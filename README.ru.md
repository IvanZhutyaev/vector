![Вектор · Автоматизация бизнес-процессов](docs/media/cover-ru.png)

[![Выпуск v0.11.0](https://img.shields.io/badge/GitHub-v0.11.0-006a86)](https://github.com/IvanZhutyaev/vector/releases/tag/v0.11.0)
[![Vector CI](https://github.com/IvanZhutyaev/vector/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/IvanZhutyaev/vector/actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/Go-1.27-006a86)
![Vue](https://img.shields.io/badge/Vue-3-18765b)
![TypeScript](https://img.shields.io/badge/TypeScript-6-235db3)
![FastAPI](https://img.shields.io/badge/Python-FastAPI-087b73)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-36588d)

**[Открыть демо](https://ivanzhutyaev.github.io/vector/) · [English](README.md) · [Видео на 3 минуты](https://github.com/IvanZhutyaev/vector/releases/download/v0.11.0/Vector.mp4) · [Скачать демо](https://github.com/IvanZhutyaev/vector/releases/download/v0.11.0/Vector-offline.zip) · [API](contracts/openapi.yaml)**

[Код только для ознакомления](LICENSE) · Использовать его в других проектах можно только с отдельного письменного разрешения правообладателей.

Какой процесс автоматизировать первым? «Вектор» помогает руководителю проверить исходные данные в документах компании, рассчитать окупаемость и принять работу исполнителя по заранее согласованным критериям.

[![Карта учебной сети «Север». Из 180 часов в месяц склад может освободить 100.](docs/media/map.png)](https://ivanzhutyaev.github.io/vector/)

## Попробовать за минуту

Откройте [карту «Севера»](https://ivanzhutyaev.github.io/vector/) без регистрации. Кнопка **Гид по демо** подскажет, что изменить. Для показа без сети распакуйте [архив](https://github.com/IvanZhutyaev/vector/releases/download/v0.11.0/Vector-offline.zip) и откройте **Vector.html** в Chrome или Edge.

1. Нажмите **Склад → Схема**. В месяц кладовщик сверяет 1 200 позиций. Если сократить время сверки с восьми минут до трёх, освободится **100 часов**.
2. Нажмите **Изменить этап**, замените одну минуту на две в правом поле и нажмите **Сохранить**. Прогноз снизится до **80 часов**.
3. Выберите **Сбросить параметры → Пилот → Смоделировать пилот**. Укажите три минуты и пять ошибок на сто операций. Скорость соответствует цели, но пилот требует доработки. Замените пять ошибок на две. Теперь оба критерия выполнены.

В [финансовом примере](https://ivanzhutyaev.github.io/vector/#/demo/finance) уменьшите бюджет с 250 000 до 180 000 ₽ и нажмите **Подобрать портфель**. Кнопка **Сбросить демо** вернёт исходную карту.

Обе версии демо используют вымышленные данные и выполняют расчёты в браузере. Для поиска по своим документам, работы с языковой моделью, учётными записями и сохранёнными планами нужна полная версия.

## От документа до внедрения

| Проверка источников | Выбор портфеля |
| --- | --- |
| [![Противоречие между памяткой и регламентом](docs/media/sources.png)](docs/media/sources.png) | [![Подбор проектов и график NPV](docs/media/finance.png)](docs/media/finance.png) |
| Памятка даёт на проверку возврата 24 часа, регламент даёт 48. Поиск показывает обе цитаты. Владелец процесса уточняет, какое правило действует. | При бюджете 250 000 ₽ в портфель вошли сверка остатков и ввод счетов. Руководитель может сравнить прогноз с фактическими расходами. |
| **Модель процесса** | **Приёмка пилота** |
| [![Схема складской сверки до и после изменений](docs/media/sever-process.png)](docs/media/sever-process.png) | [![Проверка скорости и качества](docs/media/passed.png)](docs/media/passed.png) |
| На схеме можно изменить длительность каждого шага и сразу увидеть, как изменится эффект. | Контрольная выборка показывает, выполнил ли исполнитель оба условия приёмки. |

## Запуск

Для чистой копии нужен Docker Compose версии 2.24.4 или новее. Без файла `.env` сервис ИИ по умолчанию использует демонстрационные ответы. Ключ провайдера не нужен.

```bash
git clone https://github.com/IvanZhutyaev/vector.git
cd vector
docker compose -p vector-dev -f infrastructure/docker-compose.yml up --build
```

Откройте [карту](http://localhost:5173/demo) или [рабочий кабинет](http://localhost:5173). [Проверка готовности API](http://localhost:8080/readyz) учитывает PostgreSQL и AI Core. Сборка для разработки публикует порты 5173, 8080, 8000 и 5432. Используйте изолированный компьютер и учебные данные. Для остановки выполните `docker compose -p vector-dev -f infrastructure/docker-compose.yml down`.

## Где смотреть код

| Часть проекта | Реализация |
| --- | --- |
| [Vue 3, Pinia и TypeScript](frontend/src/) | [Финансовые сценарии](frontend/src/services/finance.ts), распознавание текста в браузере, карты и отчёты |
| [Go API](backend/cmd/api/main.go) | [Подбор исполнителей](backend/internal/service/matching.go), права, сессии и транзакции при приёмке пилота |
| [Python и FastAPI](ai/app/) | [Поиск по документам](ai/app/core/knowledge.py), сравнение источников и [выбор провайдера](ai/app/core/runtime.py) |
| [PostgreSQL](backend/internal/migrate/migrations/) | Версии моделей, данные компаний, финансовые планы и журнал событий |
| [GitHub Actions](.github/workflows/ci.yml) | Тесты интерфейса, Go и Python, миграции и сквозные сценарии |

Сервер поддерживает GigaChat и локальные модели Qwen для разработки. Платежи и эскроу моделируются. Все суммы в демо относятся к вымышленной компании.

[Архитектура](docs/architecture.md) · [Разработка и тесты](docs/guide.md) · [Контроль качества](docs/quality.md) · [История версий](CHANGELOG.md) · [Развёртывание](DEPLOY.md) · [Сборка демо](docs/demo.md)

[Практикум по API](docs/workshop.md) · [Данные](docs/database.md) · [ИИ и RAG](docs/ai.md) · [Работа над кодом](CONTRIBUTING.md) · [Безопасность](SECURITY.md)

## Команда

[Иван Жутяев](https://github.com/IvanZhutyaev) отвечал за backend, контракты API и инфраструктуру. Сергей занимался интерфейсом, Амир разрабатывал AI Core. Вместе участники проверили сквозной сценарий, представили и защитили проект на хакатоне.

[Вклад команды и примеры кода](docs/portfolio.md) · [Как обработать два запроса на приёмку (EN)](docs/pilot-acceptance.md) · [Материалы защиты](https://github.com/IvanZhutyaev/vector/releases/tag/v0.11.0)
