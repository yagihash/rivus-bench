// Package report lays out a part of a sheet as a page with a heading, and adds up its amounts.
package report

import (
	"strings"

	"github.com/yagihash/rivus-bench/programs/go/sheet/book"
	"github.com/yagihash/rivus-bench/programs/go/sheet/cell"
	"github.com/yagihash/rivus-bench/programs/go/sheet/format"
)

// Layout is what surrounds the cells of a page.
type Layout struct {
	Heading string
	Columns []string
	Footer  string
}

// Page shows the heading, the column titles, a line for each row of the range and the footer.
func Page(b *book.Book, area cell.Range, lay Layout, styles *format.Table) string {
	lines := []string{lay.Heading, strings.Join(lay.Columns, " | ")}
	for row := area.From.Row; row <= area.To.Row; row++ {
		var fields []string
		for col := area.From.Col; col <= area.To.Col; col++ {
			fields = append(fields, styles.Show(col, b.At(cell.Ref{Col: col, Row: row})))
		}
		lines = append(lines, strings.Join(fields, " | "))
	}
	if lay.Footer != "" {
		lines = append(lines, lay.Footer)
	}
	return strings.Join(lines, "\n")
}

// Sum adds up the numbers of the range.
func Sum(b *book.Book, area cell.Range) int {
	total := 0
	for _, r := range area.Refs() {
		if v := b.At(r); v.Kind == cell.Number {
			total += v.Num
		}
	}
	return total
}
