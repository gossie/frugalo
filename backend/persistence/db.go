package persistence

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"math"

	"github.com/gossie/investing/api"
)

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func currency(value float64) string {
	return fmt.Sprintf("%.2f €", math.Round(value*100.0)/100.0)
}

func (s *Store) Calculate(ctx context.Context, startBalance, monthlySavings, interest float64, numberOfYears int) []api.Year {
	years := make([]api.Year, 0, numberOfYears)
	currentBalance := startBalance
	for year := 0; year < numberOfYears; year++ {
		for range 12 {
			currentBalance += monthlySavings
			currentBalance = currentBalance + (currentBalance*interest)/12
		}
		years = append(years, api.Year{Counter: year + 1, Balance: currency(currentBalance)})
	}
	return years
}

func (s *Store) CreateAccount(ctx context.Context, name string) (Account, error) {
	var accountId int
	err := s.db.QueryRowContext(ctx, "INSERT INTO accounts (name, userId) VALUES ($1, $2) RETURNING id", name, 1).Scan(&accountId)
	if err != nil {
		return Account{}, err
	}
	return NewAccount(accountId, name, 0), nil
}

func (s *Store) DeleteAccount(ctx context.Context, accountId string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM accounts WHERE id = $1", accountId)
	if err != nil {
		return err
	}
	return nil
}

func (s *Store) LoadAccount(ctx context.Context, accountId string) (Account, error) {
	sqlStatement := `
		SELECT a.id, a.name, a.balance
		FROM accounts a
		WHERE a.id = $1 AND a.userId = $2
	`
	row := s.db.QueryRowContext(ctx, sqlStatement, accountId, 1)

	var id int
	var name string
	var balance float64

	err := row.Scan(&id, &name, &balance)
	return NewAccount(id, name, balance), err
}

func (s *Store) LoadAccounts(ctx context.Context) ([]Account, error) {
	sqlStatement := `
		SELECT a.id, a.name, a.balance
		FROM accounts a
		WHERE a.userId = $1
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
		var balance float64

		rows.Scan(&id, &name, &balance)
		accounts = append(accounts, NewAccount(id, name, balance))
	}

	return accounts, rows.Err()
}
