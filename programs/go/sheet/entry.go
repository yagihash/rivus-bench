package main

import (
	"strconv"

	"github.com/yagihash/rivus-bench/programs/go/sheet/cell"
)

func area(from, to string) cell.Range {
	a, _ := cell.Parse(from)
	b, _ := cell.Parse(to)
	return cell.Range{From: a, To: b}
}

func at(name string) cell.Ref {
	r, _ := cell.Parse(name)
	return r
}

// order fills an order sheet with two lines and their totals, draws it and saves the totals.
func order() {
	s := newSession()
	f := receive(submit())
	s.enter("A1", f.Title)
	s.enter("A2", "item")
	s.enter("B2", "qty")
	s.enter("C2", "price")
	s.enter("D2", "total")
	s.enter("A3", f.Item)
	s.enter("B3", strconv.Itoa(f.Qty))
	s.enter("C3", strconv.Itoa(f.Price))
	s.enter("D3", "=B3*C3")
	s.enter("A4", f.Other)
	s.enter("B4", strconv.Itoa(f.Count))
	s.enter("C4", "25")
	s.enter("D4", "=B4*C4")
	s.enter("D5", "=SUM(D3:D4)")
	s.draw(area("A1", "D4"))
	s.save(area("D3", "D5"))
}

// budget compares what was spent with a limit, then raises the spending and keeps the change log.
func budget() {
	s := newSession()
	f := receive(submit())
	s.enter("A1", f.Label)
	s.enter("B1", strconv.Itoa(f.Limit))
	s.enter("B2", strconv.Itoa(f.Spend))
	s.enter("B3", "=IF(B2>B1,\"over\",\"ok\")")
	s.enter("B4", "=B1-B2")
	s.status(at("B3"))
	s.enter("B2", strconv.Itoa(f.Raise))
	s.status(at("B4"))
	s.journal()
}

// mistakes types into a cell that the user names, asks for the sum of an area that the user writes, and tries two cells that read
// each other.
func mistakes() {
	s := newSession()
	f := receive(submit())
	s.enter(f.Target, "1")
	s.enter("A1", "=SUM("+f.Area+")")
	s.enter("B1", strconv.Itoa(f.Cost))
	s.enter("C1", "=B1*2")
	s.enter("B1", "=C1+1")
	s.enter("D1", "=NOPE(B1)")
	s.draw(area("A1", "D1"))
}

// badge joins the two parts of a name, and writes the tag it makes to a file.
func badge() {
	s := newSession()
	f := receive(submit())
	s.enter("A1", f.First)
	s.enter("B1", f.Last)
	s.enter("C1", "=UPPER(B1)&\", \"&A1")
	s.enter("D1", "=LEN(C1)")
	s.enter("A2", "visitor")
	s.export("badge.csv", area("C1", "D1"))
	s.status(at("A2"))
}

// scores sums up three scores, then withdraws the last one.
func scores() {
	s := newSession()
	f := receive(submit())
	s.enter("A1", strconv.Itoa(f.ScoreA))
	s.enter("A2", strconv.Itoa(f.ScoreB))
	s.enter("A3", strconv.Itoa(f.ScoreC))
	s.enter("B1", "=MIN(A1:A3)")
	s.enter("B2", "=MAX(A1:A2)")
	s.enter("B3", "=AVG(A1:A3)")
	s.enter("C1", "=COUNT(A1:A3)")
	s.export("scores.csv", area("B1", "C3"))
	s.book.Clear(at("A3"))
	s.status(at("B1"))
	s.status(at("C1"))
}
