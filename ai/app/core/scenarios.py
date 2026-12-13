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
    keywords: tuple[str, ...] = ()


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
        ("обращен*", "поддержк*", "отзыв*", "сообщен*", "вопрос*", "чат*", "отвеча*", "ответ", "ответы", "ответов"),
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
        ("документ*", "счет", "счета", "счетов", "счеты", "счету", "накладн*", "реквизит*", "бухгалтер*", "договор*"),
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
        ("склад*", "остатк*", "артикул*", "инвентар*", "поставк*", "кладовщик*"),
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
        ("продаж*", "лид", "лида", "лиды", "лидов", "заявк*", "заявок", "сделк*"),
    ),
)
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
    # Plain words or prefixes ending in "*". The guest demo uses the same vocabulary offline.
    for answer in answers:
        words = set(re.findall(r"\w+", answer.lower().replace("ё", "е")))
        scores = []
        for case in SCENARIOS:
            matches = sum(
                any(word.startswith(term[:-1]) for word in words) if term.endswith("*") else term in words
                for term in case.keywords
            )
            scores.append(matches)
        best = max(scores)
        if best and scores.count(best) == 1:
            return SCENARIOS[scores.index(best)]
    return _GENERIC


# Only an explicit pair of times with the same unit can prefill a KPI.
_TIME_GOAL = re.compile(
    r"\bс\s+(\d{1,4}(?:[.,]\d+)?)\s*(?:мин(?:ут[ыу]?)?\.?\s+)?до\s+"
    r"(\d{1,4}(?:[.,]\d+)?)\s*мин(?:ут[ыу]?)?\b", re.I
)


def time_goal(answers: list[str]) -> tuple[float, float] | None:
    pairs = _TIME_GOAL.findall(" ".join(answers))
    if len(pairs) != 1:
        return None
    before, after = (float(n.replace(",", ".")) for n in pairs[0])
    return (before, after) if before > after > 0 else None


_PROCESS = re.compile(r"\b(?:excel|crm|1с|1c|таблиц\w*|почт\w*)\b", re.I)
_GOAL_QUESTION = "Какого результата вы хотите достичь?"


def local_question(request: InternalDiagnosticRequest) -> dict:
    answers = answers_for(request)
    case = classify(answers)
    text = " ".join(answers).lower()
    goal = time_goal(answers)
    monthly = re.search(r"\b\d[\d ]*\s*\w+\s+(?:в|за)\s+месяц\b", text)
    duration = re.search(r"\d\s*мин", text)
    process = _PROCESS.search(text)
    questions = [
        ("Какой процесс отнимает больше всего времени?", "проблема", bool(answers)),
        ("Кто выполняет эту работу и какими инструментами пользуется сейчас?", "текущий процесс", process),
        (f"Сколько {case.operation.lower()} за месяц проходит через команду и сколько минут уходит на одну операцию?",
         "объём и время", monthly and duration),
        (f"Предлагаю измерять «{case.metric.lower()}». {_GOAL_QUESTION}",
         "цель пилота", goal),
    ]
    asked = {m.content.strip() for m in request.messages if m.sender_type == "assistant"}
    if len(answers) < 4:
        for index, (question, topic, known) in enumerate(questions):
            # Legacy clients may submit just the answers without assistant turns.
            if not known and question not in asked and (asked or index >= len(answers)):
                return {"ready": False, "question": question, "missing": [topic]}
    return {"ready": True, "missing": []}


def local_report(request: InternalDiagnosticRequest) -> InternalDiagnosticResult:
    answers = answers_for(request)
    case = classify(answers)
    # Данные из демо-калькулятора не являются фактами о компании.
    facts = [mask_pii(text)[0] for text in answers]
    problem = facts[0] if facts else "Описание проблемы пока отсутствует."
    goal_asked = any(m.sender_type == "assistant" and m.content.endswith(_GOAL_QUESTION)
                     for m in request.messages)
    has_goal = len(facts) >= 4 or (goal_asked and len(facts) >= 2)
    details = facts[1:-1] if has_goal else facts[1:]
    if _PROCESS.search(problem):
        details.insert(0, problem)
    process = "\n".join(details) or "Текущий процесс нужно уточнить."
    goal = facts[-1] if has_goal else f"Сократить показатель «{case.metric.lower()}» без потери качества."
    kpi = dict(name=case.metric, unit="мин", direction="decrease",
               measurement_method="Сравнить среднее время на сопоставимых выборках до и после пилота.")
    times = time_goal(facts)
    if times:
        kpi.update(baseline=times[0], target=times[1])
        goal = f"Сократить показатель «{case.metric.lower()}» с {times[0]:g} до {times[1]:g} мин."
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
        next_actions=list(case.steps), missing_data=[] if times else ["Согласованные значения KPI до и после пилота"],
        assumptions=["Демо-гипотезу нужно проверить на ваших данных."],
        task_draft=dict(title=case.title, problem_description=problem, goal=goal, expected_result=goal,
                        functional_requirements=[case.solution, case.safeguard],
                        technology_approach=list(case.skills), acceptance_criteria=[case.steps[-1]],
                        kpis=[kpi], limitations=[case.risk], required_resources=[case.steps[0]]),
    )
