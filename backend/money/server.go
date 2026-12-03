package money

import (
	"context"
	"embed"
	"fmt"
	"math"
	"net/http"

	"github.com/gossie/invest-charts/api"
)

type Server struct {
	assets, htmlTemplates embed.FS
	basePath              string
}

var _ api.StrictServerInterface = (*Server)(nil)

func NewServer() *Server {
	s := Server{}

	return &s
}

func (s *Server) CalculateSavingPlan(ctx context.Context, request api.CalculateSavingPlanRequestObject) (api.CalculateSavingPlanResponseObject, error) {
	currency := func(value float64) string {
		return fmt.Sprintf("%.2f €", math.Round(value*100.0)/100.0)
	}

	years := make([]api.Year, 0, request.Body.Years)
	currentBalance := request.Body.StartBalance
	for year := 0; year < request.Body.Years; year++ {
		for range 12 {
			currentBalance += request.Body.MonthlySavings
			currentBalance = currentBalance + (currentBalance*request.Body.Interest)/12
		}
		years = append(years, api.Year{Counter: year + 1, Balance: currency(currentBalance)})
	}

	return api.CalculateSavingPlan200JSONResponse(api.SavingPlanResponse{Years: years}), nil
}

func cors(f api.StrictHandlerFunc, operationID string) api.StrictHandlerFunc {
	return func(ctx context.Context, w http.ResponseWriter, r *http.Request, request any) (any, error) {
		w.Header().Add("Access-Control-Allow-Origin", "*")
		return f(ctx, w, r, request)
	}
}

func (s *Server) ServeHTTP(port string) error {
	middleware := []api.StrictMiddlewareFunc{cors}
	return http.ListenAndServe(fmt.Sprintf(":%v", port), api.Handler(api.NewStrictHandler(s, middleware)))
}
