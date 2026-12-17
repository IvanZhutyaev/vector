import json
import unittest

from app.core.diagnostics.context import company_text, history_text
from app.core.usage import merge_usage
from app.schemas.internal import InternalDiagnosticRequest


class DiagnosticContextTests(unittest.TestCase):
    def test_profile_cannot_replace_the_topic_of_the_current_dialogue(self):
        company = {
            "name": "Север", "description": "Старая тема",
            "session_context": {"goal": "Обновление склада"},
            "business_context": {"goal": "Повысить продажи", "region": "Урал"},
        }
        self.assertEqual(json.loads(company_text(company)), {"name": "Север"})
        self.assertEqual(json.loads(company_text(company, report=True)), {
            "name": "Север", "business_context": {"region": "Урал"},
        })
        self.assertIn("goal", company["business_context"])

    def test_only_duplicate_user_turn_is_omitted(self):
        for role, count in (("assistant", 2), ("user", 1)):
            with self.subTest(role=role):
                request = InternalDiagnosticRequest(
                    diagnostic_id="x", message="Инвентаризация",
                    messages=[{"sender_type": role, "content": "Инвентаризация"}],
                )
                history = history_text(request)
                self.assertTrue(history.endswith("Клиент: Инвентаризация"))
                self.assertEqual(history.count("Инвентаризация"), count)

    def test_missing_usage_is_distinct_from_zero_tokens(self):
        self.assertIsNone(merge_usage(None, None))
        entry = {"source": "gigachat", "kind": "report"}
        self.assertIsNone(merge_usage(entry)["total_tokens"])
        combined = merge_usage({"prompt_tokens": 0}, entry)
        self.assertEqual(combined["total_tokens"], 0)
        self.assertIsNone(combined["completion_tokens"])
