import os
import time
import uuid
import json
import urllib3
import requests
from openai import OpenAI
from app.core.config import settings
from app.schemas.diagnostic import DiagnosticResult

urllib3.disable_warnings(urllib3.exceptions.InsecureRequestWarning)

_token_cache = {"token": None, "expires_at": 0}

def get_access_token():
    if _token_cache["token"] and time.time() < _token_cache["expires_at"]:
        return _token_cache["token"]

    url = "https://ngw.devices.sberbank.ru:9443/api/v2/oauth"
    payload = f"scope={settings.GIGACHAT_SCOPE}"
    headers = {
        'Content-Type': 'application/x-www-form-urlencoded',
        'Accept': 'application/json',
        'RqUID': str(uuid.uuid4()),
        'Authorization': f"Basic {settings.GIGACHAT_AUTH_KEY}"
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
        client = OpenAI(api_key=token, base_url="https://api.giga.chat/v1")
        
        response = client.chat.completions.create(
            model="GigaChat",
            messages=[{"role": "user", "content": prompt}],
            temperature=0.2,
            timeout=30,
            max_completion_tokens=800
        )
        return response.choices[0].message.content
    except Exception as e:
        print(f"[GigaChat Error] {e}")
        return get_mock_response(prompt)

def get_mock_response(prompt: str) -> str:
    """Заглушка для тестов без интернета/API"""
    # 1. Если это запрос на финальный отчет (ищем ключевые слова из FINAL_REPORT_PROMPT)
    if "системный аналитик" in prompt.lower():
        # Возвращаем идеальный JSON по ТЗ (Demo Cafe)
        mock_data = {
            "business_summary": "Сеть кафе, 3 заведения, 25 сотрудников",
            "problem_description": "Сотрудники тратят много времени на обработку отзывов и сообщений",
            "current_process": "Ручная обработка сообщений менеджерами",
            "problem_causes": "Большой поток обращений, отсутствие автоматизации",
            "recommended_solution": "Внедрение ИИ-ассистента для первичной обработки",
            "ai_applicability": "Высокая",
            "technology_suggestions": ["LLM", "Чат-бот", "Классификация тональности"],
            "expected_outcomes": "Снижение нагрузки на персонал, ускорение ответов",
            "kpi": ["Среднее время ответа", "Доля автоматизированных ответов"],
            "economic_estimate": {
                "saving_time_hours": "50 часов/мес",
                "saving_money": "30000 руб/мес",
                "payback_period": "3 месяца"
            },
            "risks": ["Сопротивление персонала", "Ошибки ИИ в сложных случаях"],
            "required_data": ["История переписок", "База знаний"],
            "complexity": "Средняя",
            "missing_information": ["Бюджет на внедрение"],
            "confidence": "Высокая",
            "draft_task": "Разработать Telegram-бота на базе GigaChat для ответов на частые вопросы клиентов."
        }
        return json.dumps(mock_data, ensure_ascii=False)
    
    # 2. Если это диалог. Смотрим, сколько раз пользователь написал (user:)
    user_count = prompt.count("user:")
    if user_count >= 3:
        return "ГОТОВ_К_ЗАВЕРШЕНИЮ"
    
    # 3. Во всех остальных случаях задаем тестовый вопрос
    return "Расскажите, сколько обращений в день вы получаете и какой у вас бюджет?"