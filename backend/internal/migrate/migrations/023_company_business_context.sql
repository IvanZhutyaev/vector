-- Профильные данные заказчика из регистрации (процесс, сложность, цель, тип бизнеса).
-- Используются AI-диагностикой, чтобы не переспрашивать известное.
ALTER TABLE companies ADD COLUMN IF NOT EXISTS business_context JSONB;
