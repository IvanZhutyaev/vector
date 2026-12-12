import os
import time
import uuid
import json
import base64
import urllib3
import requests
import httpx # <--- Добавь этот импорт
from openai import OpenAI
from app.core.config import settings

urllib3.disable_warnings(urllib3.exceptions.InsecureRequestWarning)

_token_cache = {"token": None, "expires_at": 0}

def get_access_token():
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
        'Content-Type': 'application/x-www-form-urlencoded',
        'Accept': 'application/json',
        'RqUID': str(uuid.uuid4()),
        'Authorization': f"Basic {auth_b64}"
    }
    
    response = requests.post(url, headers=headers, data=payload, verify=False, timeout=10)
    response.raise_for_status()
    data = response.json()
    
    _token_cache["token"] = data['access_token']
    _token_cache["expires_at"] = time.time() + 1700
    return data['access_token']

def ask_llm(prompt: str) -> str:
    if settings.USE_MOCK == 1:
        return get_mock_response(prompt)
    
    try:
        token = get_access_token()
        
        # Создаем httpx клиент с отключенной проверкой SSL (из-за сертификатов Минцифры)
        http_client = httpx.Client(verify=False)
        
        client = OpenAI(
            api_key=token, 
            base_url="https://gigachat.devices.sberbank.ru/api/v1", # <--- ПРАВИЛЬНЫЙ URL
            http_client=http_client
        )
        
        response = client.chat.completions.create(
            model="GigaChat",
            messages=[{"role": "user", "content": prompt}],
            temperature=0.2,
            timeout=30,
            max_tokens=2500 # Иногда в новых версиях openai нужно указывать max_tokens, а не max_completion_tokens
        )
        return response.choices[0].message.content
    except Exception as e:
        print(f"[GigaChat Error] {type(e).__name__}: {e}")
        return get_mock_response(prompt)