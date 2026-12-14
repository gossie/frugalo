-- CREATE DATABASE investing;

\connect investing

CREATE TABLE IF NOT EXISTS users (
	id SERIAL PRIMARY KEY,
    email VARCHAR(256) UNIQUE NOT NULL,
    password_hash VARCHAR(256) NOT NULL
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



INSERT INTO users (email, password_hash)
VALUES	('test@user.de', '$2a$12$Xk6MdiWBwJrUbE.AY17egusrH4GAqdQT.EYTWsHQ4HshbbluXBEXW');
