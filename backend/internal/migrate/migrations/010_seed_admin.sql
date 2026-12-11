-- Демо-администратор платформы для презентации (пароль: admin123)
INSERT INTO users (email, password_hash, first_name, last_name, role, status)
VALUES ('admin@vector.demo', '$2a$10$oA0IgP8KSqPV9Hor6UlzoOyTHZAC7C65lk8oIcx/I0rOjWiwZ7ryK', 'Platform', 'Admin', 'admin', 'active')
ON CONFLICT (email) DO NOTHING;

-- DOWN
DELETE FROM users WHERE email = 'admin@vector.demo';
