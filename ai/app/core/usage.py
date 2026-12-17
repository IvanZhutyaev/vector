"""Provider usage for one operation, including retries and nested planning calls."""
from collections.abc import Mapping
from typing import Any


def merge_usage(*entries: Mapping[str, Any] | None) -> dict | None:
    """The last recorded operation supplies the model, provider and operation label."""
    records = [entry for entry in entries if entry]
    if not records:
        return None
    primary = records[-1]

    def total(field: str) -> int | None:
        known = [entry[field] for entry in records if entry.get(field) is not None]
        return sum(known) if known else None

    prompt = total("prompt_tokens")
    completion = total("completion_tokens")
    return {
        "source": primary.get("source"),
        "model": primary.get("model"),
        "kind": primary.get("kind"),
        "calls": sum(entry.get("calls", 1) for entry in records),
        "latency_ms": round(sum(entry.get("latency_ms") or 0 for entry in records), 1),
        "prompt_tokens": prompt,
        "completion_tokens": completion,
        "total_tokens": None if prompt is None and completion is None else (prompt or 0) + (completion or 0),
    }
