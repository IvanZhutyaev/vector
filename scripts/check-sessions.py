"""Contract checks using only a new synthetic CI account."""
from concurrent.futures import ThreadPoolExecutor
import json
import os
import secrets
from urllib.request import urlopen, Request
from urllib.error import HTTPError

base = os.environ["VECTOR_API_URL"]
if base not in {"http://127.0.0.1:5173/api/v1", "https://localhost:58443/api/v1"}:
    raise SystemExit("Local test environment required")


def call(path, body=None, token=""):
    request = Request(base + "/auth/" + path, data=json.dumps(body).encode() if body else None,
                      headers={"Content-Type": "application/json", "Authorization": "Bearer " + token})
    try:
        with urlopen(request, timeout=10) as result:
            return result.status, json.load(result)["data"]
    except HTTPError as exc:
        return exc.code, None


status, account = call("register", dict(email=secrets.token_hex(10)+"@test.invalid",
                                        password=secrets.token_hex(20), role="customer"))
assert status == 201
old = account["tokens"]
assert call("me", token=old["access_token"])[0] == 200
with ThreadPoolExecutor(2) as pool:
    responses = list(pool.map(lambda _: call("refresh", {"refresh_token":old["refresh_token"]}), range(2)))
assert sorted(status for status,_ in responses) == [200,401]
new = next(data for status,data in responses if status == 200)
assert call("me", token=new["access_token"])[0] == 200
assert call("logout", {"refresh_token":new["refresh_token"]})[0] == 200
assert call("me", token=old["access_token"])[0] == 401
assert call("me", token=new["access_token"])[0] == 401
print("Session rotation and logout OK")
