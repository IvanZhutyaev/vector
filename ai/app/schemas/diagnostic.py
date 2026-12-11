from pydantic import BaseModel, Field, conlist
from typing import List, Optional

class ChatMessage(BaseModel):
    role: str = Field(description="'user' или 'assistant'")
    content: str = Field(..., max_length=2000)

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

# --- НОВАЯ СТРУКТУРА ---
class ExecutorRequirements(BaseModel):
    legal_entity: str = Field(description="Только ИП, Самозанятые, ООО")
    nda_required: bool = Field(description="Нужен ли NDA")
    confidentiality_notes: Optional[str] = Field(default=None, description="Какие данные защищаем")
    min_trust_score: int = Field(default=50, description="Минимальный рейтинг доверия")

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
    
    # Текст для людей (внутри него тоже будут требования)
    draft_task: str 
    
    # Структура для алгоритма матчинга
    executor_requirements: ExecutorRequirements

# --- Обновляем запрос для матчинга ---
class MatchRequest(BaseModel):
    draft_task: str
    budget: Optional[str] = Field(default="Не указан")
    executor_requirements: ExecutorRequirements # Передаем весь объект

class MatchedExecutor(BaseModel):
    name: str
    legal_status: str
    trust_score: int
    match_score: int
    match_reason: str
    team_format: str

class MatchResponse(BaseModel):
    matches: List[MatchedExecutor]