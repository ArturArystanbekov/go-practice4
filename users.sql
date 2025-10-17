CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    balance DECIMAL(10,2) DEFAULT 0
);

INSERT INTO users (name, email, balance)
VALUES
('Artur', 'artur@example.com', 1000.00),
('Aidar', 'aidar@example.com', 500.00),
('Dana', 'dana@example.com', 750.00);
