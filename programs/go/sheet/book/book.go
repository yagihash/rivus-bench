// Package book is the sheet itself: the cells, what was typed in them, their values and the changes made to them.
package book

import (
	"errors"
	"sort"
	"strconv"
	"strings"

	"github.com/yagihash/rivus-bench/programs/go/sheet/calc"
	"github.com/yagihash/rivus-bench/programs/go/sheet/cell"
	"github.com/yagihash/rivus-bench/programs/go/sheet/formula"
	"github.com/yagihash/rivus-bench/programs/go/sheet/graph"
)

type slot struct {
	input string
	node  formula.Node
	value cell.Value
}

// Change records that a cell shows something else than before.
type Change struct {
	Ref    cell.Ref
	Before string
	After  string
}

// Book is one sheet of cells.
type Book struct {
	slots   map[cell.Ref]*slot
	deps    *graph.Graph
	changes []Change
}

// New makes an empty sheet.
func New() *Book {
	return &Book{slots: map[cell.Ref]*slot{}, deps: graph.New()}
}

// Set types an input into the cell of the given name.
func (b *Book) Set(name, input string) error {
	at, ok := cell.Parse(name)
	if !ok {
		return errors.New("no cell " + name)
	}
	node, err := read(input)
	if err != nil {
		return errors.New("cannot read " + input + " in " + at.Name() + ": " + err.Error())
	}
	reads := node.Refs()
	if b.deps.Cycle(at, reads) {
		return errors.New("cycle at " + at.Name())
	}
	b.put(at, input, node)
	b.deps.Set(at, reads)
	b.recalc(at)
	return nil
}

// Clear empties a cell and computes its readers again.
func (b *Book) Clear(at cell.Ref) {
	b.put(at, "", &formula.Lit{})
	b.deps.Set(at, nil)
	b.recalc(at)
}

func read(input string) (formula.Node, error) {
	if strings.HasPrefix(input, "=") {
		return formula.Parse(input[1:])
	}
	if n, err := strconv.Atoi(input); err == nil {
		return &formula.Lit{Value: cell.Num(n)}, nil
	}
	return &formula.Lit{Value: cell.Str(input)}, nil
}

func (b *Book) put(at cell.Ref, input string, node formula.Node) {
	s := b.slots[at]
	if s == nil {
		s = &slot{}
		b.slots[at] = s
	}
	s.input = input
	s.node = node
}

func (b *Book) recalc(at cell.Ref) {
	order := b.deps.Order(at)
	for i := 0; i < len(order); i++ {
		r := order[i]
		s := b.slots[r]
		if s == nil {
			continue
		}
		before := s.value.String()
		s.value = calc.Eval(s.node, b)
		after := s.value.String()
		if after != before {
			b.changes = append(b.changes, Change{Ref: r, Before: before, After: after})
		}
	}
}

// At is the value of a cell; an untouched cell is empty.
func (b *Book) At(r cell.Ref) cell.Value {
	if s := b.slots[r]; s != nil {
		return s.value
	}
	return cell.Value{}
}

// Input is what was typed in a cell.
func (b *Book) Input(r cell.Ref) string {
	if s := b.slots[r]; s != nil {
		return s.input
	}
	return ""
}

// Used lists the cells that were typed in, in address order.
func (b *Book) Used() []cell.Ref {
	var refs []cell.Ref
	for r := range b.slots {
		refs = append(refs, r)
	}
	sort.Slice(refs, func(i, j int) bool {
		return cell.Less(refs[i], refs[j])
	})
	return refs
}

// Changes lists the changes in the order they were made.
func (b *Book) Changes() []Change {
	return b.changes
}
