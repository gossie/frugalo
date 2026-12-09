package persistence

import (
	"fmt"
	"math"

	"github.com/gossie/investing/api"
)

type Account struct {
	id             int
	name           string
	startBalance   float64
	monthlySavings float64
	interestRate   float64
	years          int
}

func NewAccount(id int, name string, startBalance, monthlySavings, interestRate float64, years int) Account {
	return Account{
		id:             id,
		name:           name,
		startBalance:   startBalance,
		monthlySavings: monthlySavings,
		interestRate:   interestRate,
		years:          years,
	}
}

func (a Account) Id() int {
	return a.id
}

func (a Account) Name() string {
	return a.name
}

func (a Account) StartBalance() float64 {
	return a.startBalance
}

func (a Account) MonthlySavings() float64 {
	return a.monthlySavings
}

func (a Account) InterestRate() float64 {
	return a.interestRate
}

func (a Account) Years() int {
	return a.years
}

// TODO: implement
func (a Account) Balance() float64 {
	return 0
}

func currency(value float64) string {
	return fmt.Sprintf("%.2f €", math.Round(value*100.0)/100.0)
}

// TODO: der Rückgabewert
func (a Account) Calculate() []api.Year {

	years := make([]api.Year, 0, a.years)
	currentBalance := a.startBalance
	for year := 0; year < a.years; year++ {
		for range 12 {
			currentBalance += a.monthlySavings
			currentBalance = currentBalance + (currentBalance*a.interestRate)/12
		}
		years = append(years, api.Year{Counter: year + 1, Balance: currency(currentBalance)})
	}
	return years
}
