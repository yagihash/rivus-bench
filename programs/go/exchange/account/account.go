// Package account keeps the trading accounts, their limits and the value they have open on the books.
package account

import "strconv"

// Limits bound what one account may have on the books.
type Limits struct {
	MaxQty  int
	MaxOpen int
}

// The limits of the two tiers of accounts.
var (
	Retail       = Limits{MaxQty: 500, MaxOpen: 200000}
	Professional = Limits{MaxQty: 100000, MaxOpen: 100000000}
)

// Account is one trading account.
type Account struct {
	ID     string
	Owner  string
	Limits Limits
	Open   int
}

// Rule is a check that an order passes before it may rest on a book.
type Rule interface {
	Check(a *Account, qty, price int) error
}

// Refusal is the error of a rule.
type Refusal struct {
	Account string
	Reason  string
	Value   int
}

func (r *Refusal) Error() string {
	return r.Account + ": " + r.Reason + " " + strconv.Itoa(r.Value)
}

type positive struct{}

func (positive) Check(a *Account, qty, price int) error {
	if qty <= 0 {
		return &Refusal{Account: a.ID, Reason: "bad quantity", Value: qty}
	}
	if price <= 0 {
		return &Refusal{Account: a.ID, Reason: "bad price", Value: price}
	}
	return nil
}

type size struct{}

func (size) Check(a *Account, qty, price int) error {
	if qty > a.Limits.MaxQty {
		return &Refusal{Account: a.ID, Reason: "size over limit", Value: qty}
	}
	return nil
}

type exposure struct{}

func (exposure) Check(a *Account, qty, price int) error {
	next := a.Open + qty*price
	if next > a.Limits.MaxOpen {
		return &Refusal{Account: a.ID, Reason: "open value over limit", Value: next}
	}
	return nil
}

// Registry holds the accounts by their ids and the rules they are held to.
type Registry struct {
	accounts map[string]*Account
	rules    []Rule
}

// NewRegistry returns an empty registry with the standard rules.
func NewRegistry() *Registry {
	return &Registry{accounts: map[string]*Account{}, rules: []Rule{positive{}, size{}, exposure{}}}
}

// Add opens an account. An id that is taken keeps its account.
func (r *Registry) Add(a *Account) bool {
	if _, taken := r.accounts[a.ID]; taken {
		return false
	}
	r.accounts[a.ID] = a
	return true
}

// Find returns the account of the id.
func (r *Registry) Find(id string) (*Account, bool) {
	a, ok := r.accounts[id]
	return a, ok
}

// Check runs every rule in turn and returns the first refusal.
func (r *Registry) Check(a *Account, qty, price int) error {
	for _, rule := range r.rules {
		if err := rule.Check(a, qty, price); err != nil {
			return err
		}
	}
	return nil
}
