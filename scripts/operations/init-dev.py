"""Generate local credentials before creating the first development database."""
import os
from pathlib import Path
import secrets


def initialize(root: Path):
    template = (root / ".env.example").read_text(encoding="utf-8")
    password = secrets.token_hex(32)
    values = {
        "JWT_SECRET": secrets.token_hex(32),
        "MFA_SECRET": secrets.token_hex(32),
        "POSTGRES_PASSWORD": password,
        "DATABASE_URL": f"postgres://vector:{password}@localhost:5432/vector?sslmode=disable",
    }
    lines = []
    for line in template.splitlines():
        key = line.partition("=")[0]
        if key in values:
            line = f"{key}={values.pop(key)}"
        lines.append(line)
    if values:
        raise ValueError("Missing variables in .env.example")
    with open(root / ".env", "x", encoding="utf-8",
              opener=lambda path, flags: os.open(path, flags, 0o600)) as file:
        file.write("\n".join(lines) + "\n")


if __name__ == "__main__":
    try:
        initialize(Path(__file__).resolve().parents[2])
    except FileExistsError:
        raise SystemExit("Existing .env was left unchanged")
    print("Created private .env for a new development database")
