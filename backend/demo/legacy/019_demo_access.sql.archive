-- Демо-доступ и данные для тех-чекпоинта.
-- Пароли демо-аккаунтов: demo1234 (bcrypt).
-- Одна компания уходит на модерацию верификации — для показа очереди в админке.

UPDATE users SET password_hash = '$2a$10$d60HTCu0qydOiIqbUdwuqePTqxhWS8tSkRPV.jI6FCMx2t.fZlv7.'
WHERE email IN (
    'demo@cafe.example',
    'anna@demo-ai.example',
    'boris@demo-ai.example',
    'vera@demo-ai.example',
    'retail@demo.example',
    'med@demo.example',
    'auto@demo.example'
);

UPDATE companies c
SET inn = '7707083893', verification_status = 'pending'
FROM users u
WHERE u.id = c.owner_id AND u.email = 'retail@demo.example';
