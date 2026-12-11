from pydantic import BaseModel, Field, conlist
from typing import List, Optional

class ChatMessage(BaseModel):
    role: str = Field(description="'user' или 'assistant'")
    content: str = Field(..., max_length=2000, description="Текст сообщения")

class DiagnosticChatRequest(BaseModel):
    history: conlist(ChatMessage, max_length=20)
    company_info: Optional[str] = Field(default="", max_length=1000)

class DiagnosticChatResponse(BaseModel):
    next_question: str
    is_ready_to_complete: bool

class EconomicEstimate(BaseModel):
    saving_time_hours: Optional[str] = None
    saving_money: Optional[str] = None
    payback_period: Optional[str] = None

# Обновленный отчет с учетом инсайтов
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
    
    # НОВЫЕ ПОЛЯ ПО ИНСАЙТАМ:
    nda_required: bool = Field(description="Требуется ли NDA (защита данных)")
    legal_entity_requirement: str = Field(description="Требования к юрлицу исполнителя (ИП, Самозанятый, ООО)")

# --- НОВЫЕ СХЕМЫ ДЛЯ МАТЧИНГА (ТОП-3) ---
class MatchRequest(BaseModel):
    draft_task: str
    budget: Optional[str] = Field(default="Не указан")
    requires_nda: bool = Field(default=False)

class MatchedExecutor(BaseModel):
    name: str
    legal_status: str = Field(description="ИП, Самозанятый или ООО")
    trust_score: int = Field(description="Оценка надежности от 0 до 100")
    match_score: int = Field(description="Релевантность задаче от 0 до 100")
    match_reason: str = Field(description="Почему платформа рекомендует этого исполнителя")
    team_format: str = Field(description="Соло или 'Начинающий + Наставник'")

class MatchResponse(BaseModel):
    matches: List[MatchedExecutor]