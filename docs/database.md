# Данные и транзакции PostgreSQL

[Документация](README.md) · [Архитектура](architecture.md) · [Миграции](../backend/internal/migrate/migrations/) · [Практикум](workshop.md) · [Резервирование](../DEPLOY.md#обновление-и-восстановление)

Схемы показывают основные внешние ключи. Кратность читается от родителя слева к дочерней таблице справа. Например, у задачи может быть много откликов и максимум один пилот. В SQL также есть связи с пользователями, наставниками и событиями, которые опущены на рисунках.

## Данные компании

```mermaid
erDiagram
    users ||--o{ companies : owner_id
    users ||--o{ company_members : user_id
    companies ||--o{ company_members : company_id
    companies |o--o{ diagnostics : company_id
    diagnostics ||--o{ diagnostic_messages : diagnostic_id
    companies ||--o{ financial_plans : company_id
    companies ||--o{ knowledge_documents : company_id
    knowledge_documents ||--o{ knowledge_chunks : document_id
    knowledge_documents ||--o{ process_models : document_id
```

| Где искать | Что важно при изменении |
| --- | --- |
| [Документы и фрагменты](../backend/internal/migrate/migrations/026_knowledge.sql) | `fingerprint` уникален в паре владелец + компания. Ключ фрагмента — `(document_id, seq)`. В `body` хранится текст, `terms` вычисляет PostgreSQL, `embedding` имеет тип `REAL[]` |
| [Замена документа](../backend/internal/knowledge/store.go) | Требуется текущая `version`. В одной транзакции растёт версия, очищается аудит, удаляются модели процесса и заменяются фрагменты. Прежний текст в таблице не сохраняется |
| [Модели процесса](../backend/internal/migrate/migrations/031_process_models.sql) | `document_version` указывает исходную версию. `revision` нумерует сохранения модели для документа |
| [Память копилота](../backend/internal/migrate/migrations/029_copilot_memory.sql) | На пару владельца и компании приходится одна запись темы. Удаление связанного документа или диагностики каскадно удаляет её |
| [Финансовые планы](../backend/internal/migrate/migrations/033_financial_plans.sql) | Утверждённая база `baseline` независима от документа. `revision` позволяет проверять актуальность изменений факта `actuals` |
| [Команда](../backend/internal/migrate/migrations/035_operations.sql) | Права `projects` и `finance` не предоставляют автоматический доступ к базе знаний владельца |

Удаление документа каскадно удаляет его фрагменты и сохранённые модели. Самостоятельные планы, задачи, ранее выгруженные отчёты и резервные копии требуют отдельного учёта. Подробнее о [передаче данных в ИИ](ai.md).

### Индексы и история диагностик

[Миграция 036](../backend/internal/migrate/migrations/036_search_and_diagnostics.sql) добавляет три индекса.

- `diagnostics_user_recent` заменяет индекс по `user_id`. Сортировка по дате и идентификатору стабилизирует границы страниц при одинаковых датах.
- `diagnostics_latest_facts` хранит ключи завершённых диагностик с меткой процесса. [Дашборд](../backend/internal/repository/management.sql) переходит по индексу от одной метки к следующей. При одинаковом времени замера выигрывает меньший UUID. В помесячную статистику входят текущий и 11 предыдущих месяцев UTC. Текущие обязательства учитываются независимо от даты создания задачи.
- `knowledge_chunks_terms` использует GIN для фильтрации по полнотекстовому запросу. Ограничения по владельцу, компании и выбранным документам применяются до отсечения по релевантности.

Мигратор выполняет DDL в транзакции. Создание индексов на заполненных таблицах может блокировать запись до фиксации. Перед обновлением большой базы оцените длительность на копии и выделите окно обслуживания. Пересчитывать эмбеддинги не требуется.

## Задача и пилот

```mermaid
erDiagram
    users ||--o{ executor_profiles : user_id
    companies ||--o{ tasks : company_id
    tasks ||--o{ matches : task_id
    executor_profiles ||--o{ matches : executor_id
    matches ||--o{ match_messages : match_id
    tasks ||--o| pilots : task_id
    executor_profiles ||--o{ pilots : executor_id
    pilots ||--o| simulated_escrows : pilot_id
    pilots ||--o{ pilot_events : pilot_id
    pilots ||--o| trust_events : pilot_id
```

`tasks.customer_id` указывает на пользователя, а `assigned_executor_id` — на профиль. Подставлять `users.id` вместо `executor_profiles.id` нельзя. Для пары задача + исполнитель допускается одна строка `matches`. Выбор сохраняет ссылку на профиль в задаче.

[Запуск пилота](../backend/internal/repository/pilot.go) в одной транзакции создаёт пилот, снимок KPI и единственную запись симуляции эскроу. При приёмке изменения задачи, пилота, эскроу и запись `trust_events` фиксируются вместе. Уникальность `pilot_id` в журнале защищает от двойного учёта.

После [практикума](workshop.md) выполните запрос в `psql` на учебной базе. Замените UUID на значение из `GET /tasks/...`. Для принятого пилота ожидаются `COMPLETED`, `ACCEPTED`, `RELEASED` и один факт приёмки.

```sql
SELECT t.status AS task, p.status AS pilot, e.status AS escrow,
       (SELECT count(*) FROM trust_events x WHERE x.pilot_id = p.id) AS accepted
FROM tasks t
JOIN pilots p ON p.task_id = t.id
JOIN simulated_escrows e ON e.pilot_id = p.id
WHERE t.id = '<task_id>'::uuid;
```

## Изменение схемы

1. Добавьте следующий пронумерованный SQL-файл в [каталог миграций](../backend/internal/migrate/migrations/). Сохраните уже применённые файлы. [Мигратор](../backend/internal/migrate/migrate.go) встраивает SQL в бинарник, читает файлы по имени и записывает применённые версии в `schema_migrations`.
2. Пересоберите Go. В разработке API сам применяет миграции. В релизе их применяет отдельная команда с повышенными правами, а API проверяет роль `vector_app` и историю схемы. База с историей демонстрационных данных для релиза не подходит.
3. Проверьте чистую установку, повторный запуск и необходимые права роли. [Сценарий CI](../scripts/ci/verify-release-db.sh) меняет тестовую базу и проверяет отказ на демоистории. Запускайте его только на временном PostgreSQL. Для эксплуатационной базы используйте [инструкции релиза](../DEPLOY.md).
