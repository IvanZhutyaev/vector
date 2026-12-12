# Заполняет два демо-аккаунта максимально полными профилями.
# Запуск: python fill_profiles.py
import json
import urllib.request

BASE = "http://localhost:8080/api/v1"


def req(method, path, body=None, token=None):
    data = json.dumps(body).encode() if body is not None else None
    r = urllib.request.Request(BASE + path, data=data, method=method)
    r.add_header("Content-Type", "application/json")
    if token:
        r.add_header("Authorization", f"Bearer {token}")
    try:
        with urllib.request.urlopen(r) as resp:
            return resp.status, json.loads(resp.read() or b"{}")
    except urllib.error.HTTPError as e:
        return e.code, json.loads(e.read() or b"{}")


def login(email):
    s, r = req("POST", "/auth/login", {"email": email, "password": "password123"})
    assert s == 200, f"login {email}: {s} {r}"
    return r["data"]["tokens"]["access_token"]


def show(label, s, r):
    print(f"{label}: {s} {'OK' if s < 400 else r}")


# ---------- БИЗНЕС ----------
biz_email = "business@vector.demo"
s, r = req("POST", "/auth/register", {
    "email": biz_email, "password": "password123",
    "first_name": "Марина", "last_name": "Бизнесова", "role": "customer",
})
if s >= 400:
    print("register business:", s, r)
biz_token = login(biz_email)

s, r = req("POST", "/companies", {
    "name": "Кофейня «Зерно» — сеть из 4 точек",
    "industry": "HoReCa / рестораны и кафе",
    "description": (
        "Сеть кофеен полного цикла: собственная обжарка, кухня, доставка. "
        "4 точки в центре города, ~120 заказов в день на точку, "
        "средний чек 450 ₽. Растём на 1 точку в квартал, планируем доставку "
        "по всему городу и корпоративное обслуживание."
    ),
    "employee_count": 60,
    "website": "https://zerno-coffee.example.ru",
    "inn": "500100732259",
    "business_context": {
        "business_type": "Сеть кофеен (HoReCa)",
        "process": (
            "Клиенты оставляют отзывы в 2ГИС и Яндекс.Картах, пишут в WhatsApp "
            "и Instagram, звонят на кассу. Администратор вручную переносит их "
            "в таблицу, раз в неделю собирает отчёт для управляющего. "
            "Ответ на негативный отзыв — в течение 2–3 дней."
        ),
        "challenge": (
            "Отзывы теряются между каналами, негативная обратная связь "
            "выявляется с опозданием на неделю, оценка точек по качеству "
            "сервиса субъективна — нет единой картины по сети."
        ),
        "goal": (
            "Единая система сбора и классификации отзывов по всем каналам, "
            "автоматические уведомления о негативе, аналитика по точкам. "
            "Цель: время реакции на негатив < 24 часов, рост среднего рейтинга "
            "с 4.3 до 4.6 за полгода."
        ),
    },
}, biz_token)
show("create company", s, r)

# ---------- ИСПОЛНИТЕЛЬ ----------
dev_email = "developer@vector.demo"
s, r = req("POST", "/auth/register", {
    "email": dev_email, "password": "password123",
    "first_name": "Дмитрий", "last_name": "Разработчиков", "role": "executor",
})
if s >= 400:
    print("register executor:", s, r)
dev_token = login(dev_email)

rate = 3500.0
s, r = req("POST", "/executors/profile", {
    "headline": "AI-инженер: LLM-боты, классификация текстов, аналитика",
    "description": (
        "7 лет в разработке: 4 года строю production-системы на LLM "
        "(классификация, RAG, диалоги), до этого — backend на Go и Python. "
        "Довожу проекты до продакшена: интеграции с CRM, телефонией, "
        "сервисами отзывов (2ГИС, Яндекс.Карты, Otzovik). Пишу понятную "
        "документацию и обучаю команду заказчика."
    ),
    "experience_years": 7,
    "specialization": "Внедрение ИИ в клиентский сервис и аналитику",
    "hourly_rate": rate,
    "availability": "available",
    "legal_form": "self_employed",
    "level": "specialist",
}, dev_token)
show("create executor profile", s, r)
profile_id = (r.get("data") or {}).get("id")

# Навыки — все 8 из каталога
s, skills = req("GET", "/skills")
skill_ids = {sk["name"]: sk["skill_id"] for sk in skills.get("data", [])}
proficiency = {"LLM": 5, "Python": 5, "FastAPI": 4, "REST API": 5,
               "API integration": 4, "PostgreSQL": 4, "Go": 3, "Vue.js": 2}
s, r = req("PUT", "/executors/me/skills", {
    "skills": [{"skill_id": skill_ids[name], "proficiency_level": lvl}
               for name, lvl in proficiency.items() if name in skill_ids],
}, dev_token)
show("set skills", s, r)

# Портфолио — 3 проекта
projects = [
    {
        "title": "ИИ-модерация отзывов для сети клиник",
        "description": (
            "Классификатор на LLM разбирает отзывы с 4 площадок, выделяет "
            "негатив по услугам и врачам, формирует дайджест для главврача. "
            "Сократил время реакции на жалобы с 5 дней до 1 дня."
        ),
        "technologies": ["Python", "LLM", "FastAPI", "PostgreSQL", "REST API"],
        "industry": "Медицина",
    },
    {
        "title": "Чат-бот поддержки для HoReCa сети",
        "description": (
            "Диалоговый бот на GigaChat отвечает на типовые вопросы гостей "
            "(меню, доставка, брони), эскалирует сложные кейсы менеджеру. "
            "Закрыл 70% обращений без оператора."
        ),
        "technologies": ["Python", "LLM", "FastAPI", "API integration"],
        "industry": "HoReCa",
    },
    {
        "title": "Платформа аналитики NPS по филиалам",
        "description": (
            "Сбор и агрегация NPS/отзывов по 30+ точкам, дашборд для "
            "региональных менеджеров, алерты при падении оценок. "
            "Vue-фронтенд + Go backend + Postgres."
        ),
        "technologies": ["Go", "Vue.js", "PostgreSQL", "REST API", "Python"],
        "industry": "Retail",
    },
]
for p in projects:
    s, r = req("POST", "/executors/me/projects", p, dev_token)
    show(f"project '{p['title'][:30]}'", s, r)

# Верификация: ИП, ИНН, портфолио
s, r = req("POST", "/executors/me/verification", {
    "legal_form": "self_employed",
    "inn": "500100732259",
    "portfolio_url": "https://github.com/dmitry-dev",
}, dev_token)
show("submit verification", s, r)

# Финальная проверка
s, r = req("GET", "/executors/me", token=dev_token)
me = r.get("data") or {}
print("\n=== EXECUTOR ===")
print("headline:", me.get("headline"))
print("level:", me.get("level"), "| rate:", me.get("hourly_rate"), "| availability:", me.get("availability"))
print("skills:", len(me.get("skills") or []), "| projects:", len(me.get("projects") or []))
print("verification:", me.get("verification_status"), "/", me.get("legal_verification_status"))

s, r = req("GET", "/companies/me", token=biz_token)
c = r.get("data") or {}
print("\n=== BUSINESS ===")
print("company:", c.get("name"), "| inn:", c.get("inn"), "| verification:", c.get("verification_status"))
print("business_context:", json.dumps(c.get("business_context"), ensure_ascii=False)[:300])
print("\nЛогины: business@vector.demo / developer@vector.demo, пароль: password123")
