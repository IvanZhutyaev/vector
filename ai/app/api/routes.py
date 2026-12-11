from fastapi import APIRouter, HTTPException
import json
from app.core.llm import ask_llm
from app.core.prompts import DIALOGUE_SYSTEM_PROMPT, FINAL_REPORT_PROMPT
from app.schemas.diagnostic import DiagnosticChatRequest, DiagnosticChatResponse, DiagnosticResult

router = APIRouter()

@router.post("/diagnostics/chat", response_model=DiagnosticChatResponse)
async def chat_with_diagnostic(request: DiagnosticChatRequest):
    """Эндпоинт для ведения диалога"""
    # Формируем историю для промпта
    history_text = "\n".join([f"{m.role}: {m.content}" for m in request.history])
    prompt = f"{DIALOGUE_SYSTEM_PROMPT}\n\nКонтекст компании: {request.company_info}\n\nИстория диалога:\n{history_text}\n\nassistant:"
    
    answer = ask_llm(prompt).strip()
    
    if "ГОТОВ_К_ЗАВЕРШЕНИЮ" in answer:
        return DiagnosticChatResponse(next_question="", is_ready_to_complete=True)
    
    return DiagnosticChatResponse(next_question=answer, is_ready_to_complete=False)

@router.post("/diagnostics/complete", response_model=DiagnosticResult)
async def complete_diagnostic(request: DiagnosticChatRequest):
    """Генерация финального отчета (ТЗ, KPI и т.д.)"""
    history_text = "\n".join([f"{m.role}: {m.content}" for m in request.history])
    prompt = FINAL_REPORT_PROMPT.format(history=history_text)
    
    raw_json = ask_llm(prompt)
    
    # Очистка от возможного маркдауна
    clean_json = raw_json.replace("```json", "").replace("```", "").strip()
    
    try:
        # Валидируем через Pydantic
        result = DiagnosticResult.model_validate_json(clean_json)
        return result
    except Exception as e:
        print(f"[JSON Parse Error] {e}\nRaw: {raw_json}")
        raise HTTPException(status_code=500, detail="AI вернул некорректный формат данных")