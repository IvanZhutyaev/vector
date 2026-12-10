# Вектор

Стартовый каркас веб-платформы к хакатону. Продуктовая гипотеза — в [docs/concept.md](docs/concept.md). Бизнес-сценарий, анализ процессов и экономические расчёты сознательно не реализованы: их состав определит полный кейс.

Сейчас можно поднять общее окружение и убедиться, что три части видят друг друга.

| Часть | Каталог | Что уже работает |
| --- | --- | --- |
| Интерфейс | `frontend/` | Стартовая страница и проверка сервисов |
| Backend | `backend/` | `GET /health`, тестовый вызов AI Core |
| AI Core | `ai/` | `GET /health` |
| База | `infrastructure/` | PostgreSQL через Docker Compose, без таблиц и без подключения из кода |
| Контракт | `contracts/openapi.yaml` | Только проверочные endpoint |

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

PostgreSQL для этого режима не обязателен. Если он нужен отдельно:

```powershell
docker compose --env-file .env -f infrastructure/docker-compose.yml up postgres
```

## Переменные окружения

Имена и пояснения — в `.env.example`. Локальные значения храните в `.env`. Ключи языковой модели, пароли и токены в Git не коммитятся. Провайдер модели не выбран.

`DATABASE_URL` backend читает и пишет в лог, подключена ли строка. Соединения с базой нет: схема появится вместе с данными, которые реально нужно хранить.

## Что не входит в каркас

- сценарии «есть проблема» и «найти точки улучшения»;
- вызов языковой модели, промпты и разбор бизнес-описания;
- рекомендации, статусы и план внедрения;
- финансовые формулы;
- пользователи, роли и история анализов.

Кандидаты маршрутов вроде `POST /api/v1/analysis` в OpenAPI не записаны. Контракт дополняется после кейса, вместе с внутренним API между Go и Python. Подробнее: [docs/api.md](docs/api.md) и [docs/architecture.md](docs/architecture.md).

## Кто какой каталог ведёт

Иван — `backend/`, `contracts/`, `infrastructure/`. Сергей — `frontend/`. Амир — `ai/`. Общий сценарий и интеграцию сверяет вся команда, не откладывая стыковку на конец хакатона.
