"""Private model lifecycle on an isolated database. VECTOR_API_URL is mandatory."""
import datetime
import os

from e2e_knowledge import account, call


def check_finance(owner, stranger, doc_id):
    path = "/management/finance"
    call(path, status=401)
    assert not call(path, stranger)["models"]
    data = call(path, owner)
    assert not data["plans"] and len(data["models"]) == 2
    project, incomplete = data["models"]
    assert project.pop("document") == doc_id and project.pop("position") == 1
    assert project["hours"] == 32 and project["upfront"] == 60000 and incomplete["hours"] is None
    assert "steps" not in project and "quote" not in project
    inputs = dict(title="План мастерской", start="2026-03", budget=60000, rate=15, spread=20, projects=[project])
    for change in [dict(budget=59999.99), dict(rate=-1), dict(start="2026-13"), dict(npv=900000),
                   dict(projects=[dict(project, hourly=None)]), dict(budget=120000, projects=[project, project])]:
        call(path, owner, {**inputs, **change}, status=400)
    saved = call(path, owner, inputs, status=201)
    item = path + "/" + saved["id"]
    assert saved["baseline"] == inputs
    assert len(call(path, owner)["plans"]) == 1 and not call(path, stranger)["plans"]
    call(item, stranger, status=404)
    entries = [dict(month=0, benefit=0, cost=65000), dict(month=2, benefit=0, cost=3000)]
    update = dict(revision=1, actuals=entries)
    call(item, stranger, update, method="PUT", status=404)
    for bad in [None, entries * 2, [dict(month=0, benefit=1, cost=0)], [dict(month=1, cost=5)]]:
        call(item, owner, dict(update, actuals=bad), method="PUT", status=400)
    call(item, owner, dict(update, baseline=inputs), method="PUT", status=400)
    actual = call(item, owner, update, method="PUT")
    assert actual["revision"] == 2 and actual["actuals"] == entries
    call(item, owner, update, method="PUT", status=409)
    assert call(item, owner)["actuals"] == entries
    print("Private financial baseline and actuals OK")
    return item


