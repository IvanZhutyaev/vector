"""Catch unsolicited numeric quotes in prose without stripping ordinary business KPIs."""
import re

_CUE = re.compile(
    r"бюджет|срок(?:и|а)?\s+(?:работ|проект|внедр|реализац|запуск|разработ)|"
    r"стоимость\s+(?:работ|проект|внедр|реализац|пилот|разработ)|окупаем|"
    r"(?:пилот|проект|внедрение|разработка|реализация)\b\s*"
    r"(?:стоит|займ|обойд|потребу|за\s+|от\s+|около|обычно|[:—-]|\d)|"
    r"сроки?\s*[:—-]|(?:project|implementation)\s+(?:cost|timeline)|payback",
    re.I,
)
_FIGURE = re.compile(
    r"\d[\d \u00a0.,–—-]*(?:тыс\.?|млн\.?)?\s*(?:₽|руб\w*|rub|usd|eur|[$€]|"
    r"(?:рабоч\w+\s+|календарн\w+\s+)?(?:дн\w*|день|недел\w*|мес\w*|час\w*|weeks?|days?|months?)\b)",
    re.I,
)


def filter_estimates(value):
    """Only process model output, before the calculated estimate is applied."""
    if isinstance(value, dict):
        return {k: filter_estimates(v) for k, v in value.items()}
    if isinstance(value, list):
        return [filter_estimates(v) for v in value]
    if not isinstance(value, str) or not _CUE.search(value):
        return value
    parts = re.split(r"(?<=[.!?])(?=\s+[А-ЯЁA-Z])|(?<=\n)", value)
    return "".join(_FIGURE.sub("[оценка не подтверждена]", part) if _CUE.search(part) else part
                   for part in parts)
