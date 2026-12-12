"""Price identical work under two rate cards and schedule both effort scenarios."""
from dataclasses import asdict
from datetime import date
from fractions import Fraction
from math import ceil

from . import rates
from .plan import Plan, validate_scope


def _schedule(plan: Plan, capacity: list[int], bound: str) -> dict:
    # Times measured in working days. A worker cannot execute two tasks at once.
    free = [Fraction(0) for _ in capacity]
    finishes = {}
    slots = []
    for i, t in enumerate(plan.tasks, 1):
        ready = max((finishes[d] for d in t.after), default=Fraction(0)) + t.wait_days
        worker = t.worker - 1
        start = max(ready, free[worker])
        end = start + Fraction(5 * getattr(t, bound), capacity[worker])
        free[worker] = finishes[i] = end
        slots.append([round(float(start), 3), round(float(end), 3)])
    days = ceil(max(finishes.values()))
    return {
        "slots_workdays": slots,
        "workdays": days,
        "calendar_days": days + 2 * ((days - 1) // 5),  # Monday start, no holidays
    }


def calculate(plan: Plan, customer: str, requirements: list[str], approach: list[str],
              today: date) -> dict:
    validate_scope(plan, customer, requirements, approach)
    capacity = plan.weekly_hours or [40]
    items = []
    sources = {}
    for task in plan.tasks:
        low, high, other = rates.lookup(task.role, task.grade, today)
        sources[task.role] = asdict(rates.CARD[task.role].primary)
        items.append({
            **task.model_dump(exclude={"wait_quote"}),
            "rate_rub_h": [low, high],
            "comparison_rub_h": other,
            "primary_rub": [task.low * low, task.high * high],
            "comparison_rub": [task.low * other, task.high * other],
        })

    def total(key):
        return [sum(item[key][i] for item in items) for i in (0, 1)]

    primary = total("primary_rub")
    comparison = total("comparison_rub")
    overlap = max(primary[0], comparison[0]) <= min(primary[1], comparison[1])
    # Preserve both complete scenarios. No percentage reserve or synthetic blended rate.
    budget = [min(primary[0], comparison[0]), max(primary[1], comparison[1])]
    schedule = [_schedule(plan, capacity, bound) for bound in ("low", "high")]
    return {
        "date": today, "region": plan.region, "currency": plan.currency,
        "tasks": items, "effort_hours": [sum(t.low for t in plan.tasks), sum(t.high for t in plan.tasks)],
        "sources": sources, "comparison_source": asdict(rates.COMPARISON),
        "primary_rub": primary, "comparison_rub": comparison, "overlap": overlap,
        "implementation_rub": budget, "implementation_midpoint_rub": sum(budget) / 2,
        "monthly_rub": {"api": None, "hosting": None, "maintenance": None},
        "weekly_hours": capacity, "capacity_assumed": not plan.weekly_hours,
        "schedule": schedule,
        "assumptions": [
            "Effort ranges are model hypotheses. Contractor benchmarks, no VAT adjustment.",
            "Uniform five-day week starting Monday, excluding public holiday effects.",
            "Sequential 40 hours/week of shared capacity." if not plan.weekly_hours else
            "Availability inferred from customer statement.",
            *plan.assumptions,
        ],
        "risks": plan.risks,
        "confidence": "medium" if overlap and plan.weekly_hours and not plan.risks else "low",
    }
