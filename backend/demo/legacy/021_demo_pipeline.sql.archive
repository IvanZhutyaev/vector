-- Демо-воронка для тех-чекпоинта: задачи в активных статусах,
-- чтобы показать отклик исполнителя и выбор специалиста заказчиком.
-- 1) PUBLISHED задача Demo Retail — исполнитель откликается через /tasks/{id}/apply.
-- 2) IN_REVIEW задача Demo Clinic с ACCEPTED-откликом Анны — заказчик сразу выбирает.

DO $$
DECLARE
    retail_user    uuid;
    retail_company uuid;
    med_user       uuid;
    med_company    uuid;
    anna_exec      uuid;
    t_apply        uuid;
    t_review       uuid;
BEGIN
    SELECT id INTO retail_user    FROM users WHERE email = 'retail@demo.example';
    SELECT id INTO med_user       FROM users WHERE email = 'med@demo.example';
    SELECT c.id INTO retail_company FROM companies c JOIN users u ON u.id = c.owner_id WHERE u.email = 'retail@demo.example';
    SELECT c.id INTO med_company    FROM companies c JOIN users u ON u.id = c.owner_id WHERE u.email = 'med@demo.example';
    SELECT ep.id INTO anna_exec   FROM executor_profiles ep JOIN users u ON u.id = ep.user_id WHERE u.email = 'anna@demo-ai.example';

    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, budget_min, budget_max, deadline, complexity, kpi_data, status, is_microtask)
    VALUES (retail_user, retail_company,
        'Чат-бот поддержки клиентов (Demo Retail)',
        'Telegram-бот отвечает на типовые вопросы покупателей и передаёт сложные обращения менеджеру.',
        'Клиентский сервис', 'retail',
        ARRAY['Python','LLM','API integration'], ARRAY['Python','FastAPI','LLM'], 200000, 350000,
        NOW() + INTERVAL '45 days', 'medium',
        '[{"name":"Доля автоответов","unit":"%","target":70,"baseline":10,"direction":"increase","measurement_method":"Доля обращений, закрытых ботом без оператора, по логам за 2 недели пилота."},{"name":"Время первого ответа","unit":"мин","target":2,"baseline":240,"direction":"decrease","measurement_method":"Медианное время ответа на обращение в пилотном канале."}]'::jsonb,
        'PUBLISHED', FALSE)
    RETURNING id INTO t_apply;

    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, budget_min, budget_max, deadline, complexity, kpi_data, status, is_microtask)
    VALUES (med_user, med_company,
        'ИИ-ассистент записи пациентов (Demo Clinic)',
        'Ассистент отвечает на вопросы о расписании врачей и записывает пациентов на приём.',
        'Клиентский сервис', 'healthcare',
        ARRAY['Python','FastAPI','LLM'], ARRAY['Python','FastAPI','LLM'], 250000, 400000,
        NOW() + INTERVAL '60 days', 'high',
        '[{"name":"Автозаписи в неделю","unit":"шт","target":120,"baseline":40,"direction":"increase","measurement_method":"Количество записей, созданных ассистентом, по данным расписания."},{"name":"Доля ошибок записи","unit":"%","target":2,"baseline":15,"direction":"decrease","measurement_method":"Доля записей, отменённых из-за ошибки ассистента."}]'::jsonb,
        'IN_REVIEW', FALSE)
    RETURNING id INTO t_review;

    INSERT INTO matches (task_id, executor_id, match_score, score_coverage, matching_details, status)
    VALUES (t_review, anna_exec, 88.50, 92.00,
        '{"criteria":{},"explanation":["Демонстрационный отклик: профиль, опыт и верификация соответствуют задаче."],"limitations":[],"scoring_model":"demo-seed"}'::jsonb,
        'ACCEPTED')
    ON CONFLICT DO NOTHING;
END $$;
