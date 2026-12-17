package persistence_test

import (
	"slices"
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
	for _, testCase := range balanceTests {
		actual := testCase.input.Balance()
		if actual != testCase.expected {
			t.Errorf("Account.Balance() = %v, expected %v", actual, testCase.expected)
		}
	}
}

var retirementPhaseTests = []struct {
	subject  persistence.RetirementPhase
	accounts []persistence.Account
	expected []persistence.RetirementYear
}{
	// {persistence.NewRetirementPhase(0, 0, 0, 0), []persistence.Account{}, []persistence.RetirementYear{}},
	// {persistence.NewRetirementPhase(2500, 0, 500, 16), []persistence.Account{}, []persistence.RetirementYear{}},
	// {persistence.NewRetirementPhase(2500, 1, 0, 0), []persistence.Account{}, []persistence.RetirementYear{
	// 	persistence.NewRetirementYear(-30000),
	// }},
	// {persistence.NewRetirementPhase(2500, 2, 500, 1), []persistence.Account{}, []persistence.RetirementYear{
	// 	persistence.NewRetirementYear(-30000),
	// 	persistence.NewRetirementYear(-24000),
	// }},
	// {persistence.NewRetirementPhase(2500, 2, 500, 1),
	// 	[]persistence.Account{
	// 		persistence.NewAccount(1, "Depot", 100000, 200, 0.07, 10),
	// 	},
	// 	[]persistence.RetirementYear{
	// 		persistence.NewRetirementYear(-30000),
	// 		persistence.NewRetirementYear(-24000),
	// 	}},
	{persistence.NewRetirementPhase(2500, 48, 0, 0),
		[]persistence.Account{
			persistence.NewAccount(1, "Depot", 340000, 0, 0.07, 0),
			persistence.NewAccount(2, "Tagesgeld", 125000, 0, 0.02, 0),
		},
		[]persistence.RetirementYear{
			persistence.NewRetirementYear(-30000),
			persistence.NewRetirementYear(-24000),
		}},
}

func TestRetirementPhase(t *testing.T) {
	for _, testCase := range retirementPhaseTests {
		actual := testCase.subject.Calculate(testCase.accounts)
		if !slices.Equal(actual, testCase.expected) {
			t.Errorf("RetirementPhase.Calculate(..) = %v, expected %v", actual, testCase.expected)
		}
	}
}
