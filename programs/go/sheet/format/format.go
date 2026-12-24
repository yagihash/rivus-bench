// Package format shows values as numbers of a chosen style.
package format

import (
	"strconv"

	"github.com/yagihash/rivus-bench/programs/go/sheet/cell"
)

// Style shows a value.
type Style interface {
	Apply(v cell.Value) string
}

// Plain shows a value as it is.
type Plain struct{}

// Money shows a number with a currency symbol and groups of three digits.
type Money struct {
	Symbol string
}

// Apply shows the value as it is.
func (Plain) Apply(v cell.Value) string {
	return v.String()
}

// Apply shows a number as an amount; anything else is shown as it is.
func (m Money) Apply(v cell.Value) string {
	if v.Kind != cell.Number {
		return v.String()
	}
	return m.Symbol + group(v.Num)
}

func group(n int) string {
	digits := strconv.Itoa(n)
	sign := ""
	if n < 0 {
		sign, digits = "-", digits[1:]
	}
	for i := len(digits) - 3; i > 0; i -= 3 {
		digits = digits[:i] + "," + digits[i:]
	}
	return sign + digits
}

// Table holds the style of each column that has one.
type Table struct {
	columns map[int]Style
}

// NewTable makes a table with every column plain.
func NewTable() *Table {
	return &Table{columns: map[int]Style{}}
}

// Set chooses the style of a column.
func (t *Table) Set(col int, s Style) {
	t.columns[col] = s
}

// Show shows a value of the column.
func (t *Table) Show(col int, v cell.Value) string {
	s, ok := t.columns[col]
	if !ok {
		s = Plain{}
	}
	return s.Apply(v)
}
