-- 025_pitch_demo: чистый демонстрационный датасет для финального питча.
-- Полностью очищает прикладные данные и заполняет их согласованным сценарием:
-- воронка на каждом этапе (PUBLISHED -> IN_REVIEW -> PILOT_ACTIVE -> COMPLETED),
-- переписка сторон матча, история Trust Score, уведомления, завершённая
-- AI-диагностика с реальной оценкой бюджета/сроков.
-- ВНИМАНИЕ: миграция удаляет ВСЕ данные. Все демо-аккаунты: пароль demo1234.

DO $$
DECLARE
    pw CONSTANT TEXT := '$2a$10$d60HTCu0qydOiIqbUdwuqePTqxhWS8tSkRPV.jI6FCMx2t.fZlv7.';

    bus_u   UUID; dev_u   UUID;
    anna_u  UUID; boris_u UUID; vera_u UUID;
    ret_u   UUID; med_u   UUID;

    coffee_c UUID; retail_c UUID; med_c UUID;

    dev_e   UUID; anna_e UUID; boris_e UUID; vera_e UUID;

    t1 UUID; t2 UUID; t3 UUID; t4 UUID;      -- задачи владельца (воронка)
    td1 UUID; td2 UUID; td3 UUID;            -- история developer@
    ta1 UUID; ta2 UUID; ta3 UUID;            -- история anna
    tb1 UUID; tb2 UUID; tb3 UUID;            -- история boris
    tr_cat UUID; tm_cat UUID;                -- опубликованные задачи каталога
    r_med UUID; r_ret UUID; r_cof UUID;      -- второй круг: developer@
    a_med UUID; a_ret UUID; a_cof UUID;      -- второй круг: anna@
    b_med UUID; b_ret UUID; b_cof UUID;      -- второй круг: boris@
    m_t2 UUID;                               -- ACCEPTED-матч для чата

    kpi_ai JSONB := '[
        {"name":"Среднее время ответа на обращение","description":"Среднее время первого ответа","unit":"minutes","baseline":45,"target":10,"direction":"decrease","measurement_method":"Замер по журналу обращений за неделю"},
        {"name":"Доля автоматизированных ответов","description":"Процент ответов без участия оператора","unit":"percent","baseline":0,"target":70,"direction":"increase","measurement_method":"Отчёт по тегам ответов в системе"}
    ]'::jsonb;
    res_ai JSONB := '[
        {"name":"Среднее время ответа на обращение","actual_value":8,"notes":"Бот отвечает мгновенно, оператор — в сложных случаях"},
        {"name":"Доля автоматизированных ответов","actual_value":74,"notes":"Остальные эскалированы оператору"}
    ]'::jsonb;
    kpi_dev JSONB := '[
        {"name":"Автозаписи в неделю","description":"Записи, созданные ассистентом","unit":"шт","baseline":40,"target":120,"direction":"increase","measurement_method":"Данные расписания за 2 недели пилота"},
        {"name":"Доля ошибок записи","description":"Записи, отменённые из-за ошибки ассистента","unit":"percent","baseline":15,"target":2,"direction":"decrease","measurement_method":"Отмены по вине ассистента"}
    ]'::jsonb;
    res_dev JSONB := '[
        {"name":"Автозаписи в неделю","actual_value":131,"notes":"Превышение цели на 9%"},
        {"name":"Доля ошибок записи","actual_value":1.4,"notes":"Ошибки исправлены повторным подтверждением"}
    ]'::jsonb;
    kpi_boris JSONB := '[
        {"name":"Время обработки заявки, часов","description":"От заявки до готового отчёта","unit":"hours","baseline":6,"target":1,"direction":"decrease","measurement_method":"Тайминг по задачам в трекере"}
    ]'::jsonb;
    res_boris JSONB := '[{"name":"Время обработки заявки, часов","actual_value":0.8,"notes":"API закрывает 90% кейсов автоматически"}]'::jsonb;
    kpi_vera JSONB := '[
        {"name":"Время сбора прайсов, часов в день","description":"Ручной сбор прайсов трёх поставщиков","unit":"hours","baseline":3,"target":0.5,"direction":"decrease","measurement_method":"Замер времени сотрудника закупок"}
    ]'::jsonb;
    res_vera JSONB := '[{"name":"Время сбора прайсов, часов в день","actual_value":0.4,"notes":"Сбор полностью автоматизирован"}]'::jsonb;
    kpi_active JSONB := '[
        {"name":"Доля автоответов","description":"Обращения, закрытые без оператора","unit":"%","baseline":10,"target":70,"direction":"increase","measurement_method":"Логи обращений за период пилота"},
        {"name":"Время модерации, часов в день","description":"Ручная модерация контента командой","unit":"hours","baseline":4,"target":1,"direction":"decrease","measurement_method":"Табель модераторов"}
    ]'::jsonb;
    kpi_med JSONB := '[
        {"name":"Автозаписи в неделю","description":"Записи, созданные ассистентом","unit":"шт","baseline":40,"target":120,"direction":"increase","measurement_method":"Данные расписания"},
        {"name":"Доля ошибок записи","description":"Записи, отменённые из-за ошибки ассистента","unit":"percent","baseline":15,"target":2,"direction":"decrease","measurement_method":"Отмены по вине ассистента"}
    ]'::jsonb;
    res_med JSONB := '[
        {"name":"Автозаписи в неделю","actual_value":118,"notes":"Цель достигнута"},
        {"name":"Доля ошибок записи","actual_value":1.8,"notes":"В пределах целевого диапазона"}
    ]'::jsonb;
    kpi_retail JSONB := '[
        {"name":"Доля автоответов на отзывы","description":"Отзывы с черновиком ответа","unit":"%","baseline":5,"target":80,"direction":"increase","measurement_method":"Отчёт по тегам ответов"}
    ]'::jsonb;
    res_retail JSONB := '[{"name":"Доля автоответов на отзывы","actual_value":83,"notes":"Менеджеры только проверяют черновики"}]'::jsonb;
    kpi_ta1 JSONB := kpi_ai;
    kpi_ta2 JSONB := kpi_retail;
    kpi_tb1 JSONB := kpi_boris;
    kpi_ta2_res JSONB := res_retail;
