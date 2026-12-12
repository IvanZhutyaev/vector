"""Offline fixtures exercise arithmetic, not live model effort quality."""
import unittest
from datetime import timedelta

from pydantic import ValidationError

from app.core.estimation.calculation import calculate
from app.core.estimation.plan import Plan
from app.core.estimation.rates import CHECKED, REVIEW_INTERVAL, Unavailable


CUSTOMER = "Обрабатывать заявки с сайта. Два разработчика по 40 часов в неделю. Согласование 2 рабочих дня."
AUTOMATION = [("Регистрация заявок", "build", "backend", 12, 16)]
BOT = AUTOMATION + [("Ответы через LLM", "ai", "ml", 16, 32)]
DOCUMENTS = [
    ("Разметка данных", "data", "data", 24, 32),
    ("Распознавание OCR", "ai", "ml", 32, 48),
    ("Проверка полей", "build", "backend", 16, 24),
]
CRM = AUTOMATION + [("Интеграция CRM", "integration", "backend", 16, 24)]
PLATFORM = DOCUMENTS + CRM + [
    ("Интеграция ERP", "integration", "backend", 32, 56),
    ("Разграничение доступа", "security", "backend", 16, 24),
    ("Кабинет оператора", "build", "frontend", 32, 48),
]


def fixture(scope):
    tasks = []
    for i, (work, kind, role, low, high) in enumerate(scope, 1):
        tasks.append(dict(work=work, kind=kind, role=role, grade="middle", requirements=[i],
                          after=[i-1] if i > 1 else [], low=low, high=high,
                          basis=f"{work} для одного канала, включая приёмку и повторные запросы"))
    for kind, role, work, hours in [("qa", "qa", "Тесты и отладка", (4, 8)),
                                    ("deploy", "devops", "Настройка среды", (4, 8))]:
        tasks.append(dict(work=work, kind=kind, role=role, grade="middle", requirements=[1],
                          after=[len(tasks)], low=hours[0], high=hours[1], basis="Одна среда, один цикл исправлений"))
    return dict(blockers=[], region="RU", currency="RUB", scope_quote="Обрабатывать заявки",
                assumptions=["Один канал"], risks=["Доступ к данным"], tasks=tasks)


def estimate(scope, data=None, today=CHECKED, customer=CUSTOMER, approach=None):
    return calculate(Plan.model_validate(data or fixture(scope)), customer,
                     [t[0] for t in scope], approach or [], today)


class CalculationTests(unittest.TestCase):
    def test_exact_cost_and_provenance(self):
        result = estimate(AUTOMATION)
        self.assertEqual(result["effort_hours"], [20, 32])
        self.assertEqual(result["primary_rub"], [53200, 95200])
        self.assertEqual(result["comparison_rub"], [50000, 79200])
        self.assertEqual(result["implementation_rub"], [50000, 95200])
        self.assertEqual(result["implementation_midpoint_rub"], 72600)
        self.assertEqual(result["schedule"][0]["calendar_days"], 3)
        self.assertEqual(result["schedule"][1]["calendar_days"], 4)
        self.assertTrue(result["overlap"])
        self.assertTrue(all(v is None for v in result["monthly_rub"].values()))
        for source in [*result["sources"].values(), result["comparison_source"]]:
            self.assertEqual(source["checked"], CHECKED)
            self.assertTrue(source["url"].startswith("https://"))
            self.assertTrue(source["reliability"])

    def test_scope_and_integrations(self):
        simple, bot, docs, crm, platform = map(estimate, [AUTOMATION, BOT, DOCUMENTS, CRM, PLATFORM])
        for smaller, bigger in [(simple, bot), (simple, crm), (bot, docs), (docs, platform), (crm, platform)]:
            for i in (0, 1):
                self.assertLess(smaller["implementation_rub"][i], bigger["implementation_rub"][i])
                self.assertLess(smaller["schedule"][i]["calendar_days"], bigger["schedule"][i]["calendar_days"])
        self.assertEqual(platform["tasks"][5]["kind"], "integration")

    def test_grade_changes_rate_without_adding_hours(self):
        d = fixture(BOT)
        d["tasks"][1]["grade"] = "senior"
        result = estimate(BOT, d)
        self.assertEqual(result["tasks"][1]["rate_rub_h"], [3000, 3500])
        self.assertGreater(result["implementation_rub"][0], estimate(BOT)["implementation_rub"][0])
        self.assertEqual(result["schedule"], estimate(BOT)["schedule"])

    def test_capacity_dependencies_and_waiting(self):
        d = fixture(BOT)
        d.update(weekly_hours=[40, 40], capacity_quote="Два разработчика по 40 часов")
        d["tasks"][1].update(worker=2, after=[])
        d["tasks"][2]["after"] = [1, 2]
        parallel = estimate(BOT, d)
        self.assertEqual(parallel["schedule"][1]["calendar_days"], 8)  # 6 working days
        d["tasks"][1]["after"] = [1]
        serial = estimate(BOT, d)
        self.assertEqual(serial["schedule"][1]["calendar_days"], 10)
        d["tasks"][1]["wait_days"] = 2
        with self.assertRaisesRegex(Unavailable, "unverified_wait"):
            estimate(BOT, d)
        d["tasks"][1]["wait_quote"] = "Согласование 2 рабочих дня"
        delayed = estimate(BOT, d)
        self.assertEqual(delayed["schedule"][1]["calendar_days"], 12)
        self.assertEqual(parallel["implementation_rub"], delayed["implementation_rub"])
        d["weekly_hours"] = [20, 20]
        d["capacity_quote"] = "Два разработчика по 40 часов в неделю"
        with self.assertRaisesRegex(Unavailable, "inconsistent_capacity"):
            estimate(BOT, d)
        d["capacity_quote"] = "Два разработчика по 20 часов в неделю"
        half = estimate(BOT, d, customer=CUSTOMER.replace("40", "20"))
        self.assertGreater(half["schedule"][0]["calendar_days"], delayed["schedule"][0]["calendar_days"])

    def test_missing_stale_or_conflicting(self):
        for updates in [dict(blockers=["Противоречие"]), dict(scope_quote="Несуществующая цитата"),
                        dict(region="US"), dict(currency="USD"), dict(weekly_hours=[40, 40])]:
            with self.subTest(updates=updates), self.assertRaises(Unavailable):
                estimate(BOT, {**fixture(BOT), **updates})
        for delta in [-1, REVIEW_INTERVAL.days + 1]:
            with self.assertRaisesRegex(Unavailable, "stale_rates"):
                estimate(BOT, today=CHECKED + timedelta(days=delta))
        with self.assertRaises(Unavailable):
            estimate(AUTOMATION, approach=["Интеграция с 1С"])
        with self.assertRaises(Unavailable):
            estimate(AUTOMATION, approach=["RAG"])

    def test_invalid_or_injected_tasks(self):
        for change in [dict(low=True), dict(low=0), dict(low=50), dict(worker=2), dict(grade="lead"),
                       dict(price=12), dict(after=[2]), dict(requirements=[2]), dict(role="unknown"),
                       dict(basis=""), dict(requirements=[99]), dict(kind="analysis")]:
            d = fixture(BOT)
            d["tasks"][0].update(change)
            with self.subTest(change=change), self.assertRaises((ValidationError, Unavailable)):
                estimate(BOT, d)
        d = fixture(BOT)
        d["tasks"][-2]["after"] = [1]
        with self.assertRaisesRegex(Unavailable, "incomplete_dependencies"):
            estimate(BOT, d)
