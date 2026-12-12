-- Верификация сторон (ТЗ: проверка бизнеса заказчика и исполнителя).
-- У заказчика: ИНН компании и статус верификации.
-- У исполнителя: ИНН (самозанятый/ИП) и ссылка на портфолио для модерации.

ALTER TABLE companies
    ADD COLUMN IF NOT EXISTS inn VARCHAR(12),
    ADD COLUMN IF NOT EXISTS verification_status VARCHAR(20) NOT NULL DEFAULT 'unverified',
    ADD COLUMN IF NOT EXISTS verification_note TEXT;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'companies_verification_status_check'
    ) THEN
        ALTER TABLE companies
            ADD CONSTRAINT companies_verification_status_check
            CHECK (verification_status IN ('unverified', 'pending', 'verified', 'rejected'));
    END IF;
END $$;

ALTER TABLE executor_profiles
    ADD COLUMN IF NOT EXISTS inn VARCHAR(12),
    ADD COLUMN IF NOT EXISTS portfolio_url VARCHAR(500);
