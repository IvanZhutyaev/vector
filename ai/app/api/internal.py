"""Внутренний контракт backend -> AI core.

Backend (internal/aiclient) ожидает:
  POST /internal/diagnostics/messages  -> {message, missing[], ready, source, demo}
  POST /internal/diagnostics/complete  -> {result, task_draft, source, demo}

result/task_draft должны соответствовать Go-моделям backend
(model.DiagnosticResult / model.TaskDraft) — см. app/schemas/internal.py.
"""

import json
from typing import Any

from fastapi import APIRouter, HTTPException

from app.core.llm import ask_llm
from app.core.prompts import INTERNAL_DIALOGUE_PROMPT, INTERNAL_REPORT_PROMPT, MATCH_EXPLAIN_PROMPT
from app.core.mock import mock_report_result
from app.schemas.internal import (
    InternalDiagnosticCompleteResponse,
    InternalDiagnosticMessageResponse,
    InternalDiagnosticRequest,
    InternalDiagnosticResult,
    MatchExplainRequest,
    MatchExplainResponse,
)

internal_router = APIRouter()


def _extract_json(text: str) -> Any:
    """Достаёт JSON-объект из ответа LLM, отбрасывая markdown и лишний текст."""
    cleaned = text.strip()
    if cleaned.startswith("```"):
        cleaned = cleaned.strip("`")
        if cleaned.lower().startswith("json"):
            cleaned = cleaned[4:].strip()
    start = cleaned.find("{")
    end = cleaned.rfind("}")
    if start == -1 or end == -1 or end <= start:
        return None
    try:
        return json.loads(cleaned[start:end + 1])
    except json.JSONDecodeError:
        return None


def _history_text(messages) -> str:
    parts = []
    for m in messages:
        role = "Клиент" if m.sender_type == "user" else "Ассистент"
        parts.append(f"{role}: {m.content}")
    return "\n".join(parts)


def _is_first_reply(messages) -> bool:
    """Первый ответ ассистента: в истории ещё нет сообщений от ассистента."""
    return not any(m.sender_type == "assistant" for m in messages)


def _estimate_ok(estimate: str) -> bool:
    """Оценка считается валидной, только если в ней есть конкретные цифры."""
    return any(ch.isdigit() for ch in estimate)


_COMPLEXITY_MAP = {
    "low": "low", "низкая": "low", "низкий": "low", "простая": "low", "простой": "low", "simple": "low",
    "medium": "medium", "средняя": "medium", "средний": "medium", "moderate": "medium",
    "high": "high", "высокая": "high", "высокий": "high", "complex": "high", "сложная": "high",
}


def _normalize_complexity(result: InternalDiagnosticResult) -> None:
    value = (result.complexity or "").strip().lower()
    result.complexity = _COMPLEXITY_MAP.get(value, "medium")


def _backend_problems(result: InternalDiagnosticResult) -> list[str]:
    """Зеркало validateDiagnosticResult в backend/internal/service/diagnostic.go.

    Backend отклоняет результат с 422, если нет скалярных полей, complexity
    не из low|medium|high или любой из обязательных массивов пуст.
    """
    problems = []
    for field in ("company_summary", "identified_problem", "current_process",
                  "proposed_solution", "ai_fit"):
        value = getattr(result, field)
        if not value or not str(value).strip():
            problems.append(f"empty:{field}")
    # Зеркало backend: ai_applications/limitations/missing_data могут быть пустыми.
    for field in ("root_causes", "expected_results",
                  "preliminary_kpis", "required_data", "risks",
                  "next_actions"):
        if not getattr(result, field):
            problems.append(f"empty_array:{field}")
    draft = result.task_draft
    if not draft:
        problems.append("missing:task_draft")
    elif not draft.title.strip() or not draft.problem_description.strip() or not draft.goal.strip():
        problems.append("incomplete:task_draft")
    return problems


def _company_text(company) -> str:
    if not company:
        return "не указана"
    return json.dumps(company, ensure_ascii=False)


def _merge_usage(entries: list) -> dict | None:
    """Сводит usage нескольких LLM-вызовов (ретраи complete) в одну запись."""
    entries = [e for e in entries if e]
    if not entries:
        return None
    prompt_tokens = sum(e.get("prompt_tokens") or 0 for e in entries)
    completion_tokens = sum(e.get("completion_tokens") or 0 for e in entries)
    has_tokens = any(e.get("prompt_tokens") is not None or e.get("completion_tokens") is not None
                     for e in entries)
    return {
        "source": entries[-1].get("source"),
        "model": entries[-1].get("model"),
        "kind": entries[-1].get("kind"),
        "calls": len(entries),
        "latency_ms": round(sum(e.get("latency_ms") or 0 for e in entries), 1),
        "prompt_tokens": prompt_tokens if has_tokens else None,
        "completion_tokens": completion_tokens if has_tokens else None,
        "total_tokens": (prompt_tokens + completion_tokens) if has_tokens else None,
    }


