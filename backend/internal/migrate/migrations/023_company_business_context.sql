-- Профильные данные заказчика из регистрации (процесс, сложность, цель, тип бизнеса).
-- Используются AI-диагностикой, чтобы не переспрашивать известное.
ALTER TABLE companies ADD COLUMN IF NOT EXISTS business_context JSONB;

-- Демо-контекст для сид-компаний: ИИ-диагностика сразу знает бизнес.
UPDATE companies SET business_context = '{"business_type":"сеть кофеен","process":"отзывы обрабатывают 2 менеджера вручную в 2ГИС и Яндекс.Картах","challenge":"около 60 отзывов в неделю, до 2 часов в день на магазин","goal":"автоматически закрывать типовые отзывы, сложные эскалировать менеджеру"}'::jsonb
WHERE name = 'Demo Cafe' AND business_context IS NULL;
UPDATE companies SET business_context = '{"business_type":"сеть розничных магазинов","process":"вопросы покупателей в чатах и на кассах обрабатывают продавцы-консультанты","challenge":"нет единого окна ответов, повторяющиеся вопросы про наличие и доставку","goal":"быстрые ответы на типовые вопросы покупателей на всех площадках"}'::jsonb
WHERE name = 'Demo Retail' AND business_context IS NULL;
UPDATE companies SET business_context = '{"business_type":"сеть стоматологических клиник","process":"запись пациентов ведётся по телефону и в регистратуре","challenge":"много однотипных звонков о расписании и подготовке к приёму","goal":"ассистент, который записывает пациентов и отвечает на вопросы о расписании"}'::jsonb
WHERE name = 'Demo Clinic' AND business_context IS NULL;
UPDATE companies SET business_context = '{"business_type":"автосервис","process":"запись на сервис по телефону, подтверждения вручную","challenge":"пропущенные звонки и забытые напоминания клиентам","goal":"автозапись и напоминания о визите"}'::jsonb
WHERE name = 'Demo Auto' AND business_context IS NULL;
