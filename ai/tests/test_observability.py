from contextlib import redirect_stdout
from io import StringIO
import json
import unittest

from fastapi import FastAPI
from fastapi.testclient import TestClient
from app.core.observability import RequestLog, request_id


class RequestLogTests(unittest.TestCase):
    def test_template_and_safe_failure(self):
        app = FastAPI()
        app.add_middleware(RequestLog)

        @app.get("/items/{item}")
        def item(item: str):
            if item == "private":
                raise ValueError("private data")
            return {"id": request_id.get()}

        client = TestClient(app)
        logs = StringIO()
        with redirect_stdout(logs):
            good = client.get("/items/ok", headers={"X-Request-ID": "A" * 26})
            bad = client.get("/items/private?secret=private", headers={"X-Request-ID": "private"})
            client.get("/private")
        self.assertEqual(good.json()["id"], "A" * 26)
        self.assertEqual(bad.status_code, 500)
        self.assertNotIn("private", bad.text + logs.getvalue())
        events = [json.loads(line) for line in logs.getvalue().splitlines()]
        self.assertEqual([e["status"] for e in events], [200, 500, 404])
        self.assertEqual(events[1]["error_type"], "ValueError")
        self.assertEqual(events[1]["route"], "/items/{item}")
        self.assertEqual(events[1]["request_id"], "")
        self.assertEqual(events[2]["route"], "unmatched")
