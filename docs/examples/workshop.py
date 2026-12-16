"""Учебный клиент Go API. Только для изолированных локальных баз."""
import argparse
import http.client
import json
from pathlib import Path
import secrets
import ssl


def request(path, token=None, body=None, *, method=None):
    method = method or ("GET" if body is None else "POST")
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = "Bearer " + token
    payload = json.dumps(body, ensure_ascii=False).encode() if body is not None else None
    connection.request(method, "/api/v1" + path, payload, headers)
    response = connection.getresponse()
    content = response.read()
    print(method, path, "→", response.status)
    if response.status >= 400:
        # Не печатаем заголовки, пароли и тела ответов авторизации.
        raise SystemExit(f"HTTP {response.status} при вызове {path}")
    return json.loads(content)["data"] if content else None


def account(role):
    result = request("/auth/register", body={
        "role": role, "first_name": "Тест", "last_name": "Вектор",
        "email": f"{role}-{secrets.token_hex(8)}@example.org",
        "password": secrets.token_hex(20),
    })
    return result["tokens"]["access_token"]


def check(status, expected):
    print(" ", status)
    if status != expected:
        raise SystemExit(f"Ожидалось {expected}, получено {status}")


def pilot(customer, company_id):
    executor = account("executor")
    request("/executors/profile", executor, {
        "headline": "Автоматизация склада", "experience_years": 4,
        "specialization": "Python", "availability": "part_time",
        "legal_form": "self_employed", "level": "senior",
    })
    task = request("/tasks", customer, {
        "company_id": company_id, "title": "Сверка складских остатков",
        "description": "Сопоставить строки накладной с остатками в учётной системе.",
        "required_skills": ["Python"], "budget_min": 100000, "budget_max": 200000,
        "currency": "RUB", "kpi_data": [{
            "name": "Время сверки", "unit": "мин", "baseline": 8, "target": 3,
            "direction": "decrease", "measurement_method": "Среднее по 100 строкам",
        }],
    })
    path = "/tasks/" + task["id"]
    check(task["status"], "DRAFT")

    def verify(expected):
        check(request(path, customer)["status"], expected)

    request(path + "/publish", customer, {})
    verify("PUBLISHED")
    match = request(path + "/apply", executor, {})
    check(match["status"], "ACCEPTED")
    verify("IN_REVIEW")
    request(path + "/assign", customer, {"match_id": match["id"], "offer_revision": 0})
    verify("ASSIGNED")
    started = request(path + "/pilot", customer, {"agreed_amount": 150000, "nda_required": False})
    check(started["status"], "ACTIVE")
    verify("PILOT_ACTIVE")
    pilot_path = "/pilots/" + started["id"]
    request(pilot_path + "/submit", executor, {
        "results": [{"name": "Время сверки", "actual_value": 3}],
    })
    submitted = request(path + "/pilot", customer)
    check(submitted["status"], "SUBMITTED")
    request(pilot_path + "/decision", customer, {
        "decision": "accept", "submitted_at": submitted["submitted_at"],
    })
    verify("COMPLETED")
    accepted = request(path + "/pilot", customer)
    check(accepted["status"], "ACCEPTED")
    if accepted["simulated_escrow"]["simulated"] is not True:
        raise SystemExit("Ожидалась симуляция эскроу")
    check(accepted["simulated_escrow"]["status"], "RELEASED")


def knowledge(customer, stage):
    doc = request("/knowledge", customer, {
        "title": "Учебный регламент возвратов", "parts": [{
            "location": "Страница 2",
            "text": "Склад проверяет состояние товара в течение 48 часов.",
        }],
    })
    try:
        answer = request("/knowledge/query", customer, {
            "document_id": doc["id"], "question": "Сколько часов склад проверяет состояние товара?",
        })
        print(json.dumps(answer, indent=2, ensure_ascii=False))
        check(answer["search"], "hybrid" if stage else "lexical")
        check(answer["provider"], "gigachat" if stage else "extract")
        for claim in answer["claims"]:
            index = claim["source"] - 1
            if 0 <= index < len(answer["sources"]):
                source = answer["sources"][index]
                if (source["document_id"] == doc["id"] and source["version"] == doc["version"]
                        and source["location"] == "Страница 2" and "48" in source["text"]
                        and "48" in claim["text"]):
                    return
        raise SystemExit("Нет подтверждения срока в цитате")
    finally:
        request("/knowledge/" + doc["id"], customer, method="DELETE")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("scenario", choices=["pilot", "rag", "gigachat"])
    parser.add_argument("--port", type=int, default=8080, help="Порт локального Go API для pilot и rag")
    args = parser.parse_args()
    stage = args.scenario == "gigachat"
    if stage:
        ca = Path(__file__).resolve().parents[2] / ".operations/stage/ca.pem"
        connection = http.client.HTTPSConnection("localhost", 59443, timeout=180,
                                                context=ssl.create_default_context(cafile=str(ca)))
    else:
        connection = http.client.HTTPConnection("127.0.0.1", args.port, timeout=180)
    try:
        owner = account("customer")
        company = request("/companies", owner, {
            "name": "Учебный склад " + secrets.token_hex(4), "industry": "logistics",
            "description": "Склад учебной компании", "employee_count": 15,
        })
        if args.scenario == "pilot":
            pilot(owner, company["id"])
        else:
            knowledge(owner, stage)
    finally:
        connection.close()
