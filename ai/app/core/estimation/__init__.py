"""Private estimation step after the normal diagnostic report has been validated."""
import hashlib
import json
import re
from datetime import date

from pydantic import ValidationError

from app.core.llm import ask_llm
from app.core.runtime import local_mode
from app.core.security import mask_pii
from app.schemas.internal import InternalDiagnosticRequest, InternalDiagnosticResult
from .calculation import calculate
from .plan import (LOCAL_PLAN_PROMPT, PLAN_PROMPT, Plan, expand_local_plan, repair_coverage,
                   repair_scope, repair_structure, sanitize_plan_payload)
from .rates import COMPARISON, Unavailable, check_freshness


def _range(values: list[int]) -> str:
    return "–".join(f"{n:,}".replace(",", " ") for n in dict.fromkeys(values))


def _customer_context(request: InternalDiagnosticRequest) -> dict:
    answers = [m.content for m in request.messages if m.sender_type == "user"]
    if request.message and (not answers or answers[-1] != request.message):
        answers.append(request.message)
    company = request.company or {}
    if not any(a.strip() for a in answers) and not company.get("business_context"):
        raise Unavailable("missing_context")
    for key in ("currency", "budget_currency"):
        if str(company.get(key, "RUB")).upper() not in ("RUB", "РУБ", "₽"):
            raise Unavailable("unsupported_market")
    for key in ("country", "development_country"):
        if str(company.get(key, "RU")).upper() not in ("RU", "RUS", "РОССИЯ", "РФ", "RUSSIA"):
            raise Unavailable("unsupported_market")
    text = " ".join(answers + [str(company.get("business_context", ""))])
    if re.search(r"\b(USD|EUR|GBP|KZT|BYN|CNY|AED|евро|доллар\w*|тенге)\b|[$€£]", text, re.I):
        raise Unavailable("unsupported_market")
    return {"company": company, "answers": answers}


def _merge_usage(first, second):
    if not first:
        return second
    if not second:
        return first
    merged = dict(first)
    for key, value in second.items():
        if isinstance(value, (int, float)) and isinstance(merged.get(key), (int, float)):
            merged[key] = merged[key] + value
        else:
            merged[key] = value
    return merged


def _audit(request: InternalDiagnosticRequest, record: dict) -> None:
    # Same stdout sink as [USAGE]. Do not log dialogue, company, exact quotes or raw responses.
    record["diagnostic_hash"] = hashlib.sha256(request.diagnostic_id.encode()).hexdigest()
    line = json.dumps(record, ensure_ascii=False, default=str)
    print("[ESTIMATE] " + mask_pii(line)[0], flush=True)


