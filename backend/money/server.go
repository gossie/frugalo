package money

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gossie/investing/api"
)

type Server struct {
	db *sql.DB
}

var _ api.StrictServerInterface = (*Server)(nil)

func NewServer(db *sql.DB) *Server {
	s := Server{
		db: db,
	}

	return &s
}

func (s *Server) CreateAccount(ctx context.Context, request api.CreateAccountRequestObject) (api.CreateAccountResponseObject, error) {
	account, err := s.createAccount(ctx, request.Body.Name)
	if err != nil {
		return nil, err
	}

	return api.CreateAccount201JSONResponse(mapAccount(account)), nil
}

func (s *Server) DeleteAccounts(ctx context.Context, request api.DeleteAccountsRequestObject) (api.DeleteAccountsResponseObject, error) {
	err := s.deleteAccount(ctx, request.AccountId)
	if err != nil {
		return nil, err
	}

	return api.DeleteAccounts200Response{}, nil
}

func (s *Server) GetAccounts(ctx context.Context, request api.GetAccountsRequestObject) (api.GetAccountsResponseObject, error) {
	accounts, err := s.loadAccounts(ctx)
	if err != nil {
		return nil, err
	}

	apiAccounts := make([]api.Account, 0, len(accounts))
	for i := range accounts {
		apiAccounts = append(apiAccounts, mapAccount(accounts[i]))
	}

	return api.GetAccounts200JSONResponse(apiAccounts), nil
}

func (s *Server) CalculateSavingPlan(ctx context.Context, request api.CalculateSavingPlanRequestObject) (api.CalculateSavingPlanResponseObject, error) {
	years := s.calculate(ctx, request.Body.StartBalance, request.Body.MonthlySavings, request.Body.Interest, request.Body.Years)
	return api.CalculateSavingPlan200JSONResponse(api.SavingPlanResponse{Years: years}), nil
}

func log(f api.StrictHandlerFunc, operationID string) api.StrictHandlerFunc {
	return func(ctx context.Context, w http.ResponseWriter, r *http.Request, request any) (any, error) {
		slog.InfoContext(ctx, "incoming "+r.Method+" request to "+r.URL.Path)
		return f(ctx, w, r, request)
	}
}

func (s *Server) ServeHTTP(port string) error {
	slog.Info("listening on port " + port)
	middleware := []api.StrictMiddlewareFunc{log}
	return http.ListenAndServe(fmt.Sprintf(":%v", port), api.Handler(api.NewStrictHandler(s, middleware)))
}
