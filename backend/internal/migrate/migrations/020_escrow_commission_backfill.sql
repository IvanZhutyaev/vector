-- Демо-данные: бэкфилл комиссии для эскроу, закрытых до появления колонок
-- commission_amount/payout_amount (миграция 017). Ставка платформы 12%.

UPDATE simulated_escrows
SET commission_amount = ROUND(amount * 0.12, 2),
    payout_amount     = ROUND(amount * 0.88, 2)
WHERE status = 'RELEASED' AND commission_amount IS NULL;
