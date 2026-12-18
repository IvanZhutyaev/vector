"""Consume the private Prometheus alerts API from deploy.sh."""
import json
import sys

payload = json.load(sys.stdin)
if payload["status"] != "success":
    sys.exit("Prometheus unavailable")
critical = False
for alert in payload["data"]["alerts"]:
    severity = alert["labels"]["severity"]
    print(alert["state"], severity, alert["labels"]["alertname"], alert["annotations"]["summary"],
          file=sys.stderr)
    critical |= alert["state"] == "firing" and severity == "critical"
if critical:
    sys.exit("Critical alerts firing")
