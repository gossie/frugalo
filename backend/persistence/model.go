package persistence

type Year struct {
	counter int
	balance float64
}

func (y Year) Counter() int {
	return y.counter
}

func (y Year) Balance() float64 {
	return y.balance
}

type Account struct {
	id             int
	name           string
	startBalance   float64
	monthlySavings float64
	interestRate   float64
	years          int
}

func NewAccount(id int, name string, startBalance, monthlySavings, interestRate float64, years int) Account {
	return Account{id, name, startBalance, monthlySavings, interestRate, years}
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

func (a Account) Balance() float64 {
	years := a.Calculate()
	if len(years) == 0 {
		return 0
	}
	return years[len(years)-1].balance
}

func (a Account) Calculate() []Year {
	years := make([]Year, 0, a.years)
	currentBalance := a.startBalance
	for year := 0; year < a.years; year++ {
		for range 12 {
			currentBalance += a.monthlySavings
			currentBalance = currentBalance + (currentBalance*a.interestRate)/12
		}
		years = append(years, Year{counter: year + 1, balance: currentBalance})
	}
	return years
}

type RetirementPhase struct {
	monthlyAmount       float64
	retirementYears     int
	monthlyPension      float64
	yearsWithoutPension int
}

func (r RetirementPhase) YearsWithoutPension() int {
	return r.yearsWithoutPension
}

func (r RetirementPhase) MonthlyPension() float64 {
	return r.monthlyPension
}

func (r RetirementPhase) RetirementYears() int {
	return r.retirementYears
}

func (r RetirementPhase) MonthlyAmount() float64 {
	return r.monthlyAmount
}

func NewRetirementPhase(monthlyAmount float64, retirementYears int, monthlyPension float64, yearsWithoutPension int) RetirementPhase {
	return RetirementPhase{monthlyAmount, retirementYears, monthlyPension, yearsWithoutPension}
}
