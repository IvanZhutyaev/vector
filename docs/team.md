# Команда и вклад участников

[Документация](README.md) · [Демо](https://ivanzhutyaev.github.io/vector/) · [Архитектура](architecture.md) · [Код приёмки](../backend/internal/repository/pilot_decision.go) · [Выпуск v0.11.0](https://github.com/IvanZhutyaev/vector/releases/tag/v0.11.0)

## Как работала команда

[Иван Жутяев](https://github.com/IvanZhutyaev) отвечал за Go API, контракты и инфраструктуру. Сергей разрабатывал интерфейс, Амир — AI Core. Вместе они проверили сценарий от диагностики до приёмки пилота и защитили проект на хакатоне.

В истории проекта можно отдельно проследить [первую версию интерфейса](https://github.com/IvanZhutyaev/vector/commit/1937e5b6e855724e9368f8bd2e6c87931a6b098bed5b87975d84d1a48971a86c), [диагностический диалог](https://github.com/IvanZhutyaev/vector/commit/e9f72ccb31493d6ee76b090a5200342a30d4853757302a6989e91c2f9aeb5469) и [расчёт стоимости по плану работ](https://github.com/IvanZhutyaev/vector/commit/99d2d427a276ea82b273f669c2becba6d810a69baa76bd35bc511371e397d7b5). В [сквозном сценарии](../scripts/e2e/e2e_scenario.py) заказчик публикует задачу, исполнитель сдаёт работу, а заказчик проверяет результат и оставляет отзыв.

## Вклад Ивана в серверную часть и инфраструктуру

| Задача | Решение | Как проверить |
| --- | --- | --- |
| Запустить сервисы и подготовить базу | Описал окружение в Docker Compose, подключил пул PostgreSQL и добавил миграции | [Состав сервисов](https://github.com/IvanZhutyaev/vector/commit/10b6a844b8b5d1260197e3caf2b19ba9601d9af3d5bde9f21aa7683ffdb07f89) · [Миграции и подключение](https://github.com/IvanZhutyaev/vector/commit/691c0caac496f7f318f6fcc1c0eddaa2324b5c90cb4f194053a489ddcd908584) |
| Согласовать API с клиентом | Реализовал операции с задачами и пилотами на Go. Изменения маршрутов сопровождал схемами запросов и ответов в OpenAPI | [Задачи](https://github.com/IvanZhutyaev/vector/commit/59a9de19cc9c42ac34a8ae739190f6b6b7a369d0865342604e572c092a9e6ee9) · [Пилоты](https://github.com/IvanZhutyaev/vector/commit/ecdd9fcb0c92d31cb06c63563c30ec5d185f07b25fd10e6dfd17e29bb3a3fa76) · [Контракт](../contracts/openapi.yaml) |
| Связать диагностику с AI Core | Согласовал внутренние запросы Go к Python для диалога и итогового отчёта, разделил таймауты проверки доступности и генерации | [Интеграция](https://github.com/IvanZhutyaev/vector/commit/43edd01ca096598f2cddf39c613f80be8ea1d2965716acb6fe884802ac88b0cd) · [Клиент Go](../backend/internal/aiclient/client.go) |
| Сохранить результат приёмки один раз | Объединил проверку состояния, расчёт комиссии и запись событий в транзакции PostgreSQL. Проверил результат двух одновременных запросов | [Расчёт](https://github.com/IvanZhutyaev/vector/commit/ae1306dd7db69b4f64e3e928311ba10b906fb96c2444d9ded465fedc3d1380b1) · [Интеграционный тест](../backend/internal/repository/pilot_transaction_test.go) |

## Два запроса на приёмку

Заказчик открыл две вкладки и принял один результат в обеих. Обе вкладки показывают старый статус. На сервере первый запрос блокирует строку задачи с помощью `SELECT … FOR UPDATE`. Второй ждёт. После фиксации первой транзакции он видит завершённую задачу и получает `409 INVALID_PILOT_STATE`.

Если резерва для расчёта нет, транзакция откатывает уже записанную приёмку вместе с записью аудита. В тесте после добавления резерва на 1 000 ₽ запускаются два запроса. В базе остаются одна приёмка, одна комиссия 120 ₽ и одна выплата 880 ₽. Все расчёты выполняются внутри базы, без перевода денег. [Разбор по шагам и границы гарантии на английском](pilot-acceptance.md)
