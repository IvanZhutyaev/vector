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
from app.core.prompts import INTERNAL_DIALOGUE_PROMPT, INTERNAL_REPORT_PROMPT
from app.core.mock import mock_report_result
from app.schemas.internal import (
    InternalDiagnosticCompleteResponse,
    InternalDiagnosticMessageResponse,
    InternalDiagnosticRequest,
    InternalDiagnosticResult,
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


def _company_text(company) -> str:
    if not company:
        return "не указана"
    return json.dumps(company, ensure_ascii=False)


@internal_router.post("/internal/diagnostics/messages", response_model=InternalDiagnosticMessageResponse)
async def internal_diagnostic_message(request: InternalDiagnosticRequest):
    history = _history_text(request.messages)
    if request.message and (not request.messages or request.messages[-1].content != request.message):
        history += f"\nКлиент: {request.message}"

    prompt = INTERNAL_DIALOGUE_PROMPT.format(
        company=_company_text(request.company),
        history=history or "(диалог только начинается)",
    )
    raw, source = ask_llm(prompt, "dialogue")
    payload = _extract_json(raw) or {}

    question = payload.get("question") or payload.get("next_question") or ""
    if not question:
        # LLM вернула не JSON — считаем весь текст вопросом.
        question = raw.strip() if isinstance(raw, str) else ""

    ready = bool(payload.get("ready") or payload.get("is_ready_to_complete"))
    missing = payload.get("missing") or payload.get("missing_information") or []
    if not isinstance(missing, list):
        missing = [str(missing)]

    return InternalDiagnosticMessageResponse(
        message=question or "Расскажите подробнее о процессе.",
        missing=[str(item) for item in missing],
        ready=ready,
        source=source,
        demo=source == "mock",
    )


@internal_router.post("/internal/diagnostics/complete", response_model=InternalDiagnosticCompleteResponse)
async def internal_diagnostic_complete(request: InternalDiagnosticRequest):
    history = _history_text(request.messages)
    prompt = INTERNAL_REPORT_PROMPT.format(
        company=_company_text(request.company),
        history=history or "(диалог только начинается)",
    )
    raw, source = ask_llm(prompt, "report")
    payload = _extract_json(raw)

    result: InternalDiagnosticResult | None = None
    if payload:
        try:
            result = InternalDiagnosticResult.model_validate(payload)
        except Exception as exc:
            print(f"[Internal report validation error] {exc}")
            result = None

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
    )
