package persistence

import (
	"context"
	"database/sql"
	"log/slog"

	"golang.org/x/crypto/bcrypt"
)

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Login(ctx context.Context, email, password string) error {
	var passwordHash string
	query := "SELECT password_hash FROM users WHERE email = $1"
	err := s.db.QueryRowContext(ctx, query, email).Scan(&passwordHash)
	if err != nil {
		return err
	}

	err = bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password))
	if err != nil {
		return err //errors.New("Nutzerdaten falsch")
	}
	return nil
}

func (s *Store) CreateAccount(ctx context.Context, name string) (Account, error) {
	var accountId int
	err := s.db.QueryRowContext(ctx, "INSERT INTO accounts (name, userId) VALUES ($1, $2) RETURNING id", name, 1).Scan(&accountId)
	if err != nil {
		return Account{}, err
	}
	return NewAccount(accountId, name, 0, 0, 0, 0), nil
}

func (s *Store) UpdateAccount(ctx context.Context, id int, name string, startBalance float64, monthlySavings float64, interest float64, years int) (Account, error) {
	sqlStatement := `
		UPDATE accounts
		SET name = $2, start_balance = $3, monthly_savings = $4, interest = $5, years = $6
		WHERE id = $1
	`
	_, err := s.db.ExecContext(ctx, sqlStatement, id, name, startBalance, monthlySavings, interest, years)
	if err != nil {
		return Account{}, err
	}

	return s.LoadAccount(ctx, id)
}

func (s *Store) DeleteAccount(ctx context.Context, accountId int) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM accounts WHERE id = $1", accountId)
	if err != nil {
		return err
	}
	return nil
}

func (s *Store) LoadAccount(ctx context.Context, accountId int) (Account, error) {
	sqlStatement := `
		SELECT a.id, a.name, a.start_balance, a.monthly_savings, a.interest, a.years
		FROM accounts a
		WHERE a.id = $1 AND a.userId = $2
	`
	row := s.db.QueryRowContext(ctx, sqlStatement, accountId, 1)

	var id int
	var name string
	var startBalance float64
	var monthlySavings float64
	var interest float64
	var years int

	err := row.Scan(&id, &name, &startBalance, &monthlySavings, &interest, &years)
	return NewAccount(id, name, startBalance, monthlySavings, interest, years), err
}

func (s *Store) LoadAccounts(ctx context.Context) ([]Account, error) {
	sqlStatement := `
		SELECT a.id, a.name, a.start_balance, a.monthly_savings, a.interest, a.years
		FROM accounts a
		WHERE a.userId = $1
		ORDER BY a.id
	`
	rows, err := s.db.QueryContext(ctx, sqlStatement, 1)
	if err != nil {
		slog.WarnContext(ctx, "got an error "+err.Error())
		return nil, err
	}
	defer rows.Close()

	accounts := make([]Account, 0)

	for rows.Next() {
		var id int
		var name string
		var startBalance float64
		var monthlySavings float64
		var interest float64
		var years int

		rows.Scan(&id, &name, &startBalance, &monthlySavings, &interest, &years)
		accounts = append(accounts, NewAccount(id, name, startBalance, monthlySavings, interest, years))
	}

	return accounts, rows.Err()
}
