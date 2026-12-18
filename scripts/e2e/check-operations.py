"""Release acceptance on disposable accounts, with a loopback-only API."""
import base64
from concurrent.futures import ThreadPoolExecutor
import hashlib
import hmac
import json
import os
import secrets
import struct
import time
from urllib.error import HTTPError
from urllib.request import Request, urlopen

base = os.environ["VECTOR_API_URL"]
if base not in {"http://127.0.0.1:5173/api/v1", "http://127.0.0.1:58462/api/v1"}:
    raise SystemExit("Local test environment required")


def call(path, token="", body=None, expected=200):
    req = Request(base + "/" + path, data=json.dumps(body).encode() if body is not None else None,
                  headers={"Content-Type": "application/json", "Authorization": "Bearer " + token})
    try:
        with urlopen(req, timeout=15) as result:
            assert result.status == expected, (path, result.status, expected)
            return json.load(result)["data"]
    except HTTPError as exc:
        assert exc.code == expected, (path, exc.code, expected)


def register():
    credentials = dict(email=secrets.token_hex(10)+"@test.invalid", password=secrets.token_hex(16))
    auth = call("auth/register", body=dict(**credentials, first_name="Тест", last_name="Команда"), expected=201)
    return credentials, auth["tokens"]["access_token"]


def otp(secret, offset=0):
    step = int(time.time()) // 30 + offset
    digest = hmac.new(base64.b32decode(secret), struct.pack(">Q", step), hashlib.sha1).digest()
    n = struct.unpack_from(">I", digest, digest[-1] & 15)[0] & 0x7fffffff
    return f"{n % 1000000:06d}"


owner_login, owner = register()
for resource in ("stats", "users", "models", "ai-usage", "verifications", "tasks", "pilots"):
    call("admin/" + resource, owner, expected=403)
call("admin/models", owner, {"model": "unavailable"}, 403)
call("admin/users/00000000-0000-4000-8000-000000000001/moderate", owner, {"action": "block"}, 403)
call("admin/companies/00000000-0000-4000-8000-000000000001/verification", owner, {"action": "verify"}, 403)
user_login, member = register()
org = call("companies", owner, dict(name="Мастерская", industry="art", employee_count=7,
                                    description="Тест"), 201)["id"]
uid = call("team", member)["id"]
access = dict(company=org, member=uid, email=user_login["email"], permission="projects")
path = "team/" + org
call(path, member, expected=403)
call("team", member, access, 403)
call("team", owner, dict(access, email="wrong@test.invalid"), 403)
call("team", owner, access)
assert call(path, member)["permission"] == "projects"
assert not call("team", member)["members"]
call("management", member, expected=403)
plan = dict(title="План", start="2026-03", budget=10000, rate=15, spread=20,
            projects=[dict(name="Склад", source="Замер", hours=10, hourly=500, conversion=50, upfront=5000, monthly=1000)])
saved = call("management/finance", owner, plan, 201)
assert not call(path, member)["plans"]
call("team", owner, dict(access, permission="finance"))
assert call(path, member)["plans"][0]["id"] == saved["id"]
call("team", owner, dict(access, permission="revoke"))
call(path, member, expected=403)
assert not call("team", member)["shared"]
events = {e["event"] for e in call("team", owner)["events"]}
assert {"team.projects", "team.finance", "team.view.projects", "team.view.finance", "team.revoke", "plan.created"} <= events
print("Team access, scope and audit OK")

another = call("auth/login", body=owner_login)["tokens"]
setup = call("auth/factor", owner, dict(action="setup", password=owner_login["password"]))
call("auth/factor", another["access_token"], dict(action="confirm", code="000000"), 400)
code = otp(setup["secret"])
assert call("auth/factor", owner, dict(action="confirm", code=code))["enabled"]
call("auth/me", another["access_token"], expected=401)
call("auth/refresh", body=dict(refresh_token=another["refresh_token"]), expected=401)
call("auth/login", body=owner_login, expected=403)
call("auth/login", body=dict(owner_login, code=code), expected=403)
valid = dict(owner_login, code=otp(setup["secret"], 1))


def simultaneous_login(_):
    req = Request(base + "/auth/login", data=json.dumps(valid).encode(),
                  headers={"Content-Type": "application/json"})
    try:
        with urlopen(req, timeout=15) as result:
            return result.status
    except HTTPError as exc:
        return exc.code


with ThreadPoolExecutor(max_workers=2) as pool:
    assert sorted(pool.map(simultaneous_login, range(2))) == [200, 403]
recovery = dict(owner_login, code=setup["recovery"])
recovered = call("auth/login", body=recovery)["tokens"]["access_token"]
call("auth/me", owner, expected=401)
summary = call("team", recovered)
assert not summary["enabled"]
assert {"factor.enabled", "factor.recovered", "factor.rejected"} <= {e["event"] for e in summary["events"]}
assert all(value not in json.dumps(summary) for value in (setup["secret"], setup["recovery"]))
print("Factor confirmation, replay, recovery and session revocation OK")


# A separate account tests the lockout without relying on a clock boundary.
factor = call("auth/factor", member, dict(action="setup", password=user_login["password"]))
call("auth/factor", member, dict(action="confirm", code=otp(factor["secret"])))
for _ in range(5):
    call("auth/login", body=dict(user_login, code="invalid"), expected=403)
call("auth/login", body=dict(user_login, code="invalid"), expected=429)
print("Per-account cooldown OK")
