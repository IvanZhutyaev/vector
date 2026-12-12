-- 015_demo_seed: демо-исполнители с подтверждённой историей для Vector Trust Score.
-- Данные демонстрационные: пользователи имеют status='demo' и не могут войти
-- (password_hash IS NULL). История пилотов, KPI и приглашений подставлена
-- напрямую, чтобы Trust Score и Matching было что показывать на защите.

DO $$
DECLARE
    anna_user   UUID; anna_exec  UUID;
    boris_user  UUID; boris_exec UUID;
    vera_user   UUID; vera_exec  UUID;
    cafe_user   UUID;
    retail_user UUID; med_user   UUID; auto_user UUID;
    cafe_company UUID; retail_company UUID; med_company UUID; auto_company UUID;
    t_p1 UUID; t_p2 UUID; t_p3 UUID; t_p4 UUID;
    t_b1 UUID; t_b2 UUID; t_v1 UUID;
    t_xcafe UUID; t_xretail UUID; t_xmed UUID; t_xauto UUID;
    p_anna1 UUID; p_anna2 UUID; p_anna3 UUID; p_anna4 UUID;
    p_boris1 UUID; p_boris2 UUID; p_vera1 UUID;
    kpi_anna JSONB := '[
        {"name":"Среднее время ответа на обращение","description":"Среднее время первого ответа","unit":"minutes","baseline":45,"target":10,"direction":"decrease","measurement_method":"Замер по журналу обращений за неделю"},
        {"name":"Доля автоматизированных ответов","description":"Процент ответов без участия оператора","unit":"percent","baseline":0,"target":70,"direction":"increase","measurement_method":"Отчёт по тегам ответов в системе"}
    ]'::jsonb;
    res_anna JSONB := '[
        {"name":"Среднее время ответа на обращение","actual_value":8,"notes":"Бот отвечает мгновенно, оператор — в сложных случаях"},
        {"name":"Доля автоматизированных ответов","actual_value":74,"notes":"Остальные эскалированы оператору"}
    ]'::jsonb;
    kpi_boris JSONB := '[
        {"name":"Время обработки заявки, часов","description":"От заявки до готового отчёта","unit":"hours","baseline":6,"target":1,"direction":"decrease","measurement_method":"Тайминг по задачам в трекере"}
    ]'::jsonb;
    res_boris JSONB := '[{"name":"Время обработки заявки, часов","actual_value":0.8,"notes":"API закрывает 90% кейсов автоматически"}]'::jsonb;
    kpi_vera JSONB := '[
        {"name":"Время сбора прайсов, часов в день","description":"Ручной сбор прайсов трёх поставщиков","unit":"hours","baseline":3,"target":0.5,"direction":"decrease","measurement_method":"Замер времени сотрудника закупок"}
    ]'::jsonb;
    res_vera JSONB := '[{"name":"Время сбора прайсов, часов в день","actual_value":0.4,"notes":"Сбор полностью автоматизирован"}]'::jsonb;
