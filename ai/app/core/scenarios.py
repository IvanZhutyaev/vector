"""Локальные гипотезы для демо и резервного режима диагностики."""
from dataclasses import dataclass
import re

from app.core.security import mask_pii
from app.schemas.internal import InternalDiagnosticRequest, InternalDiagnosticResult


@dataclass(frozen=True)
class Scenario:
    id: str
    label: str
    operation: str
    problem: str
    title: str
    solution: str
    risk: str
    safeguard: str
    metric: str
    skills: tuple[str, ...]
    steps: tuple[str, ...]
    volume: int
    minutes: int
    reduction: int


SCENARIOS = (
    Scenario(
        "support", "Поддержка", "Обращений",
        "Менеджеры тратят время на одинаковые вопросы клиентов.",
        "Ускорить ответы клиентам",
        "Помощник ищет ответ в базе знаний и готовит черновик. Менеджер проверяет его перед отправкой.",
        "Модель может предложить устаревшие условия.",
        "Показывать ссылку на источник и передавать спорные вопросы специалисту.",
        "Время работы с обращением", ("LLM", "Python"),
        ("Собрать обезличенные обращения и проверенные ответы.",
         "Подключить поиск по базе знаний и подготовку черновиков.",
         "Сравнить время обработки и долю исправлений на одинаковых типах вопросов."),
        1200, 10, 60,
    ),
    Scenario(
        "documents", "Документы", "Документов",
        "Бухгалтер переносит реквизиты из счетов в учётную систему вручную.",
        "Автоматизировать ввод счетов",
        "Сервис извлекает реквизиты и сверяет суммы с заказами. Бухгалтер проверяет расхождения до записи в систему.",
        "Ошибка распознавания может исказить сумму платежа.",
        "Проверять контрольные суммы и исключить автоматическую оплату.",
        "Время ввода документа", ("Python", "REST API"),
        ("Подготовить обезличенные образцы счетов разных поставщиков.",
         "Сопоставить поля документа с формой учётной системы и настроить проверку сумм.",
         "Сравнить время ввода и число ошибок на контрольной выборке."),
        600, 12, 50,
    ),
    Scenario(
        "inventory", "Склад", "Позиций",
        "Кладовщики вручную сверяют остатки в таблицах и учётной системе.",
        "Упростить сверку складских остатков",
        "Сервис сопоставляет товары по артикулам и показывает расхождения. Кладовщик проверяет только спорные позиции.",
        "Разные единицы измерения могут создать ложные расхождения.",
        "Сверять единицы и подтверждать каждую корректировку вручную.",
        "Время сверки позиции", ("Python", "PostgreSQL"),
        ("Выгрузить остатки по одному складу на общую дату.",
         "Сопоставить артикулы и единицы измерения, вывести список расхождений.",
         "Проверить найденные расхождения и сравнить время сверки с ручной проверкой."),
        2400, 4, 65,
    ),
    Scenario(
        "sales", "Продажи", "Заявок",
        "Менеджеры вручную заносят заявки в CRM и распределяют их между отделами.",
        "Ускорить распределение заявок",
        "Интеграция создаёт карточку в CRM, ищет дубликаты и назначает ответственного по правилам отдела.",
        "Повторная заявка может попасть к другому менеджеру.",
        "При совпадении контактов сохранять ответственного и запрашивать подтверждение.",
        "Время распределения заявки", ("REST API", "Python"),
        ("Выбрать один канал продаж и описать правила назначения.",
         "Настроить создание карточки и проверку повторных заявок в CRM.",
         "Сравнить время распределения и долю ошибочных назначений."),
        900, 8, 55,
    ),
)
_PATTERNS = {
    "inventory": r"склад|остатк|артикул|инвентар|поставк",
    "documents": r"документ|счет[аоуы]?\b|накладн|реквизит|бухгалтер|договор",
    "sales": r"продаж|лид(а|ы|ов)?\b|заявк|сделк",
    "support": r"обращен|поддержк|отзыв|сообщен|вопрос|чат|отвеча",
}
_GENERIC = Scenario(
    "process", "Процесс", "Операций", "Нужно уточнить узкое место процесса.",
    "Проверить автоматизацию одного этапа",
    "Описать повторяющиеся действия и проверить прототип на одном типе операций.",
    "Нетиповые случаи могут потребовать ручной обработки.",
    "Передавать исключения ответственному сотруднику.",
    "Время выполнения операции", (),
    ("Зафиксировать текущий процесс.", "Выбрать повторяющийся этап.", "Сравнить время и ошибки до и после."),
    0, 0, 0,
)


