package web

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gossie/investing/accountsapi"
	"github.com/gossie/investing/persistence"
	"github.com/gossie/investing/userapi"
)

type Server struct {
	store *persistence.Store
}

var _ accountsapi.StrictServerInterface = (*Server)(nil)
var _ userapi.StrictServerInterface = (*Server)(nil)

func NewServer(store *persistence.Store) *Server {
	s := Server{
		store: store,
	}

	return &s
}

func (s Server) Login(ctx context.Context, request userapi.LoginRequestObject) (userapi.LoginResponseObject, error) {
	err := s.store.Login(ctx, request.Body.Email, request.Body.Password)
	if err != nil {
		slog.Info("login failed")
		return userapi.Login401JSONResponse{Msg: err.Error()}, nil
	}
	slog.Info("login successful")
	return userapi.Login200Response{}, nil
}

func (s *Server) CreateAccount(ctx context.Context, request accountsapi.CreateAccountRequestObject) (accountsapi.CreateAccountResponseObject, error) {
	account, err := s.store.CreateAccount(ctx, request.Body.Name)
	if err != nil {
		return nil, err
	}

	return accountsapi.CreateAccount201JSONResponse(mapAccount(account)), nil
}

func (s *Server) DeleteAccounts(ctx context.Context, request accountsapi.DeleteAccountsRequestObject) (accountsapi.DeleteAccountsResponseObject, error) {
	err := s.store.DeleteAccount(ctx, request.AccountId)
	if err != nil {
		return nil, err
	}

	return accountsapi.DeleteAccounts200Response{}, nil
}

func (s *Server) GetAccount(ctx context.Context, request accountsapi.GetAccountRequestObject) (accountsapi.GetAccountResponseObject, error) {
	account, err := s.store.LoadAccount(ctx, request.AccountId)
	if err != nil {
		return nil, err
	}

	return accountsapi.GetAccount200JSONResponse(mapAccount(account)), nil
}

func (s *Server) UpdateAccount(ctx context.Context, request accountsapi.UpdateAccountRequestObject) (accountsapi.UpdateAccountResponseObject, error) {
	account, err := s.store.UpdateAccount(ctx, request.AccountId, request.Body.Name, request.Body.StartBalance, request.Body.MonthlySavings, request.Body.Interest, request.Body.Years)
	if err != nil {
		return nil, err
	}

	return accountsapi.UpdateAccount200JSONResponse(mapAccount(account)), nil
}

func (s *Server) GetAccounts(ctx context.Context, request accountsapi.GetAccountsRequestObject) (accountsapi.GetAccountsResponseObject, error) {
	accounts, err := s.store.LoadAccounts(ctx)
	if err != nil {
		return nil, err
	}

	apiAccounts := make([]accountsapi.Account, 0, len(accounts))
	for i := range accounts {
		apiAccounts = append(apiAccounts, mapAccount(accounts[i]))
	}

	return accountsapi.GetAccounts200JSONResponse(apiAccounts), nil
}

func logAccountRequest(f accountsapi.StrictHandlerFunc, operationID string) accountsapi.StrictHandlerFunc {
	return func(ctx context.Context, w http.ResponseWriter, r *http.Request, request any) (any, error) {
		slog.InfoContext(ctx, "incoming "+r.Method+" request to "+r.URL.Path)
		return f(ctx, w, r, request)
	}
}

func logUserRequest(f userapi.StrictHandlerFunc, operationID string) userapi.StrictHandlerFunc {
	return func(ctx context.Context, w http.ResponseWriter, r *http.Request, request any) (any, error) {
		slog.InfoContext(ctx, "incoming "+r.Method+" request to "+r.URL.Path)
		return f(ctx, w, r, request)
	}
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func combineHandlers(primary, fallback http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		primary.ServeHTTP(rec, r)
		if rec.status == http.StatusNotFound {
			// Achtung: nur nutzen, wenn primary noch keinen Body geschrieben hat
			fallback.ServeHTTP(w, r)
		}
	})
}

func (s *Server) ServeHTTP(port string) error {
	slog.Info("listening on port " + port)

	accountMiddleware := []accountsapi.StrictMiddlewareFunc{logAccountRequest}
	accountHandler := accountsapi.Handler(accountsapi.NewStrictHandler(s, accountMiddleware))

	userMiddleware := []accountsapi.StrictMiddlewareFunc{logUserRequest}
	userHandler := userapi.Handler(userapi.NewStrictHandler(s, userMiddleware))

	return http.ListenAndServe(fmt.Sprintf(":%v", port), combineHandlers(userHandler, accountHandler))
}
