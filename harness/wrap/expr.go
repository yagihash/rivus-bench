package wrap

import (
	"bytes"
	"fmt"
	"sort"
	"unicode/utf8"
)

// Pos is a place in a source: Line is 1-based, Off the byte offset in the line.
type Pos struct{ Line, Off int }

// ExprBody is a function or closure whose body is one expression (Dart `=> e`, Rust `|x| e`), found by
// ScanDart or ScanRust. The expression has no statement for an entry probe, so take-truth wraps it: the
// edits of RustEdits and DartEdits put the probe and the exit hook around the expression, and Map.Back maps
// positions back to the committed text.
type ExprBody struct {
	// Head is the token the probe's id names: a Rust closure's `|` (or `move`); a Dart named function's,
	// method's or getter's name; a Dart closure's `(`.
	Head Pos
	// From is the first byte of the expression, To the byte after its last (the end is on To's line).
	From, To Pos
	// Closure is true for a Dart closure `(x) => e`; false for a named function, method or getter.
	Closure bool
	// Async is true for `async =>`: the expression may await, which the wrapper's `() => e` cannot hold.
	Async bool
}

// RustEdits are the two edits that make the expression of a closure a block with the entry probe.
func (b ExprBody) RustEdits(id string) []Edit {
	return []Edit{
		{b.From.Line, b.From.Off, 0, fmt.Sprintf(`{ let _a = p("%s").guard(); `, id)},
		{b.To.Line, b.To.Off, 0, " }"},
	}
}

// DartEdits are the two edits that put the expression under the exit hook (§2.4), as the committed
// `=> <expr> // @p` marker of a fixture does.
func (b ExprBody) DartEdits(id string) []Edit {
	return []Edit{
		{b.From.Line, b.From.Off, 0, fmt.Sprintf(exprBefore, id)},
		{b.To.Line, b.To.Off, 0, exprAfter},
	}
}

// scanner is the code of a source with strings, characters and comments blanked (newlines kept, so every
// offset is the source's offset).
type scanner struct {
	src, code []byte
	starts    []int        // offset of each line
	bars      map[int]bool // the closing `|` of the parameters of the closures found (Rust)
}

func newScanner(src, code []byte) *scanner {
	s := &scanner{src: src, code: code, starts: []int{0}, bars: map[int]bool{}}
	for i, c := range src {
		if c == '\n' {
			s.starts = append(s.starts, i+1)
		}
	}
	return s
}

func (s *scanner) pos(off int) Pos {
	n := sort.SearchInts(s.starts, off+1) // the first line that starts after off
	return Pos{n, off - s.starts[n-1]}
}

func (s *scanner) body(head, from, to int, closure bool) ExprBody {
	return ExprBody{s.pos(head), s.pos(from), s.pos(to), closure, false}
}

// lit stands for the bytes of a string or character in the masked code: not space, so that an expression that is only a
// literal is not empty, and not a byte of a name.
const lit = 1

// blank replaces [a, b) of m by f, but keeps newlines.
func blank(m []byte, a, b int, f byte) {
	for k := a; k < b && k < len(m); k++ {
		if m[k] != '\n' {
			m[k] = f
		}
	}
}

func isIdent(c byte) bool {
	return c == '_' || c == '$' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80
}

func isSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' }

// skipSpace is the offset of the first non-space byte at or after i.
func (s *scanner) skipSpace(i int) int {
	for i < len(s.code) && isSpace(s.code[i]) {
		i++
	}
	return i
}

// prev is the offset of the last non-space byte before i, or -1.
func (s *scanner) prev(i int) int {
	for i--; i >= 0 && isSpace(s.code[i]); i-- {
	}
	return i
}

// wordBefore is the identifier that ends at offset e (inclusive): its start and text.
func (s *scanner) wordBefore(e int) (int, string) {
	b := e
	for b >= 0 && isIdent(s.code[b]) {
		b--
	}
	return b + 1, string(s.code[b+1 : e+1])
}

// matchOpen is the offset of the `(`, `[` or `{` that the closer at offset i closes, or -1.
func (s *scanner) matchOpen(i int) int {
	d := 0
	for ; i >= 0; i-- {
		switch s.code[i] {
		case ')', ']', '}':
			d++
		case '(', '[', '{':
			if d--; d == 0 {
				return i
			}
		}
	}
	return -1
}

// exprEnd is the offset after the last byte of the expression that starts at from. It ends at a depth-0
// byte of stops, or at the closer of the brackets the expression is in (always); `more` is called for the
// byte at i of depth 0 and may move i on (a nested closure's parameters) or fail.
func (s *scanner) exprEnd(from int, stops string, more func(i int) (int, error)) (int, error) {
	depth := 0
	for i := from; i < len(s.code); i++ {
		switch c := s.code[i]; c {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth == 0 {
				return s.trim(from, i)
			}
			depth--
		default:
			if depth > 0 {
				continue
			}
			if bytes.IndexByte([]byte(stops), c) >= 0 {
				return s.trim(from, i)
			}
			j, err := more(i)
			if err != nil {
				return 0, err
			}
			i = j
		}
	}
	return 0, fmt.Errorf("%s: the expression has no end", s.where(from))
}

// trim is the end of the expression [from, i) without the space before i.
func (s *scanner) trim(from, i int) (int, error) {
	if e := s.prev(i) + 1; e > from {
		return e, nil
	}
	return 0, fmt.Errorf("%s: the expression is empty", s.where(from))
}

func (s *scanner) where(off int) string {
	p := s.pos(off)
	return fmt.Sprintf("%d:%d", p.Line, p.Off+1)
}

// runeLen is the length of the UTF-8 character at i.
func runeLen(src []byte, i int) int {
	_, n := utf8.DecodeRune(src[i:])
	return n
}
