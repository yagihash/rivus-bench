package main

import (
	"strconv"

	"github.com/yagihash/rivus-bench/programs/go/sheet/cell"
	"github.com/yagihash/rivus-bench/programs/go/sheet/fakes"
	"github.com/yagihash/rivus-bench/programs/go/sheet/format"
	"github.com/yagihash/rivus-bench/programs/go/sheet/history"
	"github.com/yagihash/rivus-bench/programs/go/sheet/names"
	"github.com/yagihash/rivus-bench/programs/go/sheet/report"
)

// desk is a session with the tools of the longer jobs: undo, range names and number formats.
type desk struct {
	*session
	past   *history.History
	names  *names.Table
	styles *format.Table
}

func newDesk() *desk {
	s := newSession()
	return &desk{session: s, past: history.New(s.book), names: &names.Table{}, styles: format.NewTable()}
}

// write types into a cell so that the entry can be taken back.
func (d *desk) write(name, input string) {
	if err := d.past.Enter(name, input); err != nil {
		d.fail(err.Error())
	}
}

func (d *desk) undo() {
	if err := d.past.Undo(); err != nil {
		d.fail(err.Error())
	}
}

func (d *desk) redo() {
	if err := d.past.Redo(); err != nil {
		d.fail(err.Error())
	}
}

// pending saves the list of the entries that can be taken back.
func (d *desk) pending() {
	text := d.past.Describe()
	d.fs.WriteFile("undo.log", text)
	sinkString("k-undo", text)
}

// sum writes into a cell the sum of a named range.
func (d *desk) sum(at, name string) {
	formula, ok := d.names.Formula("SUM", name)
	if !ok {
		d.fail("no range named " + name)
		return
	}
	d.write(at, formula)
}

func (d *desk) listNames() {
	text := d.names.List()
	d.conn.Write(fakes.Frame{Kind: 3, Text: text})
	sinkString("k-names", text)
}

func (d *desk) page(area cell.Range, lay report.Layout) {
	text := report.Page(d.book, area, lay, d.styles)
	d.conn.Write(fakes.Frame{Kind: 4, Text: text})
	sinkString("k-page", text)
}

// total saves the sum of the range as one row.
func (d *desk) total(area cell.Range) {
	amount := report.Sum(d.book, area)
	d.db.Insert(fakes.Row{Key: 1, Name: "total", Qty: amount})
	sinkString("k-total", "total="+strconv.Itoa(amount))
}
