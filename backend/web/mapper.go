package web

import (
	"github.com/gossie/investing/accountsapi"
	"github.com/gossie/investing/persistence"
)

func mapAccount(account persistence.Account) accountsapi.Account {
	return accountsapi.Account{
		Id:             account.Id(),
		Name:           account.Name(),
		Balance:        account.Balance(),
		StartBalance:   account.StartBalance(),
		MonthlySavings: account.MonthlySavings(),
		Interest:       account.InterestRate(),
		Years:          account.Years(),
	}
}

func mapRetirementPhase(retirementPhase persistence.RetirementPhase) accountsapi.RetirementPhase {
	return accountsapi.RetirementPhase{
		MonthlyAmount:       retirementPhase.MonthlyAmount(),
		RetirementYears:     retirementPhase.RetirementYears(),
		MonthlyPension:      retirementPhase.MonthlyPension(),
		YearsWithoutPension: retirementPhase.YearsWithoutPension(),
	}
}
