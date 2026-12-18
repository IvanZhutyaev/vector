import io
import json
import unittest
from contextlib import redirect_stdout
from pathlib import Path
from unittest.mock import patch

from fastapi.testclient import TestClient

from app.core.config import settings
from app.core.estimation.rates import CHECKED
from app.core.mock import mock_report_result
from app.main import app
from tests.test_estimation import AUTOMATION, CUSTOMER, fixture

COMPLETE = "/internal/diagnostics/complete"
BODY = dict(diagnostic_id="private-id", company={"business_context": "Заявки из веб-формы"},
            messages=[dict(sender_type="user", content=CUSTOMER)])


def reply(payload, kind="report"):
    return json.dumps(payload, ensure_ascii=False), "gigachat", {
        "source": "gigachat", "kind": kind, "model": "GigaChat", "prompt_tokens": 2,
        "completion_tokens": 5, "latency_ms": 10,
    }


def report():
    data = mock_report_result()
    data["task_draft"].update(functional_requirements=[AUTOMATION[0][0]], technology_approach=["Python"],
                              estimated_timeline="1 минута", estimated_budget="1 ₽", estimate_rationale="guess")
    data["economic_assessment"].update(implementation_cost="guess", payback_months=999)
    return data


class RouteTests(unittest.TestCase):
    def setUp(self):
        self.client = TestClient(app)
        self.enterContext(patch.object(settings, "USE_MOCK", 1))
        self.output = self.enterContext(redirect_stdout(io.StringIO()))
        self.enterContext(patch("app.core.estimation.date")).today.return_value = CHECKED

    def complete(self, body=BODY):
        response = self.client.post(COMPLETE, json=body)
        self.assertEqual(response.status_code, 200, response.text)
        data = response.json()
        self.assertEqual(set(data), {"result", "task_draft", "source", "demo", "usage"})
        self.assertEqual(data["result"]["task_draft"], data["task_draft"])
        self.assertIsNone(data["result"]["economic_assessment"]["payback_months"])
        return data

    def assert_unknown(self, data):
        self.assertEqual(data["task_draft"]["estimated_budget"], "Недостаточно данных")
        self.assertEqual(data["task_draft"]["estimated_timeline"], "Недостаточно данных")
        self.assertIsNone(data["result"]["economic_assessment"]["implementation_cost"])

    def test_coffee_shop_estimate_keeps_requirements_and_customer_evidence(self):
        path = Path(__file__).parent / "fixtures" / "coffee-shop.json"
        sample = json.loads(path.read_text(encoding="utf-8"))
        body = dict(diagnostic_id="coffee-shop", company=sample["company"],
                    messages=[dict(sender_type="user", content=a) for a in sample["answers"]])
        diagnostic = report()
        diagnostic["task_draft"].update(sample["spec"])
        with patch("app.api.internal.ask_llm", return_value=reply(diagnostic)), \
             patch("app.core.estimation.ask_llm", return_value=reply({}, "estimate")) as planner:
            data = self.complete(body)
        self.assert_unknown(data)
        prompt, kind = planner.call_args_list[0].args
        self.assertEqual(kind, "estimate")
        for value in sample["answers"] + sample["spec"]["functional_requirements"]:
            self.assertIn(value, prompt)
        self.assertNotIn(sample["company"]["name"], self.output.getvalue())

    def test_internal_estimate_and_private_trace(self):
        plan = fixture(AUTOMATION)
        plan["risks"].append("Запрос данных у private@example.org")
        with patch("app.api.internal.ask_llm", return_value=reply(report())), \
             patch("app.core.estimation.ask_llm", return_value=reply(plan, "estimate")) as planner:
            data = self.complete()
        self.assertFalse(data["demo"])
        self.assertEqual(data["task_draft"]["estimated_budget"], "50 000–95 200 ₽")
        self.assertEqual(data["task_draft"]["estimated_timeline"], "3–4 календ. дн.")
        self.assertEqual(data["result"]["economic_assessment"]["implementation_cost"], 72600)
        self.assertIsNone(data["result"]["economic_assessment"]["monthly_savings"])
        self.assertEqual(data["result"]["preliminary_kpis"], report()["preliminary_kpis"])
        self.assertEqual(data["usage"]["kind"], "report")
        self.assertEqual(data["usage"]["calls"], 2)
        self.assertEqual(data["usage"]["total_tokens"], 14)
        prompt, kind = planner.call_args.args
        self.assertEqual(kind, "estimate")
        for value in (CUSTOMER, BODY["company"]["business_context"], AUTOMATION[0][0]):
            self.assertIn(value, prompt)
        self.assertNotIn("1 минута", prompt)
        log = self.output.getvalue()
        for value in ("private-id", "private@example.org", CUSTOMER):
            self.assertNotIn(value, log)
        trace = json.loads(log.split("[ESTIMATE] ")[1].splitlines()[0])
        self.assertEqual(trace["implementation_rub"], [50000, 95200])
        self.assertNotIn("sources", data["result"])

    def test_usage_counts_all_report_and_estimate_attempts(self):
        reports = [reply({"bad": True}), reply(report())]
        plans = [reply({}, "estimate"), reply(fixture(AUTOMATION), "estimate")]
        with (patch("app.api.internal.ask_llm", side_effect=reports) as provider,
              patch("app.core.estimation.ask_llm", side_effect=plans) as planner):
            data = self.complete()
        self.assertEqual((provider.call_count, planner.call_count), (2, 2))
        self.assertEqual(data["usage"], {
            "source": "gigachat", "model": "GigaChat", "kind": "report", "calls": 4,
            "prompt_tokens": 8, "completion_tokens": 20, "total_tokens": 28, "latency_ms": 40,
        })
        self.assertFalse(data["demo"])
        self.assertEqual(data["result"]["economic_assessment"]["implementation_cost"], 72600)

    def test_planner_failures_do_not_discard_report(self):
        for response in [("bad json", "gigachat", None), ("", "mock", {"kind": "estimate", "source": "mock"}),
                         reply({"blockers": ["inconsistent requirements"]}), reply({"price": 1}), TimeoutError()]:
            with self.subTest(response=response), patch("app.api.internal.ask_llm", return_value=reply(report())), \
                 patch("app.core.estimation.ask_llm", side_effect=[response]):
                data = self.complete()
                self.assert_unknown(data)
                self.assertEqual(data["source"], "gigachat")
                self.assertFalse(data["demo"])
                self.assertEqual(data["task_draft"]["functional_requirements"], [AUTOMATION[0][0]])

    def test_missing_context_or_foreign_market(self):
        for body in [{"diagnostic_id": "empty"}, {**BODY, "company": {"currency": "EUR"}},
                     {**BODY, "message": "Смета в долларах"}]:
            with patch("app.api.internal.ask_llm", return_value=reply(report())), \
                 patch("app.core.estimation.ask_llm") as planner:
                self.assert_unknown(self.complete(body))
                planner.assert_not_called()

    def test_report_retry_and_fallback(self):
        with patch("app.api.internal.ask_llm", return_value=reply({"bad": True})) as provider, \
             patch("app.core.estimation.ask_llm") as planner:
            data = self.complete()
            self.assert_unknown(data)
            self.assertTrue(data["demo"])
            self.assertEqual(provider.call_count, 3)
            planner.assert_not_called()

    def test_real_transport_failure_falls_back_to_unpriced_demo(self):
        with patch.object(settings, "USE_MOCK", 0), patch.object(settings, "GIGACHAT_AUTH_KEY", "offline"), patch("app.core.llm.get_access_token", side_effect=TimeoutError):
            data = self.complete()
            self.assertTrue(data["demo"])
            self.assert_unknown(data)

    def test_mock_dialogue_report_and_matching(self):
        data = self.complete()
        self.assertTrue(data["demo"])
        self.assert_unknown(data)
        for count, ready in [(1, False), (4, True)]:
            answer = self.client.post("/internal/diagnostics/messages",
                                      json={**BODY, "messages": BODY["messages"] * count}).json()
            self.assertEqual(answer["ready"], ready)
            self.assertTrue(answer["message"])
        self.assertEqual(self.client.post("/internal/match-explain", json={"context": "test"}).status_code, 200)
        self.assertEqual(self.client.get("/health").json()["status"], "ok")

    def test_free_text_quote_and_kpi(self):
        sample = report()
        sample["assumptions"] = ["Бюджет 500 тыс. ₽, срок проекта 8 недель.",
                                 "Внедрение снижает время обработки до 2 часов."]
        with patch("app.api.internal.ask_llm", return_value=reply(sample)):
            data = self.complete({"diagnostic_id": "empty"})
        notes = data["result"]["assumptions"]
        self.assertNotIn("500", notes[0])
        self.assertNotIn("8 недель", notes[0])
        self.assertEqual(notes[1], sample["assumptions"][1])

    def test_public_contract(self):
        chat = {"history": [{"role": "user", "content": CUSTOMER}]}
        answer = self.client.post("/api/v1/diagnostics/chat", json=chat).json()
        self.assertFalse(answer["is_ready_to_complete"])
        report_data = self.client.post("/api/v1/diagnostics/complete", json=chat).json()
        self.assertIn("## Цель проекта", report_data["draft_task"])
        self.assertEqual(report_data["economic_estimate"]["payback_period"], "не оценено")
        matches = self.client.post("/api/v1/match", json={
            k: report_data[k] for k in ("draft_task", "executor_requirements")
        }).json()
        self.assertTrue(matches["matches"])
