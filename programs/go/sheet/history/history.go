// Package history remembers what was typed into a sheet, so that an entry can be taken back and made again.
package history

import (
	"strings"

	"github.com/yagihash/rivus-bench/programs/go/sheet/book"
	"github.com/yagihash/rivus-bench/programs/go/sheet/cell"
)

type edit struct {
	at     cell.Ref
	before string
	after  string
}

// History is a sheet with a stack of the entries made and a stack of the entries taken back.
type History struct {
	book   *book.Book
	done   []edit
	undone []edit
}

// New starts the history of a sheet.
func New(b *book.Book) *History {
	return &History{book: b}
}

// Enter types into a cell and remembers what was there. A new entry drops the entries that were taken back.
func (h *History) Enter(name, input string) error {
	at, _ := cell.Parse(name)
	before := h.book.Input(at)
	if err := h.book.Set(name, input); err != nil {
		return err
	}
	h.done = append(h.done, edit{at: at, before: before, after: input})
	h.undone = nil
	return nil
}

// Undo takes back the last entry.
func (h *History) Undo() error {
	if len(h.done) == 0 {
		return nil
	}
	e := h.done[len(h.done)-1]
	h.done = h.done[:len(h.done)-1]
	h.undone = append(h.undone, e)
	return h.restore(e.at, e.before)
}

// Redo makes again the last entry that was taken back.
func (h *History) Redo() error {
	if len(h.undone) == 0 {
		return nil
	}
	e := h.undone[len(h.undone)-1]
	h.undone = h.undone[:len(h.undone)-1]
	h.done = append(h.done, e)
	return h.restore(e.at, e.after)
}

func (h *History) restore(at cell.Ref, input string) error {
	if input == "" {
		h.book.Clear(at)
		return nil
	}
	return h.book.Set(at.Name(), input)
}

// Describe lists the entries that can be taken back, the oldest first.
func (h *History) Describe() string {
	var lines []string
	for _, e := range h.done {
		lines = append(lines, e.at.Name()+": ["+e.before+"] -> ["+e.after+"]")
	}
	return strings.Join(lines, "\n")
}
