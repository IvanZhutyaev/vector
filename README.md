# Вектор

MVP-каркас веб-платформы к хакатону. Продуктовая гипотеза — в [docs/concept.md](docs/concept.md). Backend поддерживает авторизацию, компании, профили исполнителей, AI-диагностику, задачи, matching и пилот с симуляцией эскроу. Полный пользовательский интерфейс и репутация реализуются поэтапно.

Сейчас можно поднять окружение и пройти backend-сценарий от задачи и matching до пилота через API.

| Часть | Каталог | Что уже работает |
| --- | --- | --- |
| Интерфейс | `frontend/` | Стартовая страница и проверка сервисов |
| Backend | `backend/` | Auth, компании, профили исполнителей, диагностика, задачи, matching, пилоты и журнал подтверждённых кейсов |
| AI Core | `ai/` | Health и демонстрационный API диагностики |
| База | `infrastructure/` | PostgreSQL, подключение backend и автоматические миграции |
| Контракт | `contracts/openapi.yaml` | OpenAPI для health и реализованных `/api/v1` маршрутов |

## Запуск всего сразу

Нужен Docker.

```powershell
Copy-Item .env.example .env
docker compose --env-file .env -f infrastructure/docker-compose.yml up --build
```

- интерфейс: http://localhost:5173
- backend: http://localhost:8080/health
- AI Core: http://localhost:8000/health
- PostgreSQL: `localhost:5432`, база `vector`, пользователь и пароль `vector`

Остановка: `Ctrl+C`, затем `docker compose --env-file .env -f infrastructure/docker-compose.yml down`. Данные Postgres сохраняются в volume. Чтобы удалить и их: добавьте `-v`.

## Запуск по частям

Так удобнее разрабатывать: каждый правит свой каталог. Файл `.env` лежит в корне репозитория, сервисы находят его сами.

```powershell
Copy-Item .env.example .env
```

Три терминала.

```powershell
cd ai
python -m venv .venv
.\.venv\Scripts\python -m pip install -r requirements.txt
.\.venv\Scripts\python -m app.main
```

```powershell
cd backend
go run ./cmd/api
```

```powershell
cd frontend
npm install
npm run dev
```

Для auth и бизнес-API backend нужен PostgreSQL. Его можно поднять отдельно:

```powershell
docker compose --env-file .env -f infrastructure/docker-compose.yml up postgres
```

## Переменные окружения

Имена и пояснения — в `.env.example`. Локальные значения храните в `.env`. Ключи языковой модели, пароли и токены в Git не коммитятся. Провайдер модели не выбран.

Backend подключается к PostgreSQL по `DATABASE_URL` и автоматически применяет новые SQL-миграции при запуске. При запуске через Compose URL базы настроен для внутренней сети Docker.

## Что ещё не реализовано

- пользовательский интерфейс полного бизнес-сценария;
- подключение реального AI-провайдера (диагностика пока демонстрационная);
- числовой Trust Score, верификация проектов/юридического статуса и администрирование;
- реальная платёжная интеграция (эскроу этапа 6 — только симуляция).

Matching ранжирует исполнителей детерминированно, сначала фильтрует обязательные навыки, сохраняет до трёх приглашений и показывает объяснения и покрытие данных. Заявленные навыки, портфолио и юридический статус не считаются подтверждёнными автоматически. Реализованные маршруты и их схемы описаны в OpenAPI. Подробнее: [docs/api.md](docs/api.md) и [docs/architecture.md](docs/architecture.md).

## Кто какой каталог ведёт

Иван — `backend/`, `contracts/`, `infrastructure/`. Сергей — `frontend/`. Амир — `ai/`. Общий сценарий и интеграцию сверяет вся команда, не откладывая стыковку на конец хакатона.
