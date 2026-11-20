-- Первая миграция: создание таблицы пользователей
-- Запускается автоматически при первом старте PostgreSQL через docker-compose

CREATE TABLE IF NOT EXISTS users (
    id         SERIAL PRIMARY KEY,
    name       VARCHAR(255) NOT NULL,
    email      VARCHAR(255) NOT NULL UNIQUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Тестовые данные
INSERT INTO users (name, email) VALUES
    ('Аня', 'anya@example.com'),
    ('Коля', 'kolya@example.com')
ON CONFLICT (email) DO NOTHING;
