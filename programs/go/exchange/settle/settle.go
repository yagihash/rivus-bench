// Package settle nets the day: one amount for each account, its cash and its positions at the average price.
package settle

import (
	"strconv"

	"github.com/yagihash/rivus-bench/programs/go/exchange/ledger"
	"github.com/yagihash/rivus-bench/programs/go/exchange/tape"
)

// Statement is what one account is worth at the end of the day.
type Statement struct {
	Account string
	Value   int
}

// Line is the statement as the settlement file holds it.
func (s Statement) Line(day string) string {
	return day + " " + s.Account + " " + strconv.Itoa(s.Value)
}

// Net returns the statements in the order of the accounts.
func Net(l *ledger.Ledger, t *tape.Tape) []Statement {
	var statements []Statement
	for _, account := range l.Accounts() {
		value := l.Balance(account, ledger.Cash)
		for _, symbol := range t.Symbols() {
			held := l.Balance(account, symbol)
			value += held * t.Average(symbol)
		}
		statements = append(statements, Statement{Account: account, Value: value})
	}
	return statements
}
