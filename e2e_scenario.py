# -*- coding: utf-8 -*-
"""Полный пользовательский сценарий VECTOR: customer + executor E2E."""
import json, time, urllib.request, urllib.error, os, sys, datetime

BASE = os.environ.get("VECTOR_API_URL", "http://localhost:5173/api/v1").rstrip("/")
TS = int(time.time())

def req(method, path, body=None, token=None, timeout=200):
    data = json.dumps(body, ensure_ascii=False).encode() if body is not None else None
    r = urllib.request.Request(BASE + path, method=method, data=data,
        headers={"Content-Type": "application/json", **({"Authorization": f"Bearer {token}"} if token else {})})
    try:
        with urllib.request.urlopen(r, timeout=timeout) as resp:
            return resp.status, json.load(resp)
    except urllib.error.HTTPError as e:
        return e.code, e.read().decode("utf-8", "replace")[:500]

def ok(cond, label, extra=""):
    print(("  OK " if cond else "FAIL ") + label + (f" | {extra}" if extra else ""))
    if not cond:
        print("  >>>", extra); sys.exit(1)

def unwrap(resp):
    if isinstance(resp, dict) and "data" in resp: return resp["data"]
    return resp

print("=" * 70)
print("1. РЕГИСТРАЦИЯ: заказчик + исполнитель")
print("=" * 70)
cust_email = f"e2e_cust_{TS}@test.dev"
exec_email = f"e2e_exec_{TS}@test.dev"
s, r = req("POST", "/auth/register", {"email": cust_email, "password": "password123",
    "first_name": "Иван", "last_name": "Заказчиков", "role": "customer"})
ok(s in (200, 201), "register customer", r if s >= 400 else "")
cust = unwrap(r)["tokens"]["access_token"]
s, r = req("POST", "/auth/register", {"email": exec_email, "password": "password123",
    "first_name": "Анна", "last_name": "Исполнителева", "role": "executor"})
ok(s in (200, 201), "register executor", r if s >= 400 else "")
exec_tok = unwrap(r)["tokens"]["access_token"]

print("=" * 70)
print("2. ПРОФИЛИ: компания заказчика + профиль исполнителя")
print("=" * 70)
s, r = req("POST", "/companies", {"name": f"Кофейня E2E {TS}", "industry": "cafe",
    "description": "Сеть из 2 кофеен", "employee_count": 15}, cust)
ok(s in (200, 201), "create company", r if s >= 400 else "")
company = unwrap(r); company_id = company["id"]

s, r = req("POST", "/executors/profile", {"headline": "AI-инженер, внедрение LLM-ассистентов",
    "description": "5 лет в NLP и автоматизации поддержки", "experience_years": 5,
    "specialization": "LLM, чат-боты, автоматизация обращений", "hourly_rate": 2500,
    "availability": "part_time", "legal_form": "self_employed", "level": "senior"}, exec_tok)
ok(s in (200, 201), "create executor profile", r if s >= 400 else "")
exec_profile = unwrap(r); exec_profile_id = exec_profile.get("id") or exec_profile.get("profile_id")

s, r = req("GET", "/skills", token=exec_tok)
skills = unwrap(r) if isinstance(unwrap(r), list) else unwrap(r).get("items", [])
want = {"LLM": None, "Python": None}
for sk in skills:
    if sk["name"] in want: want[sk["name"]] = sk["skill_id"]
ok(all(want.values()), f"skills found: {want}", str(skills)[:300])
s, r = req("PUT", "/executors/me/skills", {"skills": [
    {"skill_id": want["LLM"], "proficiency_level": 5},
    {"skill_id": want["Python"], "proficiency_level": 4}]}, exec_tok)
ok(s in (200, 201, 204), "set executor skills", r if s >= 400 else "")

s, r = req("POST", "/executors/me/projects", {"title": "Чат-бот для сети кофеен",
    "description": "Автоответы на отзывы и директ", "technologies": ["LLM", "Python"],
    "industry": "HoReCa"}, exec_tok)
ok(s in (200, 201), "add portfolio project", r if s >= 400 else "")

print("=" * 70)
print("3. ДИАГНОСТИКА (ИИ-диалог -> отчёт + ТЗ)")
print("=" * 70)
s, r = req("POST", "/diagnostics", {"company_id": company_id,
    "context": {"industry": "cafe", "description": "сеть кофеен"}}, cust)
ok(s in (200, 201), "start diagnostic", r if s >= 400 else "")
diag = unwrap(r); diag_id = diag["id"]

answers = [
    "У нас 2 кофеен, отзывы и сообщения в инсте и 2gis обрабатывают 2 менеджера",
    "Примерно 50-70 обращений в день, уходит 2-3 часа у каждого менеджера",
    "Хочу чтобы ИИ сам отвечал на типовые отзывы, сложное — человеку",
]
for i, a in enumerate(answers, 1):
    s, r = req("POST", f"/diagnostics/{diag_id}/messages", {"content": a}, cust, timeout=200)
    ok(s in (200, 201), f"message {i}", r if s >= 400 else "")
    d = unwrap(r)
    print(f"    AI: {(d.get('content') or '')[:160]}")

