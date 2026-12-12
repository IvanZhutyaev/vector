-- 016_demo_seed_repeat: повторные заказы для repeat_customers у Анны.
-- Критерий repeat_customers считает заказчика «возможностью», если он прислал
-- новое приглашение ПОСЛЕ первого принятого пилота, и «повтором», если после
-- этого приглашения появился ещё один принятый пилот. Добавляем по одному
-- повторному пилоту для cafe/retail/med и приглашение между первым и вторым.

DO $$
DECLARE
    anna_exec UUID;
    cafe_user UUID; retail_user UUID; med_user UUID;
    cafe_company UUID; retail_company UUID; med_company UUID;
    t_r1 UUID; t_r2 UUID; t_r3 UUID;
    p_r1 UUID; p_r2 UUID; p_r3 UUID;
    kpi_anna JSONB := '[
        {"name":"Среднее время ответа на обращение","description":"Среднее время первого ответа","unit":"minutes","baseline":40,"target":10,"direction":"decrease","measurement_method":"Замер по журналу обращений за неделю"},
        {"name":"Доля автоматизированных ответов","description":"Процент ответов без участия оператора","unit":"percent","baseline":5,"target":70,"direction":"increase","measurement_method":"Отчёт по тегам ответов в системе"}
    ]'::jsonb;
    res_anna JSONB := '[
        {"name":"Среднее время ответа на обращение","actual_value":9,"notes":"Улучшение после доработки промптов"},
        {"name":"Доля автоматизированных ответов","actual_value":72,"notes":"Стабильно выше целевого"}
    ]'::jsonb;
