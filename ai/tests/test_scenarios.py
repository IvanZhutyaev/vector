import unittest
from unittest.mock import patch

from fastapi.testclient import TestClient

from app.core.config import settings
from app.core.scenarios import classify
from app.main import app


class DemoTests(unittest.TestCase):
    def setUp(self):
        self.client = TestClient(app)
        self.enterContext(patch.object(settings, "USE_MOCK", 1))

    def test_public_examples_do_not_call_provider(self):
        with patch("app.api.internal.ask_llm") as provider:
            cases = self.client.get("/internal/demo/scenarios").json()
            provider.assert_not_called()
        self.assertEqual({s["id"] for s in cases}, {"support", "documents", "inventory", "sales"})
        for case in cases:
            self.assertTrue(case["keywords"])
            self.assertEqual(case["volume"] % 10, 0)
            self.assertTrue(0 <= case["reduction"] <= 100)

    def test_unique_topic_and_ambiguous_descriptions(self):
        for text, expected in [
            ("Поступает 800 счетов в месяц", "documents"),
            ("Много заявок", "sales"),
            ("Показания счётчика", "process"),
            ("Склад и продажи", "process"),
            ("Склад, остатки и продажи", "inventory"),
        ]:
            self.assertEqual(classify([text]).id, expected)

    def test_user_problem_takes_priority_over_profile_and_assistant(self):
        for text, word in [("Вручную сверяем склад", "склад"), ("Вводим счета", "счетов"),
                           ("Теряются заявки", "заявок"), ("Клиенты пишут отзывы", "ответы")]:
            body = {"diagnostic_id": "test", "company": {"description": "обращения"},
                    "messages": [{"sender_type": "assistant", "content": "продажи"},
                                 {"sender_type": "user", "content": text + " test@example.org"}]}
            result = self.client.post("/internal/diagnostics/complete", json=body).json()["result"]
            self.assertIn(word, result["task_draft"]["title"])
            self.assertNotIn("test@example.org", str(result))
            self.assertTrue(result["demo"])
            self.assertIsNone(result["economic_assessment"]["monthly_savings"])
            self.assertIsNone(result["preliminary_kpis"][0]["target"])

    def test_malformed_provider_flags_and_questions(self):
        with patch("app.api.internal.ask_llm", return_value=('{"ready":"false","question":42}', "gigachat", None)):
            data = self.client.post("/internal/diagnostics/messages", json={"diagnostic_id": "test"}).json()
        self.assertFalse(data["ready"])
        self.assertIn("?", data["message"])

    def test_latest_message_and_missing_data(self):
        body = {"diagnostic_id": "test", "message": "Склад",
                "messages": [{"sender_type": "user", "content": "Склад"}]}
        response = self.client.post("/internal/diagnostics/messages", json=body).json()
        self.assertEqual(response["missing"], ["текущий процесс"])
        body["message"] = "Вручную"
        response = self.client.post("/internal/diagnostics/messages", json=body).json()
        self.assertIn("позиций", response["message"])