BEGIN
    -- ===================== Очистка =====================
    TRUNCATE TABLE ai_usage_logs, companies, diagnostic_messages, diagnostics,
        executor_profiles, executor_skills, match_messages, matches,
        nda_agreements, notifications, pilot_events, pilots, projects,
        refresh_tokens, reviews, simulated_escrows, skills, tasks,
        trust_events, users
    RESTART IDENTITY CASCADE;

    -- ===================== Навыки =====================
    INSERT INTO skills (name, category) VALUES
        ('Python', 'language'), ('Go', 'language'), ('FastAPI', 'framework'),
        ('PostgreSQL', 'database'), ('LLM', 'ai'), ('REST API', 'integration'),
        ('Vue.js', 'framework'), ('API integration', 'integration')
    ON CONFLICT (name) DO NOTHING;

    -- ===================== Пользователи =====================
    INSERT INTO users (email, password_hash, first_name, last_name, role, status) VALUES
        ('business@vector.demo',  pw, 'Марина',  'Бизнесова', 'customer',  'active'),
        ('developer@vector.demo', pw, 'Дмитрий', 'Волков',    'executor', 'active'),
        ('anna@demo-ai.example',  pw, 'Анна',    'Соколова',  'executor', 'active'),
        ('boris@demo-ai.example', pw, 'Борис',   'Орлов',     'executor', 'active'),
        ('vera@demo-ai.example',  pw, 'Вера',    'Лебедева',  'executor', 'active'),
        ('retail@demo.example',   pw, 'Ольга',   'Смирнова',  'customer', 'active'),
        ('med@demo.example',      pw, 'Игорь',   'Петров',    'customer', 'active'),
        ('admin@vector.demo',     pw, 'Админ',   'Вектор',    'admin',    'active');

    SELECT id INTO bus_u   FROM users WHERE email = 'business@vector.demo';
    SELECT id INTO dev_u   FROM users WHERE email = 'developer@vector.demo';
    SELECT id INTO anna_u  FROM users WHERE email = 'anna@demo-ai.example';
    SELECT id INTO boris_u FROM users WHERE email = 'boris@demo-ai.example';
    SELECT id INTO vera_u  FROM users WHERE email = 'vera@demo-ai.example';
    SELECT id INTO ret_u   FROM users WHERE email = 'retail@demo.example';
    SELECT id INTO med_u   FROM users WHERE email = 'med@demo.example';

    -- ===================== Компании =====================
    INSERT INTO companies (owner_id, name, industry, description, employee_count, inn, verification_status, business_context)
    VALUES (bus_u, 'Кофейня «Зерно»', 'HoReCa / Кофейни',
            'Сеть из 4 кофеен в центре города. Собираем отзывы в 2ГИС, Яндекс.Картах и WhatsApp.',
            45, '7701234567', 'verified',
            '{"company":{"name":"Кофейня «Зерно»","industry":"HoReCa / Кофейни","description":"Сеть из 4 кофеен","team_size":"45","revenue_band":"до 50 млн ₽/год"},"business_type":"сеть кофеен, 4 точки в центре города","process":"отзывы собираются вручную из 2ГИС, Яндекс.Карт и WhatsApp; ответы на них пишут 2 менеджера","challenge":"негативные отзывы узнаём с задержкой 3-4 дня; ответы на отзывы вручную","goal":"своевременная реакция на негатив; рост рейтинга на картах","products":[{"name":"Кофе и выпечка навынос","description":"Основной продукт точек"}],"channels":["2ГИС","Яндекс.Карты","WhatsApp","Instagram"],"pain_points":["негативные отзывы узнаём с задержкой 3-4 дня","ответы на отзывы вручную"],"goals":["своевременная реакция на негатив","рост рейтинга"],"constraints":{"budget_band":"до 1 млн ₽","deadline":"3 месяца"}}'::jsonb);
    INSERT INTO companies (owner_id, name, industry, description, employee_count, inn, verification_status, business_context)
    VALUES (ret_u, 'Demo Retail', 'retail', 'Demo retail chain for hackathon presentation', 40, '7707083893', 'pending',
            '{"business_type":"сеть розничных магазинов","process":"вопросы покупателей в чатах, на кассах и маркетплейсах обрабатывают продавцы-консультанты и категорийные менеджеры","challenge":"отзывы и обращения разбросаны по площадкам, нет единого окна ответов; повторяющиеся вопросы про наличие и доставку","goal":"единая лента отзывов и быстрые ответы на типовые вопросы покупателей","channels":["Wildberries","Ozon","2ГИС","WhatsApp"],"pain_points":["повторяющиеся вопросы про наличие и доставку","негатив узнаём с задержкой"],"goals":["классификация отзывов по тональности","черновики ответов для менеджеров"],"constraints":{"budget_band":"до 500 тыс ₽","deadline":"2 месяца"}}'::jsonb);
    INSERT INTO companies (owner_id, name, industry, description, employee_count, inn, verification_status, business_context)
    VALUES (med_u, 'Demo Clinic', 'healthcare', 'Demo clinic network for hackathon presentation', 60, '7712345678', 'verified',
            '{"business_type":"сеть стоматологических клиник","process":"запись пациентов ведётся по телефону и в регистратуре, подтверждения вручную","challenge":"много однотипных звонков о расписании и подготовке к приёму; пропущенные звонки и забытые напоминания","goal":"ассистент, который записывает пациентов и отвечает на вопросы о расписании","channels":["телефон","WhatsApp","сайт клиники"],"pain_points":["однотипные звонки о расписании","запись без напоминаний пациентам"],"goals":["снизить нагрузку на регистратуру","меньше пропущенных звонков"],"constraints":{"budget_band":"до 700 тыс ₽","deadline":"3 месяца"}}'::jsonb);

    SELECT c.id INTO coffee_c FROM companies c WHERE c.owner_id = bus_u;
    SELECT c.id INTO retail_c FROM companies c WHERE c.owner_id = ret_u;
    SELECT c.id INTO med_c    FROM companies c WHERE c.owner_id = med_u;

    -- ===================== Профили исполнителей =====================
    INSERT INTO executor_profiles
        (user_id, headline, description, experience_years, specialization, hourly_rate, availability, legal_form, legal_verification_status, verification_status, level, inn, portfolio_url)
    VALUES
        (dev_u,   'AI-инженер: LLM-боты, аналитика и интеграции',
                  'Проектирую и внедряю LLM-решения: диалоговые ассистенты, обработку отзывов, аналитику. 7 лет коммерческой разработки, 12 завершённых пилотов.',
                  7, 'AI / LLM', 3500, 'available', 'individual_entrepreneur', 'verified', 'verified', 'specialist', '7723456789', 'https://github.com/demo/ai-engineer'),
        (anna_u,  'AI-архитектор: автоматизация клиентского сервиса',
                  'Проектирую LLM-решения для обработки обращений, отзывов и документооборота. 8 лет в enterprise-интеграциях.',
                  8, 'AI / LLM', 4500, 'available', 'individual_entrepreneur', 'verified', 'verified', 'specialist', '7734567890', 'https://github.com/demo/anna-ai'),
        (boris_u, 'Backend-инженер: Go, API и данные',
                  'Строю надёжные backend-сервисы и интеграции для ритейла и логистики. 6 лет коммерческой разработки.',
                  6, 'Backend', 3800, 'available', 'self_employed', 'verified', 'verified', 'specialist', '7745678901', 'https://github.com/demo/boris-go'),
        (vera_u,  'Junior-разработчик: Python и интеграции',
                  'Начинающий специалист под руководством ментора. Небольшие API, боты и прототипы.',
                  1, 'Full-stack', 1500, 'available', 'self_employed', 'unverified', 'pending', 'junior', NULL, '');

    SELECT ep.id INTO dev_e   FROM executor_profiles ep WHERE ep.user_id = dev_u;
    SELECT ep.id INTO anna_e  FROM executor_profiles ep WHERE ep.user_id = anna_u;
    SELECT ep.id INTO boris_e FROM executor_profiles ep WHERE ep.user_id = boris_u;
    SELECT ep.id INTO vera_e  FROM executor_profiles ep WHERE ep.user_id = vera_u;
    UPDATE executor_profiles SET mentor_id = anna_e WHERE id = vera_e;

    -- ===================== Навыки =====================
    INSERT INTO executor_skills (executor_id, skill_id, proficiency_level, verified)
    SELECT dev_u, s.id, 5, TRUE FROM skills s WHERE s.name IN ('Python','FastAPI','LLM','REST API','PostgreSQL','API integration');
    INSERT INTO executor_skills (executor_id, skill_id, proficiency_level, verified)
    SELECT anna_u, s.id, 5, TRUE FROM skills s WHERE s.name IN ('Python','FastAPI','LLM','REST API','API integration','PostgreSQL');
    INSERT INTO executor_skills (executor_id, skill_id, proficiency_level, verified)
    SELECT boris_u, s.id, 5, TRUE FROM skills s WHERE s.name IN ('Go','PostgreSQL','REST API','API integration');
    INSERT INTO executor_skills (executor_id, skill_id, proficiency_level, verified)
    SELECT vera_u, s.id, 3, FALSE FROM skills s WHERE s.name IN ('Python','Vue.js','API integration');

    -- ===================== Портфолио =====================
    INSERT INTO projects (executor_id, title, description, technologies, industry, project_status, verification_status)
    SELECT dev_u, 'ИИ-ассистент записи пациентов', 'Диалоговый ассистент записывает пациентов и отвечает на вопросы о расписании.', ARRAY['Python','FastAPI','LLM'], 'healthcare', 'completed', 'verified';
    INSERT INTO projects (executor_id, title, description, technologies, industry, project_status, verification_status)
    SELECT dev_u, 'Платформа сбора отзывов для ритейла', 'Агрегация отзывов с маркетплейсов и соцсетей в единую ленту с аналитикой тональности.', ARRAY['Python','LLM','PostgreSQL'], 'retail', 'completed', 'verified';
    INSERT INTO projects (executor_id, title, description, technologies, industry, project_status, verification_status)
    SELECT dev_u, 'Чат-бот поддержки для HoReCa', 'Бот отвечает на вопросы гостей и собирает обратную связь после визита.', ARRAY['Python','FastAPI','LLM'], 'public catering', 'in_progress', 'verified';
    INSERT INTO projects (executor_id, title, description, technologies, industry, project_status, verification_status)
    SELECT anna_u, 'AI-ассистент для сети кофеен', 'Диалоговый ассистент отвечает на отзывы и сообщения клиентов трёх заведений.', ARRAY['Python','FastAPI','LLM'], 'public catering', 'completed', 'verified';
    INSERT INTO projects (executor_id, title, description, technologies, industry, project_status, verification_status)
    SELECT anna_u, 'Автообработка отзывов маркетплейса', 'Классификация и черновики ответов на отзывы, эскалация сложных случаев оператору.', ARRAY['Python','LLM','REST API'], 'retail', 'completed', 'verified';
    INSERT INTO projects (executor_id, title, description, technologies, industry, project_status, verification_status)
    SELECT boris_u, 'Платёжный шлюз для логистики', 'API приёма и сверки платежей для транспортной компании.', ARRAY['Go','PostgreSQL'], 'logistics', 'completed', 'verified';
    INSERT INTO projects (executor_id, title, description, technologies, industry, project_status, verification_status)
    SELECT boris_u, 'API аналитики для ритейла', 'Единый слой агрегации продаж и остатков для сети магазинов.', ARRAY['Go','REST API'], 'retail', 'completed', 'verified';
    INSERT INTO projects (executor_id, title, description, technologies, industry, project_status, verification_status)
    SELECT vera_u, 'Парсер прайсов поставщика', 'Еженедельный сбор и нормализация прайсов в единую таблицу.', ARRAY['Python','API integration'], 'retail', 'completed', 'unverified';

    -- ===================== T1: PUBLISHED, приглашения отправлены =====================
    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, budget_min, budget_max, deadline, complexity, kpi_data, status, is_microtask)
    VALUES (bus_u, coffee_c,
        'Платформа для централизованного управления отзывами',
        'Сбор отзывов из 2ГИС, Яндекс.Карт и WhatsApp в единую ленту, классификация по тональности, уведомления о негативе и автоответы-черновики для менеджеров. Сейчас отзывы разбросаны по трём каналам и о негативе узнаём с задержкой 3-4 дня.',
        'Клиентский сервис', 'HoReCa',
        ARRAY['Python','LLM','API integration','REST API'], ARRAY['Python','FastAPI','LLM'], 300000, 550000,
        NOW() + INTERVAL '60 days', 'high', kpi_ai, 'PUBLISHED', FALSE)
    RETURNING id INTO t1;

    INSERT INTO matches (task_id, executor_id, match_score, score_coverage, matching_details, status, created_at)
    VALUES
        (t1, dev_e,  92.00, 94.00, '{"criteria":{},"explanation":["Прямое совпадение по домену HoReCa и стеку","Высокий Trust Score, свободная загрузка"],"limitations":[],"scoring_model":"v1"}'::jsonb, 'INVITED', NOW() - INTERVAL '1 day'),
        (t1, anna_e, 85.00, 88.00, '{"criteria":{},"explanation":["Опыт AI-ассистентов для кофеен"],"limitations":["Высокая загрузка"],"scoring_model":"v1"}'::jsonb, 'INVITED', NOW() - INTERVAL '1 day');

    -- ===================== T2: IN_REVIEW + ACCEPTED-матч + чат =====================
    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, budget_min, budget_max, deadline, complexity, kpi_data, status, is_microtask)
    VALUES (bus_u, coffee_c,
        'Автоответы на негативные отзывы в мессенджерах',
        'LLM-ассистент формирует черновики ответов на негативные отзывы и сообщения WhatsApp, эскалирует спорные кейсы менеджеру. Цель — сократить время реакции с дней до часов.',
        'Клиентский сервис', 'HoReCa',
        ARRAY['Python','LLM','FastAPI'], ARRAY['Python','FastAPI','LLM'], 180000, 320000,
        NOW() + INTERVAL '45 days', 'medium', kpi_ai, 'IN_REVIEW', FALSE)
    RETURNING id INTO t2;

    INSERT INTO matches (task_id, executor_id, match_score, score_coverage, matching_details, status, created_at, responded_at)
    VALUES (t2, dev_e, 91.50, 94.00,
        '{"criteria":{},"explanation":["Подтверждённые пилоты по обработке отзывов","Верифицированный профиль, свободная загрузка"],"limitations":[],"scoring_model":"v1"}'::jsonb,
        'ACCEPTED', NOW() - INTERVAL '2 days', NOW() - INTERVAL '2 days' + INTERVAL '4 hours')
    RETURNING id INTO m_t2;

    INSERT INTO match_messages (match_id, sender_id, content, created_at)
    VALUES
        (m_t2, bus_u,  'Добрый день! Посмотрел ваш профиль — опыт с отзывами для HoReCa прямо в точку. Расскажите, как планируете подключать 2ГИС и WhatsApp?', NOW() - INTERVAL '2 days' + INTERVAL '5 hours'),
        (m_t2, dev_u,  'Здравствуйте, Марина! Сначала поднимем единый слой сбора (2ГИС API + парсеры), затем LLM-слой классификации и черновиков ответов. WhatsApp — через Business API с модерацией менеджером. Пришлю план и оценку в течение дня.', NOW() - INTERVAL '2 days' + INTERVAL '6 hours'),
        (m_t2, bus_u,  'Отлично. Нам важно, чтобы черновики не уходили клиентам автоматически — только на утверждение. И отчёт по тональности раз в неделю.', NOW() - INTERVAL '2 days' + INTERVAL '8 hours'),
        (m_t2, dev_u,  'Принято: автоотправки не будет, все ответы проходят модерацию. Добавлю еженедельный отчёт по тональности и топ-причинам негатива в KPI пилота.', NOW() - INTERVAL '1 day' + INTERVAL '3 hours');

    -- ===================== T3: PILOT_ACTIVE =====================
    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, budget_min, budget_max, deadline, complexity, kpi_data, status, is_microtask)
    VALUES (bus_u, coffee_c,
        'ИИ-модерация пользовательского контента',
        'Автоматическая модерация фото и текстов от гостей в соцсетях и на сайте: фильтрация спама и оскорблений, маркировка контента для публикации.',
        'Операции', 'HoReCa',
        ARRAY['Python','LLM','API integration'], ARRAY['Python','FastAPI'], 120000, 220000,
        NOW() + INTERVAL '30 days', 'medium', kpi_active, 'PILOT_ACTIVE', FALSE)
    RETURNING id INTO t3;

    INSERT INTO matches (task_id, executor_id, match_score, score_coverage, matching_details, status, created_at, responded_at)
    VALUES (t3, dev_e, 88.00, 90.00,
        '{"criteria":{},"explanation":["Опыт LLM-классификации контента"],"limitations":[],"scoring_model":"v1"}'::jsonb,
        'SELECTED', NOW() - INTERVAL '6 days', NOW() - INTERVAL '6 days' + INTERVAL '2 hours');

    UPDATE tasks SET assigned_executor_id = dev_e WHERE id = t3;

    INSERT INTO pilots (task_id, customer_id, executor_id, status, kpi_snapshot, results, agreed_amount, currency, submitted_at, decided_at, first_submitted_at, deadline_exception_reason, nda_accepted, nda_required, is_microtask, mentor_id)
    VALUES (t3, bus_u, dev_e, 'ACTIVE', kpi_active, NULL, 120000, 'RUB',
            NULL, NULL, NULL, 'NONE', FALSE, TRUE, FALSE, NULL);

    INSERT INTO simulated_escrows (pilot_id, amount, currency, status, commission_amount, payout_amount)
    SELECT p.id, p.agreed_amount, p.currency, 'HELD',
           ROUND(p.agreed_amount * 0.12, 2), ROUND(p.agreed_amount * 0.88, 2)
    FROM pilots p WHERE p.task_id = t3;

    INSERT INTO nda_agreements (pilot_id, customer_id, executor_id, status, document_reference)
    SELECT p.id, bus_u, dev_e, 'PENDING', 'NDA-VECTOR-DEMO-001'
    FROM pilots p WHERE p.task_id = t3;

    INSERT INTO pilot_events (pilot_id, actor_id, event_type, details, created_at)
    SELECT p.id, bus_u, 'PILOT_CREATED', '{"agreed_amount":120000,"nda_required":true}'::jsonb, NOW() - INTERVAL '1 day'
    FROM pilots p WHERE p.task_id = t3;

    -- ===================== T4: COMPLETED, микрозадача Веры =====================
    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, budget_min, budget_max, deadline, complexity, kpi_data, status, is_microtask)
    VALUES (bus_u, coffee_c,
        'Парсер акций конкурентов (Кофейня «Зерно»)',
        'Еженедельный сбор акций соседних кофеен в единую таблицу для планирования цен.',
        'Операции', 'HoReCa',
        ARRAY['Python','API integration'], ARRAY['Python'], 15000, 30000,
        NOW() - INTERVAL '10 days', 'low', kpi_vera, 'COMPLETED', TRUE)
    RETURNING id INTO t4;

    INSERT INTO matches (task_id, executor_id, match_score, score_coverage, matching_details, status, created_at, responded_at)
    VALUES (t4, vera_e, 74.00, 48.00,
        '{"criteria":{},"explanation":["Junior-специалист с наставником, микрозадача"],"limitations":["Мало подтверждённых проектов"],"scoring_model":"v1"}'::jsonb,
        'SELECTED', NOW() - INTERVAL '12 days', NOW() - INTERVAL '12 days' + INTERVAL '8 hours');

    UPDATE tasks SET assigned_executor_id = vera_e WHERE id = t4;

    INSERT INTO pilots (task_id, customer_id, executor_id, status, kpi_snapshot, results, agreed_amount, currency, submitted_at, decided_at, first_submitted_at, deadline_exception_reason, nda_accepted, nda_required, is_microtask, mentor_id)
    VALUES (t4, bus_u, vera_e, 'ACCEPTED', kpi_vera, res_vera, 22000, 'RUB',
            NOW() - INTERVAL '9 days', NOW() - INTERVAL '8 days', NOW() - INTERVAL '9 days', 'NONE', FALSE, FALSE, TRUE, anna_e);

    -- ===================== История developer@ =====================
    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, budget_min, budget_max, deadline, complexity, kpi_data, status, is_microtask)
    VALUES (med_u, med_c,
        'ИИ-ассистент записи пациентов (Demo Clinic)',
        'Ассистент отвечает на вопросы о расписании врачей и записывает пациентов на приём.',
        'Клиентский сервис', 'healthcare',
        ARRAY['Python','FastAPI','LLM'], ARRAY['Python','FastAPI','LLM'], 250000, 400000,
        NOW() - INTERVAL '55 days', 'high', kpi_dev, 'COMPLETED', FALSE)
    RETURNING id INTO td1;

    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, budget_min, budget_max, deadline, complexity, kpi_data, status, is_microtask)
    VALUES (ret_u, retail_c,
        'Система сбора и анализа отзывов (Demo Retail)',
        'Агрегация отзывов покупателей с маркетплейсов и соцсетей, классификация тональности, дайджест для категорийных менеджеров.',
        'Клиентский сервис', 'retail',
        ARRAY['Python','LLM','API integration'], ARRAY['Python','LLM','PostgreSQL'], 200000, 350000,
        NOW() - INTERVAL '40 days', 'high', kpi_ai, 'COMPLETED', FALSE)
    RETURNING id INTO td2;

    UPDATE tasks SET assigned_executor_id = dev_e WHERE id IN (td1, td2);

    INSERT INTO matches (task_id, executor_id, match_score, score_coverage, matching_details, status, created_at, responded_at)
    VALUES
        (td1, dev_e, 93.00, 95.00, '{"explanation":["Прямое совпадение по домену и стеку"],"limitations":[]}'::jsonb, 'SELECTED', NOW() - INTERVAL '60 days', NOW() - INTERVAL '60 days' + INTERVAL '3 hours'),
        (td2, dev_e, 90.00, 92.00, '{"explanation":["Опыт платформ сбора отзывов"],"limitations":[]}'::jsonb, 'SELECTED', NOW() - INTERVAL '45 days', NOW() - INTERVAL '45 days' + INTERVAL '5 hours');

    INSERT INTO pilots (task_id, customer_id, executor_id, status, kpi_snapshot, results, agreed_amount, currency, submitted_at, decided_at, first_submitted_at, deadline_exception_reason, nda_accepted, nda_required, is_microtask, mentor_id)
    VALUES
        (td1, med_u, dev_e, 'ACCEPTED', kpi_med, res_med, 275000, 'RUB', NOW() - INTERVAL '58 days', NOW() - INTERVAL '56 days', NOW() - INTERVAL '58 days', 'NONE', TRUE, TRUE, FALSE, NULL),
        (td2, ret_u, dev_e, 'ACCEPTED', kpi_ai,  res_ai,  160000, 'RUB', NOW() - INTERVAL '43 days', NOW() - INTERVAL '41 days', NOW() - INTERVAL '43 days', 'NONE', TRUE, TRUE, FALSE, NULL);

    -- ===================== История anna =====================
    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, budget_min, budget_max, deadline, complexity, kpi_data, status, is_microtask)
    VALUES (ret_u, retail_c,
        'Автоответы на отзывы покупателей (Demo Retail)',
        'Классификация и черновики ответов на отзывы маркетплейсов.',
        'Клиентский сервис', 'retail',
        ARRAY['Python','LLM','API integration'], ARRAY['Python','LLM'], 120000, 200000,
        NOW() - INTERVAL '75 days', 'medium', kpi_ta1, 'COMPLETED', FALSE)
    RETURNING id INTO ta1;

    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, budget_min, budget_max, deadline, complexity, kpi_data, status, is_microtask)
    VALUES (med_u, med_c,
        'Чат-бот для записи к врачам (Demo Clinic)',
        'Бот отвечает на типовые вопросы и помогает выбрать врача и время приёма.',
        'Клиентский сервис', 'healthcare',
        ARRAY['Python','FastAPI','LLM'], ARRAY['Python','FastAPI'], 150000, 240000,
        NOW() - INTERVAL '50 days', 'medium', kpi_ta1, 'COMPLETED', FALSE)
    RETURNING id INTO ta2;

    UPDATE tasks SET assigned_executor_id = anna_e WHERE id IN (ta1, ta2);

    INSERT INTO matches (task_id, executor_id, match_score, score_coverage, matching_details, status, created_at, responded_at)
    VALUES
        (ta1, anna_e, 91.00, 92.00, '{"explanation":["Опыт автоответов на отзывы подтверждён"],"limitations":[]}'::jsonb, 'SELECTED', NOW() - INTERVAL '80 days', NOW() - INTERVAL '80 days' + INTERVAL '5 hours'),
        (ta2, anna_e, 88.00, 90.00, '{"explanation":["Медицинская отрасль, высокий Trust Score"],"limitations":[]}'::jsonb, 'SELECTED', NOW() - INTERVAL '55 days', NOW() - INTERVAL '55 days' + INTERVAL '4 hours');

    INSERT INTO pilots (task_id, customer_id, executor_id, status, kpi_snapshot, results, agreed_amount, currency, submitted_at, decided_at, first_submitted_at, deadline_exception_reason, nda_accepted, nda_required, is_microtask, mentor_id)
    VALUES
        (ta1, ret_u, anna_e, 'ACCEPTED', kpi_ta1, res_ai, 160000, 'RUB', NOW() - INTERVAL '77 days', NOW() - INTERVAL '75 days', NOW() - INTERVAL '77 days', 'NONE', FALSE, FALSE, FALSE, NULL),
        (ta2, med_u, anna_e, 'ACCEPTED', kpi_med, res_med, 140000, 'RUB', NOW() - INTERVAL '52 days', NOW() - INTERVAL '50 days', NOW() - INTERVAL '52 days', 'NONE', FALSE, FALSE, FALSE, NULL);

    -- ===================== История boris =====================
    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, budget_min, budget_max, deadline, complexity, kpi_data, status, is_microtask)
    VALUES (ret_u, retail_c,
        'API аналитики продаж (Demo Retail)',
        'Единый API агрегации продаж и остатков для сети магазинов.',
        'Операции', 'retail',
        ARRAY['Go','PostgreSQL','REST API'], ARRAY['Go','PostgreSQL'], 150000, 260000,
        NOW() - INTERVAL '65 days', 'medium', kpi_tb1, 'COMPLETED', FALSE)
    RETURNING id INTO tb1;

    UPDATE tasks SET assigned_executor_id = boris_e WHERE id = tb1;

    INSERT INTO matches (task_id, executor_id, match_score, score_coverage, matching_details, status, created_at, responded_at)
    VALUES (tb1, boris_e, 89.00, 85.00, '{"explanation":["Go и интеграции подтверждены проектами"],"limitations":[]}'::jsonb, 'SELECTED', NOW() - INTERVAL '70 days', NOW() - INTERVAL '70 days' + INTERVAL '4 hours');

    INSERT INTO pilots (task_id, customer_id, executor_id, status, kpi_snapshot, results, agreed_amount, currency, submitted_at, decided_at, first_submitted_at, deadline_exception_reason, nda_accepted, nda_required, is_microtask, mentor_id)
    VALUES (tb1, ret_u, boris_e, 'ACCEPTED', kpi_tb1, res_boris, 180000, 'RUB',
            NOW() - INTERVAL '64 days', NOW() - INTERVAL '60 days', NOW() - INTERVAL '64 days', 'NONE', FALSE, FALSE, FALSE, NULL);

    -- ===================== Доп. пилоты: третий клиент для Trust Score =====================
    -- developer@ + Кофейня «Зерно» (у dev уже med + retail)
    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, budget_min, budget_max, deadline, complexity, kpi_data, status, is_microtask)
    VALUES (bus_u, coffee_c,
        'Чат-бот для гостей кофеен (Кофейня «Зерно»)',
        'Бот в Telegram отвечает на вопросы о меню, акциях и часах работы, принимает предзаказы.',
        'Клиентский сервис', 'HoReCa',
        ARRAY['Python','FastAPI','LLM'], ARRAY['Python','FastAPI'], 140000, 240000,
        NOW() - INTERVAL '42 days', 'medium', kpi_ai, 'COMPLETED', FALSE)
    RETURNING id INTO td3;
    UPDATE tasks SET assigned_executor_id = dev_e WHERE id = td3;
    INSERT INTO matches (task_id, executor_id, match_score, score_coverage, matching_details, status, created_at, responded_at)
    VALUES (td3, dev_e, 90.00, 91.00, '{"explanation":["Опыт ботов для HoReCa"],"limitations":[]}'::jsonb, 'SELECTED', NOW() - INTERVAL '48 days', NOW() - INTERVAL '48 days' + INTERVAL '3 hours');
    INSERT INTO pilots (task_id, customer_id, executor_id, status, kpi_snapshot, results, agreed_amount, currency, submitted_at, decided_at, first_submitted_at, deadline_exception_reason, nda_accepted, nda_required, is_microtask, mentor_id)
    VALUES (td3, bus_u, dev_e, 'ACCEPTED', kpi_ai, res_ai, 150000, 'RUB',
            NOW() - INTERVAL '45 days', NOW() - INTERVAL '40 days', NOW() - INTERVAL '45 days', 'NONE', FALSE, FALSE, FALSE, NULL);

    -- anna + Кофейня «Зерно» (у anna уже retail + med)
    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, budget_min, budget_max, deadline, complexity, kpi_data, status, is_microtask)
    VALUES (bus_u, coffee_c,
        'Дайджест отзывов для управляющего (Кофейня «Зерно»)',
        'Еженедельный дайджест: новые отзывы, тональность, топ-претензии и рекомендации.',
        'Клиентский сервис', 'HoReCa',
        ARRAY['Python','LLM','API integration'], ARRAY['Python','LLM'], 90000, 160000,
        NOW() - INTERVAL '30 days', 'low', kpi_ai, 'COMPLETED', FALSE)
    RETURNING id INTO ta3;
    UPDATE tasks SET assigned_executor_id = anna_e WHERE id = ta3;
    INSERT INTO matches (task_id, executor_id, match_score, score_coverage, matching_details, status, created_at, responded_at)
    VALUES (ta3, anna_e, 87.00, 86.00, '{"explanation":["Опыт дайджестов и аналитики отзывов"],"limitations":[]}'::jsonb, 'SELECTED', NOW() - INTERVAL '35 days', NOW() - INTERVAL '35 days' + INTERVAL '6 hours');
    INSERT INTO pilots (task_id, customer_id, executor_id, status, kpi_snapshot, results, agreed_amount, currency, submitted_at, decided_at, first_submitted_at, deadline_exception_reason, nda_accepted, nda_required, is_microtask, mentor_id)
    VALUES (ta3, bus_u, anna_e, 'ACCEPTED', kpi_ai, res_ai, 120000, 'RUB',
            NOW() - INTERVAL '28 days', NOW() - INTERVAL '25 days', NOW() - INTERVAL '28 days', 'NONE', FALSE, FALSE, FALSE, NULL);

    -- boris + Demo Clinic и Кофейня «Зерно» (у boris был только retail)
    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, budget_min, budget_max, deadline, complexity, kpi_data, status, is_microtask)
    VALUES (med_u, med_c,
        'Витрина свободных окон врачей (Demo Clinic)',
        'Публичный API свободных слотов для записи на сайте клиники.',
        'Операции', 'healthcare',
        ARRAY['Go','PostgreSQL','REST API'], ARRAY['Go','PostgreSQL'], 130000, 220000,
        NOW() - INTERVAL '35 days', 'medium', kpi_tb1, 'COMPLETED', FALSE)
    RETURNING id INTO tb2;
    UPDATE tasks SET assigned_executor_id = boris_e WHERE id = tb2;
    INSERT INTO matches (task_id, executor_id, match_score, score_coverage, matching_details, status, created_at, responded_at)
    VALUES (tb2, boris_e, 86.00, 83.00, '{"explanation":["Опыт API для расписаний"],"limitations":[]}'::jsonb, 'SELECTED', NOW() - INTERVAL '40 days', NOW() - INTERVAL '40 days' + INTERVAL '4 hours');
    INSERT INTO pilots (task_id, customer_id, executor_id, status, kpi_snapshot, results, agreed_amount, currency, submitted_at, decided_at, first_submitted_at, deadline_exception_reason, nda_accepted, nda_required, is_microtask, mentor_id)
    VALUES (tb2, med_u, boris_e, 'ACCEPTED', kpi_tb1, res_boris, 165000, 'RUB',
            NOW() - INTERVAL '38 days', NOW() - INTERVAL '34 days', NOW() - INTERVAL '38 days', 'NONE', FALSE, FALSE, FALSE, NULL);

    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, budget_min, budget_max, deadline, complexity, kpi_data, status, is_microtask)
    VALUES (bus_u, coffee_c,
        'Синхронизация меню с сервисами доставки (Кофейня «Зерно»)',
        'Автоматическая выгрузка меню и цен в Яндекс.Еду и Delivery Club.',
        'Операции', 'HoReCa',
        ARRAY['Go','API integration'], ARRAY['Go'], 110000, 190000,
        NOW() - INTERVAL '25 days', 'low', kpi_tb1, 'COMPLETED', FALSE)
    RETURNING id INTO tb3;
    UPDATE tasks SET assigned_executor_id = boris_e WHERE id = tb3;
    INSERT INTO matches (task_id, executor_id, match_score, score_coverage, matching_details, status, created_at, responded_at)
    VALUES (tb3, boris_e, 84.00, 80.00, '{"explanation":["Интеграции с внешними API"],"limitations":[]}'::jsonb, 'SELECTED', NOW() - INTERVAL '28 days', NOW() - INTERVAL '28 days' + INTERVAL '5 hours');
    INSERT INTO pilots (task_id, customer_id, executor_id, status, kpi_snapshot, results, agreed_amount, currency, submitted_at, decided_at, first_submitted_at, deadline_exception_reason, nda_accepted, nda_required, is_microtask, mentor_id)
    VALUES (tb3, bus_u, boris_e, 'ACCEPTED', kpi_tb1, res_boris, 140000, 'RUB',
            NOW() - INTERVAL '24 days', NOW() - INTERVAL '20 days', NOW() - INTERVAL '24 days', 'NONE', FALSE, FALSE, FALSE, NULL);

    -- ===================== Второй круг пилотов: repeat_customers =====================
    -- По одной COMPLETED-задаче от каждого заказчика на каждого специалиста:
    -- приглашение создано ПОСЛЕ первого принятого пилота, новый пилот принят
    -- после приглашения — это и есть «повторный заказчик» в Trust Score.
    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, budget_min, budget_max, deadline, complexity, kpi_data, status, is_microtask)
    VALUES (med_u, med_c,
        'Модуль телемедиции (Demo Clinic)',
        'Видеоконсультации и электронные рецепты для повторных пациентов.',
        'Клиентский сервис', 'healthcare',
        ARRAY['Python','FastAPI','LLM'], ARRAY['Python','FastAPI'], 300000, 500000,
        NOW() - INTERVAL '9 days', 'high', kpi_med, 'COMPLETED', FALSE)
    RETURNING id INTO r_med;
    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, budget_min, budget_max, deadline, complexity, kpi_data, status, is_microtask)
    VALUES (ret_u, retail_c,
        'Программа лояльности с ИИ-рекомендациями (Demo Retail)',
        'Персональные рекомендации товаров и динамические скидки на основе истории покупок.',
        'Продажи', 'retail',
        ARRAY['Python','LLM','PostgreSQL'], ARRAY['Python','PostgreSQL'], 250000, 450000,
        NOW() - INTERVAL '9 days', 'high', kpi_ai, 'COMPLETED', FALSE)
    RETURNING id INTO r_ret;
    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, budget_min, budget_max, deadline, complexity, kpi_data, status, is_microtask)
    VALUES (bus_u, coffee_c,
        'Программа лояльности для гостей (Кофейня «Зерно»)',
        'Накопительные скидки и персональные предложения в Telegram-боте.',
        'Продажи', 'HoReCa',
        ARRAY['Python','FastAPI','API integration'], ARRAY['Python','FastAPI'], 150000, 280000,
        NOW() - INTERVAL '9 days', 'medium', kpi_ai, 'COMPLETED', FALSE)
    RETURNING id INTO r_cof;

    -- developer@: SELECTED-матчи и пилоты по всем трём задачам
    UPDATE tasks SET assigned_executor_id = dev_e WHERE id IN (r_med, r_ret, r_cof);
    INSERT INTO matches (task_id, executor_id, match_score, score_coverage, matching_details, status, created_at, responded_at)
    VALUES
        (r_med, dev_e, 89.00, 88.00, '{"explanation":["Повторное приглашение, подтверждённый опыт"],"limitations":[]}'::jsonb, 'SELECTED', NOW() - INTERVAL '12 days', NOW() - INTERVAL '12 days' + INTERVAL '3 hours'),
        (r_ret, dev_e, 88.00, 87.00, '{"explanation":["Повторное приглашение, подтверждённый опыт"],"limitations":[]}'::jsonb, 'SELECTED', NOW() - INTERVAL '12 days', NOW() - INTERVAL '12 days' + INTERVAL '4 hours'),
        (r_cof, dev_e, 87.00, 86.00, '{"explanation":["Повторное приглашение, подтверждённый опыт"],"limitations":[]}'::jsonb, 'SELECTED', NOW() - INTERVAL '12 days', NOW() - INTERVAL '12 days' + INTERVAL '2 hours');
    INSERT INTO pilots (task_id, customer_id, executor_id, status, kpi_snapshot, results, agreed_amount, currency, submitted_at, decided_at, first_submitted_at, deadline_exception_reason, nda_accepted, nda_required, is_microtask, mentor_id)
    VALUES
        (r_med, med_u,   dev_e, 'ACCEPTED', kpi_med, res_med, 190000, 'RUB', NOW() - INTERVAL '11 days', NOW() - INTERVAL '6 days', NOW() - INTERVAL '11 days', 'NONE', FALSE, FALSE, FALSE, NULL),
        (r_ret, ret_u,   dev_e, 'ACCEPTED', kpi_ai,  res_ai,  210000, 'RUB', NOW() - INTERVAL '11 days', NOW() - INTERVAL '6 days', NOW() - INTERVAL '11 days', 'NONE', FALSE, FALSE, FALSE, NULL),
        (r_cof, bus_u,   dev_e, 'ACCEPTED', kpi_ai,  res_ai,  160000, 'RUB', NOW() - INTERVAL '11 days', NOW() - INTERVAL '6 days', NOW() - INTERVAL '11 days', 'NONE', FALSE, FALSE, FALSE, NULL);

    -- anna@: свои задачи от тех же заказчиков
    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, budget_min, budget_max, deadline, complexity, kpi_data, status, is_microtask)
    VALUES (med_u, med_c,
        'ИИ-сортировка обращений (Demo Clinic)',
        'Автоматическая маршрутизация обращений пациентов по отделениям и срочности.',
        'Операции', 'healthcare',
        ARRAY['Python','LLM','FastAPI'], ARRAY['Python','FastAPI'], 170000, 300000,
        NOW() - INTERVAL '9 days', 'medium', kpi_med, 'COMPLETED', FALSE)
    RETURNING id INTO a_med;
    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, budget_min, budget_max, deadline, complexity, kpi_data, status, is_microtask)
    VALUES (ret_u, retail_c,
        'Ответы на отзывы Wildberries (Demo Retail)',
        'Генерация черновиков ответов на отзывы маркетплейса с модерацией.',
        'Клиентский сервис', 'retail',
        ARRAY['Python','LLM'], ARRAY['Python','LLM'], 140000, 240000,
        NOW() - INTERVAL '9 days', 'medium', kpi_retail, 'COMPLETED', FALSE)
    RETURNING id INTO a_ret;
    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, budget_min, budget_max, deadline, complexity, kpi_data, status, is_microtask)
    VALUES (bus_u, coffee_c,
        'Опросы удовлетворённости гостей (Кофейня «Зерно»)',
        'Автоматические опросы после визита с аналитикой NPS по точкам.',
        'Клиентский сервис', 'HoReCa',
        ARRAY['Python','FastAPI','API integration'], ARRAY['Python','FastAPI'], 110000, 200000,
        NOW() - INTERVAL '9 days', 'medium', kpi_ai, 'COMPLETED', FALSE)
    RETURNING id INTO a_cof;
    UPDATE tasks SET assigned_executor_id = anna_e WHERE id IN (a_med, a_ret, a_cof);
    INSERT INTO matches (task_id, executor_id, match_score, score_coverage, matching_details, status, created_at, responded_at)
    VALUES
        (a_med, anna_e, 90.00, 89.00, '{"explanation":["Повторное приглашение"],"limitations":[]}'::jsonb, 'SELECTED', NOW() - INTERVAL '12 days', NOW() - INTERVAL '12 days' + INTERVAL '5 hours'),
        (a_ret, anna_e, 88.00, 87.00, '{"explanation":["Повторное приглашение"],"limitations":[]}'::jsonb, 'SELECTED', NOW() - INTERVAL '12 days', NOW() - INTERVAL '12 days' + INTERVAL '6 hours'),
        (a_cof, anna_e, 87.00, 85.00, '{"explanation":["Повторное приглашение"],"limitations":[]}'::jsonb, 'SELECTED', NOW() - INTERVAL '12 days', NOW() - INTERVAL '12 days' + INTERVAL '4 hours');
    INSERT INTO pilots (task_id, customer_id, executor_id, status, kpi_snapshot, results, agreed_amount, currency, submitted_at, decided_at, first_submitted_at, deadline_exception_reason, nda_accepted, nda_required, is_microtask, mentor_id)
    VALUES
        (a_med, med_u, anna_e, 'ACCEPTED', kpi_med, res_med, 180000, 'RUB', NOW() - INTERVAL '11 days', NOW() - INTERVAL '6 days', NOW() - INTERVAL '11 days', 'NONE', FALSE, FALSE, FALSE, NULL),
        (a_ret, ret_u, anna_e, 'ACCEPTED', kpi_retail, res_retail, 150000, 'RUB', NOW() - INTERVAL '11 days', NOW() - INTERVAL '6 days', NOW() - INTERVAL '11 days', 'NONE', FALSE, FALSE, FALSE, NULL),
        (a_cof, bus_u, anna_e, 'ACCEPTED', kpi_ai, res_ai, 130000, 'RUB', NOW() - INTERVAL '11 days', NOW() - INTERVAL '6 days', NOW() - INTERVAL '11 days', 'NONE', FALSE, FALSE, FALSE, NULL);

    -- boris@: свои задачи от тех же заказчиков
    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, budget_min, budget_max, deadline, complexity, kpi_data, status, is_microtask)
    VALUES (med_u, med_c,
        'Интеграция МИС с лабораториями (Demo Clinic)',
        'Обмен результатами анализов между МИС клиники и лабораторной системой.',
        'Операции', 'healthcare',
        ARRAY['Go','API integration','PostgreSQL'], ARRAY['Go','PostgreSQL'], 200000, 340000,
        NOW() - INTERVAL '9 days', 'medium', kpi_tb1, 'COMPLETED', FALSE)
    RETURNING id INTO b_med;
    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, budget_min, budget_max, deadline, complexity, kpi_data, status, is_microtask)
    VALUES (ret_u, retail_c,
        'Синхронизация остатков с маркетплейсами (Demo Retail)',
        'Автообновление остатков на Ozon и WB из учётной системы.',
        'Операции', 'retail',
        ARRAY['Go','API integration'], ARRAY['Go'], 160000, 280000,
        NOW() - INTERVAL '9 days', 'medium', kpi_tb1, 'COMPLETED', FALSE)
    RETURNING id INTO b_ret;
    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, budget_min, budget_max, deadline, complexity, kpi_data, status, is_microtask)
    VALUES (bus_u, coffee_c,
        'Учёт поставок и списаний (Кофейня «Зерно»)',
        'Учёт ингредиентов и готовой продукции по 4 точкам, списания и отчёты.',
        'Операции', 'HoReCa',
        ARRAY['Go','PostgreSQL'], ARRAY['Go','PostgreSQL'], 120000, 210000,
        NOW() - INTERVAL '9 days', 'medium', kpi_tb1, 'COMPLETED', FALSE)
    RETURNING id INTO b_cof;
    UPDATE tasks SET assigned_executor_id = boris_e WHERE id IN (b_med, b_ret, b_cof);
    INSERT INTO matches (task_id, executor_id, match_score, score_coverage, matching_details, status, created_at, responded_at)
    VALUES
        (b_med, boris_e, 86.00, 84.00, '{"explanation":["Повторное приглашение"],"limitations":[]}'::jsonb, 'SELECTED', NOW() - INTERVAL '12 days', NOW() - INTERVAL '12 days' + INTERVAL '7 hours'),
        (b_ret, boris_e, 87.00, 85.00, '{"explanation":["Повторное приглашение"],"limitations":[]}'::jsonb, 'SELECTED', NOW() - INTERVAL '12 days', NOW() - INTERVAL '12 days' + INTERVAL '5 hours'),
        (b_cof, boris_e, 84.00, 82.00, '{"explanation":["Повторное приглашение"],"limitations":[]}'::jsonb, 'SELECTED', NOW() - INTERVAL '12 days', NOW() - INTERVAL '12 days' + INTERVAL '8 hours');
    INSERT INTO pilots (task_id, customer_id, executor_id, status, kpi_snapshot, results, agreed_amount, currency, submitted_at, decided_at, first_submitted_at, deadline_exception_reason, nda_accepted, nda_required, is_microtask, mentor_id)
    VALUES
        (b_med, med_u, boris_e, 'ACCEPTED', kpi_tb1, res_boris, 175000, 'RUB', NOW() - INTERVAL '11 days', NOW() - INTERVAL '6 days', NOW() - INTERVAL '11 days', 'NONE', FALSE, FALSE, FALSE, NULL),
        (b_ret, ret_u, boris_e, 'ACCEPTED', kpi_tb1, res_boris, 155000, 'RUB', NOW() - INTERVAL '11 days', NOW() - INTERVAL '6 days', NOW() - INTERVAL '11 days', 'NONE', FALSE, FALSE, FALSE, NULL),
        (b_cof, bus_u, boris_e, 'ACCEPTED', kpi_tb1, res_boris, 125000, 'RUB', NOW() - INTERVAL '11 days', NOW() - INTERVAL '6 days', NOW() - INTERVAL '11 days', 'NONE', FALSE, FALSE, FALSE, NULL);

    -- ===================== Каталог: свежие PUBLISHED-задачи =====================
    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, budget_min, budget_max, deadline, complexity, kpi_data, status, is_microtask)
    VALUES (ret_u, retail_c,
        'Интеграция с 1С и маркетплейсами (Demo Retail)',
        'Синхронизация остатков и цен между 1С, сайтом и двумя маркетплейсами. Сейчас обновления вручную, расхождения до 15%.',
        'Операции', 'retail',
        ARRAY['Go','API integration','PostgreSQL'], ARRAY['Go','PostgreSQL'], 200000, 400000,
        NOW() + INTERVAL '50 days', 'medium', kpi_boris, 'PUBLISHED', FALSE)
    RETURNING id INTO tr_cat;

    INSERT INTO matches (task_id, executor_id, match_score, score_coverage, matching_details, status, created_at)
    VALUES (tr_cat, boris_e, 86.00, 82.00,
        '{"criteria":{},"explanation":["Опыт интеграций и API для ритейла"],"limitations":[],"scoring_model":"v1"}'::jsonb, 'INVITED', NOW() - INTERVAL '12 hours');

    INSERT INTO tasks (customer_id, company_id, title, description, category, industry, required_skills, technologies, budget_min, budget_max, deadline, complexity, kpi_data, status, is_microtask)
    VALUES (med_u, med_c,
        'Система напоминаний пациентам (Demo Clinic)',
        'Автоматические напоминания о приёме в Telegram/WhatsApp, подтверждение или перенос записи.',
        'Клиентский сервис', 'healthcare',
        ARRAY['Python','FastAPI','API integration'], ARRAY['Python','FastAPI'], 150000, 280000,
        NOW() + INTERVAL '40 days', 'medium', kpi_med, 'PUBLISHED', FALSE)
    RETURNING id INTO tm_cat;

    -- boris: отвеченное приглашение на каталожную задачу (timely_invitation_response)
    INSERT INTO matches (task_id, executor_id, match_score, score_coverage, matching_details, status, created_at, responded_at, closed_at)
    VALUES (tm_cat, boris_e, 78.00, 75.00,
        '{"explanation":["Приглашение по специализации"],"limitations":["Загрузка"],"scoring_model":"v1"}'::jsonb,
        'DECLINED', NOW() - INTERVAL '2 days', NOW() - INTERVAL '2 days' + INTERVAL '4 hours', NOW() - INTERVAL '2 days' + INTERVAL '4 hours');

    -- ===================== Эскроу RELEASED для всех принятых пилотов =====================
    INSERT INTO simulated_escrows (pilot_id, amount, currency, status, commission_amount, payout_amount)
    SELECT p.id, p.agreed_amount, p.currency, 'RELEASED',
           ROUND(p.agreed_amount * 0.12, 2), ROUND(p.agreed_amount * 0.88, 2)
    FROM pilots p WHERE p.status = 'ACCEPTED';

    -- ===================== NDA для пилотов с nda_required =====================
    INSERT INTO nda_agreements (pilot_id, customer_id, executor_id, status, accepted_by_customer_at, accepted_by_executor_at, document_reference)
    SELECT p.id, p.customer_id, p.executor_id, 'ACCEPTED',
           p.decided_at, p.decided_at, 'NDA-VECTOR-DEMO-HIST'
    FROM pilots p WHERE p.nda_required = TRUE AND p.status = 'ACCEPTED';

    -- ===================== События пилотов =====================
    INSERT INTO pilot_events (pilot_id, actor_id, event_type, details, created_at)
    SELECT p.id, p.customer_id, 'PILOT_CREATED', ('{"agreed_amount":' || p.agreed_amount || '}')::jsonb, p.submitted_at - INTERVAL '1 day'
    FROM pilots p WHERE p.status = 'ACCEPTED';

    INSERT INTO pilot_events (pilot_id, actor_id, event_type, details, created_at)
    SELECT p.id, ep.user_id, 'RESULTS_SUBMITTED', ('{"kpi_count":' || jsonb_array_length(p.results) || '}')::jsonb, p.submitted_at
    FROM pilots p JOIN executor_profiles ep ON ep.id = p.executor_id
    WHERE p.status = 'ACCEPTED' AND p.results IS NOT NULL;

    INSERT INTO pilot_events (pilot_id, actor_id, event_type, details, created_at)
    SELECT p.id, p.customer_id, 'RESULT_ACCEPTED', '{"decision":"accept"}'::jsonb, p.decided_at
    FROM pilots p WHERE p.status = 'ACCEPTED';

    INSERT INTO pilot_events (pilot_id, actor_id, event_type, details, created_at)
    SELECT p.id, p.customer_id, 'NDA_ACCEPTED', '{}'::jsonb, p.decided_at
    FROM pilots p WHERE p.status = 'ACCEPTED' AND p.nda_accepted = TRUE;

    -- ===================== События доверия =====================
    INSERT INTO trust_events (pilot_id, task_id, executor_id, customer_id, event_type, event_data, created_at)
    SELECT p.id, p.task_id, p.executor_id, p.customer_id, 'PILOT_ACCEPTED',
           jsonb_build_object('kpi_snapshot', p.kpi_snapshot, 'results', p.results, 'deadline_exception_reason', p.deadline_exception_reason),
           p.decided_at
    FROM pilots p WHERE p.status = 'ACCEPTED';

    -- ===================== Отзывы =====================
    INSERT INTO reviews (pilot_id, task_id, author_id, author_role, subject_type, subject_id, rating, text)
    SELECT p.id, p.task_id, p.customer_id, 'customer', 'executor', p.executor_id, 5,
           'Ассистент превысил целевые KPI, коммуникация на высоте. Рекомендую.'
    FROM pilots p WHERE p.task_id = td1;
    INSERT INTO reviews (pilot_id, task_id, author_id, author_role, subject_type, subject_id, rating, text)
    SELECT p.id, p.task_id, p.customer_id, 'customer', 'executor', p.executor_id, 5,
           'Платформа отзывов работает стабильно, дайджесты экономят время категории.'
    FROM pilots p WHERE p.task_id = td2;
    INSERT INTO reviews (pilot_id, task_id, author_id, author_role, subject_type, subject_id, rating, text)
    SELECT p.id, p.task_id, p.customer_id, 'customer', 'executor', p.executor_id, 5,
           'Черновики ответов точные, модерация занимает минуты. Отличный пилот.'
    FROM pilots p WHERE p.task_id = ta1;
    INSERT INTO reviews (pilot_id, task_id, author_id, author_role, subject_type, subject_id, rating, text)
    SELECT p.id, p.task_id, p.customer_id, 'customer', 'executor', p.executor_id, 4,
           'Бот записывает корректно, пара нюансов с переносом приёма исправлены в ходе пилота.'
    FROM pilots p WHERE p.task_id = ta2;
    INSERT INTO reviews (pilot_id, task_id, author_id, author_role, subject_type, subject_id, rating, text)
    SELECT p.id, p.task_id, p.customer_id, 'customer', 'executor', p.executor_id, 4,
           'API быстрый и стабильный, документация полная. Небольшая задержка на старте.'
    FROM pilots p WHERE p.task_id = tb1;
    INSERT INTO reviews (pilot_id, task_id, author_id, author_role, subject_type, subject_id, rating, text)
    SELECT p.id, p.task_id, p.customer_id, 'customer', 'executor', p.executor_id, 5,
           'Вера с наставником закрыла задачу точно в срок и бюджет. Микрозадача — идеально.'
    FROM pilots p WHERE p.task_id = t4;
    INSERT INTO reviews (pilot_id, task_id, author_id, author_role, subject_type, subject_id, rating, text)
    SELECT p.id, p.task_id, p.customer_id, 'customer', 'executor', p.executor_id, 5,
           'Бот отвечает быстро и по делу, предзаказы работают без сбоев.'
    FROM pilots p WHERE p.task_id = td3;
    INSERT INTO reviews (pilot_id, task_id, author_id, author_role, subject_type, subject_id, rating, text)
    SELECT p.id, p.task_id, p.customer_id, 'customer', 'executor', p.executor_id, 5,
           'Дайджест пришёл в срок, рекомендации по меню пригодились.'
    FROM pilots p WHERE p.task_id = ta3;
    INSERT INTO reviews (pilot_id, task_id, author_id, author_role, subject_type, subject_id, rating, text)
    SELECT p.id, p.task_id, p.customer_id, 'customer', 'executor', p.executor_id, 5,
           'API слотов работает стабильно, интеграция заняла один день.'
    FROM pilots p WHERE p.task_id = tb2;
    INSERT INTO reviews (pilot_id, task_id, author_id, author_role, subject_type, subject_id, rating, text)
    SELECT p.id, p.task_id, p.customer_id, 'customer', 'executor', p.executor_id, 4,
           'Синхронизация меню поднялась быстро, поддержка на связи.'
    FROM pilots p WHERE p.task_id = tb3;

    -- ===================== Уведомления =====================
    INSERT INTO notifications (user_id, type, title, message, link, is_read, created_at)
    VALUES
        -- владельцу: непрочитанные для «живого» вида
        (bus_u, 'message', 'Новое сообщение', 'Дмитрий Волков ответил в переписке по задаче «Автоответы на негативные отзывы».', '/request/' || t2::text, FALSE, NOW() - INTERVAL '1 day'),
        (bus_u, 'match', 'Новый отклик на задачу', 'Дмитрий Волков принял приглашение по задаче «Автоответы на негативные отзывы в мессенджерах».', '/request/' || t2::text, FALSE, NOW() - INTERVAL '2 days'),
        (bus_u, 'pilot', 'Пилот запущен', 'Пилот «ИИ-модерация пользовательского контента» активен. Ожидается подписание NDA.', '/request/' || t3::text, TRUE, NOW() - INTERVAL '1 day'),
        (bus_u, 'system', 'Приглашения отправлены', 'По задаче «Платформа для централизованного управления отзывами» приглашены 2 специалиста.', '/request/' || t1::text, TRUE, NOW() - INTERVAL '1 day'),
        (bus_u, 'review', 'Пилот завершён', 'Микрозадача «Парсер акций конкурентов» принята. Результаты и выплата зафиксированы.', '/request/' || t4::text, TRUE, NOW() - INTERVAL '8 days'),
        -- исполнителю developer@
        (dev_u, 'invite', 'Новое приглашение на проект', 'Вас пригласили на задачу «Платформа для централизованного управления отзывами» (Кофейня «Зерно»).', '/opportunity/' || t1::text, FALSE, NOW() - INTERVAL '1 day'),
        (dev_u, 'match', 'Отклик принят', 'Ваш отклик по задаче «Автоответы на негативные отзывы в мессенджерах» принят заказчиком.', '/opportunity/' || t2::text, TRUE, NOW() - INTERVAL '2 days'),
        (dev_u, 'pilot', 'Пилот активен', 'Пилот «ИИ-модерация пользовательского контента» запущен. Подпишите NDA и приступайте к работам.', '/opportunity/' || t3::text, FALSE, NOW() - INTERVAL '1 day'),
        (dev_u, 'system', 'Результат принят', 'Заказчик принял результаты пилота «Система сбора и анализа отзывов». Выплата разблокирована.', '/opportunity/' || td2::text, TRUE, NOW() - INTERVAL '41 days'),
        -- anna: приглашение на каталожную задачу
        (anna_u, 'invite', 'Новое приглашение на проект', 'Вас пригласили на задачу «Интеграция с 1С и маркетплейсами» (Demo Retail).', '/opportunity/' || tr_cat::text, FALSE, NOW() - INTERVAL '12 hours');

    -- ===================== Завершённая AI-диагностика =====================
    INSERT INTO diagnostics (company_id, user_id, status, business_context, result_data, task_draft, ai_source, completed_at)
    VALUES (coffee_c, bus_u, 'COMPLETED', '{}'::jsonb,
        '{"summary":"ИИ-ассистент для сбора и реакции на отзывы из 2ГИС, Яндекс.Карт и WhatsApp","confidence":"high"}'::jsonb,
        '{
            "title": "Платформа сбора и анализа отзывов клиентов",
            "problem_description": "Отзывы клиентов разбросаны по 2ГИС, Яндекс.Картам и WhatsApp. Негативные отзывы узнаём с задержкой 3-4 дня, отвечаем вручную.",
            "goal": "Единая лента отзывов с классификацией тональности, мгновенные уведомления о негативе и черновики ответов для менеджеров.",
            "functional_requirements": [
                "Сбор отзывов из 2ГИС API и Яндекс.Карт",
                "Парсинг и классификация отзывов из WhatsApp",
                "Классификация тональности и тематик (LLM)",
                "Уведомления менеджеру о негативных отзывах",
                "Черновики ответов на утверждение"
            ],
            "expected_result": "Время реакции на негатив — до 2 часов вместо 3-4 дней; 80% ответов — черновики ИИ.",
            "technology_approach": ["Python + FastAPI", "LLM для классификации и черновиков", "PostgreSQL", "Интеграции по API"],
            "acceptance_criteria": ["Отзывы из всех каналов в единой ленте", "Уведомление о негативе в течение 15 минут", "Черновик ответа генерируется автоматически"],
            "kpis": [{"name":"Время реакции на негатив","unit":"часов","baseline":72,"target":2,"direction":"decrease"}],
            "limitations": ["Автоотправка ответов исключена — только черновики на модерации"],
            "estimated_timeline": "18–29 календ. дн.",
            "estimated_budget": "272 500–468 000 ₽",
            "estimate_rationale": "Оценка по плану из 6 задач: сборщики интеграций, LLM-слой классификации, модерация и отчётность. Ставки подтверждены данными платформы.",
            "required_resources": ["Доступ к API 2ГИС и Яндекс.Карт", "WhatsApp Business API"]
        }'::jsonb,
        'gigachat', NOW() - INTERVAL '3 hours');

    INSERT INTO diagnostic_messages (diagnostic_id, sender_type, content, created_at)
    SELECT d.id, 'user', 'У нас 4 кофейни. Отзывы собираем в 2ГИС, Яндекс.Картах и WhatsApp — негатив узнаём через 3-4 дня, отвечаем вручную. Хотим ИИ, который будет собирать всё в одно место и помогать отвечать.', NOW() - INTERVAL '3 hours' + INTERVAL '1 minute'
    FROM diagnostics d WHERE d.user_id = bus_u ORDER BY d.created_at DESC LIMIT 1;
    INSERT INTO diagnostic_messages (diagnostic_id, sender_type, content, created_at)
    SELECT d.id, 'assistant', 'Понял задачу: единая платформа сбора отзывов с LLM-классификацией тональности и черновиками ответов. Уточню детали: какой канал сейчас даёт больше всего негатива и есть ли доступ к API площадок?', NOW() - INTERVAL '3 hours' + INTERVAL '2 minutes'
    FROM diagnostics d WHERE d.user_id = bus_u ORDER BY d.created_at DESC LIMIT 1;
    INSERT INTO diagnostic_messages (diagnostic_id, sender_type, content, created_at)
    SELECT d.id, 'user', 'Больше всего негатива в Яндекс.Картах — про очередь и качество кофе. Доступ к API есть, WhatsApp — через Business API.', NOW() - INTERVAL '3 hours' + INTERVAL '3 minutes'
    FROM diagnostics d WHERE d.user_id = bus_u ORDER BY d.created_at DESC LIMIT 1;
    INSERT INTO diagnostic_messages (diagnostic_id, sender_type, content, created_at)
    SELECT d.id, 'assistant', 'Отлично, данных достаточно. Собрал техническое задание: сбор из трёх каналов, LLM-классификация, уведомления о негативе за 15 минут и черновики ответов на модерации. Ориентировочный бюджет 272 500–468 000 ₽, сроки 18–29 дней. Хотите, оформлю как задачу на платформе?', NOW() - INTERVAL '3 hours' + INTERVAL '4 minutes'
    FROM diagnostics d WHERE d.user_id = bus_u ORDER BY d.created_at DESC LIMIT 1;
    INSERT INTO diagnostic_messages (diagnostic_id, sender_type, content, created_at)
    SELECT d.id, 'user', 'Да, давайте.', NOW() - INTERVAL '3 hours' + INTERVAL '5 minutes'
    FROM diagnostics d WHERE d.user_id = bus_u ORDER BY d.created_at DESC LIMIT 1;
END $$;
