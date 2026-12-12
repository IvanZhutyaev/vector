import json
import time
import uuid
import base64
import urllib3
import requests
import httpx
from openai import OpenAI
from app.core.config import settings
from app.core.mock import get_mock_response
from app.core.security import mask_pii, unmask_pii, scrub_error_message

urllib3.disable_warnings(urllib3.exceptions.InsecureRequestWarning)

_token_cache = {"token": None, "expires_at": 0}


def get_access_token() -> str:
    if _token_cache["token"] and time.time() < _token_cache["expires_at"]:
        return _token_cache["token"]

    url = "https://ngw.devices.sberbank.ru:9443/api/v2/oauth"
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

    response = requests.post(url, headers=headers, data=payload, verify=False, timeout=10)
    response.raise_for_status()
    data = response.json()

    _token_cache["token"] = data["access_token"]
    _token_cache["expires_at"] = time.time() + 1700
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
    print(f"[USAGE] {json.dumps(entry, ensure_ascii=False)}", flush=True)


def ask_llm(prompt: str, kind: str = "generic") -> tuple[str, str, dict | None]:
    """
    Возвращает (текст_ответа, источник, usage). Источник: 'gigachat' или 'mock'.

    Безопасность:
    - Перед отправкой в GigaChat маскирует PII (email, телефоны, карты, IP).
    - После ответа восстанавливает оригинальные значения.
    - Ошибки логируются без попадания промпта в лог.
    """
    started = time.monotonic()

    if settings.USE_MOCK == 1:
        text = get_mock_response(prompt, kind)
        latency = (time.monotonic() - started) * 1000
        log_usage(kind, "mock", latency)
        return text, "mock", _usage_entry(kind, "mock", latency)

    # 1. Маскируем PII перед отправкой в облако
    masked_prompt, pii_mapping = mask_pii(prompt)

    try:
        token = get_access_token()

        # httpx с отключённой проверкой SSL (сертификаты Минцифры)
        http_client = httpx.Client(verify=False)

        client = OpenAI(
            api_key=token,
            base_url="https://gigachat.devices.sberbank.ru/api/v1",
            http_client=http_client,
        )

        response = client.chat.completions.create(
            model="GigaChat",
            messages=[{"role": "user", "content": masked_prompt}],
            temperature=0.2,
            timeout=60,
            max_tokens=4000,
        )

        usage = getattr(response, "usage", None)
        latency = (time.monotonic() - started) * 1000
        prompt_tokens = getattr(usage, "prompt_tokens", None)
        completion_tokens = getattr(usage, "completion_tokens", None)

        raw_content = response.choices[0].message.content

        # 2. Восстанавливаем PII в ответе
        restored_content = unmask_pii(raw_content, pii_mapping)

        log_usage(kind, "gigachat", latency, prompt_tokens, completion_tokens, "GigaChat")
        return restored_content, "gigachat", _usage_entry(
            kind, "gigachat", latency, prompt_tokens, completion_tokens, "GigaChat"
        )

    except Exception as e:
        # Логируем БЕЗ промпта (только тип + короткое сообщение)
        safe_msg = scrub_error_message(str(e))
        print(f"[GigaChat Error] {type(e).__name__}: {safe_msg}", flush=True)

        # Fallback на mock — но восстанавливать PII не нужно:
        # get_mock_response не знает о плейсхолдерах, а промпт уже был замаскирован.
        # Поэтому передаём ОРИГИНАЛЬНЫЙ prompt в mock, чтобы он работал корректно.
        text = get_mock_response(prompt, kind)
        latency = (time.monotonic() - started) * 1000
        log_usage(kind, "mock", latency)
        return text, "mock", _usage_entry(kind, "mock", latency)