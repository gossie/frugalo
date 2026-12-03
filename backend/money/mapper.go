package money

import "github.com/gossie/investing/api"

func mapAccount(account account) api.Account {
	return api.Account{
		Id:      account.id,
		Name:    account.name,
		Balance: account.balance,
	}
}
