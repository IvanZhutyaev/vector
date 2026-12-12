-- Экономика платформы (ТЗ 1.1 §27): комиссия с пилота в симуляции эскроу
-- и оценка стоимости AI-запросов для юнит-экономики.

ALTER TABLE simulated_escrows
    ADD COLUMN IF NOT EXISTS commission_amount NUMERIC(12,2),
    ADD COLUMN IF NOT EXISTS payout_amount NUMERIC(12,2);

ALTER TABLE ai_usage_logs
    ADD COLUMN IF NOT EXISTS estimated_cost NUMERIC(14,6),
    ADD COLUMN IF NOT EXISTS cost_currency CHAR(3) NOT NULL DEFAULT 'RUB';
