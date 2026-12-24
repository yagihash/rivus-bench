// Package names keeps the names that a user gives to ranges of cells.
package names

import (
	"strings"

	"github.com/yagihash/rivus-bench/programs/go/sheet/cell"
)

type entry struct {
	name string
	area cell.Range
}

// Table lists the named ranges in the order they were first defined.
type Table struct {
	entries []entry
}

// Define gives a name to a range, and replaces the range of a name that is taken.
func (t *Table) Define(name string, area cell.Range) {
	for i := range t.entries {
		if t.entries[i].name == name {
			t.entries[i].area = area
			return
		}
	}
	t.entries = append(t.entries, entry{name: name, area: area})
}

// Formula is the formula that applies a function to the named range.
func (t *Table) Formula(fn, name string) (string, bool) {
	for _, e := range t.entries {
		if e.name == name {
			return "=" + fn + "(" + e.area.From.Name() + ":" + e.area.To.Name() + ")", true
		}
	}
	return "", false
}

// List describes each name on a line of its own.
func (t *Table) List() string {
	var lines []string
	for _, e := range t.entries {
		lines = append(lines, e.name+" = "+e.area.From.Name()+":"+e.area.To.Name())
	}
	return strings.Join(lines, "\n")
}
