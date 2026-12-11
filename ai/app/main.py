from fastapi import FastAPI
from pydantic import BaseModel, Field

from app.core.config import get_settings

settings = get_settings()

app = FastAPI(
    title="Вектор AI Core",
    version="0.0.1",
    description="Внутренний AI-компонент. В каркасе доступна только проверка живости.",
)


class DiagnosticMessage(BaseModel):
    sender_type: str
    content: str


class DiagnosticMessageRequest(BaseModel):
    diagnostic_id: str
    company: dict | None = None
    messages: list[DiagnosticMessage] = Field(default_factory=list)
    message: str


class DiagnosticMessageResponse(BaseModel):
    message: str
    missing: list[str] = Field(default_factory=list)
    ready: bool = False
    source: str = "demo"
    demo: bool = True


class DiagnosticCompleteRequest(BaseModel):
    diagnostic_id: str
    company: dict | None = None
    messages: list[DiagnosticMessage] = Field(default_factory=list)


class DiagnosticCompleteResponse(BaseModel):
    result: dict
    task_draft: dict
    source: str = "demo"
    demo: bool = True


@app.get("/health")
def health() -> dict[str, str]:
    return {"status": "ok", "service": "ai"}


@app.post("/internal/diagnostics/messages", response_model=DiagnosticMessageResponse)
def diagnostic_message(request: DiagnosticMessageRequest) -> DiagnosticMessageResponse:
    text = request.message.strip()
    lower = text.lower()

    missing: list[str] = []
    if "час" not in lower:
        missing.append("Сколько часов или обращений сотрудники обрабатывают вручную")
    if "канал" not in lower:
        missing.append("Через какие каналы поступают обращения")

    if "каф" in lower or "ресторан" in lower or "отзыв" in lower:
        reply = (
            "Понимаю задачу: нужно сократить ручную обработку обращений клиентов "
            "и сохранить контроль сотрудника над сложными или негативными случаями. "
            "Уточните, пожалуйста, сколько обращений поступает в день, сколько времени "
            "занимает ответ в среднем и через какие каналы приходят сообщения."
        )
        ready = bool("обращ" in lower and "час" in lower)
    else:
        reply = (
            "Опишите повторяющийся бизнес-процесс, частоту его выполнения, "
            "участников, затрачиваемые ресурсы и ожидаемый результат."
        )
        ready = False

    return DiagnosticMessageResponse(
        message=reply,
        missing=missing,
        ready=ready,
        source="demo",
        demo=True,
    )


@app.post("/internal/diagnostics/complete", response_model=DiagnosticCompleteResponse)
def diagnostic_complete(request: DiagnosticCompleteRequest) -> DiagnosticCompleteResponse:
    company = request.company or {}
    company_name = company.get("name") or "Демонстрационная компания"
    industry = company.get("industry") or "не указана"

    result = {
        "company_summary": f"{company_name}, отрасль: {industry}.",
        "identified_problem": "Часть повторяющихся обращений клиентов обрабатывается вручную.",
        "current_process": "Сотрудники получают обращения, классифицируют и формируют ответы вручную.",
        "root_causes": [
            "Высокая доля однотипных обращений.",
            "Отсутствие единой автоматической классификации.",
        ],
        "proposed_solution": "Использовать ИИ-ассистент для черновиков ответов с обязательной проверкой сотрудником.",
        "ai_applications": ["классификация обращений", "черновики ответов", "маршрутизация"],
        "ai_fit": "ИИ подходит как вспомогательный инструмент, не как полностью автономная система.",
        "complexity": "medium",
        "expected_results": [
            "Сокращение времени первичной обработки обращения.",
            "Повышение единообразия ответов.",
        ],
        "preliminary_kpis": [
            {
                "name": "Среднее время первичного ответа",
                "description": "Время от получения обращения до первого ответа",
                "unit": "minutes",
                "baseline": None,
                "target": None,
            },
            {
                "name": "Доля обращений с автоматическим черновиком",
                "description": "Количество обращений, для которых система создала черновик",
                "unit": "percent",
                "baseline": None,
                "target": None,
            },
        ],
        "required_data": [
            "Количество обращений в день.",
            "Среднее время обработки.",
            "Стоимость рабочего часа.",
            "Каналы поступления обращений.",
        ],
        "risks": [
            "Некорректные ответы ИИ.",
            "Передача конфиденциальных данных.",
            "Недостаточная точность классификации.",
        ],
        "limitations": [
            "Данные недостаточны для точного финансового расчёта.",
            "Человеческий контроль остаётся обязательным.",
        ],
        "next_actions": [
            "Собрать реальные показатели за 2–4 недели.",
            "Провести ограниченный пилот.",
            "Зафиксировать KPI до запуска.",
        ],
        "missing_data": [
            "Количество обращений в день.",
            "Среднее время обработки.",
            "Стоимость рабочего часа.",
        ],
        "assumptions": [
            "Показатели и экономический эффект являются гипотетическими до сбора данных.",
        ],
        "economic_assessment": {
            "current_monthly_hours": None,
            "hourly_cost": None,
            "automation_percent": None,
            "monthly_savings": None,
            "implementation_cost": None,
            "payback_months": None,
            "assumptions": [
                "Точные финансовые показатели не рассчитаны из-за отсутствия исходных данных.",
            ],
        },
        "demo": True,
    }

    task_draft = {
        "title": "ИИ-помощник для обработки клиентских обращений",
        "problem_description": "Сотрудники вручную обрабатывают повторяющиеся обращения клиентов.",
        "goal": "Сократить время первичной обработки и сохранить контроль сотрудника.",
        "functional_requirements": [
            "Классифицировать входящие обращения.",
            "Формировать черновик ответа.",
            "Маршрутизировать сложные обращения сотруднику.",
        ],
        "expected_result": "Рабочий пилот с измеренными KPI и возможностью ручной проверки.",
        "technology_approach": ["LLM", "API-интеграция", "ручная верификация"],
        "acceptance_criteria": [
            "Черновики доступны для проверки сотрудником.",
            "Сложные обращения передаются человеку.",
            "Измерены согласованные KPI.",
        ],
        "kpis": result["preliminary_kpis"],
        "limitations": [
            "Без реальных интеграционных данных система не подтверждает производственный эффект.",
        ],
        "estimated_timeline": "Уточняется на этапе пилота.",
        "required_resources": [
            "История обращений.",
            "Ответственный сотрудник.",
            "Согласованные критерии качества.",
        ],
    }

    result["task_draft"] = task_draft
    return DiagnosticCompleteResponse(
        result=result,
        task_draft=task_draft,
        source="demo",
        demo=True,
    )


if __name__ == "__main__":
    import uvicorn

    uvicorn.run(app, host="0.0.0.0", port=settings.port)
