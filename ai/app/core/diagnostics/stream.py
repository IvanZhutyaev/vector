"""Convert provider chunks to typed NDJSON events without exposing raw output."""
import json
import re
from collections.abc import Iterable, Iterator

from app.schemas.internal import InternalDiagnosticRequest
from .dialogue import MAX_QUESTION_LENGTH, dialogue_result

MAX_PREVIEW_LENGTH = 2048


# Only the leading question string may be previewed, never raw model JSON.
_QUESTION = re.compile(r'^\s*(?:```(?:json)?\s*)?\{\s*"question"\s*:\s*(".*)', re.S)


def _preview(raw: str) -> str:
    match = _QUESTION.match(raw)
    if not match:
        return ""
    text = match[1]
    try:
        value, _ = json.JSONDecoder().raw_decode(text)
    except json.JSONDecodeError:
        # A chunk may end in the middle of a JSON escape.
        try:
            value = json.loads(text + '"')
        except json.JSONDecodeError:
            return ""
    # Wait for final validation before showing numbers, placeholders or estimates.
    if len(value) > MAX_QUESTION_LENGTH or re.search(r'[0-9{}<>\[\]\ud800-\udfff]', value):
        return ""
    return value


def dialogue_events(request: InternalDiagnosticRequest, chunks: Iterable[str | dict]) -> Iterator[dict]:
    raw = preview = ""
    for chunk in chunks:
        if isinstance(chunk, str):
            raw += chunk
            if len(raw) <= MAX_PREVIEW_LENGTH:
                text = _preview(raw)
                if text and text != preview:
                    preview = text
                    yield {"type": "preview", "text": text}
            continue

        source = chunk.get("source")
        if not source or source == "unavailable":
            break
        result = dialogue_result(request, raw, source, chunk)
        if result.message != preview:
            yield {"type": "preview", "text": result.message}
        yield {"type": "done", "data": result.model_dump()}
        return

    # A provider stream can end before the usage record. Never commit a partial reply.
    yield {"type": "error", "code": "PROVIDER_UNAVAILABLE"}
