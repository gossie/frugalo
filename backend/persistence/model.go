package persistence

type Account struct {
	id      int
	name    string
	balance float64
}

func NewAccount(id int, name string, balance float64) Account {
	return Account{
		id:      id,
		name:    name,
		balance: balance,
	}
}

func (a Account) Id() int {
	return a.id
}

func (a Account) Name() string {
	return a.name
}

func (a Account) Balance() float64 {
	return a.balance
}
