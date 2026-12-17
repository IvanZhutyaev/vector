"""Keep profile hints separate from the process described in the current dialogue."""
import json

from app.schemas.internal import InternalDiagnosticRequest


def history_text(request: InternalDiagnosticRequest) -> str:
    messages = request.messages
    parts = []
    for message in messages:
        role = "Клиент" if message.sender_type == "user" else "Ассистент"
        parts.append(f"{role}: {message.content}")
    if request.message and (not messages or messages[-1].sender_type != "user"
                            or messages[-1].content != request.message):
        parts.append(f"Клиент: {request.message}")
    return "\n".join(parts)


_PROFILE_PROBLEM_KEYS = {"pain_points", "goals", "challenge", "process", "goal"}


def company_text(company: dict | None, *, report: bool = False) -> str:
    if not company:
        return "не указана"
    # The profile may describe a different process. Keep only neutral company facts.
    facts = {k: v for k, v in company.items() if k in ("name", "industry", "employee_count")}
    context = company.get("business_context")
    if report and isinstance(context, dict):
        neutral = {k: v for k, v in context.items() if k not in _PROFILE_PROBLEM_KEYS}
        if neutral:
            facts["business_context"] = neutral
    return json.dumps(facts, ensure_ascii=False) if facts else "не указана"
