package web

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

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

func (s *Server) Register(ctx context.Context, request userapi.RegisterRequestObject) (userapi.RegisterResponseObject, error) {
	if request.Body.Password != request.Body.PasswordConfirm {
		return userapi.Register400JSONResponse{Msg: "password and password confirmation do not match"}, nil
	}

	err := s.store.CreateUser(ctx, request.Body.Email, request.Body.Password)
	if err != nil {
		return userapi.Register409JSONResponse{Msg: "email is already taken"}, nil
	}

	return userapi.Register200Response{}, nil
}

type Login200ResponseWithCookie struct {
	userapi.Login200Response
	sessionId string
	ctx       context.Context
}

func (response Login200ResponseWithCookie) VisitLoginResponse(w http.ResponseWriter) error {
	authCookie := http.Cookie{
		Name:     "sessionId",
		Value:    response.sessionId,
		Path:     "/",
		MaxAge:   86400,
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
	}
	http.SetCookie(w, &authCookie)
	slog.InfoContext(response.ctx, "session cookie set -> user is logged in")

	return response.Login200Response.VisitLoginResponse(w)
}

func (s *Server) Login(ctx context.Context, request userapi.LoginRequestObject) (userapi.LoginResponseObject, error) {
	sessionId, err := s.store.Login(ctx, request.Body.Email, request.Body.Password)
	if err != nil {
		slog.InfoContext(ctx, "login failed")
		return userapi.Login401JSONResponse{Msg: "Login failed"}, nil
	}
	slog.InfoContext(ctx, "login successful")
	return Login200ResponseWithCookie{sessionId: sessionId, ctx: ctx}, nil
}

type Logout200ResponseWithoutCookie struct {
	userapi.Logout200Response
	ctx context.Context
}

func (response Logout200ResponseWithoutCookie) VisitLogoutResponse(w http.ResponseWriter) error {
	authCookie := http.Cookie{
		Name:     "sessionId",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
	}
	http.SetCookie(w, &authCookie)
	slog.InfoContext(response.ctx, "session cookie deleted -> user is logged out")

	return response.Logout200Response.VisitLogoutResponse(w)
}

func (s *Server) Logout(ctx context.Context, request userapi.LogoutRequestObject) (userapi.LogoutResponseObject, error) {
	err := s.store.Logout(ctx)
	return Logout200ResponseWithoutCookie{ctx: ctx}, err
}

func (s *Server) GetAccountTypes(ctx context.Context, request accountsapi.GetAccountTypesRequestObject) (accountsapi.GetAccountTypesResponseObject, error) {
	return accountsapi.GetAccountTypes200JSONResponse([]accountsapi.AccountType{
		accountsapi.DEPOT,
		accountsapi.SAVINGSACCOUNT,
	}), nil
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

func (s *Server) GetRetirementPhase(ctx context.Context, request accountsapi.GetRetirementPhaseRequestObject) (accountsapi.GetRetirementPhaseResponseObject, error) {
	retirementPhase, err := s.store.LoadRetirementPhase(ctx)
	if err != nil {
		return nil, err
	}

	accounts, err := s.store.LoadAccounts(ctx)
	if err != nil {
		return nil, err
	}

	return accountsapi.GetRetirementPhase200JSONResponse(mapRetirementPhase(retirementPhase, accounts)), nil
}

func (s *Server) UpdateRetirementPhase(ctx context.Context, request accountsapi.UpdateRetirementPhaseRequestObject) (accountsapi.UpdateRetirementPhaseResponseObject, error) {
	retirementPhase, err := s.store.UpdateRetirementPhase(ctx, request.Body.MonthlyAmount, request.Body.RetirementYears, request.Body.MonthlyPension, request.Body.YearsWithoutPension)
	if err != nil {
		return nil, err
	}

	accounts, err := s.store.LoadAccounts(ctx)
	if err != nil {
		return nil, err
	}

	return accountsapi.UpdateRetirementPhase200JSONResponse(mapRetirementPhase(retirementPhase, accounts)), nil
}

func logUserRequest(f userapi.StrictHandlerFunc, operationID string) userapi.StrictHandlerFunc {
	return func(ctx context.Context, w http.ResponseWriter, r *http.Request, request any) (any, error) {
		slog.InfoContext(ctx, "incoming "+r.Method+" request to "+r.URL.Path)
		return f(ctx, w, r, request)
	}
}

func logAccountRequest(f accountsapi.StrictHandlerFunc, operationID string) accountsapi.StrictHandlerFunc {
	return func(ctx context.Context, w http.ResponseWriter, r *http.Request, request any) (any, error) {
		slog.InfoContext(ctx, "incoming "+r.Method+" request to "+r.URL.Path)
		return f(ctx, w, r, request)
	}
}

func (s *Server) userAuth(f accountsapi.StrictHandlerFunc, operationID string) accountsapi.StrictHandlerFunc {
	return func(ctx context.Context, w http.ResponseWriter, r *http.Request, request any) (any, error) {

		if !strings.HasSuffix(r.URL.Path, "logout") {
			return f(ctx, w, r, request)
		}

		c, err := r.Cookie("sessionId")
		if err != nil {
			w.WriteHeader(200)
			return nil, nil
		}
		userId, err := s.store.UserId(ctx, c.Value)
		if err != nil {
			w.WriteHeader(200)
			return nil, nil
		}

		return f(context.WithValue(ctx, "userId", userId), w, r, request)
	}
}

func (s *Server) accountsAuth(f accountsapi.StrictHandlerFunc, operationID string) accountsapi.StrictHandlerFunc {
	return func(ctx context.Context, w http.ResponseWriter, r *http.Request, request any) (any, error) {
		slog.InfoContext(ctx, "check authorization")
		c, err := r.Cookie("sessionId")
		if err != nil {
			slog.InfoContext(ctx, "no session cookie in request: "+err.Error())
			w.WriteHeader(401)
			return nil, nil
		}
		userId, err := s.store.UserId(ctx, c.Value)
		if err != nil {
			slog.InfoContext(ctx, "no userId for session cookie: "+err.Error())
			w.WriteHeader(401)
			return nil, nil
		}

		return f(context.WithValue(ctx, "userId", userId), w, r, request)
	}
}

func (s *Server) ServeHTTP(port string) error {
	slog.Info("listening on port " + port)

	userMiddleware := []accountsapi.StrictMiddlewareFunc{s.userAuth, logUserRequest}
	userHandler := userapi.Handler(userapi.NewStrictHandler(s, userMiddleware))

	accountMiddleware := []accountsapi.StrictMiddlewareFunc{s.accountsAuth, logAccountRequest}
	accountHandler := accountsapi.Handler(accountsapi.NewStrictHandler(s, accountMiddleware))

	return http.ListenAndServe(fmt.Sprintf(":%v", port), http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/api/users") || strings.HasPrefix(r.URL.Path, "/api/users/login") || strings.HasPrefix(r.URL.Path, "/api/users/logout"):
			slog.InfoContext(r.Context(), "forwarding to user api")
			userHandler.ServeHTTP(w, r)
		case strings.HasPrefix(r.URL.Path, "/api/accounts") || strings.HasPrefix(r.URL.Path, "/api/retirement-phase"):
			slog.InfoContext(r.Context(), "forwarding to accounts api")
			accountHandler.ServeHTTP(w, r)
		default:
			w.WriteHeader(404)
		}
	}))
}