BEGIN
    -- ===================== Пользователи =====================
    INSERT INTO users (email, password_hash, first_name, last_name, role, status) VALUES
        ('anna@demo-ai.example',  NULL, 'Анна',  'Соколова', 'executor', 'demo'),
        ('boris@demo-ai.example', NULL, 'Борис', 'Орлов',    'executor', 'demo'),
        ('vera@demo-ai.example',  NULL, 'Вера',  'Лебедева', 'executor', 'demo'),
        ('retail@demo.example',   NULL, 'Ольга', 'Смирнова', 'customer', 'demo'),
        ('med@demo.example',      NULL, 'Игорь', 'Волков',   'customer', 'demo'),
        ('auto@demo.example',     NULL, 'Марина','Козлова',  'customer', 'demo')
    ON CONFLICT (email) DO NOTHING;

    SELECT id INTO anna_user   FROM users WHERE email = 'anna@demo-ai.example';
    SELECT id INTO boris_user  FROM users WHERE email = 'boris@demo-ai.example';
    SELECT id INTO vera_user   FROM users WHERE email = 'vera@demo-ai.example';
    SELECT id INTO cafe_user   FROM users WHERE email = 'demo@cafe.example';
    SELECT id INTO retail_user FROM users WHERE email = 'retail@demo.example';
    SELECT id INTO med_user    FROM users WHERE email = 'med@demo.example';
    SELECT id INTO auto_user   FROM users WHERE email = 'auto@demo.example';

    -- ===================== Компании заказчиков =====================
    INSERT INTO companies (owner_id, name, industry, description, employee_count)
    SELECT retail_user, 'Demo Retail', 'retail', 'Demo retail chain for hackathon presentation', 40
    WHERE NOT EXISTS (SELECT 1 FROM companies WHERE owner_id = retail_user);
    INSERT INTO companies (owner_id, name, industry, description, employee_count)
    SELECT med_user, 'Demo Clinic', 'healthcare', 'Demo clinic network for hackathon presentation', 60
    WHERE NOT EXISTS (SELECT 1 FROM companies WHERE owner_id = med_user);
    INSERT INTO companies (owner_id, name, industry, description, employee_count)
    SELECT auto_user, 'Demo Auto', 'automotive', 'Demo auto service chain for hackathon presentation', 30
    WHERE NOT EXISTS (SELECT 1 FROM companies WHERE owner_id = auto_user);

    SELECT c.id INTO cafe_company FROM companies c JOIN users u ON u.id = c.owner_id WHERE u.email = 'demo@cafe.example' LIMIT 1;
    SELECT id INTO retail_company FROM companies WHERE owner_id = retail_user LIMIT 1;
    SELECT id INTO med_company    FROM companies WHERE owner_id = med_user LIMIT 1;
    SELECT id INTO auto_company   FROM companies WHERE owner_id = auto_user LIMIT 1;

    -- ===================== Профили исполнителей =====================
    INSERT INTO executor_profiles
        (user_id, headline, description, experience_years, specialization, hourly_rate, availability, legal_form, legal_verification_status, verification_status, level)
    VALUES
        (anna_user,  'AI-архитектор: автоматизация клиентского сервиса', 'Проектирую LLM-решения для обработки обращений, отзывов и документооборота. 8 лет в enterprise-интеграциях.', 8, 'AI / LLM', 4500, 'available', 'individual_entrepreneur', 'verified', 'verified', 'specialist'),
        (boris_user, 'Backend-инженер: Go, API и данные', 'Строю надёжные backend-сервисы и интеграции для ритейла и логистики. 6 лет коммерческой разработки.', 6, 'Backend', 3800, 'available', 'self_employed', 'verified', 'verified', 'specialist'),
        (vera_user,  'Junior-разработчик: Python и интеграции', 'Начинающий специалист под руководством ментора. Небольшие API, боты и прототипы.', 1, 'Full-stack', 1500, 'available', 'self_employed', 'unverified', 'pending', 'junior')
    ON CONFLICT DO NOTHING;

    SELECT id INTO anna_exec  FROM executor_profiles WHERE user_id = anna_user;
    SELECT id INTO boris_exec FROM executor_profiles WHERE user_id = boris_user;
    SELECT id INTO vera_exec  FROM executor_profiles WHERE user_id = vera_user;

    UPDATE executor_profiles SET mentor_id = anna_exec WHERE id = vera_exec AND mentor_id IS NULL;

    -- ===================== Навыки =====================
    INSERT INTO executor_skills (executor_id, skill_id, proficiency_level, verified)
    SELECT anna_user, s.id, 5, TRUE FROM skills s WHERE s.name IN ('Python','FastAPI','LLM','REST API','API integration','PostgreSQL')
    ON CONFLICT DO NOTHING;
    INSERT INTO executor_skills (executor_id, skill_id, proficiency_level, verified)
    SELECT boris_user, s.id, 5, TRUE FROM skills s WHERE s.name IN ('Go','PostgreSQL','REST API','API integration')
    ON CONFLICT DO NOTHING;
    INSERT INTO executor_skills (executor_id, skill_id, proficiency_level, verified)
    SELECT vera_user, s.id, 3, FALSE FROM skills s WHERE s.name IN ('Python','Vue.js','API integration')
    ON CONFLICT DO NOTHING;

    -- ===================== Портфолио =====================
    INSERT INTO projects (executor_id, title, description, technologies, industry, project_status, verification_status)
    SELECT anna_user, 'AI-ассистент для сети кофеен', 'Диалоговый ассистент отвечает на отзывы и сообщения клиентов трёх заведений.', ARRAY['Python','FastAPI','LLM'], 'public catering', 'completed', 'verified'
    WHERE NOT EXISTS (SELECT 1 FROM projects WHERE executor_id = anna_user AND title LIKE 'AI-ассистент%');
    INSERT INTO projects (executor_id, title, description, technologies, industry, project_status, verification_status)
    SELECT anna_user, 'Автообработка отзывов маркетплейса', 'Классификация и черновики ответов на отзывы, эскалация сложных случаев оператору.', ARRAY['Python','LLM','REST API'], 'retail', 'completed', 'verified'
    WHERE NOT EXISTS (SELECT 1 FROM projects WHERE executor_id = anna_user AND title LIKE 'Автообработка%');
    INSERT INTO projects (executor_id, title, description, technologies, industry, project_status, verification_status)
    SELECT boris_user, 'Платёжный шлюз для логистики', 'API приёма и сверки платежей для транспортной компании.', ARRAY['Go','PostgreSQL'], 'logistics', 'completed', 'verified'
    WHERE NOT EXISTS (SELECT 1 FROM projects WHERE executor_id = boris_user AND title LIKE 'Платёжный%');
    INSERT INTO projects (executor_id, title, description, technologies, industry, project_status, verification_status)
    SELECT boris_user, 'API аналитики для ритейла', 'Единый слой агрегации продаж и остатков для сети магазинов.', ARRAY['Go','REST API'], 'retail', 'completed', 'verified'
    WHERE NOT EXISTS (SELECT 1 FROM projects WHERE executor_id = boris_user AND title LIKE 'API аналитики%');
    INSERT INTO projects (executor_id, title, description, technologies, industry, project_status, verification_status)
    SELECT vera_user, 'Парсер прайсов поставщика', 'Ежедневный сбор и нормализация прайсов в единую таблицу.', ARRAY['Python','API integration'], 'retail', 'completed', 'unverified'
    WHERE NOT EXISTS (SELECT 1 FROM projects WHERE executor_id = vera_user);

    -- ===================== Задачи пилотов Анны =====================
    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, budget_min, budget_max, deadline, complexity, kpi_data, status, assigned_executor_id, is_microtask)
    VALUES (cafe_user, cafe_company,
        'Автоматизация ответов на отзывы (Demo Cafe)', 'LLM-ассистент обрабатывает отзывы и сообщения клиентов.', 'Клиентский сервис', 'public catering',
        ARRAY['Python','LLM','REST API'], ARRAY['Python','FastAPI','LLM'], 150000, 250000,
        NOW() - INTERVAL '68 days', 'medium', '[]'::jsonb, 'COMPLETED', anna_exec, FALSE)
    RETURNING id INTO t_p1;

    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, budget_min, budget_max, deadline, complexity, kpi_data, status, assigned_executor_id, is_microtask)
    VALUES (retail_user, retail_company,
        'Автоответы на отзывы покупателей (Demo Retail)', 'Классификация и черновики ответов на отзывы маркетплейсов.', 'Клиентский сервис', 'retail',
        ARRAY['Python','LLM','API integration'], ARRAY['Python','LLM'], 120000, 200000,
        NOW() - INTERVAL '53 days', 'medium', '[]'::jsonb, 'COMPLETED', anna_exec, FALSE)
    RETURNING id INTO t_p2;

    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, budget_min, budget_max, deadline, complexity, kpi_data, status, assigned_executor_id, is_microtask)
    VALUES (med_user, med_company,
        'Обработка обращений пациентов (Demo Clinic)', 'Ассистент отвечает на типовые вопросы и записывает на приём.', 'Клиентский сервис', 'healthcare',
        ARRAY['Python','FastAPI','LLM'], ARRAY['Python','FastAPI'], 200000, 350000,
        NOW() - INTERVAL '38 days', 'high', '[]'::jsonb, 'COMPLETED', anna_exec, FALSE)
    RETURNING id INTO t_p3;

    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, budget_min, budget_max, deadline, complexity, kpi_data, status, assigned_executor_id, is_microtask)
    VALUES (auto_user, auto_company,
        'Чат-бот записи на сервис (Demo Auto)', 'Бот отвечает на вопросы о ценах и свободных окнах.', 'Клиентский сервис', 'automotive',
        ARRAY['Python','LLM','REST API'], ARRAY['Python','LLM'], 100000, 180000,
        NOW() - INTERVAL '23 days', 'low', '[]'::jsonb, 'COMPLETED', anna_exec, FALSE)
    RETURNING id INTO t_p4;

    -- ===================== Задачи пилотов Бориса =====================
    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, budget_min, budget_max, deadline, complexity, kpi_data, status, assigned_executor_id, is_microtask)
    VALUES (cafe_user, cafe_company,
        'API сверки заказов поставщиков (Demo Cafe)', 'Интеграция учёта заказов с таблицами поставщиков.', 'Операции', 'public catering',
        ARRAY['Go','REST API','API integration'], ARRAY['Go','PostgreSQL'], 90000, 160000,
        NOW() - INTERVAL '50 days', 'medium', '[]'::jsonb, 'COMPLETED', boris_exec, FALSE)
    RETURNING id INTO t_b1;

    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, budget_min, budget_max, deadline, complexity, kpi_data, status, assigned_executor_id, is_microtask)
    VALUES (retail_user, retail_company,
        'Витрина остатков по магазинам (Demo Retail)', 'Единый API остатков для сайта и мобильного приложения.', 'Продажи', 'retail',
        ARRAY['Go','PostgreSQL'], ARRAY['Go'], 80000, 150000,
        NOW() - INTERVAL '18 days', 'medium', '[]'::jsonb, 'COMPLETED', boris_exec, FALSE)
    RETURNING id INTO t_b2;

    -- ===================== Микрозадача Веры =====================
    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, budget_min, budget_max, deadline, complexity, kpi_data, status, assigned_executor_id, is_microtask)
    VALUES (cafe_user, cafe_company,
        'Парсер акций конкурентов (Demo Cafe)', 'Еженедельный сбор акций соседних кофеен в таблицу.', 'Операции', 'public catering',
        ARRAY['Python','API integration'], ARRAY['Python'], 15000, 30000,
        NOW() - INTERVAL '10 days', 'low', '[]'::jsonb, 'COMPLETED', vera_exec, TRUE)
    RETURNING id INTO t_v1;

    -- ===================== Отменённые задачи для истории приглашений =====================
    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, status, is_microtask)
    VALUES (cafe_user, cafe_company, 'Отменённый запрос: выгрузка отчётов (Demo Cafe)', 'Историческая задача.', 'Операции', 'public catering', ARRAY['Python'], ARRAY['Python'], 'CANCELLED', FALSE)
    RETURNING id INTO t_xcafe;
    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, status, is_microtask)
    VALUES (retail_user, retail_company, 'Отменённый запрос: интеграция 1С (Demo Retail)', 'Историческая задача.', 'Операции', 'retail', ARRAY['Go','API integration'], ARRAY['Go'], 'CANCELLED', FALSE)
    RETURNING id INTO t_xretail;
    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, status, is_microtask)
    VALUES (med_user, med_company, 'Отменённый запрос: портал пациентов (Demo Clinic)', 'Историческая задача.', 'Операции', 'healthcare', ARRAY['Python','FastAPI'], ARRAY['Python'], 'CANCELLED', FALSE)
    RETURNING id INTO t_xmed;
    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, status, is_microtask)
    VALUES (auto_user, auto_company, 'Отменённый запрос: онлайн-запись (Demo Auto)', 'Историческая задача.', 'Клиентский сервис', 'automotive', ARRAY['Python','LLM'], ARRAY['Python'], 'CANCELLED', FALSE)
    RETURNING id INTO t_xauto;

    -- ===================== Пилоты Анны =====================
    INSERT INTO pilots (task_id, customer_id, executor_id, status, kpi_snapshot, results, agreed_amount, currency, submitted_at, decided_at, first_submitted_at, deadline_exception_reason, nda_accepted, nda_required, is_microtask, mentor_id)
    VALUES (t_p1, cafe_user, anna_exec, 'ACCEPTED', kpi_anna, res_anna, 200000, 'RUB',
            NOW() - INTERVAL '77 days', NOW() - INTERVAL '75 days', NOW() - INTERVAL '77 days', 'NONE', FALSE, FALSE, FALSE, NULL)
    RETURNING id INTO p_anna1;
    INSERT INTO pilots (task_id, customer_id, executor_id, status, kpi_snapshot, results, agreed_amount, currency, submitted_at, decided_at, first_submitted_at, deadline_exception_reason, nda_accepted, nda_required, is_microtask, mentor_id)
    VALUES (t_p2, retail_user, anna_exec, 'ACCEPTED', kpi_anna, res_anna, 160000, 'RUB',
            NOW() - INTERVAL '66 days', NOW() - INTERVAL '65 days', NOW() - INTERVAL '66 days', 'NONE', FALSE, FALSE, FALSE, NULL)
    RETURNING id INTO p_anna2;
    INSERT INTO pilots (task_id, customer_id, executor_id, status, kpi_snapshot, results, agreed_amount, currency, submitted_at, decided_at, first_submitted_at, deadline_exception_reason, nda_accepted, nda_required, is_microtask, mentor_id)
    VALUES (t_p3, med_user, anna_exec, 'ACCEPTED', kpi_anna, res_anna, 275000, 'RUB',
            NOW() - INTERVAL '51 days', NOW() - INTERVAL '50 days', NOW() - INTERVAL '51 days', 'NONE', FALSE, FALSE, FALSE, NULL)
    RETURNING id INTO p_anna3;
    INSERT INTO pilots (task_id, customer_id, executor_id, status, kpi_snapshot, results, agreed_amount, currency, submitted_at, decided_at, first_submitted_at, deadline_exception_reason, nda_accepted, nda_required, is_microtask, mentor_id)
    VALUES (t_p4, auto_user, anna_exec, 'ACCEPTED', kpi_anna, res_anna, 140000, 'RUB',
            NOW() - INTERVAL '36 days', NOW() - INTERVAL '35 days', NOW() - INTERVAL '36 days', 'NONE', FALSE, FALSE, FALSE, NULL)
    RETURNING id INTO p_anna4;

    -- ===================== Пилоты Бориса =====================
    INSERT INTO pilots (task_id, customer_id, executor_id, status, kpi_snapshot, results, agreed_amount, currency, submitted_at, decided_at, first_submitted_at, deadline_exception_reason, nda_accepted, nda_required, is_microtask, mentor_id)
    VALUES (t_b1, cafe_user, boris_exec, 'ACCEPTED', kpi_boris, res_boris, 125000, 'RUB',
            NOW() - INTERVAL '64 days', NOW() - INTERVAL '60 days', NOW() - INTERVAL '64 days', 'NONE', FALSE, FALSE, FALSE, NULL)
    RETURNING id INTO p_boris1;
    INSERT INTO pilots (task_id, customer_id, executor_id, status, kpi_snapshot, results, agreed_amount, currency, submitted_at, decided_at, first_submitted_at, deadline_exception_reason, nda_accepted, nda_required, is_microtask, mentor_id)
    VALUES (t_b2, retail_user, boris_exec, 'ACCEPTED', kpi_boris, res_boris, 115000, 'RUB',
            NOW() - INTERVAL '34 days', NOW() - INTERVAL '30 days', NOW() - INTERVAL '34 days', 'NONE', FALSE, FALSE, FALSE, NULL)
    RETURNING id INTO p_boris2;

    -- ===================== Микропилот Веры =====================
    INSERT INTO pilots (task_id, customer_id, executor_id, status, kpi_snapshot, results, agreed_amount, currency, submitted_at, decided_at, first_submitted_at, deadline_exception_reason, nda_accepted, nda_required, is_microtask, mentor_id)
    VALUES (t_v1, cafe_user, vera_exec, 'ACCEPTED', kpi_vera, res_vera, 22000, 'RUB',
            NOW() - INTERVAL '22 days', NOW() - INTERVAL '20 days', NOW() - INTERVAL '22 days', 'NONE', FALSE, FALSE, TRUE, anna_exec)
    RETURNING id INTO p_vera1;

    -- ===================== Симулированные эскроу (RELEASED) =====================
    INSERT INTO simulated_escrows (pilot_id, amount, currency, status)
    SELECT p.id, p.agreed_amount, p.currency, 'RELEASED'
    FROM pilots p WHERE p.id IN (p_anna1, p_anna2, p_anna3, p_anna4, p_boris1, p_boris2, p_vera1);

    -- ===================== События доверия =====================
    INSERT INTO trust_events (pilot_id, task_id, executor_id, customer_id, event_type, event_data, created_at)
    SELECT p.id, p.task_id, p.executor_id, p.customer_id, 'PILOT_ACCEPTED',
           jsonb_build_object('kpi_snapshot', p.kpi_snapshot, 'results', p.results, 'deadline_exception_reason', p.deadline_exception_reason),
           p.decided_at
    FROM pilots p WHERE p.id IN (p_anna1, p_anna2, p_anna3, p_anna4, p_boris1, p_boris2, p_vera1);

    -- ===================== Приглашения (matches) =====================
    -- Победившие match на задачах пилотов: SELECTED, ответ в течение 3 часов.
    INSERT INTO matches (task_id, executor_id, match_score, score_coverage, matching_details, status, created_at, responded_at, closed_at)
    VALUES
        (t_p1, anna_exec,  94, 96, '{"explanation":["Полное совпадение по навыкам и подтверждённым пилотам"],"limitations":[]}'::jsonb, 'SELECTED', NOW() - INTERVAL '80 days', NOW() - INTERVAL '80 days' + INTERVAL '3 hours', NOW() - INTERVAL '80 days' + INTERVAL '3 hours'),
        (t_p2, anna_exec,  91, 92, '{"explanation":["Опыт автоответов на отзывы подтверждён"],"limitations":[]}'::jsonb, 'SELECTED', NOW() - INTERVAL '70 days', NOW() - INTERVAL '70 days' + INTERVAL '5 hours', NOW() - INTERVAL '70 days' + INTERVAL '5 hours'),
        (t_p3, anna_exec,  88, 90, '{"explanation":["Медицинская отрасль, высокий Trust Score"],"limitations":[]}'::jsonb, 'SELECTED', NOW() - INTERVAL '55 days', NOW() - INTERVAL '55 days' + INTERVAL '2 hours', NOW() - INTERVAL '55 days' + INTERVAL '2 hours'),
        (t_p4, anna_exec,  86, 88, '{"explanation":["Подходит по стеку и бюджету"],"limitations":[]}'::jsonb, 'SELECTED', NOW() - INTERVAL '40 days', NOW() - INTERVAL '40 days' + INTERVAL '6 hours', NOW() - INTERVAL '40 days' + INTERVAL '6 hours'),
        (t_b1, boris_exec, 89, 85, '{"explanation":["Go и интеграции подтверждены проектами"],"limitations":[]}'::jsonb, 'SELECTED', NOW() - INTERVAL '70 days', NOW() - INTERVAL '70 days' + INTERVAL '4 hours', NOW() - INTERVAL '70 days' + INTERVAL '4 hours'),
        (t_b2, boris_exec, 84, 80, '{"explanation":["Опыт API для ритейла"],"limitations":[]}'::jsonb, 'SELECTED', NOW() - INTERVAL '55 days', NOW() - INTERVAL '55 days' + INTERVAL '7 hours', NOW() - INTERVAL '55 days' + INTERVAL '7 hours'),
        (t_v1, vera_exec,  72, 45, '{"explanation":["Junior-специалист с наставником, микрозадача"],"limitations":["Мало подтверждённых проектов"]}'::jsonb, 'SELECTED', NOW() - INTERVAL '25 days', NOW() - INTERVAL '25 days' + INTERVAL '10 hours', NOW() - INTERVAL '25 days' + INTERVAL '10 hours');

    -- Исторические приглашения на отменённых задачах (все отвечены вовремя).
    INSERT INTO matches (task_id, executor_id, match_score, score_coverage, matching_details, status, created_at, responded_at, closed_at)
    VALUES
        -- Anna: 2 дополнительных (всего 6), даты до её первого принятого пилота — не влияют на repeat_customers
        (t_xcafe,   anna_exec,  70, 60, '{"explanation":["Историческое приглашение"],"limitations":[]}'::jsonb, 'DECLINED', NOW() - INTERVAL '85 days', NOW() - INTERVAL '85 days' + INTERVAL '3 hours', NOW() - INTERVAL '85 days' + INTERVAL '3 hours'),
        (t_xretail, anna_exec,  68, 60, '{"explanation":["Историческое приглашение"],"limitations":[]}'::jsonb, 'DECLINED', NOW() - INTERVAL '85 days', NOW() - INTERVAL '85 days' + INTERVAL '8 hours', NOW() - INTERVAL '85 days' + INTERVAL '8 hours'),
        -- Boris: 4 дополнительных (всего 6)
        (t_xcafe,   boris_exec, 75, 62, '{"explanation":["Историческое приглашение"],"limitations":[]}'::jsonb, 'DECLINED', NOW() - INTERVAL '70 days', NOW() - INTERVAL '70 days' + INTERVAL '3 hours', NOW() - INTERVAL '70 days' + INTERVAL '3 hours'),
        (t_xretail, boris_exec, 80, 65, '{"explanation":["Историческое приглашение"],"limitations":[]}'::jsonb, 'DECLINED', NOW() - INTERVAL '55 days', NOW() - INTERVAL '55 days' + INTERVAL '6 hours', NOW() - INTERVAL '55 days' + INTERVAL '6 hours'),
        (t_xmed,    boris_exec, 66, 55, '{"explanation":["Историческое приглашение"],"limitations":[]}'::jsonb, 'DECLINED', NOW() - INTERVAL '55 days', NOW() - INTERVAL '55 days' + INTERVAL '4 hours', NOW() - INTERVAL '55 days' + INTERVAL '4 hours'),
        (t_xauto,   boris_exec, 71, 58, '{"explanation":["Историческое приглашение"],"limitations":[]}'::jsonb, 'DECLINED', NOW() - INTERVAL '55 days', NOW() - INTERVAL '55 days' + INTERVAL '9 hours', NOW() - INTERVAL '55 days' + INTERVAL '9 hours'),
        -- Vera: 4 дополнительных (всего 5)
        (t_xcafe,   vera_exec,  60, 40, '{"explanation":["Историческое приглашение"],"limitations":[]}'::jsonb, 'DECLINED', NOW() - INTERVAL '30 days', NOW() - INTERVAL '30 days' + INTERVAL '5 hours', NOW() - INTERVAL '30 days' + INTERVAL '5 hours'),
        (t_xretail, vera_exec,  58, 40, '{"explanation":["Историческое приглашение"],"limitations":[]}'::jsonb, 'DECLINED', NOW() - INTERVAL '30 days', NOW() - INTERVAL '30 days' + INTERVAL '12 hours', NOW() - INTERVAL '30 days' + INTERVAL '12 hours'),
        (t_xmed,    vera_exec,  55, 38, '{"explanation":["Историческое приглашение"],"limitations":[]}'::jsonb, 'DECLINED', NOW() - INTERVAL '30 days', NOW() - INTERVAL '30 days' + INTERVAL '7 hours', NOW() - INTERVAL '30 days' + INTERVAL '7 hours'),
        (t_xauto,   vera_exec,  57, 40, '{"explanation":["Историческое приглашение"],"limitations":[]}'::jsonb, 'DECLINED', NOW() - INTERVAL '30 days', NOW() - INTERVAL '30 days' + INTERVAL '20 hours', NOW() - INTERVAL '30 days' + INTERVAL '20 hours');

    -- ===================== Отзывы =====================
    INSERT INTO reviews (pilot_id, task_id, author_id, author_role, subject_type, subject_id, rating, text)
    VALUES
        (p_anna1, t_p1, cafe_user,   'customer', 'executor', anna_exec,  5, 'Ассистент закрыл 70% обращений без оператора. Отличная коммуникация и документы.'),
        (p_anna2, t_p2, retail_user, 'customer', 'executor', anna_exec,  5, 'Сроки выдержаны, KPI подтверждены отчётом. Рекомендую.'),
        (p_boris1, t_b1, cafe_user,  'customer', 'executor', boris_exec, 4, 'API работает стабильно, интеграция заняла чуть больше планового.')
    ON CONFLICT DO NOTHING;

    -- ===================== События пилотов =====================
    INSERT INTO pilot_events (pilot_id, actor_id, event_type, details, created_at)
    SELECT p.id, p.customer_id, 'RESULT_ACCEPTED',
           jsonb_build_object('decision', 'accept', 'note', 'Результат подтверждён заказчиком (demo seed)'),
           p.decided_at
    FROM pilots p WHERE p.id IN (p_anna1, p_anna2, p_anna3, p_anna4, p_boris1, p_boris2, p_vera1);
END $$;
