package web

import (
	"fmt"
	"math"

	"github.com/gossie/investing/api"
	"github.com/gossie/investing/persistence"
)

func mapAccount(account persistence.Account) api.Account {
	return api.Account{
		Id:             account.Id(),
		Name:           account.Name(),
		Balance:        account.Balance(),
		StartBalance:   account.StartBalance(),
		MonthlySavings: account.MonthlySavings(),
		Interest:       account.InterestRate(),
		Years:          account.Years(),
	}
}

func currency(value float64) string {
	return fmt.Sprintf("%.2f €", math.Round(value*100.0)/100.0)
}

func mapYear(year persistence.Year) api.Year {
	return api.Year{
		Counter: year.Counter(),
		Balance: currency(year.Balance()),
	}
}
