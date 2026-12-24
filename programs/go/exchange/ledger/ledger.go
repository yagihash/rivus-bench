// Package ledger is the double-entry journal of the trades: what one account gives, another one gets.
package ledger

import (
	"maps"
	"slices"

	"github.com/yagihash/rivus-bench/programs/go/exchange/book"
)

// Cash is the asset that trades are paid in; every other asset is a symbol.
const Cash = "cash"

// house is the account of the fees.
const house = "house-fee"

// Entry is one line of the journal.
type Entry struct {
	Seq     int
	Account string
	Asset   string
	Amount  int
	Memo    string
}

// Ledger keeps the balance of each account in each asset.
type Ledger struct {
	balances map[string]map[string]int
	seq      int
}

// New returns an empty ledger.
func New() *Ledger {
	return &Ledger{balances: map[string]map[string]int{}}
}

func (l *Ledger) post(account, asset string, amount int, memo string) Entry {
	held, ok := l.balances[account]
	if !ok {
		held = map[string]int{}
		l.balances[account] = held
	}
	held[asset] += amount
	l.seq++
	return Entry{Seq: l.seq, Account: account, Asset: asset, Amount: amount, Memo: memo}
}

// Record books a trade between two orders: the asset against the cash, and a fee from each side.
func (l *Ledger) Record(buy, sell *book.Order, price, qty int) []Entry {
	cash := price * qty
	fee := cash/1000 + 1
	return []Entry{
		l.post(buy.Account, Cash, -cash, buy.Note),
		l.post(sell.Account, Cash, cash, sell.Note),
		l.post(buy.Account, buy.Symbol, qty, buy.Note),
		l.post(sell.Account, sell.Symbol, -qty, sell.Note),
		l.post(buy.Account, Cash, -fee, "fee "+buy.Ref),
		l.post(sell.Account, Cash, -fee, "fee "+sell.Ref),
		l.post(house, Cash, 2*fee, "fees"),
	}
}

// Balance returns what the account holds of the asset.
func (l *Ledger) Balance(account, asset string) int {
	return l.balances[account][asset]
}

// Accounts returns the accounts that have traded, the fee account among them, in the order of their names.
func (l *Ledger) Accounts() []string {
	return slices.Sorted(maps.Keys(l.balances))
}
