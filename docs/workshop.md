# Практикум по API

[Документация](README.md) · [Архитектура](architecture.md) · [Справочник API](api.md) · [OpenAPI](../contracts/openapi.yaml) · [Исходный код примеров](examples/workshop.py)

Цель первого запуска — создать задачу от лица заказчика, сдать результат от лица исполнителя и прочитать итоговый статус из базы через API. Второй пример проверяет, откуда взялось число в ответе ИИ.

## Локальный запуск без ключей

Нужны Git, Docker Compose от 2.24.4, Python 3.12 или 3.13 и curl. Клиент использует только стандартную библиотеку. В чистой копии оставьте настройки по умолчанию, без `.env`. Используйте изолированный компьютер со свободными портами 5432, 8000 и 8080. [Compose для разработки](../infrastructure/docker-compose.yml) по умолчанию открывает порты только на `127.0.0.1`.

```bash
git clone https://github.com/IvanZhutyaev/vector.git
cd vector
docker compose -p vector-lab -f infrastructure/docker-compose.yml up -d --build postgres ai backend
curl -fsS --retry 20 --retry-delay 2 --retry-all-errors http://127.0.0.1:8080/readyz
python3 docs/examples/workshop.py pilot
python3 docs/examples/workshop.py rag
```

Ожидайте `{"status":"ok"}` от Go. Для уже запущенного локального API укажите другой порт через `--port 5173`, если сам Go слушает его. Порт Vite для этого не подходит. При сбое проверьте `docker compose -p vector-lab -f infrastructure/docker-compose.yml ps` и [готовность зависимостей](architecture.md#данные-и-готовность).

Каждый запуск создаёт случайные аккаунты и компанию. Пароли генерируются в памяти, токены не выводятся. Записи о задаче и пользователях останутся в учебной базе. Если `/health/dependencies` возвращает `503`, а AI Core отвечает на `/health`, проверьте доступ из контейнера backend. При системном HTTP-прокси имя `ai` должно входить в `NO_PROXY`, как в файле Compose.

По завершении остановите сервисы из той же директории. Команда сохраняет том базы для повторного просмотра.

```bash
docker compose -p vector-lab -f infrastructure/docker-compose.yml down
```

## Заказчик и исполнитель

Все пути ниже начинаются с `/api/v1`. Для обоих пользователей клиент выполняет `POST /auth/register` с разными `email`, `password`, `first_name`, `last_name` и `role` (`customer` и `executor`). Дальше он передаёт `Authorization: Bearer <data.tokens.access_token>` соответствующей роли и `Content-Type: application/json`. Заказчик создаёт компанию через `POST /companies`, исполнитель заполняет `POST /executors/profile`.

Ниже приведены тела запросов и сокращённые ответы. Подставляйте возвращённые UUID вместо значений в угловых скобках. В [готовом клиенте](examples/workshop.py) все подстановки выполняются автоматически.

**Заказчик** отправляет `POST /tasks` с идентификатором компании.

```json
{
  "company_id": "<company_id>",
  "title": "Сверка складских остатков",
  "description": "Сопоставить строки накладной с остатками в учётной системе.",
  "required_skills": ["Python"],
  "budget_min": 100000, "budget_max": 200000, "currency": "RUB",
  "kpi_data": [{
    "name": "Время сверки", "unit": "мин", "baseline": 8, "target": 3,
    "direction": "decrease", "measurement_method": "Среднее по 100 строкам"
  }]
}
```

Ответ `201 Created` содержит идентификатор задачи.

```json
{"success":true,"data":{"id":"<task_id>","status":"DRAFT"}}
```

После `POST /tasks/<task_id>/publish` с телом `{}` проверьте `GET /tasks/<task_id>`. В ответе `200 OK` поле `data.status` должно смениться на `PUBLISHED`.

**Исполнитель** отправляет `POST /tasks/<task_id>/apply` с телом `{}`. Ответ `201 Created` описывает отклик. Его `id` понадобится для назначения.

```json
{"success":true,"data":{"id":"<match_id>","task_id":"<task_id>","status":"ACCEPTED"}}
```

У задачи в этот момент статус `IN_REVIEW`. Статус `ACCEPTED` относится к согласию исполнителя участвовать. Дальше клиент выполняет следующие запросы.

| Роль | Запрос | Тело или проверка |
| --- | --- | --- |
| Заказчик | `POST /tasks/<task_id>/assign` | `{"match_id":"<match_id>","offer_revision":0}` для отклика без отдельного предложения |
| Заказчик | `POST /tasks/<task_id>/pilot` | `{"agreed_amount":150000,"nda_required":false}` → `201`, сохраните `data.id` пилота |
| Исполнитель | `POST /pilots/<pilot_id>/submit` | `{"results":[{"name":"Время сверки","actual_value":3}]}` → `200`, `SUBMITTED` |
| Заказчик | `GET /tasks/<task_id>/pilot` | Прочитайте `data.submitted_at` последней сдачи |
| Заказчик | `POST /pilots/<pilot_id>/decision` | `{"decision":"accept","submitted_at":"<submitted_at>"}` → `200`, `ACCEPTED` |
| Заказчик | `GET /tasks/<task_id>` | `200`, `data.status` равно `COMPLETED` |

Последняя проверка `GET /tasks/<task_id>/pilot` подтверждает приёмку и состояние симуляции эскроу. Реального движения денег нет.

```json
{"success":true,"data":{"status":"ACCEPTED","simulated_escrow":{"status":"RELEASED","simulated":true}}}
```

Если исполнитель потратил четыре минуты при цели три, `accept` вернёт `409`. Заказчик может отправить `{"decision":"revise","note":"Сократите время сверки до трёх минут"}`. После доработки повторите сдачу и перечитайте время. Пример с предложениями, NDA и контрольными точками есть в [сквозном тесте](../scripts/e2e/e2e_scenario.py).

## Поиск без генерации

Сценарий `rag` отправляет от владельца компании `POST /knowledge`. Сервер возвращает `201` и `data.id` документа.

```json
{"title":"Учебный регламент возвратов","parts":[{"location":"Страница 2","text":"Склад проверяет состояние товара в течение 48 часов."}]}
```

Для `POST /knowledge/query` клиент ограничивает поиск созданным документом.

```json
{"document_id":"<document_id>","question":"Сколько часов склад проверяет состояние товара?"}
```

Сокращённый ответ `200 OK` из чистой локальной установки содержит выдержку из документа.

```json
{
  "success": true,
  "data": {
    "search": "lexical", "provider": "extract",
    "claims": [{"text": "Склад проверяет состояние товара в течение 48 часов.", "source": 1}],
    "sources": [{"location": "Страница 2", "text": "Склад проверяет состояние товара в течение 48 часов."}]
  }
}
```

Проверяйте `sources[claim.source - 1]`. Скрипт ищет число 48 одновременно в ответе и указанном источнике, проверяет страницу и удаляет учебный документ через `DELETE /knowledge/<document_id>` даже при ошибке проверки.

## Проверка с GigaChat

Эту команду запускают **только на подготовленном [изолированном стенде](../DEPLOY.md#стенд-с-gigachat)** после `./deploy.sh stage check`. Запрос отправит учебный текст внешнему провайдеру и может расходовать оплачиваемые токены. Секрет доступен сервису ИИ, клиенту нужен только локальный сертификат `.operations/stage/ca.pem`.

```bash
python3 docs/examples/workshop.py gigachat
```

Клиент обращается к `https://localhost:59443/api/v1`, загружает тот же регламент и повторяет тот же вопрос. Критерии успеха — `search=hybrid`, `provider=gigachat` и проверяемая цитата о 48 часах на второй странице. Формулировка модели может отличаться. `extract` или `fallback` не подтверждают работу GigaChat. [Как устроен поиск и что получает провайдер](ai.md).

## Если запрос не прошёл

| Код | Что проверить |
| --- | --- |
| `400` | Названия KPI, единицы, диапазон бюджета и обязательные поля тела |
| `401` / `403` | Срок жизни токена, роль и наличие компании у владельца базы знаний |
| `404` | Правильность UUID и доступ к документу под текущим аккаунтом |
| `409` | Текущую версию, состояние задачи, последнее предложение или достижение цели |
| `429` | Лимит регистраций или запросов к ИИ. Дождитесь следующего окна |
| `503` | `/health/ready`, `/health/dependencies` и логи нужного сервиса без секретов |
