package persistence_test

import (
	"testing"

	"github.com/gossie/investing/persistence"
)

var balanceTests = []struct {
	input    persistence.Account
	expected float64
}{
	{persistence.NewAccount(0, "", 0, 0, 0, 0), 0},
	{persistence.NewAccount(0, "", 0, 0, 0, 1), 0},
	{persistence.NewAccount(0, "", 0, 0, 0.05, 1), 0},
	{persistence.NewAccount(0, "", 0, 100, 0, 1), 1200},
	{persistence.NewAccount(0, "", 1000, 0, 0, 1), 1000},
	{persistence.NewAccount(0, "", 0, 100, 0.05, 1), 1233.0017389497698},
	{persistence.NewAccount(0, "", 1000, 100, 0.05, 10), 17239.938392026103},
}

func TestAccountBalance(t *testing.T) {
	for _, el := range balanceTests {
		actual := el.input.Balance()
		if actual != el.expected {
			t.Errorf("Account.Balance() = %v, expected %v", actual, el.expected)
		}
	}
}