def check():
    owner, stranger = account(), account()
    content = {"title": "Мастерская", "parts": [
        {"location": "Пункт 1", "text": "Процесс: Реставрация книг. 240 книг в месяц. Архивист вручную регистрирует издание, с 5 до 2 минут."},
        {"location": "Пункт 2", "text": "Реставратор проверяет переплёт, с 10 до 6 минут. Затем куратор утверждает акт, с 4 до 3 минут."},
        {"location": "Пункт 3", "text": "Процесс: Приём экспонатов. Хранитель проверяет маркировку."},
    ]}
    doc = call("/knowledge", owner, content, status=201)
    path = "/knowledge/" + doc["id"]
    models = path + "/processes"
    question = {"scope": "documents", "document_id": doc["id"], "question": "Какой эффект и узкое место по модели?"}
    call(models, status=401)
    call(models, stranger, status=404)
    call(path + "/discover", stranger, method="POST", status=404)
    assert not call(models, owner)["history"]
    result = call(path + "/discover", owner, method="POST")
    print("Discovery", result["provider"], result.get("model"), result["assisted"])
    if os.getenv("VECTOR_REQUIRE_RAG") == "1":
        assert result["provider"] == "local" and result["assisted"] >= 1
    assert len(result["processes"]) == 2, result
    series, other = result["processes"]
    assert other["volume"] is None and other["steps"][0]["minutes"] is None
    assert series["name"] == "Реставрация книг" and series["volume"] == 240
    assert [(s["minutes"], s["target"]) for s in series["steps"]] == [(5, 2), (10, 6), (4, 3)]
    assert series["steps"][1]["location"] == "Пункт 2"
    assert not call(models, owner)["processes"]
    series.update(hourly=1000, monthly=3000, conversion=50, upfront=60000)
    draft = {"version": result["version"], "revision": 0, "processes": result["processes"]}
    call(models, stranger, draft, status=404)
    first = series["steps"][0]
    for key, value in [("depends", [2]), ("minutes", -2), ("quote", "Подложная цитата")]:
        original, first[key] = first[key], value
        call(models, owner, draft, status=400)
        first[key] = original
    first["location"] = "неверно"
    saved = call(models, owner, draft)
    assert saved["revision"] == 1 and saved["processes"][0]["steps"][0]["location"] == "Пункт 1"
    call(models, owner, draft, status=409)
    answer = call("/copilot", owner, question)
    print("Copilot", answer["claims"])
    assert answer["provider"] == "calculation" and answer["sources"][0]["kind"] == "process"
    assert any("32.00" in c["text"] and "13000.00" in c["text"] for c in answer["claims"])
    call("/copilot", stranger, question, status=404)
    # Questions and local previews never create tasks.
    risk = call("/copilot", owner, {**question, "question": "Какие риски у модели реставрации книг? Подготовь черновик задачи."})
    assert risk["topic"] == "risk" and len(risk["sources"]) == 1, risk
    source = risk["sources"][0]
    decision = source["decision"]
    assert decision["revision"] == 1 and source["position"] == 1
    assert decision["plan"]["hourly"] == 1000 and not decision["plan"]["steps"][0]["quote"]
    assert any("этапа 2" in r["reason"] for r in decision["risks"]), decision
    print("Pilot review", risk["provider"], risk.get("model"), len(risk["steps"]))
    assert not call("/tasks?status=DRAFT", owner)["items"]
    origin = dict(document_id=doc["id"], version=decision["version"], revision=1, position=1, confirmed=False)
    proposal = dict(title="Пилот мастерской", description="Измерить время проверки переплёта",
                    required_skills=["Аналитика"], copilot=origin)
    call("/tasks", owner, proposal, status=400)
    origin["confirmed"] = True
    call("/tasks", stranger, proposal, status=404)
    origin["position"] = 5
    call("/tasks", owner, proposal, status=409)
    origin["position"] = 1
    saved_task = call("/tasks", owner, proposal, status=201)
    assert saved_task["status"] == "DRAFT"
    call("/tasks", owner, proposal, status=409)
    assert len(call("/tasks?status=DRAFT", owner)["items"]) == 1
    assert not call("/tasks?status=DRAFT", stranger)["items"]
    call("/tasks/" + saved_task["id"], stranger, status=403)
    launch = "/tasks/" + saved_task["id"] + "/launch"
    terms = dict(updated_at=saved_task["updated_at"], confirmed=True, title="Проверка переплёта",
                 description="Сопоставить результаты выборки", required_skills=["Аналитика"],
                 budget_max=60000, deadline=(datetime.datetime.now(datetime.timezone.utc) + datetime.timedelta(days=15)).isoformat(),
                 kpi_data=[dict(name="Время", unit="мин", baseline=19, target=11, direction="decrease",
                                measurement_method="Журнал")])
    call(launch, stranger, terms, status=403)
    call(launch, owner, dict(terms, confirmed=False), status=400)
    call(launch, owner, dict(terms, kpi_data=[]), status=400)
    call(launch, owner, dict(terms, updated_at="2001-01-01T00:00:00Z"), status=409)
    assert call("/tasks/"+saved_task["id"], owner)["status"] == "DRAFT"
    published = call(launch, owner, terms)
    assert published["status"] == "PUBLISHED" and published["id"] == saved_task["id"]
    assert published["description"] == terms["description"] and published["kpi_data"][0]["target"] == 11
    call(launch, owner, terms, status=409)
    print("Explicit draft launch OK")
    finance = check_finance(owner, stranger, doc["id"])
    draft["revision"] = 1
    first["target"] = 3
    assert call(models, owner, draft)["revision"] == 2
    proposal["title"] = "Другая задача"
    call("/tasks", owner, proposal, status=409)
    latest = call(models, owner)
    assert [r["revision"] for r in latest["history"]] == [2, 1]
    assert call(models + "?revision=1", owner)["processes"][0]["steps"][0]["target"] == 2
    assert any("28.00" in c["text"] for c in call("/copilot", owner, question)["claims"])
    call(models + "?revision=1", stranger, status=404)
    call(path + "/replace", owner, {**content, "version": 1})
    assert not call(models, owner)["history"]
    call(models + "?revision=1", owner, status=404)
    call(models, owner, draft, status=409)
    call(path, owner, method="DELETE")
    call(models, owner, status=404)
    assert call(finance, owner)["baseline"]["projects"][0]["hours"] == 32
    print("Process lifecycle OK")


if __name__ == "__main__":
    check()
