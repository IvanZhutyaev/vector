"""Bounded read workload on a disposable loopback stand. Only synthetic tenants."""
import argparse
import concurrent.futures
import http.client
import json
import math
import secrets
import ssl
import threading
import time
from contextlib import closing
from dataclasses import dataclass, field

PATHS = ("/management", "/knowledge", "/diagnostics", "/team")
P95_BUDGET_MS = 1000


@dataclass(frozen=True)
class Tenant:
    token: str = field(repr=False)
    name: str
    company_id: str
    document_id: str
    diagnostic_id: str

    def check(self, path, data):
        if path == "/management":
            valid = data["company"] == self.name
        elif path == "/team":
            valid = data["owned"] == [{"id": self.company_id, "name": self.name}] and not data["shared"]
        elif path == "/knowledge":
            valid = [item["id"] for item in data] == [self.document_id]
        elif path == "/diagnostics":
            valid = [item["id"] for item in data] == [self.diagnostic_id]
        else:
            raise ValueError("Unexpected endpoint")
        if not valid:
            raise RuntimeError(f"{path}: unexpected tenant data")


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
    if "no-store" not in response.headers.get("Cache-Control", "").lower():
        raise RuntimeError(f"{path}: API response is cacheable")
    if expected >= 400:
        return None
    envelope = json.loads(content)
    if envelope.get("success") is not True:
        raise RuntimeError(f"{path}: unsuccessful API response")
    return envelope["data"]


def provision(conn):
    credentials = dict(email=secrets.token_hex(12) + "@test.invalid", password=secrets.token_hex(20),
                       first_name="Тест", last_name="Приёмка", role="customer")
    token = request(conn, "/auth/register", credentials, expected=201)["tokens"]["access_token"]
    name = "Стенд " + secrets.token_hex(6)
    company = request(conn, "/companies", dict(name=name, industry="cafe", employee_count=5,
                      description="Проверка релиза"), token, 201)
    doc = request(conn, "/knowledge", {"title": name, "parts": [
        {"location": "Страница 1", "text": "Склад проверяет возвраты в течение двух рабочих дней."},
    ]}, token, 201)
    diagnostic = request(conn, "/diagnostics", {"company_id": company["id"]}, token, 201)
    return Tenant(token, name, company["id"], doc["id"], diagnostic["id"])


def percentiles(samples):
    ordered = sorted(samples)
    return {f"p{p}_ms": ordered[math.ceil(len(ordered) * p / 100) - 1] for p in (50, 95, 99)}


def measure(connect, tenants, clients, cycles):
    # Warm up each connection before synchronizing the start of the timed interval.
    ready = threading.Barrier(clients, timeout=60)

    def worker(index):
        tenant = tenants[index % len(tenants)]
        with closing(connect()) as conn:
            try:
                for path in PATHS:
                    tenant.check(path, request(conn, path, token=tenant.token))
            except Exception:
                ready.abort()
                raise
            ready.wait()
            start = time.perf_counter()
            timings = []
            for _ in range(cycles):
                for path in PATHS:
                    before = time.perf_counter()
                    tenant.check(path, request(conn, path, token=tenant.token))
                    timings.append((path, 1000 * (time.perf_counter() - before)))
            return start, time.perf_counter(), timings

    with concurrent.futures.ThreadPoolExecutor(max_workers=clients) as pool:
        batches = list(pool.map(worker, range(clients)))
    elapsed = max(end for _, end, _ in batches) - min(start for start, _, _ in batches)
    samples = {path: [] for path in PATHS}
    for _, _, batch in batches:
        for path, ms in batch:
            samples[path].append(ms)
    all_times = [ms for group in samples.values() for ms in group]
    return dict(clients=clients, cycles=cycles, tenants=len(tenants), requests=len(all_times),
                requests_per_second=round(len(all_times) / elapsed, 1), errors=0,
                **percentiles(all_times), endpoints={
                    path: dict(requests=len(values), **percentiles(values)) for path, values in samples.items()
                })


def check_budget(report):
    for path, stats in report["endpoints"].items():
        if stats["p95_ms"] > P95_BUDGET_MS:
            raise SystemExit(f"{path}: p95 above {P95_BUDGET_MS} ms")


def summary(report):
    rows = [
        "## Local API workload",
        f"{report['clients']} clients, {report['requests']} timed reads, "
        f"{report['requests_per_second']} requests/s, p95 budget {report['p95_budget_ms']} ms per endpoint.",
        "",
        "| Endpoint | Requests | p50 ms | p95 ms | p99 ms |",
        "| --- | ---: | ---: | ---: | ---: |",
    ]
    for name, stats in [*report["endpoints"].items(), ("All", report)]:
        rows.append(f"| {name} | {stats['requests']} | {stats['p50_ms']:.2f} | "
                    f"{stats['p95_ms']:.2f} | {stats['p99_ms']:.2f} |")
    return "\n".join(rows) + "\n"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    target = parser.add_mutually_exclusive_group(required=True)
    target.add_argument("ca", nargs="?", help="CA for https://localhost:58443")
    target.add_argument("--local-port", type=int, help="Disposable HTTP API on 127.0.0.1")
    parser.add_argument("--clients", type=int, default=8, choices=range(1, 25))
    parser.add_argument("--cycles", type=int, default=10, choices=range(1, 51))
    parser.add_argument("--summary", help="Append Markdown results to this file")
    args = parser.parse_args()
    if args.ca:
        context = ssl.create_default_context(cafile=args.ca)

        def connect():
            return http.client.HTTPSConnection("localhost", 58443, context=context, timeout=15)
    else:
        if not 1024 <= args.local_port <= 65535:
            parser.error("Expected an unprivileged loopback port")

        def connect():
            return http.client.HTTPConnection("127.0.0.1", args.local_port, timeout=15)

    with closing(connect()) as conn:
        request(conn, "/auth/register", dict(email=secrets.token_hex(12) + "@test.invalid", password="short",
                first_name="Тест", last_name="Приёмка", role="customer"), expected=400)
        request(conn, "/management", expected=401)
        tenants = [provision(conn) for _ in range(min(args.clients, 2))]
    report = measure(connect, tenants, args.clients, args.cycles)
    report["transport"] = "https" if args.ca else "http"
    report["p95_budget_ms"] = P95_BUDGET_MS
    print(json.dumps(report))
    if args.summary:
        with open(args.summary, "a", encoding="utf-8") as output:
            output.write(summary(report))
    check_budget(report)


if __name__ == "__main__":
    main()
