CREATE DATABASE investing;

\connect investing

CREATE TABLE users (
	id SERIAL PRIMARY KEY,
    email VARCHAR(256) UNIQUE NOT NULL
);

CREATE TABLE accounts (
	id SERIAL PRIMARY KEY,
    name VARCHAR(256) NOT NULL,
	balance BIGINT NOT NULL,
    userId INT REFERENCES users(id)
);

INSERT INTO users (email)
VALUES	('test@user.de');

INSERT INTO accounts (name, balance, userId)
VALUES	('Depot', 350000, 1),
	('Tagesgeld', 150000, 1),
	('Testgeld', 50000, 1),
	('Bitcoin', 10000, 1);