BEGIN
    SELECT ep.id INTO anna_exec FROM executor_profiles ep JOIN users u ON u.id = ep.user_id WHERE u.email = 'anna@demo-ai.example';
    SELECT id INTO cafe_user   FROM users WHERE email = 'demo@cafe.example';
    SELECT id INTO retail_user FROM users WHERE email = 'retail@demo.example';
    SELECT id INTO med_user    FROM users WHERE email = 'med@demo.example';
    SELECT c.id INTO cafe_company   FROM companies c JOIN users u ON u.id = c.owner_id WHERE u.email = 'demo@cafe.example' LIMIT 1;
    SELECT id INTO retail_company FROM companies WHERE owner_id = retail_user LIMIT 1;
    SELECT id INTO med_company    FROM companies WHERE owner_id = med_user LIMIT 1;

    -- Повторные задачи (вторая итерация у каждого заказчика)
    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, budget_min, budget_max, deadline, complexity, kpi_data, status, assigned_executor_id, is_microtask)
    VALUES (cafe_user, cafe_company,
        'Вторая волна: автоответы на отзывы (Demo Cafe)', 'Расширение ассистента на ответы в мессенджерах.', 'Клиентский сервис', 'public catering',
        ARRAY['Python','LLM','API integration'], ARRAY['Python','LLM'], 80000, 140000,
        NOW() - INTERVAL '55 days', 'medium', '[]'::jsonb, 'COMPLETED', anna_exec, FALSE)
    RETURNING id INTO t_r1;

    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, budget_min, budget_max, deadline, complexity, kpi_data, status, assigned_executor_id, is_microtask)
    VALUES (retail_user, retail_company,
        'Автоответы: второй этап (Demo Retail)', 'Подключение ответов на отзывы Wildberries и Ozon.', 'Клиентский сервис', 'retail',
        ARRAY['Python','LLM','API integration'], ARRAY['Python','LLM'], 70000, 120000,
        NOW() - INTERVAL '45 days', 'medium', '[]'::jsonb, 'COMPLETED', anna_exec, FALSE)
    RETURNING id INTO t_r2;

    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, budget_min, budget_max, deadline, complexity, kpi_data, status, assigned_executor_id, is_microtask)
    VALUES (med_user, med_company,
        'Расширение ассистента: запись и FAQ (Demo Clinic)', 'Добавление сценариев записи и ответов на FAQ.', 'Клиентский сервис', 'healthcare',
        ARRAY['Python','FastAPI','LLM'], ARRAY['Python','FastAPI'], 90000, 150000,
        NOW() - INTERVAL '35 days', 'medium', '[]'::jsonb, 'COMPLETED', anna_exec, FALSE)
    RETURNING id INTO t_r3;

    -- Приглашения на повторные задачи — ПОСЛЕ первого принятого пилота каждого заказчика.
    INSERT INTO matches (task_id, executor_id, match_score, score_coverage, matching_details, status, created_at, responded_at, closed_at)
    VALUES
        (t_r1, anna_exec, 95, 97, '{"explanation":["Повторный заказ: заказчик уже подтвердил результат"],"limitations":[],"repeat_collaboration":true}'::jsonb, 'SELECTED', NOW() - INTERVAL '65 days', NOW() - INTERVAL '65 days' + INTERVAL '2 hours', NOW() - INTERVAL '65 days' + INTERVAL '2 hours'),
        (t_r2, anna_exec, 93, 94, '{"explanation":["Повторный заказ: подтверждённый опыт в ритейле"],"limitations":[],"repeat_collaboration":true}'::jsonb, 'SELECTED', NOW() - INTERVAL '58 days', NOW() - INTERVAL '58 days' + INTERVAL '3 hours', NOW() - INTERVAL '58 days' + INTERVAL '3 hours'),
        (t_r3, anna_exec, 90, 91, '{"explanation":["Повторный заказ: успешный первый пилот"],"limitations":[],"repeat_collaboration":true}'::jsonb, 'SELECTED', NOW() - INTERVAL '45 days', NOW() - INTERVAL '45 days' + INTERVAL '4 hours', NOW() - INTERVAL '45 days' + INTERVAL '4 hours');

    -- Повторные пилоты (приняты после приглашений)
    INSERT INTO pilots (task_id, customer_id, executor_id, status, kpi_snapshot, results, agreed_amount, currency, submitted_at, decided_at, first_submitted_at, deadline_exception_reason, nda_accepted, nda_required, is_microtask, mentor_id)
    VALUES (t_r1, cafe_user, anna_exec, 'ACCEPTED', kpi_anna, res_anna, 110000, 'RUB',
            NOW() - INTERVAL '60 days', NOW() - INTERVAL '58 days', NOW() - INTERVAL '60 days', 'NONE', FALSE, FALSE, FALSE, NULL)
    RETURNING id INTO p_r1;
    INSERT INTO pilots (task_id, customer_id, executor_id, status, kpi_snapshot, results, agreed_amount, currency, submitted_at, decided_at, first_submitted_at, deadline_exception_reason, nda_accepted, nda_required, is_microtask, mentor_id)
    VALUES (t_r2, retail_user, anna_exec, 'ACCEPTED', kpi_anna, res_anna, 95000, 'RUB',
            NOW() - INTERVAL '52 days', NOW() - INTERVAL '50 days', NOW() - INTERVAL '52 days', 'NONE', FALSE, FALSE, FALSE, NULL)
    RETURNING id INTO p_r2;
    INSERT INTO pilots (task_id, customer_id, executor_id, status, kpi_snapshot, results, agreed_amount, currency, submitted_at, decided_at, first_submitted_at, deadline_exception_reason, nda_accepted, nda_required, is_microtask, mentor_id)
    VALUES (t_r3, med_user, anna_exec, 'ACCEPTED', kpi_anna, res_anna, 120000, 'RUB',
            NOW() - INTERVAL '42 days', NOW() - INTERVAL '40 days', NOW() - INTERVAL '42 days', 'NONE', FALSE, FALSE, FALSE, NULL)
    RETURNING id INTO p_r3;

    INSERT INTO simulated_escrows (pilot_id, amount, currency, status)
    SELECT p.id, p.agreed_amount, p.currency, 'RELEASED'
    FROM pilots p WHERE p.id IN (p_r1, p_r2, p_r3);

    INSERT INTO trust_events (pilot_id, task_id, executor_id, customer_id, event_type, event_data, created_at)
    SELECT p.id, p.task_id, p.executor_id, p.customer_id, 'PILOT_ACCEPTED',
           jsonb_build_object('kpi_snapshot', p.kpi_snapshot, 'results', p.results, 'deadline_exception_reason', p.deadline_exception_reason),
           p.decided_at
    FROM pilots p WHERE p.id IN (p_r1, p_r2, p_r3);

    INSERT INTO pilot_events (pilot_id, actor_id, event_type, details, created_at)
    SELECT p.id, p.customer_id, 'RESULT_ACCEPTED',
           jsonb_build_object('decision', 'accept', 'note', 'Повторный заказ подтверждён (demo seed)'),
           p.decided_at
    FROM pilots p WHERE p.id IN (p_r1, p_r2, p_r3);

    -- Один KPI у первого пилота Анны частично не достигнут — kpi_achievement < 100.
    UPDATE pilots p
    SET results = '[
        {"name":"Среднее время ответа на обращение","actual_value":12,"notes":"Часть обращений ждала оператора"},
        {"name":"Доля автоматизированных ответов","actual_value":74,"notes":"Выше целевого"}
    ]'::jsonb
    FROM tasks t
    WHERE p.task_id = t.id AND t.title LIKE 'Чат-бот записи на сервис%';
    UPDATE trust_events te
    SET event_data = jsonb_set(te.event_data, '{results}', p.results)
    FROM pilots p, tasks t
    WHERE te.pilot_id = p.id AND p.task_id = t.id AND t.title LIKE 'Чат-бот записи на сервис%';
END $$;
