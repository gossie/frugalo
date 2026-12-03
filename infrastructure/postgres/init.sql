CREATE DATABASE investing;

\connect investing

CREATE TABLE IF NOT EXISTS users (
	id SERIAL PRIMARY KEY,
    email VARCHAR(256) UNIQUE NOT NULL
);

CREATE TABLE IF NOT EXISTS accounts (
	id SERIAL PRIMARY KEY,
    name VARCHAR(256) NOT NULL,
	balance BIGINT NOT NULL DEFAULT 0,
    userId INT REFERENCES users(id)
);

INSERT INTO users (email)
VALUES	('test@user.de');
