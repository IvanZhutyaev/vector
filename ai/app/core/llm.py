import json
import time
from threading import Lock
from fastapi import HTTPException
import uuid
import base64
import ssl
import requests
import httpx
from openai import OpenAI
from app.core.config import settings
from app.core import runtime
from app.core.observability import request_id
from app.core.mock import get_mock_response
from app.core.security import mask_pii, unmask_pii

TOKEN_URL = "https://ngw.devices.sberbank.ru:9443/api/v2/oauth"
API_BASE = "https://gigachat.devices.sberbank.ru/api/v1"
_token_lock = Lock()


def provider_verify() -> ssl.SSLContext:
    return ssl.create_default_context(cafile=settings.GIGACHAT_CA_BUNDLE or None)


_token_cache = {"token": None, "expires_at": 0}


def get_access_token() -> str:
    with _token_lock:
        return _access_token()


def _access_token() -> str:
    if _token_cache["token"] and time.time() < _token_cache["expires_at"]:
        return _token_cache["token"]

    url = TOKEN_URL
    payload = f"scope={settings.GIGACHAT_SCOPE}"

    raw_key = settings.GIGACHAT_AUTH_KEY
    if ":" in raw_key:
        auth_b64 = base64.b64encode(raw_key.encode()).decode()
    else:
        auth_b64 = raw_key

    headers = {
        "Content-Type": "application/x-www-form-urlencoded",
        "Accept": "application/json",
        "RqUID": str(uuid.uuid4()),
        "Authorization": f"Basic {auth_b64}",
    }

    response = requests.post(url, headers=headers, data=payload, verify=settings.GIGACHAT_CA_BUNDLE or True, timeout=10)
    response.raise_for_status()
    data = response.json()

    _token_cache["token"] = data["access_token"]
    _token_cache["expires_at"] = min(time.time() + 1700, float(data.get("expires_at", 0))/1000 - 60) if data.get("expires_at") else time.time() + 1700
    return data["access_token"]


def _usage_entry(kind: str, source: str, latency_ms: float,
                 prompt_tokens: int | None = None,
                 completion_tokens: int | None = None,
                 model: str | None = None) -> dict:
    return {
        "kind": kind,
        "source": source,
        "model": model,
        "latency_ms": round(latency_ms, 1),
        "prompt_tokens": prompt_tokens,
        "completion_tokens": completion_tokens,
        "total_tokens": (
            (prompt_tokens or 0) + (completion_tokens or 0)
            if prompt_tokens is not None or completion_tokens is not None
            else None
        ),
    }


def log_usage(kind: str, source: str, latency_ms: float,
              prompt_tokens: int | None = None,
              completion_tokens: int | None = None,
              model: str | None = None) -> None:
    """Пишет одну JSON-строку в stdout — собирается в docker logs (ai_usage_logs)."""
    entry = _usage_entry(kind, source, latency_ms, prompt_tokens, completion_tokens, model)
    entry["ts"] = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
    entry.update(event="ai_usage", request_id=request_id.get())
    print(json.dumps(entry, ensure_ascii=False), flush=True)


def client_for(provider: runtime.Provider) -> OpenAI:
    if provider.source == "local":
        return OpenAI(api_key=settings.RAG_LLM_KEY or "local", base_url=settings.RAG_LLM_URL,
                      http_client=httpx.Client(trust_env=False), max_retries=0)
    return OpenAI(api_key=get_access_token(), base_url=API_BASE,
                  http_client=httpx.Client(verify=provider_verify()), max_retries=0)


def options(provider, kind):
    if provider.source != "local":
        return {}
    if kind == "brief":
        sentence = {"type": "string", "minLength": 12, "maxLength": 300}
        schema = {"type": "object", "properties": {"action": sentence, "risk": sentence},
                  "required": ["action", "risk"], "additionalProperties": False}
        return {"response_format": {"type": "json_schema", "json_schema": {
            "name": "brief", "strict": True, "schema": schema}}}
    if kind == "dialogue":
        schema = {"type": "object", "properties": {
            "question": {"type": "string"}, "ready": {"type": "boolean"},
            "missing": {"type": "array", "items": {"type": "string"}, "maxItems": 4}},
            "required": ["question", "ready", "missing"], "additionalProperties": False}
        return {"response_format": {"type": "json_schema", "json_schema": {
            "name": "dialogue", "strict": True, "schema": schema}}}
    if kind in {"report", "estimate", "result", "match"}:
        return {"response_format": {"type": "json_object"}}
    return {}


def _record(kind, started, provider=None, usage=None):
    source, model = (provider.source, provider.model) if provider else ("mock", None)
    latency = (time.monotonic() - started) * 1000
    tokens = (getattr(usage, "prompt_tokens", None), getattr(usage, "completion_tokens", None))
    log_usage(kind, source, latency, *tokens, model)
    return _usage_entry(kind, source, latency, *tokens, model)


def ask_llm(prompt: str, kind: str = "generic") -> tuple[str, str, dict | None]:
    started = time.monotonic()
    try:
        provider = runtime.resolve(kind)
        if provider:
            masked, mapping = mask_pii(prompt)
            # Leave room for both calls inside the 90 s Go client timeout.
            timeout = {"brief": 32, "estimate": 42}.get(kind, 60) if provider.source == "local" else 60
            with client_for(provider) as client:
                response = client.chat.completions.create(
                    model=provider.model, messages=[{"role": "user", "content": masked}],
                    temperature=0 if provider.source == "local" else 0.2, timeout=timeout,
                    max_tokens=160 if kind == "brief" else 4000, **options(provider, kind))
            content = response.choices[0].message.content
            if not content or not content.strip():
                raise ValueError("Empty provider response")
            return (unmask_pii(content, mapping), provider.source,
                    _record(kind, started, provider, response.usage))
    except Exception as exc:
        print(f"[LLM] {type(exc).__name__}", flush=True)
    if settings.APP_ENV == "production":
        raise HTTPException(503, "Provider unavailable")
    return get_mock_response(prompt, kind), "mock", _record(kind, started)


def stream_dialogue(prompt: str):
    """Only validated previews from the API layer are sent to the browser."""
    started = time.monotonic()
    try:
        provider = runtime.resolve("dialogue")
        if provider:
            masked, _ = mask_pii(prompt)
            usage = None
            received = False
            with client_for(provider) as client:
                with client.chat.completions.create(
                    model=provider.model, messages=[{"role": "user", "content": masked}],
                    temperature=0.2, timeout=60, max_tokens=600, stream=True,
                    **options(provider, "dialogue"),
                ) as stream:
                    for part in stream:
                        if part.usage:
                            usage = part.usage
                        if part.choices and part.choices[0].delta.content:
                            received = True
                            yield part.choices[0].delta.content
            if received:
                yield _record("dialogue", started, provider, usage)
                return
    except Exception as exc:
        print(f"[LLM stream] {type(exc).__name__}", flush=True)
    if settings.APP_ENV == "production":
        yield {"source": "unavailable"}
        return
    yield _record("dialogue", started)
