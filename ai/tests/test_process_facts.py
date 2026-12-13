import unittest
from unittest.mock import patch

from app.api.internal import internal_diagnostic_complete
from app.core.config import settings
from app.core.process_facts import process_facts
from app.schemas.internal import InternalDiagnosticRequest


def request(text):
    return InternalDiagnosticRequest(diagnostic_id="example", messages=[
        {"sender_type": "assistant", "content": "Склад, 500 позиций в месяц по 15 минут?"},
        {"sender_type": "user", "content": text},
    ])


class FactsTest(unittest.TestCase):
    def test_summary_is_not_in_public_draft(self):
        with patch.object(settings, "USE_MOCK", 1):
            reply = internal_diagnostic_complete(request(
                "Документы в Excel и 1С. 1 200 счетов в месяц. Снизить время с 8 до 3 минут."
            ))
        facts = reply.result["process_facts"]
        self.assertEqual(facts["category"], "documents")
        self.assertEqual(facts["tools"], ["Excel", "1С"])
        self.assertEqual(facts["hours"], 160)
        self.assertEqual(facts["saved_hours"], 100)
        self.assertNotIn("process_facts", reply.task_draft)

    def test_omit_unmeasured_or_conflicting_amounts(self):
        for text in ("До 15 минут", "200 операций в день по 4 минуты",
                     "30 обращений в месяц по 5 минут или по 7 минут",
                     "200 позиций в месяц и 300 позиций в месяц по 5 минут"):
            self.assertNotIn("hours", process_facts(request(text)), text)

    def test_no_assistant_or_contact_in_memory(self):
        facts = process_facts(request("CRM, 600 заявок за месяц по 2,5 минуты. a@example.com"))
        self.assertEqual(facts["hours"], 25)
        self.assertNotIn("saved_hours", facts)
        self.assertNotIn("@", str(facts))
