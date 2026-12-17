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

func mapRetirementYear(year persistence.RetirementYear) accountsapi.RetirementYear {
	accounts := make([]accountsapi.RetirementYearAccount, 0, len(year.Accounts()))
	for _, a := range year.Accounts() {
		accounts = append(accounts, accountsapi.RetirementYearAccount{Name: a.Name(), Balance: a.Balance()})
	}

	return accountsapi.RetirementYear{
		Accounts:     accounts,
		TotalBalance: year.TotalBalance(),
	}
}

func mapRetirementPhase(retirementPhase persistence.RetirementPhase, accounts []persistence.Account) accountsapi.RetirementPhase {
	retirementYears := retirementPhase.Calculate(accounts)
	apiYears := make([]accountsapi.RetirementYear, 0, len(retirementPhase.Calculate(accounts)))
	for _, y := range retirementYears {
		apiYears = append(apiYears, mapRetirementYear(y))
	}

	return accountsapi.RetirementPhase{
		MonthlyAmount:       retirementPhase.MonthlyAmount(),
		RetirementYears:     retirementPhase.RetirementYears(),
		MonthlyPension:      retirementPhase.MonthlyPension(),
		YearsWithoutPension: retirementPhase.YearsWithoutPension(),
		Years:               apiYears,
	}
}
