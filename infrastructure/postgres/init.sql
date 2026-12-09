CREATE DATABASE investing;

\connect investing

CREATE TABLE IF NOT EXISTS users (
	id SERIAL PRIMARY KEY,
    email VARCHAR(256) UNIQUE NOT NULL
);

CREATE TABLE IF NOT EXISTS accounts (
	id SERIAL PRIMARY KEY,
    name VARCHAR(256) NOT NULL,
	start_balance numeric(38, 2) NOT NULL DEFAULT 0,
    monthly_savings numeric(38, 2) NOT NULL DEFAULT 0,
    interest numeric(5, 4) NOT NULL DEFAULT 0,
    years int NOT NULL DEFAULT 0,
    userId BIGINT REFERENCES users(id)
);

INSERT INTO users (email)
VALUES	('test@user.de');
