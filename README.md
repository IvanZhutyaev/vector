# Вектор

MVP веб-платформы к хакатону. Продуктовая гипотеза — в [docs/concept.md](docs/concept.md). Frontend подключён к Go Backend: регистрация и профили, диагностика бизнеса, задачи и matching используют REST API.

Сейчас можно поднять окружение и пройти пользовательский сценарий заказчика от регистрации до публикации задачи и подбора исполнителей. Исполнитель может зарегистрировать профиль и ответить на приглашение. Backend также поддерживает пилоты и симуляцию эскроу через API.

| Часть | Каталог | Что уже работает |
| --- | --- | --- |
| Интерфейс | `frontend/` | Регистрация, диагностика, задачи, matching и ответ на приглашение |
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

## Ограничения текущего MVP

- реальная платёжная интеграция (эскроу — только симуляция с расчётом комиссии);
- юридическая верификация ИНН/портфолио — демонстрационная, модерация вручную в админке;
- отзыв refresh-токенов и rotate-сессии не реализованы (refresh живёт 7 дней).

Matching ранжирует исполнителей детерминированно: фильтр обязательных навыков → Task Fit × 0.70 + Reliability (Trust Score) × 0.30, сохраняет до трёх приглашений и показывает объяснения и покрытие данных. Назначить можно исполнителя, принявшего приглашение. Заявленные навыки, портфолио и юридический статус не считаются подтверждёнными автоматически. Реализованные маршруты и их схемы описаны в OpenAPI. Подробнее: [docs/api.md](docs/api.md) и [docs/architecture.md](docs/architecture.md).

## API-запросы frontend → backend

По умолчанию фронт ходит same-origin: `VITE_API_BASE_URL` пустой, запросы идут на `/api/v1/*` текущего origin, а vite-прокси (`vite.config.ts`) пересылает их в backend. Это работает с любого устройства в LAN (`http://<host>:5173`) и не требует CORS. Цель прокси — `VITE_API_PROXY_TARGET` (локально `http://localhost:8080`, в compose зашито `http://backend:8080`).

Запросы имеют таймаут (30с, AI-эндпоинты — 120с), один retry для GET при сетевом сбое/502-504 и single-flight обновление токена при 401. Задайте `VITE_API_BASE_URL` только для статического прод-развёртывания без прокси.

## Кто какой каталог ведёт

Иван — `backend/`, `contracts/`, `infrastructure/`. Сергей — `frontend/`. Амир — `ai/`. Общий сценарий и интеграцию сверяет вся команда, не откладывая стыковку на конец хакатона.