def answers_for(request: InternalDiagnosticRequest) -> list[str]:
    answers = [m.content.strip() for m in request.messages if m.sender_type == "user" and m.content.strip()]
    latest = (request.message or "").strip()
    if latest and (not answers or latest != answers[-1]):
        answers.append(latest)
    return answers


def classify(answers: list[str]) -> Scenario:
    for answer in answers:
        text = answer.lower().replace("ё", "е")
        for key, pattern in _PATTERNS.items():
            if re.search(r"\b(?:" + pattern + ")", text):
                return next(item for item in SCENARIOS if item.id == key)
    return _GENERIC


def local_question(request: InternalDiagnosticRequest) -> dict:
    answers = answers_for(request)
    case = classify(answers)
    questions = [
        ("Какой процесс отнимает больше всего времени?", "проблема"),
        ("Кто выполняет эту работу и какими инструментами пользуется сейчас?", "текущий процесс"),
        (f"Сколько {case.operation.lower()} за месяц проходит через команду и сколько минут уходит на одну операцию?", "объём и время"),
        (f"Предлагаю измерять «{case.metric.lower()}». Какого результата вы хотите достичь?", "цель пилота"),
    ]
    if len(answers) >= len(questions):
        return {"ready": True, "missing": []}
    question, topic = questions[len(answers)]
    return {"ready": False, "question": question, "missing": [topic]}


def local_report(request: InternalDiagnosticRequest) -> InternalDiagnosticResult:
    answers = answers_for(request)
    case = classify(answers)
    # Данные из демо-калькулятора не являются фактами о компании.
    facts = [mask_pii(text)[0] for text in answers]
    problem = facts[0] if facts else "Описание проблемы пока отсутствует."
    process = "\n".join(facts[1:-1] if len(facts) >= 4 else facts[1:]) or "Текущий процесс нужно уточнить."
    goal = facts[-1] if len(facts) >= 4 else f"Сократить показатель «{case.metric.lower()}» без потери качества."
    kpi = dict(name=case.metric, unit="мин", direction="decrease",
               measurement_method="Сравнить среднее время на сопоставимых выборках до и после пилота.")
    uses_llm = "LLM" in case.skills
    return InternalDiagnosticResult(
        demo=True, company_summary=str((request.company or {}).get("name") or "Компания заказчика"),
        identified_problem=problem, current_process=process,
        root_causes=["Проверить, какая часть времени уходит на повторяющиеся действия."],
        proposed_solution=case.solution, ai_applications=["Подготовка черновика ответа"] if uses_llm else [],
        ai_fit=("Языковая модель готовит текст под контролем специалиста." if uses_llm else
                "Для первого пилота стоит проверить обычную автоматизацию по правилам."),
        complexity="medium", expected_results=[goal], preliminary_kpis=[kpi],
        required_data=[case.steps[0]], risks=[case.risk], limitations=[case.safeguard],
        next_actions=list(case.steps), missing_data=["Согласованные значения KPI до и после пилота"],
        assumptions=["Демо-гипотезу нужно проверить на ваших данных."],
        task_draft=dict(title=case.title, problem_description=problem, goal=goal, expected_result=goal,
                        functional_requirements=[case.solution, case.safeguard],
                        technology_approach=list(case.skills), acceptance_criteria=[case.steps[-1]],
                        kpis=[kpi], limitations=[case.risk], required_resources=[case.steps[0]]),
    )
