"""Small, bounded authenticated workload for the isolated HTTPS stand. No arbitrary target."""
import argparse
import concurrent.futures
import http.client
import json
import math
import secrets
import ssl
import time

parser = argparse.ArgumentParser()
parser.add_argument("ca")
parser.add_argument("--clients", type=int, default=8, choices=range(1, 25))
parser.add_argument("--cycles", type=int, default=10, choices=range(1, 51))
args = parser.parse_args()
context = ssl.create_default_context(cafile=args.ca)
host = "localhost"


def connect():
    return http.client.HTTPSConnection(host, 58443, context=context, timeout=15)


def request(conn, path, body=None, token="", expected=200):
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = "Bearer " + token
    conn.request("GET" if body is None else "POST", "/api/v1" + path,
                 json.dumps(body).encode() if body is not None else None, headers)
    response = conn.getresponse()
    content = response.read()
    if response.status != expected:
        raise RuntimeError(f"{path}: HTTP {response.status}, expected {expected}")
    if "no-store" not in response.headers.get("Cache-Control", ""):
        raise RuntimeError("API response is cacheable")
    return json.loads(content).get("data")


with_connection = connect()
credentials = dict(email=secrets.token_hex(12)+"@test.invalid", password=secrets.token_hex(20),
                   first_name="Тест", last_name="Приёмка", role="customer")
request(with_connection, "/auth/register", {**credentials, "password":"short"}, expected=400)
token = request(with_connection, "/auth/register", credentials, expected=201)["tokens"]["access_token"]
name = "Стенд " + secrets.token_hex(6)
request(with_connection, "/companies", dict(name=name, industry="cafe", employee_count=5,
        description="Проверка релиза"), token, 201)
request(with_connection, "/management", expected=401)
with_connection.close()


def worker(_):
    connection = connect()
    samples = []
    try:
        for _ in range(args.cycles):
            for path in ("/management", "/knowledge", "/diagnostics", "/team"):
                start = time.perf_counter()
                data = request(connection, path, token=token)
                if path == "/management" and data["company"] != name:
                    raise RuntimeError("incorrect tenant")
                samples.append(1000 * (time.perf_counter()-start))
    finally:
        connection.close()
    return samples


started = time.perf_counter()
with concurrent.futures.ThreadPoolExecutor(max_workers=args.clients) as pool:
    times = sorted(t for batch in pool.map(worker, range(args.clients)) for t in batch)
elapsed = time.perf_counter()-started
latency = {f"p{p}_ms":round(times[math.ceil(len(times)*p/100)-1], 1) for p in (50,95,99)}
print(json.dumps(dict(clients=args.clients, requests=len(times), errors=0,
                      requests_per_second=round(len(times)/elapsed,1), **latency)))
if latency["p95_ms"] > 1000:
    raise SystemExit("Local acceptance budget exceeded")