def apply_estimate(request: InternalDiagnosticRequest, result: InternalDiagnosticResult) -> dict | None:
    """Replace all estimate fields, including on failure. Return only LLM usage to the caller."""
    draft = result.task_draft
    economics = result.economic_assessment
    economics.implementation_cost = economics.payback_months = None
    draft.estimated_budget = draft.estimated_timeline = "Недостаточно данных"
    draft.estimate_rationale = "Для расчёта нужно уточнить объём работ и зависимости."
    usage = None
    trace = None
    reason = "planner_error"
    # Модель ошибается в структуре плана (пропущенные поля, Coverage,
    # зависимости) — до трёх попыток с текстом причины отказа.
    feedback = ""
    for _attempt in range(1 if local_mode() else 3):
        try:
            if result.demo:
                raise Unavailable("demo")
            if not draft.functional_requirements:
                raise Unavailable("incomplete_scope_empty_draft")
            context = _customer_context(request)
            today = date.today()
            check_freshness(COMPARISON, today)
            spec = draft.model_dump(exclude={"estimated_budget", "estimated_timeline", "estimate_rationale"})
            data = {"customer": context, "specification": spec, "complexity": result.complexity,
                    "risks": result.risks, "missing": result.missing_data, "required_data": result.required_data}
            prompt = PLAN_PROMPT
            # Keep the full schema when the customer specifies capacity or waiting times.
            compact = local_mode() and not re.search(
                r"команд|разработчик|час\w* в неделю|ч/нед|ожидани|доступ через|worker|team",
                json.dumps(context, ensure_ascii=False), re.I)
            if compact:
                prompt = LOCAL_PLAN_PROMPT
                data = {"customer": context["answers"], "requirements": draft.functional_requirements,
                        "context": context["company"].get("business_context"),
                        "approach": draft.technology_approach, "missing": result.missing_data}
            raw, source, step_usage = ask_llm(
                prompt + json.dumps(data, ensure_ascii=False) + feedback, "estimate")
            usage = _merge_usage(usage, step_usage)
            if source == "mock" or not isinstance(raw, str):
                raise Unavailable("planner_unavailable")
            cleaned = raw.strip().removeprefix("```json").strip("` \r\n")
            payload = json.loads(cleaned)
            if isinstance(payload, dict) and payload.get("blockers"):
                raise Unavailable("blockers_" + "|".join(str(b)[:60] for b in payload["blockers"][:3]))
            plan = Plan.model_validate(expand_local_plan(payload) if compact else sanitize_plan_payload(payload))
            if not compact:
                repair_coverage(plan, draft.functional_requirements)
            customer = "\n".join(context["answers"] + [json.dumps(context["company"], ensure_ascii=False)])
            scope_corpus = customer + " " + " ".join(
                draft.functional_requirements + draft.technology_approach)
            if not compact:
                repair_scope(plan, scope_corpus, draft.functional_requirements[0])
                repair_structure(plan, customer)
            trace = calculate(plan, customer, draft.functional_requirements, draft.technology_approach, today)
            break
        except Unavailable as exc:
            reason = str(exc)
            if reason in {"demo", "missing_context", "unsupported_market", "stale_rates", "invalid_rates"}:
                break
            hint = ""
            if "uncovered_" in reason:
                reqs = draft.functional_requirements
                missed = [reqs[int(i) - 1] for i in reason.split("uncovered_", 1)[1].split("_")
                          if i.isdigit() and 0 < int(i) <= len(reqs)]
                hint = (" Требования без покрытия: " + "; ".join(missed) +
                        ". Добавь или расширь задачи build/integration/ai/data/security "
                        "с этими номерами в requirements.")
            feedback = (f"\nПредыдущий план отклонён проверкой: {reason}.{hint} "
                        "Составь план заново, устранив причину.")
        except ValidationError as exc:
            # Только пути и типы ошибок схемы — без значений и контекста клиента.
            detail = ";".join(f"{'.'.join(map(str, e['loc']))}:{e['type']}" for e in exc.errors()[:5])
            reason = "invalid_plan_" + detail[:180]
            feedback = "\nПредыдущий план не прошёл схему. Верни строго один JSON с полями из инструкции."
        except json.JSONDecodeError:
            reason = "invalid_plan_json"
            feedback = "\nОтвет не является JSON. Верни строго один JSON-объект без пояснений."
        except Exception as exc:
            # A failed optional call must never invalidate a usable technical specification.
            reason = "planner_error_" + type(exc).__name__
            break
    if trace is not None:
        _audit(request, trace)
        draft.estimated_budget = _range(trace["implementation_rub"]) + " ₽"
        draft.estimated_timeline = _range([s["calendar_days"] for s in trace["schedule"]]) + " календ. дн."
        capacity = " + ".join(map(str, trace["weekly_hours"]))
        confidence = "средняя" if trace["confidence"] == "medium" else "низкая"
        draft.estimate_rationale = (
            f"Разовые работы по ТЗ — {_range(trace['effort_hours'])} чел.-ч по ставкам подрядчиков РФ. "
            f"Расчётная загрузка — {capacity} ч/нед. Уверенность {confidence}. "
            "API, хостинг и поддержка оцениваются отдельно."
        )
        economics.implementation_cost = trace["implementation_midpoint_rub"]
        economics.assumptions.append("Стоимость внедрения — середина диапазона разовых работ. "
                                     "Для окупаемости нужны подтверждённая экономия и текущие расходы.")
        return usage

    if reason in {"unsupported_market", "unsupported_role", "stale_rates", "invalid_rates"}:
        draft.estimate_rationale = "Нет актуальных подтверждённых ставок для выбранного рынка или специалистов."
    elif reason == "demo" or reason.startswith("planner_"):
        draft.estimate_rationale = "Расчёт по ТЗ недоступен. Повторите оценку позднее."
    _audit(request, {"status": "unavailable", "reason": reason, "confidence": "none"})
    return usage
