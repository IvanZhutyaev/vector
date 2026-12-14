"""Integration check for an isolated test database. Set VECTOR_API_URL explicitly."""
import json
import os
import secrets
from urllib.error import HTTPError
from urllib.request import Request, urlopen

API = os.environ["VECTOR_API_URL"].rstrip("/")


def call(path, token=None, data=None, method=None, status=200):
    req = Request(API + path, method=method, data=json.dumps(data).encode() if data is not None else None,
                  headers={"Content-Type": "application/json", "Authorization": "Bearer " + (token or "")})
    try:
        with urlopen(req, timeout=110) as response:
            assert response.status == status
            return json.load(response)["data"]
    except HTTPError as exc:
        if exc.code != status:
            raise AssertionError((path, exc.code, exc.read()[:300])) from exc


def account():
    user = call("/auth/register", data=dict(email=secrets.token_hex(10)+"@test.dev", password=secrets.token_hex(16),
                first_name="Антон", last_name="Тестов", role="customer"), status=201)
    token = user["tokens"]["access_token"]
    call("/companies", token, dict(name="Магазин", industry="retail", description="Тест", employee_count=12), status=201)
    return token


if __name__ == "__main__":
    owner, stranger = account(), account()
    call("/admin/models", status=401)
    call("/admin/models", owner, status=403)
    call("/admin/models", owner, {"model": "qwen3.5-2b"}, status=403)
    call("/copilot/memory", status=401)
    call("/knowledge", status=401)
    content = {"title": "Возвраты", "parts": [
        {"location": "Страница 1", "text": "Менеджер регистрирует заявку на возврат в CRM. Почта test@example.org."},
        {"location": "Страница 2", "text": "Склад проверяет состояние товара в течение 48 часов. Если есть повреждения, эксперт оформляет акт."},
        {"location": "Страница 3", "text": "Бухгалтерия перечисляет деньги в течение 5 рабочих дней после проверки."},
    ]}
    doc = call("/knowledge", owner, content, status=201)
    print("Index", doc["encoder"], doc["count"])
    call("/knowledge", owner, content, status=409)
    assert len(call("/knowledge", owner)) == 1
    assert not call("/knowledge", stranger)
    query = {"question": "Сколько часов склад проверяет состояние товара?"}
    assert not call("/knowledge/query", stranger, query)["sources"]
    call("/knowledge/query", stranger, {**query, "document_id": doc["id"]}, status=404)
    call("/knowledge/"+doc["id"], stranger, method="DELETE", status=404)
    response = call("/knowledge/query", owner, query)
    print("Question", response["search"], response["provider"], response["claims"])
    if os.getenv("VECTOR_REQUIRE_RAG") == "1":
        assert doc["encoder"].startswith("multilingual-e5-")
        assert response["search"] == "hybrid" and response["provider"] in ("local", "gigachat")
        # No shared lexical roots between this question and its evidence.
        paraphrase = call("/knowledge/query", owner, {"question": "Когда вернут средства?"})
        assert any("5" in c["text"] and "Бухгалтерия" in paraphrase["sources"][c["source"]-1]["text"]
                   for c in paraphrase["claims"]), paraphrase
    assert response["sources"][0]["location"] == "Страница 2"
    assert "test@example.org" not in str(response)
    assert any("48" in item["text"] and "48" in response["sources"][item["source"]-1]["text"]
               for item in response["claims"])
    irrelevant = call("/knowledge/query", owner, {"question": "Какой курс японской иены?"})
    assert not irrelevant["claims"], irrelevant
    report = call("/knowledge/query", owner, {"document_id": doc["id"], "analysis": True})
    print("Analysis", report["provider"], report["steps"])
    if os.getenv("VECTOR_REQUIRE_RAG") == "1":
        assert report["provider"] in ("local", "gigachat")
    assert len(report["steps"]) >= 2
    assert all(1 <= row["source"] <= len(report["sources"]) for row in report["steps"])
    prompt = {**query, "scope":"documents", "document_id":doc["id"]}
    memory = "/copilot/memory"
    call(memory, stranger, prompt, status=404)
    call(memory, owner, {**prompt, "reply": {"sources": []}}, status=400)
    saved = call(memory, owner, {**prompt, "previous": ["Когда вернут деньги?"]})["topic"]
    assert saved["question"] == query["question"] and len(saved["previous"]) == 1
    assert call(memory, stranger)["topic"] is None
    assert call(memory, stranger, method="DELETE")
    assert call(memory, owner)["topic"] == saved
    assert call(memory, owner, method="DELETE") and call(memory, owner)["topic"] is None
    call(memory, owner, prompt)
    call("/copilot", data=prompt, status=401)
    call("/copilot", stranger, prompt, status=404)
    call("/copilot", owner, {**prompt, "dashboard":{"budget":1}}, status=400)
    call("/copilot", owner, {**prompt, "months":-1}, status=400)
    answer = call("/copilot", owner, prompt)
    assert any("48" in item["text"] for item in answer["claims"]), answer
    assert all(s["kind"] == "document" and s["id"] == doc["id"] for s in answer["sources"])
    assert "test@example.org" not in str(answer)
    if os.getenv("VECTOR_REQUIRE_RAG") == "1":
        assert answer["provider"] in ("local","gigachat") and answer["search"] == "hybrid"
    assert call("/knowledge/"+doc["id"], owner, method="DELETE")
    assert call(memory, owner)["topic"] is None
    call("/copilot", owner, {**prompt, "previous":[query["question"]]}, status=404)
    assert not call("/knowledge/query", owner, query)["sources"]
    audit_doc = call("/knowledge", owner, {"title": "Нагрузка", "parts": [
        {"location": "Страница 1", "text": "Оператор вручную ищет ответ."},
        {"location": "Страница 2", "text": "Склад. 1200 позиций в месяц. Снизить время с 8 до 3 минут."},
    ]}, status=201)
    path = "/knowledge/" + audit_doc["id"] + "/audit"
    call(path, stranger, method="POST", status=404)
    audit = call(path, owner, method="POST")
    assert audit["total"] == audit["found"] == 2
    best, other = audit["items"]
    assert (best["volume"], best["minutes"], best["target"]) == (1200, 8, 3)
    assert best["location"] == "Страница 2" and "1200" in best["quote"]
    assert other["volume"] is None and other["action"]
    call("/management", status=401)
    items = call("/management", owner)["opportunities"]
    assert len(items) == 2 and items[0]["data"]["volume"] == 1200
    assert "quote" not in items[0]["data"] and items[0]["id"] == audit_doc["id"]
    assert not call("/management", stranger)["opportunities"]
    prompt = {"question": "Что автоматизировать в первую очередь?"}
    priority = call("/copilot", owner, prompt)
    assert priority["sources"][0]["id"] == audit_doc["id"]
    assert priority["sources"][0]["hours"] == 100
    assert not call("/copilot", stranger, prompt)["claims"]
    assert call("/knowledge/" + audit_doc["id"], owner, method="DELETE")
    call(path, owner, method="POST", status=404)
    assert not call("/management", owner)["opportunities"]
    print("Knowledge and audit journey OK")
