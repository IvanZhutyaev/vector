"""Populate a local development API with two new synthetic demo accounts."""
import json
import os
from getpass import getpass
from pathlib import Path
from secrets import token_hex
from urllib.parse import urlsplit
from urllib.request import Request, urlopen

ROOT = Path(__file__).resolve().parents[1]


def main():
    base = os.environ.get("VECTOR_API_URL", "http://127.0.0.1:8080/api/v1").rstrip("/")
    url = urlsplit(base)
    if url.hostname not in {"localhost", "127.0.0.1", "::1"} or url.scheme not in {"http", "https"}:
        raise SystemExit("Use a local development API")
    password = os.getenv("VECTOR_DEMO_PASSWORD") or getpass("Пароль для двух новых демо-аккаунтов: ")
    sample = json.loads((ROOT / "ai/tests/fixtures/coffee-shop.json").read_text(encoding="utf-8"))
    developer = json.loads((ROOT / "scripts/fixtures/executor.json").read_text(encoding="utf-8"))

    def call(path, body=None, token=None, method=None):
        headers = {"Content-Type": "application/json"}
        if token:
            headers["Authorization"] = f"Bearer {token}"
        data = json.dumps(body).encode() if body is not None else None
        with urlopen(Request(base + path, data=data, headers=headers, method=method), timeout=15) as response:
            return json.load(response)["data"]

    def register(role, first_name, last_name):
        email = f"{role}-{token_hex(5)}@demo.invalid"
        result = call("/auth/register", dict(email=email, password=password, role=role,
                                            first_name=first_name, last_name=last_name))
        print(role, email)
        return result["tokens"]["access_token"]

    customer = register("customer", "Марина", "Бизнесова")
    call("/companies", sample["company"], customer)
    executor = register("executor", "Дмитрий", "Разработчиков")
    call("/executors/profile", developer["executor"], executor)
    catalog = {item["name"]: item["skill_id"] for item in call("/skills")}
    skills = [{"skill_id": catalog[name], "proficiency_level": level}
              for name, level in developer["proficiency"].items() if name in catalog]
    call("/executors/me/skills", {"skills": skills}, executor, "PUT")
    for project in developer["projects"]:
        call("/executors/me/projects", project, executor)
    call("/executors/me/verification", {
        "legal_form": "self_employed", "portfolio_url": "https://example.org/demo",
    }, executor)
    profile = call("/executors/me", token=executor)
    print("Навыки", len(profile["skills"]), "Проекты", len(profile["projects"]))


if __name__ == "__main__":
    main()