@internal_router.post("/internal/diagnostics/messages", response_model=InternalDiagnosticMessageResponse)
def internal_diagnostic_message(request: InternalDiagnosticRequest):
    history = _history_text(request.messages)
    if request.message and (not request.messages or request.messages[-1].content != request.message):
        history += f"\nКлиент: {request.message}"

    prompt = INTERNAL_DIALOGUE_PROMPT.format(
        company=_company_text(request.company),
        history=history or "(диалог только начинается)",
    )
    first_reply = _is_first_reply(request.messages)
    raw, source, usage = "", "mock", None
    payload: dict = {}
    # На первом ответе требуем estimate с цифрами — до двух попыток.
    for attempt in range(2 if first_reply else 1):
        raw, attempt_source, attempt_usage = ask_llm(prompt, "dialogue")
        source, usage = attempt_source, attempt_usage
        candidate = _extract_json(raw) or {}
        estimate_candidate = candidate.get("estimate") or ""
        if not isinstance(estimate_candidate, str):
            estimate_candidate = str(estimate_candidate)
        if not first_reply or _estimate_ok(estimate_candidate):
            payload = candidate
            break
        payload = candidate

    question = payload.get("question") or payload.get("next_question") or ""
    estimate = payload.get("estimate") or ""
    if not isinstance(estimate, str):
        estimate = str(estimate)
    estimate = estimate.strip()
    if not _estimate_ok(estimate):
        estimate = ""
    ready = bool(payload.get("ready") or payload.get("is_ready_to_complete"))

    if ready:
        # Диагностика завершена: не возвращаем пользователю JSON/сырой текст модели.
        question = question or "Спасибо! Информации достаточно — формирую отчёт диагностики."
        estimate = ""
    elif not question:
        # LLM вернула не JSON — считаем весь текст вопросом.
        question = raw.strip() if isinstance(raw, str) else ""

    if estimate:
        question = f"{estimate}\n\n{question}".strip()

    missing = payload.get("missing") or payload.get("missing_information") or []
    if not isinstance(missing, list):
        missing = [str(missing)]

    return InternalDiagnosticMessageResponse(
        message=question or "Расскажите подробнее о процессе.",
        missing=[str(item) for item in missing],
        ready=ready,
        source=source,
        demo=source == "mock",
        usage=_merge_usage([usage]),
    )


@internal_router.post("/internal/diagnostics/complete", response_model=InternalDiagnosticCompleteResponse)
def internal_diagnostic_complete(request: InternalDiagnosticRequest):
    history = _history_text(request.messages)
    prompt = INTERNAL_REPORT_PROMPT.format(
        company=_company_text(request.company),
        history=history or "(диалог только начинается)",
    )
    result: InternalDiagnosticResult | None = None
    source = "mock"
    usages: list = []
    # До двух попыток: GigaChat иногда возвращает пустые массивы/поля,
    # которые backend отклоняет с 422 — повторный запрос часто чинит это.
    for attempt in range(3):
        raw, attempt_source, attempt_usage = ask_llm(prompt, "report")
        usages.append(attempt_usage)
        if attempt_source == "mock":
            break
        payload = _extract_json(raw)
        candidate: InternalDiagnosticResult | None = None
        if payload:
            try:
                candidate = InternalDiagnosticResult.model_validate(payload)
            except Exception as exc:
                print(f"[Internal report validation error] {exc}")
        if candidate is not None:
            _normalize_complexity(candidate)
            problems = _backend_problems(candidate)
            if not problems:
                result, source = candidate, attempt_source
                break
            print(f"[Internal report] попытка {attempt + 1}: {', '.join(problems)}")

    if result is None:
        # Невалидный ответ LLM — отдаём детерминированный демо-результат,
        # чтобы backend не падал в свой fallback без KPI.
        try:
            result = InternalDiagnosticResult.model_validate(mock_report_result())
        except Exception as exc:
            raise HTTPException(status_code=500, detail=f"AI вернул некорректный результат: {exc}")
        source = "mock"

    result.demo = source == "mock"
    return InternalDiagnosticCompleteResponse(
        result=result.model_dump(mode="json"),
        task_draft=result.task_draft.model_dump(mode="json"),
        source=source,
        demo=result.demo,
        usage=_merge_usage(usages),
    )


@internal_router.post("/internal/match-explain", response_model=MatchExplainResponse)
def internal_match_explain(request: MatchExplainRequest):
    prompt = MATCH_EXPLAIN_PROMPT.format(context=request.context)
    raw, source, usage = ask_llm(prompt, "match_explain")
    explanation = raw.strip() if isinstance(raw, str) else str(raw)
    return MatchExplainResponse(
        explanation=explanation,
        source=source,
        demo=source == "mock",
        usage=_merge_usage([usage]),
    )
