package web

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gossie/investing/api"
	"github.com/gossie/investing/persistence"
)

type Server struct {
	store *persistence.Store
}

var _ api.StrictServerInterface = (*Server)(nil)

func NewServer(store *persistence.Store) *Server {
	s := Server{
		store: store,
	}

	return &s
}

func (s *Server) CreateAccount(ctx context.Context, request api.CreateAccountRequestObject) (api.CreateAccountResponseObject, error) {
	account, err := s.store.CreateAccount(ctx, request.Body.Name)
	if err != nil {
		return nil, err
	}

	return api.CreateAccount201JSONResponse(mapAccount(account)), nil
}

func (s *Server) DeleteAccounts(ctx context.Context, request api.DeleteAccountsRequestObject) (api.DeleteAccountsResponseObject, error) {
	err := s.store.DeleteAccount(ctx, request.AccountId)
	if err != nil {
		return nil, err
	}

	return api.DeleteAccounts200Response{}, nil
}

func (s *Server) GetAccount(ctx context.Context, request api.GetAccountRequestObject) (api.GetAccountResponseObject, error) {
	account, err := s.store.LoadAccount(ctx, request.AccountId)
	if err != nil {
		return nil, err
	}

	return api.GetAccount200JSONResponse(mapAccount(account)), nil
}

func (s *Server) UpdateAccount(ctx context.Context, request api.UpdateAccountRequestObject) (api.UpdateAccountResponseObject, error) {
	account, err := s.store.UpdateAccount(ctx, request.AccountId, request.Body.Name, request.Body.StartBalance, request.Body.MonthlySavings, request.Body.Interest, request.Body.Years)
	if err != nil {
		return nil, err
	}

	return api.UpdateAccount200JSONResponse(mapAccount(account)), nil
}

func (s *Server) GetAccounts(ctx context.Context, request api.GetAccountsRequestObject) (api.GetAccountsResponseObject, error) {
	accounts, err := s.store.LoadAccounts(ctx)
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
	account, err := s.store.LoadAccount(ctx, request.AccountId)
	if err != nil {
		return nil, err
	}

	years := make([]api.Year, 0, account.Years())
	for _, y := range account.Calculate() {
		years = append(years, mapYear(y))
	}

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
