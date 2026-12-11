from pydantic import BaseModel, Field, conlist
from typing import List, Optional

class ChatMessage(BaseModel):
    role: str = Field(description="'user' или 'assistant'")
    content: str = Field(..., max_length=2000, description="Текст сообщения")

# Запрос на ведение диалога
class DiagnosticChatRequest(BaseModel):
    history: conlist(ChatMessage, max_length=20) = Field(description="История диалога (макс. 20 сообщений)")
    company_info: Optional[str] = Field(default="", max_length=1000, description="Информация о компании") # Исправлена опечатка max_lenght -> max_length

class DiagnosticChatResponse(BaseModel):
    next_question: str
    is_ready_to_complete: bool = Field(description="Готов ли ИИ выдать финальный отчет")

# Финальный отчет (по ТЗ 5.7)
class EconomicEstimate(BaseModel):
    saving_time_hours: Optional[str] = None
    saving_money: Optional[str] = None
    payback_period: Optional[str] = None

class DiagnosticResult(BaseModel):
    business_summary: str
    problem_description: str
    current_process: str
    problem_causes: str
    recommended_solution: str
    ai_applicability: str
    technology_suggestions: List[str]
    expected_outcomes: str
    kpi: List[str]
    economic_estimate: EconomicEstimate
    risks: List[str]
    required_data: List[str]
    complexity: str
    missing_information: List[str]
    confidence: str
    draft_task: str