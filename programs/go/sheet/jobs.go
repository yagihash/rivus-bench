package main

import (
	"strconv"

	"github.com/yagihash/rivus-bench/programs/go/sheet/format"
	"github.com/yagihash/rivus-bench/programs/go/sheet/load"
	"github.com/yagihash/rivus-bench/programs/go/sheet/report"
)

// revise changes a plan, takes some of the changes back and keeps the list of those that are left.
func revise() {
	d := newDesk()
	f := receive(submit())
	d.write("A1", f.Title)
	d.write("B1", strconv.Itoa(f.Limit))
	d.write("B2", strconv.Itoa(f.Spend))
	d.write("B2", strconv.Itoa(f.Raise))
	d.write("B3", "=B1-B2")
	d.write("A1", f.Label)
	d.undo()
	d.draw(area("A1", "B3"))
	d.undo()
	d.undo()
	d.status(at("B2"))
	d.redo()
	d.pending()
}

// intake reads the lines of an uploaded file into the sheet and passes parts of it on.
func intake() {
	d := newDesk()
	u := unpack(attach())
	load.Lines(u.Lines, at("A1"), d.enter, d.fail)
	d.draw(area("A1", "C1"))
	d.status(at("A2"))
	d.export("intake.csv", area("A1", "C3"))
	d.save(area("A3", "C3"))
}

// statement prices two lines, shows each with its amount as money and saves the sum of the tax on them.
func statement() {
	d := newDesk()
	f := receive(submit())
	u := unpack(attach())
	d.write("A1", f.Item)
	d.write("B1", strconv.Itoa(f.Price))
	d.write("A2", f.Other)
	d.write("B2", strconv.Itoa(f.Cost))
	d.write("D1", strconv.Itoa(u.Rate))
	if u.Rate < 0 || u.Rate > 500 {
		d.fail("rate out of range: " + strconv.Itoa(u.Rate))
	}
	d.write("C1", "=B1*D1/100")
	d.write("C2", "=B2*D1/100")
	d.styles.Set(2, format.Money{Symbol: u.Currency})
	lay := report.Layout{Heading: u.Heading, Columns: []string{"item", u.Column}, Footer: u.Footer}
	d.page(area("A1", "B2"), lay)
	d.total(area("C1", "C2"))
}

// catalog names two ranges, adds up a range by its name and lists the names.
func catalog() {
	d := newDesk()
	f := receive(submit())
	u := unpack(attach())
	d.write("A1", strconv.Itoa(f.ScoreA))
	d.write("A2", strconv.Itoa(f.ScoreB))
	d.write("B1", strconv.Itoa(f.Count))
	d.names.Define(u.Alias, area("A1", "A2"))
	d.names.Define("visits", area("B1", "B1"))
	d.sum("C1", u.Alias)
	d.sum("C2", u.Wanted)
	d.status(at("C1"))
	d.listNames()
}
