# API

Публичный контракт: [`contracts/openapi.yaml`](../contracts/openapi.yaml). Его обслуживает Go Backend. Формат — JSON по HTTP.

## Реализованные маршруты

| Метод | Путь | Кто отвечает | Назначение |
| --- | --- | --- | --- |
| GET | `/health` | Go Backend | Сервис запущен |
| GET | `/health/dependencies` | Go Backend | Backend достучался до AI Core |
| GET | `/health/ready` | Go Backend | PostgreSQL доступен |
| GET | `/health` | Python AI Core, порт 8000 | Внутренняя проверка AI Core |
| POST | `/api/v1/auth/register`, `/login`, `/refresh`, `/logout` | Go Backend | Авторизация |
| GET | `/api/v1/auth/me` | Go Backend | Текущий пользователь |
| POST/GET/PATCH | `/api/v1/companies` | Go Backend | Создание, просмотр и изменение компаний |
| POST/GET/PATCH | `/api/v1/executors` | Go Backend | Создание, просмотр и изменение профилей |
| POST/GET/PATCH | `/api/v1/diagnostics` | Go Backend | Диалог, сохранение истории, результат и черновик ТЗ |
| POST/GET/PATCH | `/api/v1/tasks` | Go Backend | Создание, просмотр, редактирование черновика, публикация и отмена |

Для задач список показывает опубликованные задачи и все задачи текущего заказчика; остальные статусы чужих задач скрыты. Изменять можно только свои задачи в статусе `DRAFT`. Публикация требует описания и хотя бы одного обязательного навыка; заданный бюджет проверяется на неотрицательность и допустимый диапазон, заданный срок — на то, что он в будущем.

Списки принимают `limit` и `offset`; ответ списка задач также включает общее число найденных записей в `data.pagination.total`. Задачи дополнительно поддерживают фильтры `status`, `industry` и `category`. Ошибочные переходы статусов возвращают `409`.

`GET /health/dependencies` возвращает `200`, если AI Core ответил `status: ok`. Если компонент недоступен или ответ некорректен, backend возвращает `503`. AI-диагностика сейчас использует явно помеченный демонстрационный режим, без внешнего LLM-провайдера.

Ещё не реализованы маршруты матчинга, откликов, пилотов, KPI, репутации и административного управления. Контракт этапа 4 — `POST/GET /api/v1/tasks`, `GET/PATCH /api/v1/tasks/{id}`, `POST /api/v1/tasks/{id}/publish` и `POST /api/v1/tasks/{id}/cancel`.
