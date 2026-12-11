import os
import time
import uuid
import json
import urllib3
import requests
from openai import OpenAI
from app.core.config import settings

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
            max_completion_tokens=2500
        )
        return response.choices[0].message.content
    except Exception as e:
        print(f"[GigaChat Error] {e}")
        return get_mock_response(prompt)

def get_mock_response(prompt: str) -> str:
    if "алгоритм подбора исполнителей" in prompt.lower():
        # Мок для Топ-3
        mock_matches = {
            "matches": [
                {
                    "name": "ООО 'НейроЛаб'",
                    "legal_status": "ООО",
                    "trust_score": 98,
                    "match_score": 95,
                    "match_reason": "Подтвержденный опыт работы с NDA. Внедряли аналогичные решения для ритейла.",
                    "team_format": "Соло"
                },
                {
                    "name": "Иван (ИП)",
                    "legal_status": "ИП",
                    "trust_score": 85,
                    "match_score": 88,
                    "match_reason": "Специализируется на чат-ботах. Готов подписать NDA.",
                    "team_format": "Соло"
                },
                {
                    "name": "Команда 'Стажеры+' (Самозанятые)",
                    "legal_status": "Самозанятые",
                    "trust_score": 60,
                    "match_score": 75,
                    "match_reason": "Оптимальное решение под ваш бюджет. Работают под контролем опытного наставника.",
                    "team_format": "Начинающий + Наставник"
                }
            ]
        }
        return json.dumps(mock_matches, ensure_ascii=False)

    if "системный аналитик" in prompt.lower():
        mock_data = {
            "business_summary": "Сеть кафе, 3 заведения, 25 сотрудников",
            "problem_description": "Сотрудники тратят много времени на обработку отзывов",
            "current_process": "Ручная обработка сообщений",
            "problem_causes": "Большой поток обращений",
            "recommended_solution": "Внедрение ИИ-ассистента",
            "ai_applicability": "Высокая",
            "technology_suggestions": ["LLM", "Чат-бот"],
            "expected_outcomes": "Снижение нагрузки, ускорение ответов",
            "kpi": ["Среднее время ответа", "Доля автоматизированных ответов"],
            "economic_estimate": {
                "saving_time_hours": "50 часов/мес",
                "saving_money": "30000 руб/мес",
                "payback_period": "3 месяца"
            },
            "risks": ["Сопротивление персонала"],
            "required_data": ["История переписок", "База знаний"],
            "complexity": "Средняя",
            "missing_information": ["Бюджет"],
            "confidence": "Высокая",
            "draft_task": "## Задача\nРазработать Telegram-бота на базе GigaChat.\n\n## Требования к исполнителю\n- Юридический статус: только ИП, Самозанятый или ООО\n- NDA: обязателен (работа с базой клиентов)\n- Минимальный Trust Score: 70",
            "executor_requirements": {
                "legal_entity": "Только ИП/Самозанятые/ООО",
                "nda_required": True,
                "confidentiality_notes": "Персональные данные клиентов кафе",
                "min_trust_score": 70
            }
        }
        return json.dumps(mock_data, ensure_ascii=False)
    
    user_count = prompt.count("user:")
    if user_count >= 3:
        return "ГОТОВ_К_ЗАВЕРШЕНИЮ"
    return "Есть ли у вас конфиденциальные данные клиентов, которые нельзя передавать третьим лицам?"