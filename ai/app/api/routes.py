from fastapi import APIRouter, HTTPException, Request
import json
from app.core.estimation.prose import filter_estimates
from app.core.llm import ask_llm
from app.core.limiter import limiter
from app.core.prompts import (
    DIALOGUE_SYSTEM_PROMPT,
    FINAL_REPORT_PROMPT,
    MATCHING_PROMPT,
)
from app.core.security import detect_prompt_injection
from app.schemas.diagnostic import (
    DiagnosticChatRequest,
    DiagnosticChatResponse,
    DiagnosticResult,
    MatchRequest,
    MatchResponse,
)

router = APIRouter()


def extract_json(text: str) -> str:
    """Вырезает JSON-объект из ответа ИИ, отбрасывая лишний текст до и после."""
    start = text.find("{")
    end = text.rfind("}")
    if start != -1 and end != -1 and end > start:
        return text[start:end + 1]
    return text


def _validate_history(history) -> None:
    """
    Проверяет сообщения пользователя на попытки prompt injection.
    При обнаружении кидает HTTPException(400).
    """
    for msg in history:
        if detect_prompt_injection(msg.content):
            raise HTTPException(
                status_code=400,
                detail="Запрос содержит потенциально опасную конструкцию и был отклонён системой безопасности.",
            )


@router.post("/diagnostics/chat", response_model=DiagnosticChatResponse)
@limiter.limit("20/minute")
def chat_with_diagnostic(request: Request, body: DiagnosticChatRequest):
    user_messages_count = sum(1 for m in body.history if m.role == "user")
    if user_messages_count >= 6:
        return DiagnosticChatResponse(next_question="", is_ready_to_complete=True)

    _validate_history(body.history)
    if detect_prompt_injection(body.company_info):
        raise HTTPException(
            status_code=400,
            detail="Запрос содержит потенциально опасную конструкцию и был отклонён системой безопасности.",
        )

    history_text = "\n".join([f"{m.role}: {m.content}" for m in body.history])
    prompt = (
        f"{DIALOGUE_SYSTEM_PROMPT}\n\n"
        f"Контекст: {body.company_info}\n\n"
        f"История:\n{history_text}\n\nassistant:"
    )

    answer, _source, _usage = ask_llm(prompt, "chat")
    answer = answer.strip()

    if "ГОТОВ_К_ЗАВЕРШЕНИЮ" in answer:
        return DiagnosticChatResponse(next_question="", is_ready_to_complete=True)
    return DiagnosticChatResponse(next_question=filter_estimates(answer), is_ready_to_complete=False)


@router.post("/diagnostics/complete", response_model=DiagnosticResult)
@limiter.limit("10/minute")
def complete_diagnostic(request: Request, body: DiagnosticChatRequest):
    _validate_history(body.history)
    if detect_prompt_injection(body.company_info):
        raise HTTPException(
            status_code=400,
            detail="Запрос содержит потенциально опасную конструкцию и был отклонён системой безопасности.",
        )

    history_text = "\n".join([f"{m.role}: {m.content}" for m in body.history])
    prompt = FINAL_REPORT_PROMPT.format(history=history_text)

    raw_response, _source, _usage = ask_llm(prompt, "result")
    clean_json = extract_json(raw_response)

    try:
        payload = json.loads(clean_json)
        # В этом контракте нет подтверждённых затрат на внедрение и эксплуатацию.
        if isinstance(payload.get("economic_estimate"), dict):
            payload["economic_estimate"]["payback_period"] = "не оценено"
        return DiagnosticResult.model_validate(filter_estimates(payload))
    except Exception as e:
        print(f"[JSON Error] {type(e).__name__}", flush=True)
        raise HTTPException(status_code=500, detail="AI вернул некорректный JSON")


@router.post("/match", response_model=MatchResponse)
@limiter.limit("10/minute")
def match_executors(request: Request, body: MatchRequest):
    if detect_prompt_injection(body.draft_task):
        raise HTTPException(
            status_code=400,
            detail="Запрос содержит потенциально опасную конструкцию и был отклонён системой безопасности.",
        )

    executors_mock = [
        {"name": "ООО 'НейроЛаб'", "legal_status": "ООО", "skills": ["LLM", "Python"], "nda": True},
        {"name": "Иван (ИП)", "legal_status": "ИП", "skills": ["Чат-боты"], "nda": True},
        {"name": "Команда 'Стажеры+'", "legal_status": "Самозанятые", "skills": ["Боты"], "nda": False, "mentor": True},
        {"name": "Петя (Физлицо)", "legal_status": "Физлицо", "skills": ["Вайбкодинг"], "nda": False},
    ]

    req_str = json.dumps(body.executor_requirements.model_dump(), ensure_ascii=False)

    prompt = MATCHING_PROMPT.format(
        draft_task=body.draft_task,
        budget=body.budget,
        requirements=req_str,
        executors_json=json.dumps(executors_mock, ensure_ascii=False),
    )

    raw_response, _source, _usage = ask_llm(prompt, "match")
    clean_json = extract_json(raw_response)

    try:
        return MatchResponse.model_validate_json(clean_json)
    except Exception as e:
        print(f"[Match JSON Error] {type(e).__name__}", flush=True)
        raise HTTPException(status_code=500, detail="Ошибка матчинга")