from typing import List, Optional, Any
from pydantic import BaseModel, Field, field_validator


def _to_text(value: Any) -> str:
    """GigaChat иногда возвращает объект/список вместо строки — приводим к тексту."""
    if value is None:
        return ""
    if isinstance(value, str):
        return value
    if isinstance(value, (int, float)):
        return str(value)
    if isinstance(value, list):
        return "; ".join(_to_text(v) for v in value if _to_text(v))
    if isinstance(value, dict):
        # Пытаемся склеить значения словаря, игнорируя пустые.
        parts = [_to_text(v) for v in value.values() if _to_text(v)]
        return "; ".join(parts) if parts else ""
    return str(value)


def _to_float(value: Any) -> Optional[float]:
    """Достаёт число из строки вида '15 минут' или '30%'."""
    if value is None or isinstance(value, bool):
        return None
    if isinstance(value, (int, float)):
        return float(value)
    if isinstance(value, str):
        import re
        match = re.search(r"-?\d+(?:[.,]\d+)?", value)
        if match:
            try:
                return float(match.group(0).replace(",", "."))
            except ValueError:
                return None
    return None


def _to_str_list(value: Any) -> list:
    """Приводит поле-массив к списку строк: LLM может вернуть объект или скаляр."""
    if value is None:
        return []
    if isinstance(value, str):
        return [value] if value.strip() else []
    if isinstance(value, list):
        return [_to_text(item) for item in value if _to_text(item)]
    if isinstance(value, dict):
        # Словарь вместо списка — берём его строковые значения.
        return [_to_text(v) for v in value.values() if _to_text(v)]
    return [_to_text(value)] if _to_text(value) else []


class DiagnosticChatMessage(BaseModel):
    sender_type: str = Field(description="'user' или 'assistant'")
    content: str


class InternalDiagnosticRequest(BaseModel):
    diagnostic_id: str
    company: Optional[dict] = None
    messages: List[DiagnosticChatMessage] = Field(default_factory=list)
    message: Optional[str] = None


class InternalDiagnosticMessageResponse(BaseModel):
    message: str
    missing: List[str] = Field(default_factory=list)
    ready: bool = False
    source: str = "demo"
    demo: bool = True
    usage: Optional[dict] = None


class InternalKPI(BaseModel):
    name: str
    description: str = ""
    unit: str = ""
    baseline: Optional[float] = None
    target: Optional[float] = None
    direction: str = "increase"
    measurement_method: str = ""

    @field_validator("name", "description", "unit", "direction", "measurement_method", mode="before")
    @classmethod
    def coerce_kpi_strings(cls, v):
        return _to_text(v)

    @field_validator("baseline", "target", mode="before")
    @classmethod
    def coerce_kpi_numbers(cls, v):
        return _to_float(v)


class InternalTaskDraft(BaseModel):
    title: str
    problem_description: str
    goal: str
    functional_requirements: List[str] = Field(default_factory=list)
    expected_result: str = ""
    technology_approach: List[str] = Field(default_factory=list)
    acceptance_criteria: List[str] = Field(default_factory=list)
    kpis: List[InternalKPI] = Field(default_factory=list)
    limitations: List[str] = Field(default_factory=list)
    estimated_timeline: str = ""
    estimated_budget: str = ""
    estimate_rationale: str = ""
    required_resources: List[str] = Field(default_factory=list)

    @field_validator("title", "problem_description", "goal", "expected_result", "estimated_timeline", "estimated_budget", "estimate_rationale", mode="before")
    @classmethod
    def coerce_draft_strings(cls, v):
        return _to_text(v)

    @field_validator(
        "functional_requirements", "technology_approach",
        "acceptance_criteria", "limitations", "required_resources", mode="before",
    )
    @classmethod
    def coerce_draft_lists(cls, v):
        return _to_str_list(v)

    @field_validator("kpis", mode="before")
    @classmethod
    def coerce_draft_kpis(cls, v):
        if isinstance(v, dict):
            return [v]
        return v if isinstance(v, list) else []


class InternalEconomicAssessment(BaseModel):
    current_monthly_hours: Optional[float] = None
    hourly_cost: Optional[float] = None
    automation_percent: Optional[float] = None
    monthly_savings: Optional[float] = None
    implementation_cost: Optional[float] = None
    payback_months: Optional[float] = None
    assumptions: List[str] = Field(default_factory=list)


class InternalDiagnosticResult(BaseModel):
    company_summary: str
    identified_problem: str
    current_process: str
    root_causes: List[str]
    proposed_solution: str
    ai_applications: List[str]
    ai_fit: str
    complexity: str
    expected_results: List[str]
    preliminary_kpis: List[InternalKPI]
    required_data: List[str]
    risks: List[str]
    limitations: List[str]
    next_actions: List[str]
    missing_data: List[str]
    assumptions: List[str] = Field(default_factory=list)
    economic_assessment: InternalEconomicAssessment = Field(default_factory=InternalEconomicAssessment)
    task_draft: InternalTaskDraft
    demo: bool = False

    @field_validator(
        "company_summary", "identified_problem", "current_process",
        "proposed_solution", "ai_fit", "complexity", mode="before",
    )
    @classmethod
    def coerce_strings(cls, v):
        return _to_text(v)

    @field_validator(
        "root_causes", "ai_applications", "expected_results",
        "required_data", "risks", "limitations", "next_actions",
        "missing_data", "assumptions", mode="before",
    )
    @classmethod
    def coerce_lists(cls, v):
        return _to_str_list(v)

    @field_validator("preliminary_kpis", mode="before")
    @classmethod
    def coerce_kpi_list(cls, v):
        if isinstance(v, dict):
            return [v]
        return v if isinstance(v, list) else []


class InternalDiagnosticCompleteResponse(BaseModel):
    result: dict
    task_draft: dict
    source: str = "demo"
    demo: bool = True
    usage: Optional[dict] = None


class MatchExplainRequest(BaseModel):
    context: str


class MatchExplainResponse(BaseModel):
    explanation: str
    source: str
    demo: bool
    usage: Optional[dict] = None
