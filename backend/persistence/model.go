package persistence

type AccountYear struct {
	counter int
	balance float64
}

func (y AccountYear) Counter() int {
	return y.counter
}

func (y AccountYear) Balance() float64 {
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
		return a.startBalance
	}
	return years[len(years)-1].balance
}

func (a Account) Calculate() []AccountYear {
	years := make([]AccountYear, 0, a.years)
	currentBalance := a.startBalance
	for year := 0; year < a.years; year++ {
		for range 12 {
			currentBalance += a.monthlySavings
			currentBalance = currentBalance + (currentBalance*a.interestRate)/12
		}
		years = append(years, AccountYear{counter: year + 1, balance: currentBalance})
	}
	return years
}

type RetirementYearAccount struct {
	name    string
	balance float64
}

func (a RetirementYearAccount) Name() string {
	return a.name
}

func (a RetirementYearAccount) Balance() float64 {
	return a.balance
}

type RetirementYear struct {
	accounts []RetirementYearAccount
}

func NewRetirementYear(accounts []RetirementYearAccount) RetirementYear {
	return RetirementYear{accounts}
}

func (y RetirementYear) Accounts() []RetirementYearAccount {
	return y.accounts
}

func (y RetirementYear) TotalBalance() float64 {
	totalBalance := 0.0
	for _, a := range y.accounts {
		totalBalance += a.balance
	}
	return totalBalance
}

type RetirementPhase struct {
	monthlyAmount       float64
	retirementYears     int
	monthlyPension      float64
	yearsWithoutPension int
}

func NewRetirementPhase(monthlyAmount float64, retirementYears int, monthlyPension float64, yearsWithoutPension int) RetirementPhase {
	return RetirementPhase{monthlyAmount, retirementYears, monthlyPension, yearsWithoutPension}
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

func (r RetirementPhase) Calculate(accounts []Account) []RetirementYear {
	type mutableAccount struct {
		name         string
		balance      float64
		interestRate float64
		ratio        float64
	}

	calculateRatios := func(mutableAccounts []mutableAccount) {
		total := 0.0
		for i := range len(mutableAccounts) {
			total += mutableAccounts[i].balance
		}

		for i := range len(mutableAccounts) {
			mutableAccounts[i].ratio = mutableAccounts[i].balance / total
		}
	}

	mutableAccounts := make([]mutableAccount, 0, len(accounts))
	for _, account := range accounts {
		mutableAccounts = append(mutableAccounts, mutableAccount{name: account.name, balance: account.Balance(), interestRate: account.interestRate})
	}

	years := make([]RetirementYear, 0, r.retirementYears)

	for y := range r.retirementYears {
		calculateRatios(mutableAccounts)

		for range 12 {
			monthlyAmount := r.monthlyAmount
			if y >= r.yearsWithoutPension {
				monthlyAmount -= r.monthlyPension
			}

			for i := 0; i < len(mutableAccounts); i++ {
				mutableAccounts[i].balance -= monthlyAmount * mutableAccounts[i].ratio
				mutableAccounts[i].balance += (mutableAccounts[i].balance * mutableAccounts[i].interestRate) / 12
			}
		}

		retirementYearAccounts := make([]RetirementYearAccount, 0, len(mutableAccounts))
		for i := range len(mutableAccounts) {
			retirementYearAccounts = append(retirementYearAccounts, RetirementYearAccount{name: mutableAccounts[i].name, balance: mutableAccounts[i].balance})
		}

		years = append(years, NewRetirementYear(retirementYearAccounts))
	}

	return years
}
