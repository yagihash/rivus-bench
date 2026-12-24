// Package view renders parts of a sheet as text.
package view

import (
	"strconv"
	"strings"

	"github.com/yagihash/rivus-bench/programs/go/sheet/book"
	"github.com/yagihash/rivus-bench/programs/go/sheet/cell"
)

// Grid draws a range as lines of columns, with the column letters on top and the row numbers on the left.
func Grid(b *book.Book, area cell.Range) string {
	var out strings.Builder
	for col := area.From.Col; col <= area.To.Col; col++ {
		out.WriteString("|" + cell.Letters(col))
	}
	for row := area.From.Row; row <= area.To.Row; row++ {
		out.WriteString("\n" + strconv.Itoa(row))
		for col := area.From.Col; col <= area.To.Col; col++ {
			out.WriteString("|" + b.At(cell.Ref{Col: col, Row: row}).String())
		}
	}
	return out.String()
}

// CSV writes the values of a range as comma separated lines.
func CSV(b *book.Book, area cell.Range) string {
	var lines []string
	for row := area.From.Row; row <= area.To.Row; row++ {
		var fields []string
		for col := area.From.Col; col <= area.To.Col; col++ {
			fields = append(fields, quote(b.At(cell.Ref{Col: col, Row: row}).String()))
		}
		lines = append(lines, strings.Join(fields, ","))
	}
	return strings.Join(lines, "\n")
}

func quote(field string) string {
	if strings.ContainsAny(field, ",\"\n") {
		return "\"" + strings.ReplaceAll(field, "\"", "\"\"") + "\""
	}
	return field
}

// Line is the status line of one cell: its name, its value and, for a formula, the formula.
func Line(b *book.Book, at cell.Ref) string {
	text := at.Name() + ": " + b.At(at).String()
	if input := b.Input(at); strings.HasPrefix(input, "=") {
		text += " (" + input + ")"
	}
	return text
}

// History describes each change on a line of its own.
func History(changes []book.Change) string {
	var out strings.Builder
	for _, c := range changes {
		out.WriteString(c.Ref.Name() + " [" + c.Before + "] -> [" + c.After + "]\n")
	}
	return out.String()
}
