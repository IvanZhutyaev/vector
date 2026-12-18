"""Exercise the API and its separate metrics listener on the disposable CI stand."""
import json
import re
import sys
from urllib.error import HTTPError
from urllib.request import Request, urlopen


def get(port, path, status=200):
    req = Request(f"http://127.0.0.1:{port}{path}", headers={"X-Request-ID": "untrusted"})
    try:
        res = urlopen(req, timeout=8)
    except HTTPError as exc:
        res = exc
    with res:
        assert res.status == status, (path, status, res.status)
        if port == 5173:
            assert re.fullmatch("[A-Z2-7]{26,64}", res.headers["X-Request-ID"])
        return res.read().decode()


def check(ai_up, db_up):
    assert json.loads(get(5173, "/health"))["status"] == "ok"
    get(5173, "/readyz", 200 if ai_up and db_up else 503)
    get(5173, "/health/ready", 200 if db_up else 503)
    get(5173, "/metrics", 404)
    get(5173, "/api/v1/auth/me?private_marker=1", 401)
    get(9191, "/health", 404)
    metrics = get(9191, "/metrics")
    assert f'vector_dependency_up{{dependency="postgres"}} {int(db_up)}' in metrics
    assert f'vector_dependency_up{{dependency="ai"}} {int(ai_up)}' in metrics
    assert 'vector_http_requests_total{route="GET /api/v1/auth/me",status="401"}' in metrics
    assert "private_marker" not in metrics and "untrusted" not in metrics
    assert "vector_http_panics_total 0" in metrics
    print("Private metrics, readiness and liveness OK. AI available:", ai_up, "DB available:", db_up)


if __name__ == "__main__":
    if sys.argv[1:] not in (["healthy"], ["ai-offline"], ["db-offline"]):
        sys.exit("Specify healthy, db-offline or ai-offline")
    check(sys.argv[1] != "ai-offline", sys.argv[1] != "db-offline")
