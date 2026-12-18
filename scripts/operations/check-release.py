"""Consume resolved Compose config from stdin without printing it."""
import json
import re
import sys
from urllib.parse import urlparse

services = json.load(sys.stdin)["services"]
db = services["postgres"]["environment"]["POSTGRES_PASSWORD"]
app = services["migrate"]["environment"]["APP_DB_PASSWORD"]
jwt = services["backend"]["environment"]["JWT_SECRET"]
if len({db,app,jwt}) != 3 or not all(re.fullmatch(r"[a-fA-F0-9]{64}", s) for s in (db,app,jwt)):
    sys.exit("Generate three independent 32-byte hex secrets")
if urlparse(services["backend"]["environment"]["DATABASE_URL"]).password != app:
    sys.exit("Incorrect runtime database credentials")
mfa = services["backend"]["environment"].get("MFA_SECRET")
if mfa and (mfa in {db, app, jwt} or not re.fullmatch(r"[a-fA-F0-9]{64}", mfa)):
    sys.exit("Generate an independent 32-byte hex MFA secret")
ai = services["ai"]
key = ai["environment"]["GIGACHAT_AUTH_KEY"].strip()
offline = sys.argv[1] == "offline"
if (key == "offline-fixture") != offline or (not offline and len(key) < 16):
    sys.exit("Set the GigaChat secret for this environment")
if offline != ("fixture.py" in str(ai.get("command", ""))):
    sys.exit("Invalid provider mode")
if any(s.get("ports") for name, s in services.items() if name != "caddy"):
    sys.exit("Unexpected public port")
if sys.argv[1] != "prod" and any(p.get("host_ip") != "127.0.0.1" for p in services["caddy"]["ports"]):
    sys.exit("Staging ports must be loopback only")

runtime = services["backend"]["environment"]
if runtime.get("TRUSTED_PROXY_HOST") != "frontend" or runtime.get("METRICS_ADDR") != ":9090":
    sys.exit("Incorrect private backend configuration")
if set(services["prometheus"]["networks"]) != {"monitoring"}:
    sys.exit("Prometheus requires the dedicated monitoring network")
