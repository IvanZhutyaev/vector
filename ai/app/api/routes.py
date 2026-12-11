from fastapi import APIRouter, HTTPException
import json
from app.core.llm import ask_llm
from app.core.prompts import DIALOGUE_SYSTEM_PROMPT, FINAL_REPORT_PROMPT, MATCHING_PROMPT
from app.schemas.diagnostic import (
    DiagnosticChatRequest, DiagnosticChatResponse, 
    DiagnosticResult, MatchRequest, MatchResponse
)

router = APIRouter()

@router.post("/diagnostics/chat", response_model=DiagnosticChatResponse)
async def chat_with_diagnostic(request: DiagnosticChatRequest):
    history_text = "\n".join([f"{m.role}: {m.content}" for m in request.history])
    prompt = f"{DIALOGUE_SYSTEM_PROMPT}\n\nКонтекст: {request.company_info}\n\nИстория:\n{history_text}\n\nassistant:"
    answer = ask_llm(prompt).strip()
    if "ГОТОВ_К_ЗАВЕРШЕНИЮ" in answer:
        return DiagnosticChatResponse(next_question="", is_ready_to_complete=True)
    return DiagnosticChatResponse(next_question=answer, is_ready_to_complete=False)

@router.post("/diagnostics/complete", response_model=DiagnosticResult)
async def complete_diagnostic(request: DiagnosticChatRequest):
    history_text = "\n".join([f"{m.role}: {m.content}" for m in request.history])
    prompt = FINAL_REPORT_PROMPT.format(history=history_text)
    raw_json = ask_llm(prompt).replace("```json", "").replace("```", "").strip()
    try:
        return DiagnosticResult.model_validate_json(raw_json)
    except Exception as e:
        print(f"[JSON Error] {e}")
        raise HTTPException(status_code=500, detail="AI вернул некорректный JSON")

@router.post("/match", response_model=MatchResponse)
async def match_executors(request: MatchRequest):
    # В реальности здесь мы бы делали запрос в Go-бэкенд за списком исполнителей.
    # Но для хакатона используем мок-данные прямо тут.
    executors_mock = [
        {"name": "ООО 'НейроЛаб'", "legal_status": "ООО", "skills": ["LLM", "Python"], "nda": True},
        {"name": "Иван (ИП)", "legal_status": "ИП", "skills": ["Чат-боты"], "nda": True},
        {"name": "Команда 'Стажеры+'", "legal_status": "Самозанятые", "skills": ["Боты"], "nda": False, "mentor": True},
        {"name": "Петя (Физлицо)", "legal_status": "Физлицо", "skills": ["Вайбкодинг"], "nda": False} # Наш фильтр его отсеет
    ]
    
    prompt = MATCHING_PROMPT.format(
        draft_task=request.draft_task,
        budget=request.budget,
        requires_nda=request.requires_nda,
        executors_json=json.dumps(executors_mock, ensure_ascii=False)
    )
    
    raw_json = ask_llm(prompt).replace("```json", "").replace("```", "").strip()
    try:
        return MatchResponse.model_validate_json(raw_json)
    except Exception:
        raise HTTPException(status_code=500, detail="Ошибка матчинга")