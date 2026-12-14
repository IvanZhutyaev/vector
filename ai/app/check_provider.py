"""Explicit synthetic probe. Never send customer data or print provider responses."""
import sys
from app.core import llm
from app.core.config import settings


def check():
    if settings.APP_ENV != "production":
        raise RuntimeError("production settings required")
    text, source, _ = llm.ask_llm("Ответь только словом Вектор.", "readiness")
    if source != "gigachat" or not text.strip():
        raise RuntimeError("empty response")


if __name__ == "__main__":
    try:
        check()
    except Exception as exc:
        sys.exit(f"GigaChat probe failed ({type(exc).__name__})")
    print("GigaChat synthetic completion OK")
