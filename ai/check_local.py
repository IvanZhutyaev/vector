"""Opt-in synthetic acceptance test against the configured localhost llama.cpp router."""
import json

from fastapi.testclient import TestClient

from app.core.config import settings
from app.main import app

PASSAGES = [
    "Менеджер регистрирует заявку на возврат в CRM.",
    "Склад проверяет состояние товара в течение 48 часов. Если есть повреждения, эксперт оформляет акт.",
    "Бухгалтерия перечисляет деньги в течение 5 рабочих дней после проверки.",
]


def check():
    if settings.AI_MODE != "local":
        raise RuntimeError("Set AI_MODE=local and RAG_LLM_URL before running this check")
    with TestClient(app) as client:
        catalog = client.post("/internal/models").raise_for_status().json()
        assert catalog["models"], "No installed models"
        for model in catalog["models"]:
            client.headers["X-Vector-Model"] = model
            for question, match in [
                ("Сколько часов склад проверяет состояние товара?", 2),
                ("Когда вернут средства?", 3),
                ("Сколько стоит доставка возврата?", 0),
            ]:
                result = client.post("/internal/knowledge/answer", json={
                    "question": question, "passages": PASSAGES}).raise_for_status().json()
                assert result["provider"] == "local" and result["model"] == model, result
                expected = [{"source": match, "text": PASSAGES[match-1].split(". ")[0].rstrip(".") + "."}] if match else []
                assert result["claims"] == expected, result
                print(model, question, result["latency_ms"], "ms OK")
            stream = client.post("/internal/diagnostics/messages/stream", json={
                "diagnostic_id": "probe", "message": "Сотрудники сверяют остатки вручную."})
            events = [json.loads(line) for line in stream.raise_for_status().iter_lines()]
            final = events[-1]
            assert final["type"] == "done" and final["data"]["source"] == "local", final
            assert final["data"]["usage"]["model"] == model, final
            print(model, "stream OK", final["data"]["usage"]["latency_ms"], "ms")


if __name__ == "__main__":
    check()
