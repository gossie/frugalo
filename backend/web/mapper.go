package web

import (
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

func mapYear(year persistence.Year) api.Year {
	return api.Year{
		Counter: year.Counter(),
		Balance: year.Balance(),
	}
}
