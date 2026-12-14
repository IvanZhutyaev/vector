"""Model policy. A request may select an installed alias, never a URL or credentials."""
from contextvars import ContextVar
from dataclasses import dataclass
import os
from pathlib import Path

import httpx

from app.core.config import settings

SMALL, LARGE = "qwen3.5-2b", "qwen3.5-4b"
requested = ContextVar("requested_model", default="auto")


@dataclass(frozen=True)
class Provider:
    source: str
    model: str


def capacity():
    """Conservative CPU heuristic, including Linux container limits."""
    cores = os.cpu_count() or 1
    memory = 0
    try:
        memory = os.sysconf("SC_AVPHYS_PAGES") * os.sysconf("SC_PAGE_SIZE")
        for line in Path("/proc/meminfo").read_text().splitlines():
            if line.startswith("MemAvailable:"):
                memory = int(line.split()[1]) * 1024
        quota, period = Path("/sys/fs/cgroup/cpu.max").read_text().split()
        if quota != "max":
            cores = min(cores, max(1, int(quota) // int(period)))
        maximum = Path("/sys/fs/cgroup/memory.max").read_text().strip()
        if maximum != "max":
            used = int(Path("/sys/fs/cgroup/memory.current").read_text())
            memory = min(memory, max(0, int(maximum) - used))
    except (OSError, AttributeError, ValueError, IndexError, ZeroDivisionError):
        pass
    return cores, memory


def preferred(models):
    cores, memory = capacity()
    if LARGE in models and (SMALL not in models or (cores >= 6 and memory >= 6 * 1024**3)):
        return LARGE
    return SMALL if SMALL in models else ""


def installed():
    with httpx.Client(timeout=3, trust_env=False) as client:
        response = client.get(settings.RAG_LLM_URL.rstrip("/") + "/models",
                              headers={"Authorization": "Bearer " + (settings.RAG_LLM_KEY or "local")})
        response.raise_for_status()
        ids = {row["id"] for row in response.json()["data"]}
    return [alias for alias in (SMALL, LARGE) if alias in ids]


def local_mode():
    return settings.APP_ENV != "production" and settings.AI_MODE == "local"


def resolve(kind: str) -> Provider | None:
    if local_mode():
        alias = requested.get()
        if alias == "auto":
            alias = preferred(installed())
        if alias not in (SMALL, LARGE):
            raise ValueError("No compatible local model")
        return Provider("local", alias)
    if kind == "knowledge" and settings.RAG_LLM_URL and settings.APP_ENV != "production":
        return Provider("local", settings.RAG_LLM_MODEL)
    if not settings.USE_MOCK and settings.GIGACHAT_AUTH_KEY:
        return Provider("gigachat", "GigaChat")
    return None


def catalog():
    if local_mode():
        try:
            models = installed()
        except (httpx.HTTPError, ValueError, TypeError, KeyError):
            models = []
        selection = requested.get()
        automatic = preferred(models)
        active = automatic if selection == "auto" else selection
        return dict(selection=selection, active=active if active in models else "",
                    models=models, mode="local", automatic=automatic)
    provider = resolve("generic")
    reader = resolve("knowledge")
    return dict(selection="auto", active=provider.model if provider else "mock", models=[],
                reader=reader.model if reader else "", mode="configured")
