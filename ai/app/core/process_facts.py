"""Reproducible metrics from explicit user statements, independent of model output."""
import re

from app.core.scenarios import answers_for, classify, time_goal
from app.schemas.internal import InternalDiagnosticRequest

_VOLUME = re.compile(
    r"(?<![\w.,–—+-])(\d{1,7})\s+"
    r"(?:операц\w*|обращен\w*|сообщен\w*|заявк\w*|заявок|документ\w*|счет\w*|позиц\w*|заказ\w*|лидов|накладных)"
    r"\s+(?:в|за)\s+месяц\b"
)
_DURATION = re.compile(
    r"(?<![\w.,–—+-])(?<!до\s)(\d{1,4}(?:[.,]\d{1,2})?)\s*мин(?:ут[ыу]?)?\b"
)
_TOOLS = {
    "Excel": r"excel|эксель",
    "1С": r"1[сc]",
    "CRM": r"crm|срм",
    "Google Таблицы": r"google (?:sheets|таблиц\w*)",
}


def process_facts(request: InternalDiagnosticRequest) -> dict:
    return extract_facts(answers_for(request))


def extract_facts(answers: list[str]) -> dict:
    case = classify(answers)
    text = "\n".join(answers).lower().replace("ё", "е")
    text = re.sub(r"(?<=\d)[ \u00a0\u202f](?=\d{3}\b)", "", text)
    volumes = {int(value) for value in _VOLUME.findall(text)}
    times = time_goal(answers)
    # A target is not a measurement. Reconcile stated baselines with explicit goals.
    durations = {float(value.replace(",", ".")) for value in _DURATION.findall(text)}
    if times:
        durations.add(times[0])
    tools = [name for name, pattern in _TOOLS.items() if re.search(rf"\b(?:{pattern})\b", text)]
    facts = {"category": case.id, "label": case.label, "tools": tools}
    if len(volumes) == 1 and 0 < (volume := volumes.pop()) <= 1_000_000:
        facts["volume"] = volume
    if len(durations) == 1 and 0 < (minutes := durations.pop()) <= 1440:
        facts["minutes"] = minutes
        if times:
            facts["target"] = times[1]
    if "volume" in facts and "minutes" in facts:
        facts["hours"] = round(facts["volume"] * facts["minutes"] / 60, 2)
        if "target" in facts:
            facts["saved_hours"] = round(facts["volume"] * (facts["minutes"] - facts["target"]) / 60, 2)
            facts["advice"] = case.safeguard
        else:
            facts["advice"] = "Задайте целевое время на операцию, чтобы оценить экономию."
    elif "volume" in facts:
        facts["advice"] = "Замерьте среднее время на одну операцию в минутах."
    else:
        facts["advice"] = "Уточните количество операций за месяц, чтобы оценить нагрузку."
    return facts
