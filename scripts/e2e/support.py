"""Shared test API helpers. Always point VECTOR_API_URL at a disposable database."""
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
