package wrap

import (
	"bytes"
	"fmt"
)

// ScanRust finds the closures of a Rust source whose body is an expression (`|x| e`). A closure with a
// block body (`|x| {…}`, or `|x| -> T {…}`) has a statement for the probe and is not listed. A `|…|` is a
// closure only after `(`, `,`, `=`, `[`, `{`, `;`, `=>`, `move` or `return`; the expression ends at a depth-0
// `,` or `;`, or at the closer of the brackets it is in. What the scanner cannot decide is an error.
func ScanRust(src []byte) ([]ExprBody, error) {
	code, err := maskRust(src)
	if err != nil {
		return nil, err
	}
	s := newScanner(src, code)
	var out []ExprBody
	for i := 0; i < len(code); i++ {
		head, end, ok := s.rustClosure(i)
		if !ok {
			continue
		}
		s.bars[end-1] = true
		i = end - 1 // nested closures of the body are found next
		k := s.skipSpace(end)
		if k >= len(code) {
			return nil, fmt.Errorf("%s: closure without a body", s.where(head))
		}
		if code[k] == '{' || bytes.HasPrefix(code[k:], []byte("->")) {
			continue
		}
		to, err := s.exprEnd(k, ",;", s.rustMore)
		if err != nil {
			return nil, err
		}
		out = append(out, s.body(head, k, to, true))
	}
	return out, nil
}

// rustMore skips what at depth 0 of an expression holds a `,` that does not end it: the parameters of a nested
// closure and a turbofish.
func (s *scanner) rustMore(i int) (int, error) {
	if _, end, ok := s.rustClosure(i); ok {
		s.bars[end-1] = true
		return end - 1, nil
	}
	c := s.code
	if c[i] == '<' && i >= 2 && c[i-1] == ':' && c[i-2] == ':' {
		for d, j := 0, i; j < len(c); j++ {
			switch {
			case c[j] == '<':
				d++
			case c[j] == '>' && c[j-1] != '-':
				if d--; d == 0 {
					return j, nil
				}
			}
		}
		return 0, fmt.Errorf("%s: unclosed turbofish", s.where(i))
	}
	return i, nil
}

// rustClosure tells whether the byte at i starts the parameters of a closure: head is the offset of the
// closure's first token (`move` or `|`), end the offset after the closing `|`.
func (s *scanner) rustClosure(i int) (head, end int, ok bool) {
	c := s.code
	if c[i] != '|' {
		return 0, 0, false
	}
	head = i
	p := s.prev(i)
	if p < 0 {
		return 0, 0, false
	}
	switch c[p] {
	case '(', ',', '[', '{', ';':
	case '|': // `|x| |y| e`: the closure's body is a closure
		if !s.bars[p] {
			return 0, 0, false
		}
	case '=':
		// `=` itself, or the end of `=>`; not `==`, `<=`, `+=`, ...
		if p > 0 && bytes.IndexByte([]byte("=!<>+-*/%&|^"), c[p-1]) >= 0 {
			return 0, 0, false
		}
	case '>':
		if p == 0 || c[p-1] != '=' {
			return 0, 0, false
		}
	default:
		b, w := s.wordBefore(p)
		if w != "move" && w != "return" {
			return 0, 0, false
		}
		if w == "move" {
			head = b
		}
	}
	if (c[p] == '{' || c[p] == ',') && s.armAhead(i+1) {
		return 0, 0, false
	}
	if c[i+1] == '|' {
		return head, i + 2, true
	}
	for d, j := 0, i+1; j < len(c); j++ {
		switch c[j] {
		case '(', '[', '<':
			d++
		case ')', ']':
			d--
		case '>':
			if c[j-1] != '-' {
				d--
			}
		case '|':
			if d <= 0 {
				return head, j + 1, true
			}
		case '{', ';':
			return 0, 0, false
		}
	}
	return 0, 0, false
}

// maskRust blanks the strings, characters and comments of Rust code. A lifetime is not a character.
func maskRust(src []byte) ([]byte, error) {
	m := bytes.Clone(src)
	for i := 0; i < len(src); {
		c := src[i]
		switch {
		case c == '/' && i+1 < len(src) && src[i+1] == '/':
			j := bytes.IndexByte(src[i:], '\n')
			if j < 0 {
				j = len(src) - i
			}
			blank(m, i, i+j, ' ')
			i += j
		case c == '/' && i+1 < len(src) && src[i+1] == '*':
			d, j := 1, i+2
			for ; j < len(src) && d > 0; j++ {
				switch {
				case src[j] == '/' && j+1 < len(src) && src[j+1] == '*':
					d, j = d+1, j+1
				case src[j] == '*' && j+1 < len(src) && src[j+1] == '/':
					d, j = d-1, j+1
				}
			}
			if d > 0 {
				return nil, fmt.Errorf("unterminated comment")
			}
			blank(m, i, j, ' ')
			i = j
		case c == '"':
			j := i + 1
			for ; j < len(src) && src[j] != '"'; j++ {
				if src[j] == '\\' {
					j++
				}
			}
			if j >= len(src) {
				return nil, fmt.Errorf("unterminated string")
			}
			blank(m, i, j+1, lit)
			i = j + 1
		case c == '\'':
			switch {
			case i+1 < len(src) && src[i+1] == '\\':
				j := bytes.IndexByte(src[i+3:], '\'')
				if j < 0 {
					return nil, fmt.Errorf("unterminated character")
				}
				blank(m, i, i+3+j+1, lit)
				i += 3 + j + 1
			case i+1 < len(src) && i+1+runeLen(src, i+1) < len(src) && src[i+1+runeLen(src, i+1)] == '\'':
				n := i + 1 + runeLen(src, i+1) + 1
				blank(m, i, n, lit)
				i = n
			default: // a lifetime
				i++
			}
		case isIdent(c):
			j := i
			for j < len(src) && isIdent(src[j]) {
				j++
			}
			w := string(src[i:j])
			if w == "r" && j+1 < len(src) && src[j] == '#' && isIdent(src[j+1]) {
				// a raw identifier (`r#type`): an ordinary word, kept as it is
				for j++; j < len(src) && isIdent(src[j]); j++ {
				}
			} else if (w == "r" || w == "br" || w == "cr") && j < len(src) && (src[j] == '"' || src[j] == '#') {
				h := j
				for h < len(src) && src[h] == '#' {
					h++
				}
				if h >= len(src) || src[h] != '"' {
					return nil, fmt.Errorf("bad raw string")
				}
				end := bytes.Index(src[h+1:], append([]byte{'"'}, bytes.Repeat([]byte{'#'}, h-j)...))
				if end < 0 {
					return nil, fmt.Errorf("unterminated raw string")
				}
				j = h + 1 + end + 1 + (h - j)
				blank(m, i, j, lit)
			}
			i = j
		default:
			i++
		}
	}
	return m, nil
}

// armAhead tells whether the text from i, after a `|` that follows `{` or `,`, is a match arm with a leading `|`
// (`| A | B => e`) and no closure: a `=>` comes at depth 0 before a `,`, a `;` or the closer of the brackets. The
// body of a closure is an expression or a block, so a `=>` of its own is always inside brackets.
func (s *scanner) armAhead(i int) bool {
	c := s.code
	for d, j := 0, i; j < len(c); j++ {
		switch c[j] {
		case '(', '[', '{':
			d++
		case ')', ']', '}':
			if d--; d < 0 {
				return false
			}
		case ',', ';':
			if d == 0 {
				return false
			}
		case '>':
			if d == 0 && c[j-1] == '=' {
				return true
			}
		}
	}
	return false
}
