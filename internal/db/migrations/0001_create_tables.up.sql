CREATE SCHEMA IF NOT EXISTS public;
GRANT ALL ON SCHEMA public TO gymbo;
-- Таблица users: тренеры и клиенты
CREATE TABLE users (
                       id BIGINT PRIMARY KEY,
                       username TEXT,
                       role TEXT,
                       name TEXT NOT NULL,
                       created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Ограничение для поля role
ALTER TABLE users
    ADD CONSTRAINT users_role_check
        CHECK (role IS NULL OR role IN ('trainer', 'client'));

-- Таблица trainer_clients: связь тренер ↔ клиент
CREATE TABLE trainer_clients (
                                 trainer_id BIGINT REFERENCES users(id) ON DELETE CASCADE,
                                 client_id BIGINT REFERENCES users(id) ON DELETE CASCADE,
                                 created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                                 PRIMARY KEY (trainer_id, client_id)
);

-- Таблица workouts: тренировки
CREATE TABLE workouts (
                          id SERIAL PRIMARY KEY,
                          user_id BIGINT REFERENCES users(id) ON DELETE CASCADE,
                          author_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
                          date DATE NOT NULL,
                          notes TEXT,
                          created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

create unique index workouts_date_user_id_uindex
    on workouts (date, user_id);

-- Таблица weight_logs: логи веса
CREATE TABLE weight_logs (
                             id SERIAL PRIMARY KEY,
                             user_id BIGINT REFERENCES users(id) ON DELETE CASCADE,
                             date DATE NOT NULL,
                             weight FLOAT NOT NULL,
                             created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Таблица meal_plans: планы питания
CREATE TABLE meal_plans (
                            id SERIAL PRIMARY KEY,
                            user_id BIGINT REFERENCES users(id) ON DELETE CASCADE,
                            date DATE NOT NULL,
                            description TEXT NOT NULL,
                            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);