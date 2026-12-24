// Package tape is the record of the trades as the market sees them, without the names of the accounts.
package tape

import (
	"maps"
	"slices"
	"strconv"
)

type total struct {
	qty   int
	value int
}

// Tape adds up the trades of each symbol.
type Tape struct {
	totals map[string]*total
}

// New returns an empty tape.
func New() *Tape {
	return &Tape{totals: map[string]*total{}}
}

// Add records a trade and returns its line: the symbol, the price, the quantity and the volume of the day so far.
func (t *Tape) Add(symbol string, price, qty int) string {
	sum, ok := t.totals[symbol]
	if !ok {
		sum = &total{}
		t.totals[symbol] = sum
	}
	sum.qty += qty
	sum.value += price * qty
	return symbol + "," + strconv.Itoa(price) + "," + strconv.Itoa(qty) + "," + strconv.Itoa(sum.qty)
}

// Average is the volume-weighted price of a symbol that has traded.
func (t *Tape) Average(symbol string) int {
	sum := t.totals[symbol]
	return sum.value / sum.qty
}

// Symbols returns the symbols that have traded, in order.
func (t *Tape) Symbols() []string {
	return slices.Sorted(maps.Keys(t.totals))
}
