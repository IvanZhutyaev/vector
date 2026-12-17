import json
import unittest
from unittest.mock import patch

import httpx
from fastapi.testclient import TestClient

from app.api.internal import _dialogue_events
from app.core.config import settings
from app.core.scenarios import local_question, local_report, time_goal
from app.schemas.internal import InternalDiagnosticRequest
from app.main import app


class StreamTests(unittest.TestCase):
    def test_missing_terminal_record_never_completes_partial_reply(self):
        for chunks in ([], ['{"question":"Как'], ['{"question":"Как?"}', {}]):
            with self.subTest(chunks=chunks), patch("app.api.internal.stream_dialogue", return_value=chunks):
                events = list(_dialogue_events(InternalDiagnosticRequest(diagnostic_id="x")))
                self.assertEqual(events[-1], {"type": "error", "code": "PROVIDER_UNAVAILABLE"})
                self.assertNotIn("done", [event["type"] for event in events])

    def test_stream_and_json_apply_identical_validation(self):
        client = TestClient(app)
        path = "/internal/diagnostics/messages"
        body = {"diagnostic_id": "x"}
        usage = {"source": "gigachat", "kind": "dialogue"}
        for question in ("Как идёт проверка?", "   ", "Бюджет 500 тыс. ₽?", "я" * 351):
            raw = json.dumps({"question": question, "ready": False, "missing": [" Сроки ", 2]})
            with (self.subTest(question=question),
                  patch("app.api.internal.ask_llm", return_value=(raw, "gigachat", usage)),
                  patch("app.api.internal.stream_dialogue", return_value=[raw[:19], raw[19:], usage])):
                answer = client.post(path, json=body).json()
                events = [json.loads(line) for line in client.post(path + "/stream", json=body).iter_lines()]
                self.assertEqual(events[-1], {"type": "done", "data": answer})
                self.assertEqual(answer["missing"], ["Сроки"])
                self.assertTrue(answer["message"].strip())
                self.assertNotIn("500", str(events))

    def test_provider_sse_through_sdk(self):
        sent = {}

        def respond(request):
            sent.update(json.loads(request.content))
            chunks = []
            for part in ['{"question":"Сколько', ' заявок?","ready":false,"missing":[]}']:
                event = {
                    "id": "test", "model": "GigaChat", "object": "chat.completion.chunk", "created": 1,
                    "choices": [{"index": 0, "delta": {"content": part}, "finish_reason": None}],
                }
                chunks.append("data: " + json.dumps(event) + "\n\n")
            return httpx.Response(200, headers={"Content-Type": "text/event-stream"},
                                  content="".join(chunks) + "data: [DONE]\n\n")

        with (
            patch.object(settings, "USE_MOCK", 0),
            patch.object(settings, "GIGACHAT_AUTH_KEY", "offline"),
            patch.object(settings, "GIGACHAT_CA_BUNDLE", ""),
            patch("app.core.llm.get_access_token", return_value="offline"),
            patch("app.core.llm.httpx") as transport,
        ):
            transport.Client.return_value = httpx.Client(transport=httpx.MockTransport(respond))
            request = InternalDiagnosticRequest(diagnostic_id="x", message="Пишут на test@example.org")
            events = list(_dialogue_events(request))
        self.assertTrue(sent["stream"])
        self.assertNotIn("test@example.org", str(sent))
        self.assertIn("[EMAIL_1]", str(sent))
        self.assertEqual(events[0], {"type": "preview", "text": "Сколько"})
        self.assertEqual(events[-1]["data"]["source"], "gigachat")
        self.assertEqual(events[-1]["data"]["message"], "Сколько заявок?")

    def test_short_dialogue_keeps_goal_and_process(self):
        problem = "Склад ведём в Excel, 200 позиций в месяц по 8 минут."
        request = InternalDiagnosticRequest(diagnostic_id="x", messages=[
            {"sender_type": "user", "content": problem},
        ])
        goal = "Хотим сократить время вдвое."
        report = local_report(InternalDiagnosticRequest(diagnostic_id="x", messages=[
            *request.messages,
            {"sender_type": "assistant", "content": local_question(request)["question"]},
            {"sender_type": "user", "content": goal},
        ]))
        self.assertEqual(report.current_process, problem)
        self.assertEqual(report.task_draft.goal, goal)

    def test_preview_before_metadata(self):
        def fake_provider(_):
            yield '{"question":"Сколько'
            yield ' заказов в день?", "ready":false,'
            yield '"missing":["объём"]}'
            yield {"source": "gigachat", "kind": "dialogue"}

        with patch("app.api.internal.stream_dialogue", fake_provider):
            events = _dialogue_events(InternalDiagnosticRequest(diagnostic_id="x"))
            self.assertEqual(next(events), {"type": "preview", "text": "Сколько"})
            rest = list(events)
        self.assertEqual(rest[0]["text"], "Сколько заказов в день?")
        self.assertEqual(rest[-1]["data"]["missing"], ["объём"])
        self.assertEqual(rest[-1]["type"], "done")

    def test_no_unverified_estimate_in_preview(self):
        with patch("app.api.internal.stream_dialogue", return_value=[
            '{"question":"Бюджет 500 тыс. ₽?", "ready": false}', {"source": "gigachat"}
        ]):
            events = list(_dialogue_events(InternalDiagnosticRequest(diagnostic_id="x")))
        self.assertNotIn("500", str(events))

    def test_explicit_goal_skips_redundant_questions(self):
        text = "Склад ведём в Excel, 200 позиций в месяц. Снизить время с 8 до 3 минут."
        body = {"diagnostic_id": "x", "messages": [{"sender_type": "user", "content": text}]}
        with patch.object(settings, "USE_MOCK", 1):
            resp = TestClient(app).post("/internal/diagnostics/messages/stream", json=body)
        self.assertIn("application/x-ndjson", resp.headers["content-type"])
        events = [json.loads(line) for line in resp.iter_lines()]
        self.assertTrue(events[-1]["data"]["ready"])
        kpi = local_report(InternalDiagnosticRequest(**body)).task_draft.kpis[0]
        self.assertEqual((kpi.baseline, kpi.target), (8, 3))
        self.assertIsNone(time_goal(["с 8 до 3 часов"]))
        self.assertIsNone(time_goal(["с 5 до 2 минут и с 6 до 4 минут"]))
