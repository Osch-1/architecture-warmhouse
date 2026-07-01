-- Примечание: База данных 'smarthome' уже создана через переменную окружения POSTGRES_DB
-- Этот скрипт выполняется в контексте этой базы данных

-- Создание таблицы датчиков
CREATE TABLE IF NOT EXISTS sensors (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    type VARCHAR(50) NOT NULL,
    location VARCHAR(100) NOT NULL,
    value FLOAT DEFAULT 0,
    unit VARCHAR(20),
    status VARCHAR(20) NOT NULL DEFAULT 'inactive',
    last_updated TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Создание индексов для частых запросов
CREATE INDEX IF NOT EXISTS idx_sensors_type ON sensors(type);
CREATE INDEX IF NOT EXISTS idx_sensors_location ON sensors(location);
CREATE INDEX IF NOT EXISTS idx_sensors_status ON sensors(status);

-- Вставка тестовых данных
-- Примечание: Данные будут вставлены только при первом запуске или после сброса базы данных
INSERT INTO sensors (name, type, location, value, unit, status) VALUES
    ('Датчик температуры гостиной', 'temperature', 'Гостиная', 22.5, '°C', 'active'),
    ('Датчик температуры спальни', 'temperature', 'Спальня', 20.0, '°C', 'active'),
    ('Датчик температуры кухни', 'temperature', 'Кухня', 23.2, '°C', 'active'),
    ('Датчик температуры ванной', 'temperature', 'Ванная', 21.8, '°C', 'inactive'),
    ('Датчик температуры офиса', 'temperature', 'Офис', 19.5, '°C', 'active');