s, r = req("POST", f"/diagnostics/{diag_id}/complete", {}, cust, timeout=280)
ok(s in (200, 201), "complete diagnostic", r if s >= 400 else "")
diag_full = unwrap(r)
diag_obj = diag_full.get("diagnostic", diag_full)
task_draft = diag_obj.get("task_draft") or {}
if isinstance(task_draft, str): task_draft = json.loads(task_draft)
print(f"    status={diag_obj.get('status')} source={diag_obj.get('ai_source')}")
print(f"    ТЗ: {task_draft.get('title')}")
print(f"    срок={task_draft.get('estimated_timeline')} бюджет={task_draft.get('estimated_budget')}")
print(f"    rationale={str(task_draft.get('estimate_rationale'))[:150]}")

print("=" * 70)
print("4. ЗАДАЧА: создание -> публикация -> матчинг")
print("=" * 70)
kpis = (diag_obj.get("result_data") or {}).get("preliminary_kpis") or task_draft.get("kpis") or [
    {"name": "Среднее время ответа", "unit": "minutes", "baseline": 120, "target": 15,
     "direction": "decrease", "description": "время первого ответа", "measurement_method": "логи"}]
# В деморежиме цель задаёт заказчик, а не модель.
if diag_obj.get("ai_source") == "mock":
    ok(bool(kpis[0].get("measurement_method")), "mock suggests KPI measurement method")
    kpis[0].update(baseline=12, target=6, direction="decrease")
task_body = {
    "company_id": company_id,
    "title": task_draft.get("title") or "ИИ-ассистент для отзывов",
    "description": f"Проблема: {task_draft.get('problem_description', '')}\n\nОжидаемый результат: {task_draft.get('expected_result') or task_draft.get('goal', '')}",
    "category": "Клиентский сервис", "industry": "cafe",
    "required_skills": ["LLM", "Python"], "technologies": ["LLM", "Python"],
    "budget_min": 200000, "budget_max": 600000, "currency": "RUB",
    "deadline": (datetime.datetime.now(datetime.timezone.utc) + datetime.timedelta(weeks=6)).isoformat(),
    "complexity": "medium", "kpi_data": kpis,
}
s, r = req("POST", "/tasks", task_body, cust)
ok(s in (200, 201), "create task", r if s >= 400 else "")
task = unwrap(r); task_id = task["id"]
print(f"    task={task_id} status={task.get('status')}")

s, r = req("POST", f"/tasks/{task_id}/publish", {}, cust)
ok(s in (200, 201), "publish task", r if s >= 400 else "")
task = unwrap(r); print(f"    status={task.get('status')}")

s, r = req("POST", f"/tasks/{task_id}/match", {}, cust, timeout=280)
ok(s in (200, 201), "run matching", r if s >= 400 else "")
match_resp = unwrap(r)
matches = match_resp.get("matches") if isinstance(match_resp, dict) else match_resp
print(f"    matches: {len(matches or [])}")
for m in (matches or [])[:3]:
    print(f"      - score={m.get('match_score')} coverage={m.get('score_coverage')} status={m.get('status')} exec={m.get('executor', {}).get('headline', '')[:40]}")

print("=" * 70)
print("5. ИСПОЛНИТЕЛЬ: приглашение -> отклик")
print("=" * 70)
s, r = req("GET", "/executors/me/matches", token=exec_tok)
invs = unwrap(r)
items = invs.get("items", invs) if isinstance(invs, dict) else invs
our = []
for m in items:
    inner = m.get("match", m) if isinstance(m, dict) else {}
    if inner.get("task_id") == task_id:
        our.append(inner)
ok(len(our) > 0, f"executor sees {len(our)} invitations", str(items)[:300])
match_id = our[0]["id"]
s, r = req("POST", f"/executors/me/matches/{match_id}/respond", {"decision": "accept"}, exec_tok)
ok(s in (200, 201), "executor accepts invitation", r if s >= 400 else "")

print("=" * 70)
print("6. ЗАКАЗЧИК: выбор исполнителя -> назначение -> пилот")
print("=" * 70)
s, r = req("GET", f"/tasks/{task_id}/matches", token=cust)
cust_matches = unwrap(r)
if isinstance(cust_matches, dict): cust_matches = cust_matches.get("matches", cust_matches.get("items", []))
accepted = [m for m in cust_matches if m.get("status") == "ACCEPTED"]
ok(len(accepted) > 0, f"accepted matches: {len(accepted)}", str(cust_matches)[:300])
sel = accepted[0]

s, r = req("POST", f"/tasks/{task_id}/assign", {"match_id": sel["id"]}, cust)
ok(s in (200, 201), "assign executor", r if s >= 400 else "")
task = unwrap(r); print(f"    task status={task.get('status')}")

