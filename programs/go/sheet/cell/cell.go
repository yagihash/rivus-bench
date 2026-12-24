// Package cell holds the address of a cell, the range of cells and the value of a cell.
package cell

import "strconv"

// Ref is the address of a cell: column and row, both from 1.
type Ref struct {
	Col int
	Row int
}

// Parse reads an address such as B3: capital letters, then digits.
func Parse(s string) (Ref, bool) {
	col, i := 0, 0
	for i < len(s) && s[i] >= 'A' && s[i] <= 'Z' {
		col = col*26 + int(s[i]-'A') + 1
		i++
	}
	if i == 0 || i > 2 {
		return Ref{}, false
	}
	row, err := strconv.Atoi(s[i:])
	if err != nil || row < 1 {
		return Ref{}, false
	}
	return Ref{Col: col, Row: row}, true
}

// Letters is the name of a column.
func Letters(col int) string {
	name := ""
	for col > 0 {
		col--
		name = string(rune('A'+col%26)) + name
		col /= 26
	}
	return name
}

// Name is the address as it is written.
func (r Ref) Name() string {
	return Letters(r.Col) + strconv.Itoa(r.Row)
}

// Less orders addresses by row, then by column.
func Less(a, b Ref) bool {
	if a.Row != b.Row {
		return a.Row < b.Row
	}
	return a.Col < b.Col
}

// Range is the rectangle of cells between two corners.
type Range struct {
	From Ref
	To   Ref
}

// Refs lists the addresses of the range, row by row.
func (g Range) Refs() []Ref {
	var refs []Ref
	for row := g.From.Row; row <= g.To.Row; row++ {
		for col := g.From.Col; col <= g.To.Col; col++ {
			refs = append(refs, Ref{Col: col, Row: row})
		}
	}
	return refs
}
