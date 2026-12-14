"""Offline acceptance data only. This module is never copied into the AI image."""
import json
import re
import threading
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

import uvicorn
from app.core import llm
from app.core.config import settings
from app.core.scenarios import local_report
from app.schemas.internal import InternalDiagnosticRequest

if settings.GIGACHAT_AUTH_KEY != "offline-fixture":
    raise RuntimeError("The offline fixture refuses real credentials")


def respond(messages):
    prompt = messages[-1]["content"]
    if "identified_problem" in prompt:
        sample = InternalDiagnosticRequest(diagnostic_id="synthetic", messages=[
            {"sender_type": "user", "content": "В кофейне вручную отвечаем на отзывы клиентов."}])
        report = local_report(sample).model_dump()
        report["preliminary_kpis"][0].update(baseline=12, target=6)
        return report
    if len(messages) == 1:
        return {"question": "Какие обращения повторяются?", "missing": [], "ready": False}
    if prompt.startswith("Источник "):
        passages = [json.loads(p) for p in re.findall(r"^Источник \d+: (.*)$", prompt, re.M)]
        question = prompt.split("Вопрос: ")[-1]
    else:
        data = json.loads(prompt)
        if not isinstance(data, dict):
            return {"claims": []}
        passages = [s["text"] for s in data.get("sources", [])]
        question = data.get("question", "")
    words = "Бухгалтерия" if "средства" in question else "48 часов"
    facts = [{"text": p.split(". ")[0].rstrip(".") + ".", "source": i}
             for i, p in enumerate(passages, 1)]
    return {"claims": [f for f in facts if words in f["text"] and "иены" not in question][:1],
            "steps": facts if "в порядке выполнения" in messages[0]["content"] else []}


class Fixture(BaseHTTPRequestHandler):
    def log_message(self, *_):
        pass

    def do_POST(self):
        body = self.rfile.read(int(self.headers["Content-Length"]))
        stream = False
        if self.path == "/oauth":
            if self.headers.get("Authorization") != "Basic offline-fixture":
                return self.send_error(401)
            result = {"access_token": "fixture-only", "expires_at": int(time.time()+1800)*1000}
        elif self.path == "/v1/chat/completions":
            payload = json.loads(body)
            if self.headers.get("Authorization") != "Bearer fixture-only" or payload["model"] != "GigaChat":
                return self.send_error(401)
            if "test@example.org" in body.decode():
                return self.send_error(400)
            stream = payload.get("stream")
            text = json.dumps(respond(payload["messages"]), ensure_ascii=False)
            result = {"id": "staging", "created": 1, "model": "GigaChat",
                      "object": "chat.completion.chunk" if stream else "chat.completion",
                      "choices": [{"index": 0, "finish_reason": "stop",
                                   "delta" if stream else "message": {"role": "assistant", "content": text}}]}
        else:
            return self.send_error(404)
        self.send_response(200)
        self.send_header("Content-Type", "text/event-stream" if stream else "application/json")
        self.end_headers()
        content = json.dumps(result)
        self.wfile.write((("data: "+content+"\n\ndata: [DONE]\n\n") if stream else content).encode())


if __name__ == "__main__":
    server = ThreadingHTTPServer(("127.0.0.1", 0), Fixture)
    threading.Thread(target=server.serve_forever, daemon=True).start()
    llm.API_BASE = f"http://127.0.0.1:{server.server_port}/v1"
    llm.TOKEN_URL = f"http://127.0.0.1:{server.server_port}/oauth"
    uvicorn.run("app.main:app", host="0.0.0.0", port=8000)
