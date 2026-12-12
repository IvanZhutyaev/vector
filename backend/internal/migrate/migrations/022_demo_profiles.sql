-- Демо-профили исполнителей: портфолио и ИНН, чтобы карточки специалистов
-- не выглядели пустыми на тех-чекпоинте.

UPDATE executor_profiles ep
SET portfolio_url = 'https://github.com/demo-vector/anna-ai-assistant',
    inn = '771234567890'
FROM users u
WHERE u.id = ep.user_id AND u.email = 'anna@demo-ai.example'
  AND (ep.portfolio_url IS NULL OR ep.portfolio_url = '');

UPDATE executor_profiles ep
SET portfolio_url = 'https://github.com/demo-vector/boris-backend',
    inn = '500100732259'
FROM users u
WHERE u.id = ep.user_id AND u.email = 'boris@demo-ai.example'
  AND (ep.portfolio_url IS NULL OR ep.portfolio_url = '');

UPDATE executor_profiles ep
SET portfolio_url = 'https://github.com/demo-vector/vera-junior'
FROM users u
WHERE u.id = ep.user_id AND u.email = 'vera@demo-ai.example'
  AND (ep.portfolio_url IS NULL OR ep.portfolio_url = '');
