from typing import List, Optional, Any
from pydantic import BaseModel, Field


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


class InternalKPI(BaseModel):
    name: str
    description: str = ""
    unit: str = ""
    baseline: Optional[float] = None
    target: Optional[float] = None
    direction: str = "increase"
    measurement_method: str = ""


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
    required_resources: List[str] = Field(default_factory=list)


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


class InternalDiagnosticCompleteResponse(BaseModel):
    result: dict
    task_draft: dict
    source: str = "demo"
    demo: bool = True