s, r = req("POST", f"/tasks/{task_id}/pilot", {"agreed_amount": 350000, "nda_required": True}, cust)
ok(s in (200, 201), "start pilot", r if s >= 400 else "")
pilot = unwrap(r); pilot_id = pilot["id"]
s, r = req("GET", "/management", token=cust)
ok(s == 200 and unwrap(r)["portfolio"]["committed"] == 350000, "active pilot budget", r if s != 200 else "")
ok(unwrap(r)["portfolio"]["budget"] is None, "no double counting of task and pilot")
s, r = req("GET", "/management", token=exec_tok)
ok(s == 403, "executor cannot open company analytics")
print(f"    pilot={pilot_id} status={pilot.get('status')} escrow={pilot.get('simulated_escrow', {}).get('status')}")

print("=" * 70)
print("7. NDA: подписание обеими сторонами")
print("=" * 70)
for label, tok in [("customer", cust), ("executor", exec_tok)]:
    s, r = req("GET", f"/pilots/{pilot_id}/nda", token=tok)
    nda = unwrap(r)
    print(f"    NDA [{label}]: status={nda.get('status') if isinstance(nda, dict) else nda}")
    s2, r2 = req("POST", f"/pilots/{pilot_id}/nda/accept", {"document_reference": "e2e-nda-1"}, tok)
    ok(s2 in (200, 201), f"NDA accept [{label}]", r2 if s2 >= 400 else "")

print("=" * 70)
print("8. ИСПОЛНИТЕЛЬ: сдача результатов KPI")
print("=" * 70)
kpi_snapshot = pilot.get("kpi_snapshot") or []
results = []
for k in kpi_snapshot:
    tgt = k.get("target")
    val = tgt if tgt is not None else 0
    results.append({"name": k.get("name"), "actual_value": val, "notes": "e2e"})
if not results:
    results = [{"name": "Среднее время ответа", "actual_value": 15, "notes": "e2e"}]
s, r = req("POST", f"/pilots/{pilot_id}/submit", {"results": results}, exec_tok)
ok(s in (200, 201), "submit KPI results", r if s >= 400 else "")
pilot = unwrap(r); print(f"    pilot status={pilot.get('status')}")

print("=" * 70)
print("9. ЗАКАЗЧИК: приёмка -> эскроу -> Trust Score")
print("=" * 70)
s, r = req("POST", f"/pilots/{pilot_id}/decision", {"decision": "accept", "nda_accepted": True}, cust)
ok(s in (200, 201), "customer accepts pilot", r if s >= 400 else "")
pilot = unwrap(r)
print(f"    pilot status={pilot.get('status')}")
print(f"    escrow={json.dumps(pilot.get('simulated_escrow'), ensure_ascii=False)}")

s, r = req("GET", f"/executors/{exec_profile_id}/trust-score", token=cust)
ts = unwrap(r)
print(f"    executor trust_score={ts.get('score')} status={ts.get('status')} coverage={ts.get('data_coverage')} pilots={ts.get('confirmed_pilot_count')}")
for c in (ts.get("criteria") or [])[:5]:
    print(f"      - {c.get('name')}: {c.get('score')} (w={c.get('weight')}, n={c.get('sample_size')}, {c.get('status')})")

s, r = req("GET", f"/tasks/{task_id}/pilot", token=cust)
pilot2 = unwrap(r)
s, r = req("GET", "/management", token=cust)
ok(s == 200, "executive dashboard")
report = unwrap(r)
ok(len(report["history"]) == 12 and report["portfolio"]["committed"] is None, "monthly series and closed pilot")
current = report["history"][-1]
ok(current["requests"] == current["pilots"] == current["accepted"] == 1, "events counted once")
ok(current["amount"] == 350000 and current["achieved"] == current["measured"], "accepted amount and KPI")
ok(any(p["id"] == diag_id for p in report["opportunities"]), "diagnostic available for prioritization")
s, r = req("POST", "/copilot", {"question":"Какие риски выявила диагностика?", "scope":"diagnostics",
                                "diagnostic_id":diag_id}, cust)
ok(s == 200 and unwrap(r)["sources"][0]["id"] == diag_id, "copilot diagnostic reference")
s, r = req("POST", "/copilot", {"question":"Сколько принято работ по пилотам?", "scope":"management",
                               "months":3}, cust)
ok(s == 200 and "350 000" in unwrap(r)["claims"][0]["text"], "copilot uses actual pilot totals")
print(f"    final pilot status={pilot2.get('status')} decided_at={pilot2.get('decided_at')}")

print("=" * 70)
print("10. ОТЗЫВ заказчика исполнителю")
print("=" * 70)
s, r = req("POST", f"/pilots/{pilot_id}/review", {"rating": 5, "text": "Отличная работа, KPI выполнены"}, cust)
print(f"    review: {s} {str(r)[:200]}")

print()
print("=" * 70)
print("СЦЕНАРИЙ ЗАВЕРШЁН")
print("=" * 70)
