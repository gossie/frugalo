package persistence

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"uuid"

	"golang.org/x/crypto/bcrypt"
)

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) CreateUser(ctx context.Context, email, password string) error {
	slog.InfoContext(ctx, "create new user")
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return err
	}

	sqlStatement := "INSERT INTO users (email, password_hash) VALUES ($1, $2)"
	_, err = s.db.ExecContext(ctx, sqlStatement, email, passwordHash)
	return err
}

func (s *Store) Login(ctx context.Context, email, password string) (string, error) {
	var passwordHash string
	query := "SELECT password_hash FROM users WHERE email = $1"
	err := s.db.QueryRowContext(ctx, query, email).Scan(&passwordHash)
	if err != nil {
		return "", err
	}

	err = bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password))
	if err != nil {
		return "", err //errors.New("Nutzerdaten falsch")
	}

	sessionId := uuid.New().String()
	sqlStatement := `
		UPDATE users
		SET session_id = $2
		WHERE email = $1
	`
	_, err = s.db.ExecContext(ctx, sqlStatement, email, sessionId)
	return sessionId, err
}

func (s *Store) Logout(ctx context.Context) error {
	userId := ctx.Value("userId")
	slog.InfoContext(ctx, fmt.Sprintf("logging out user with ID %v", userId))

	sqlStatement := `
		UPDATE users
		SET session_id = NULL
		WHERE id = $1
	`
	_, err := s.db.ExecContext(ctx, sqlStatement, userId)
	return err
}

func (s *Store) UserId(ctx context.Context, sessionId string) (int, error) {
	var userId int
	err := s.db.QueryRowContext(ctx, "SELECT id FROM users WHERE session_id = $1", sessionId).Scan(&userId)
	return userId, err
}

func (s *Store) CreateAccount(ctx context.Context, name string) (Account, error) {
	var accountId int
	err := s.db.QueryRowContext(ctx, "INSERT INTO accounts (name, user_id) VALUES ($1, $2) RETURNING id", name, ctx.Value("userId")).Scan(&accountId)
	if err != nil {
		return Account{}, err
	}
	return NewAccount(accountId, name, 0, 0, 0, 0), nil
}

func (s *Store) UpdateAccount(ctx context.Context, id int, name string, startBalance float64, monthlySavings float64, interest float64, years int) (Account, error) {
	sqlStatement := `
		UPDATE accounts
		SET name = $3, start_balance = $4, monthly_savings = $5, interest = $6, years = $7
		WHERE id = $1 AND user_id = $2
	`
	_, err := s.db.ExecContext(ctx, sqlStatement, id, ctx.Value("userId"), name, startBalance, monthlySavings, interest, years)
	if err != nil {
		return Account{}, err
	}

	return s.LoadAccount(ctx, id)
}

func (s *Store) DeleteAccount(ctx context.Context, accountId int) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM accounts WHERE id = $1 AND user_id = $2", accountId, ctx.Value("userId"))
	if err != nil {
		return err
	}
	return nil
}

func (s *Store) LoadAccount(ctx context.Context, accountId int) (Account, error) {
	sqlStatement := `
		SELECT a.id, a.name, a.start_balance, a.monthly_savings, a.interest, a.years
		FROM accounts a
		WHERE a.id = $1 AND a.user_id = $2
	`
	row := s.db.QueryRowContext(ctx, sqlStatement, accountId, ctx.Value("userId"))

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
	userId := ctx.Value("userId")
	slog.InfoContext(ctx, fmt.Sprintf("loading accounts for user with ID %v", userId))

	sqlStatement := `
		SELECT a.id, a.name, a.start_balance, a.monthly_savings, a.interest, a.years
		FROM accounts a
		WHERE a.user_id = $1
		ORDER BY a.id
	`
	rows, err := s.db.QueryContext(ctx, sqlStatement, userId)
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

func (s *Store) LoadRetirementPhase(ctx context.Context) (RetirementPhase, error) {
	userId := ctx.Value("userId")
	slog.InfoContext(ctx, fmt.Sprintf("load retirment phase for user with ID %v", userId))

	sqlStatement := `
		SELECT rp.monthly_amount, rp.retirement_years, rp.monthly_pension, rp.years_without_pension
		FROM retirement_phase rp
		WHERE rp.user_id = $1
	`
	row := s.db.QueryRowContext(ctx, sqlStatement, userId)

	var monthlyAmount float64
	var retirementYears int
	var monthlyPension float64
	var yearsWithoutPension int

	err := row.Scan(&monthlyAmount, &retirementYears, &monthlyPension, &yearsWithoutPension)
	return NewRetirementPhase(monthlyAmount, retirementYears, monthlyPension, yearsWithoutPension), err
}

func (s *Store) UpdateRetirementPhase(ctx context.Context, monthlyAmount float64, retirementYears int, monthlyPension float64, yearsWithoutPensionn int) (RetirementPhase, error) {
	userId := ctx.Value("userId")
	slog.InfoContext(ctx, fmt.Sprintf("update retirement phase of user with ID %v", userId))

	sqlStatement := `
		UPDATE retirement_phase
		SET monthly_amount = $2, retirement_years = $3, monthly_pension = $4, years_without_pension = $5
		WHERE user_id = $1
	`
	_, err := s.db.ExecContext(ctx, sqlStatement, userId, monthlyAmount, retirementYears, monthlyPension, yearsWithoutPensionn)
	if err != nil {
		return RetirementPhase{}, err
	}

	return s.LoadRetirementPhase(ctx)
}
