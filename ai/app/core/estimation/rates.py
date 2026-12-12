"""Reviewed Russian contractor rates in RUB per hour. Never populated by the LLM."""
from dataclasses import dataclass
from datetime import date, timedelta


@dataclass(frozen=True)
class Source:
    url: str
    checked: date
    reliability: str


@dataclass(frozen=True)
class Rates:
    primary: Source
    # Lower and upper published rates, then the second provider's point rate.
    middle: tuple[int, int, int]
    senior: tuple[int, int, int]


# Snapshot review policy, not a claim about how long a vendor guarantees prices.
REVIEW_INTERVAL = timedelta(days=180)
CHECKED = date(2026, 12, 12)
YUSMP = Source(
    "https://yusmpgroup.ru/services/autstaffing", CHECKED,
    "medium: vendor indicative 2026 ranges, excluding VAT",
)
COMPARISON = Source(
    "https://svobodno.tech/prices.php", CHECKED,
    "medium: vendor list rates, publication date and VAT basis unspecified",
)


def _aspirity(specialism: str) -> Rates:
    source = Source(
        "https://aspirity.ru/services/outstaffing/autstaffing-" + specialism, CHECKED,
        "medium: vendor ranges, publication date and VAT basis unspecified",
    )
    return Rates(source, (2500, 2800, 2500), (3000, 3500, 2900))


# Comparison rows: Python, React, native iOS/Android, QA Manual/Automation,
# DevOps, ML/AI/NLP, Data Engineer and System/Data Analysts respectively.
CARD = {
    "backend": Rates(YUSMP, (2700, 3100, 2600), (3000, 3400, 3000)),
    "frontend": Rates(YUSMP, (2700, 3000, 2500), (3100, 3400, 2900)),
    "mobile": Rates(YUSMP, (2900, 3200, 2600), (3200, 3400, 3000)),
    "qa": Rates(YUSMP, (2400, 2700, 2000), (2800, 3000, 2500)),
    "qa_auto": Rates(YUSMP, (2400, 2700, 2700), (2800, 3000, 3100)),
    "devops": Rates(YUSMP, (2800, 3000, 2700), (3200, 3400, 3100)),
    "ml": _aspirity("ml-inzhenerov"),
    "data": _aspirity("data-inzhenerov"),
    "analyst": _aspirity("sistemnyh-analitikov"),
}


class Unavailable(ValueError):
    """A safe, non-customer-derived reason to withhold the estimate."""


def check_freshness(source: Source, today: date) -> None:
    if not timedelta() <= today - source.checked <= REVIEW_INTERVAL:
        raise Unavailable("stale_rates")


def lookup(role: str, grade: str, today: date) -> tuple[int, int, int]:
    rates = CARD.get(role)
    if rates is None or grade not in ("middle", "senior"):
        raise Unavailable("unsupported_role")
    check_freshness(rates.primary, today)
    check_freshness(COMPARISON, today)
    low, high, comparison = rates.middle if grade == "middle" else rates.senior
    if not 0 < low <= high or comparison <= 0:
        raise Unavailable("invalid_rates")
    return low, high, comparison
