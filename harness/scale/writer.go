package scale

import (
	"fmt"
	"strings"
)

// Pos is a position in a generated file: 1-based line and 1-based byte column, as the fixtures' `file:line:col` rows use.
type Pos struct{ Line, Col int }

// At renders the position of file as `file:line:col`.
func (p Pos) At(file string) string { return fmt.Sprintf("%s:%d:%d", file, p.Line, p.Col) }

// Writer builds the text of one generated file and tells the position of every token it is asked about, so no line number is typed
// anywhere (PLAN §3). Indent is the unit of one level (a tab in Go, two spaces in Dart, four in Rust).
type Writer struct {
	Indent string
	depth  int
	buf    strings.Builder
	line   int // 0-based number of completed lines
	col    int // bytes written on the current line
}

// Open and Close change the indentation level of the following lines.
func (w *Writer) Open()  { w.depth++ }
func (w *Writer) Close() { w.depth-- }

// Tok writes s on the current line, without a line end, and returns the position of its first byte.
func (w *Writer) Tok(s string) Pos {
	if w.col == 0 && s != "" {
		w.write(strings.Repeat(w.Indent, w.depth))
	}
	p := Pos{w.line + 1, w.col + 1}
	w.write(s)
	return p
}

// End finishes the current line.
func (w *Writer) End() {
	w.buf.WriteByte('\n')
	w.line++
	w.col = 0
}

// Line writes s as a whole line (indented, empty lines stay empty).
func (w *Writer) Line(s string) {
	w.Tok(s)
	w.End()
}

// LineMark writes s as a whole line and returns the position of the first occurrence of tok in it (the zero Pos if tok is not in s).
func (w *Writer) LineMark(s, tok string) Pos {
	p := w.Tok(s)
	w.End()
	i := strings.Index(s, tok)
	if i < 0 || s == "" {
		return Pos{}
	}
	return Pos{p.Line, p.Col + i}
}

func (w *Writer) write(s string) {
	w.buf.WriteString(s)
	w.col += len(s)
}

// Bytes is the text written so far.
func (w *Writer) Bytes() []byte { return []byte(w.buf.String()) }

// Lines is the number of lines finished so far.
func (w *Writer) Lines() int { return w.line }
