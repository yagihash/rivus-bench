package wrap

import (
	"bytes"
	"fmt"
)

// ScanDart finds the functions of a Dart source whose body is an expression: a named function, method or
// getter (`f(x) => e;`, `get g => e;`, `operator ==(o) => e;`) and a closure (`(x) => e`). The arms of a
// switch expression (`pattern => e`) are not functions. A named function ends at a depth-0 `;`, a closure at a
// depth-0 `,`, `;` or the closer of the brackets it is in. A depth-0 `<` after a name in a closure may open
// type arguments with a comma, which the scanner cannot tell from a comparison: that is an error, and the
// author adds parentheses. What the scanner cannot decide is an error.
func ScanDart(src []byte) ([]ExprBody, error) {
	code, err := maskDart(src)
	if err != nil {
		return nil, err
	}
	s := newScanner(src, code)
	type frame struct{ sw, arm bool } // a switch expression's brace; its arm's body is open
	var stack []frame
	var out []ExprBody
	for i := 0; i < len(code); i++ {
		switch c := code[i]; c {
		case '(', '[':
			stack = append(stack, frame{})
		case '{':
			sw, err := s.isSwitchBrace(i)
			if err != nil {
				return nil, err
			}
			stack = append(stack, frame{sw: sw})
		case ')', ']', '}':
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		case ',':
			if n := len(stack); n > 0 {
				stack[n-1].arm = false
			}
		case '=':
			if i+1 >= len(code) || code[i+1] != '>' {
				continue
			}
			if n := len(stack); n > 0 && stack[n-1].sw && !stack[n-1].arm {
				stack[n-1].arm = true
				i++
				continue
			}
			head, closure, async, err := s.dartHead(i)
			if err != nil {
				return nil, err
			}
			from := s.skipSpace(i + 2)
			stops, more := ";", func(i int) (int, error) { return i, nil }
			if closure {
				stops, more = ",;", s.dartMore
			}
			to, err := s.exprEnd(from, stops, more)
			if err != nil {
				return nil, err
			}
			b := s.body(head, from, to, closure)
			b.Async = async
			out = append(out, b)
			i++
		}
	}
	return out, nil
}

// isSwitchBrace tells whether the `{` at i opens the arms of a switch expression. The cases of a switch statement
// (`switch (e) { case 1: … }`) have no arms: a `=>` there is a function's. A statement starts after `;`, `{`, `}`, `else` or `do`
// or at the start of the file, an expression after anything else; after `:` or `)` (a case label, a conditional
// expression, the body of an `if`) it cannot be told, which is an error.
func (s *scanner) isSwitchBrace(i int) (bool, error) {
	p := s.prev(i)
	if p < 0 || s.code[p] != ')' {
		return false, nil
	}
	o := s.matchOpen(p)
	if o < 0 {
		return false, nil
	}
	q := s.prev(o)
	if q < 0 {
		return false, nil
	}
	b, w := s.wordBefore(q)
	if w != "switch" {
		return false, nil
	}
	switch r := s.prev(b); {
	case r < 0 || s.code[r] == ';' || s.code[r] == '{' || s.code[r] == '}':
		return false, nil // a statement
	case s.isWordBefore(r, "else", "do"):
		return false, nil // the body of `else` or `do` is a statement
	case s.code[r] == ':' || s.code[r] == ')':
		return false, fmt.Errorf("%s: cannot tell a switch statement from a switch expression here: put the switch in a block or in parentheses", s.where(b))
	}
	return true, nil
}

// isWordBefore tells whether the identifier that ends at offset e is one of ws.
func (s *scanner) isWordBefore(e int, ws ...string) bool {
	_, w := s.wordBefore(e)
	for _, x := range ws {
		if w == x {
			return true
		}
	}
	return false
}

// dartKeywords are the words that may stand before a closure's `(`.
var dartKeywords = map[string]bool{"return": true, "await": true, "yield": true, "in": true, "case": true, "when": true, "else": true, "is": true, "as": true, "throw": true, "assert": true, "if": true, "while": true, "for": true, "switch": true}

// dartHead is the head of the function whose `=>` is at i, and whether it is a closure.
func (s *scanner) dartHead(i int) (head int, closure, async bool, err error) {
	c := s.code
	p := s.prev(i)
	if p < 0 {
		return 0, false, false, fmt.Errorf("%s: `=>` without a function", s.where(i))
	}
	if b, w := s.wordBefore(p); w == "async" {
		async = true
		if p = s.prev(b); p < 0 {
			return 0, false, false, fmt.Errorf("%s: `=>` without a function", s.where(i))
		}
	}
	if isIdent(c[p]) { // a getter: `get name =>`
		b, _ := s.wordBefore(p)
		if q := s.prev(b); q >= 0 {
			if _, w := s.wordBefore(q); w == "get" {
				return b, false, async, nil
			}
		}
	}
	if c[p] != ')' {
		return 0, false, false, fmt.Errorf("%s: cannot tell which function this `=>` is of", s.where(i))
	}
	o := s.matchOpen(p)
	q := s.prev(o)
	switch {
	case o < 0:
		return 0, false, false, fmt.Errorf("%s: unbalanced parentheses before `=>`", s.where(i))
	case q < 0, c[q] == '>' && q > 0 && c[q-1] == '=': // after `=>`
		return o, true, async, nil
	case isIdent(c[q]):
		b, w := s.wordBefore(q)
		if dartKeywords[w] {
			return o, true, async, nil
		}
		return b, false, async, nil
	case c[q] == '>': // `name<T>(x) =>`
		for d, j := 0, q; j >= 0; j-- {
			switch c[j] {
			case '>':
				d++
			case '<':
				if d--; d == 0 {
					if r := s.prev(j); r >= 0 && isIdent(c[r]) {
						b, _ := s.wordBefore(r)
						return b, false, async, nil
					}
					return o, true, async, nil
				}
			}
		}
		return 0, false, false, fmt.Errorf("%s: unbalanced `<>` before `(`", s.where(o))
	}
	// `operator ==(o) =>`: the operator's characters, then the word
	r := q
	for r >= 0 && !isSpace(c[r]) && !isIdent(c[r]) && c[r] != '(' && c[r] != ',' {
		r--
	}
	if r = s.prev(r + 1); r >= 0 && isIdent(c[r]) {
		if b, w := s.wordBefore(r); w == "operator" {
			return b, false, async, nil
		}
	}
	return o, true, async, nil
}

// dartMore finds, at depth 0 of a closure's expression, a `<` that may open type arguments with a comma.
func (s *scanner) dartMore(i int) (int, error) {
	c := s.code
	if c[i] != '<' {
		return i, nil
	}
	if p := s.prev(i); p < 0 || !isIdent(c[p]) {
		return i, nil
	}
	d, comma := 0, false
	for j := i; j < len(c); j++ {
		switch {
		case c[j] == '<':
			d++
		case c[j] == '>':
			if d--; d == 0 {
				if comma {
					return 0, fmt.Errorf("%s: type arguments with a comma in an expression body: put the expression in parentheses", s.where(i))
				}
				return i, nil
			}
		case c[j] == ',':
			comma = true
		case isIdent(c[j]) || isSpace(c[j]) || c[j] == '?' || c[j] == '.':
		default:
			return i, nil
		}
	}
	return i, nil
}

// maskDart blanks the strings and comments of Dart code. An interpolation `${…}` is part of its string; it
// cannot hold `=>`, because a function there would not be found.
func maskDart(src []byte) ([]byte, error) {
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
		case c == '\'' || c == '"':
			raw := i > 0 && src[i-1] == 'r' && (i < 2 || !isIdent(src[i-2]))
			end, err := dartStringEnd(src, i, raw)
			if err != nil {
				return nil, err
			}
			blank(m, i, end, lit)
			if raw {
				m[i-1] = lit
			}
			i = end
		default:
			i++
		}
	}
	return m, nil
}

// dartStringEnd is the offset after the string that starts at its quote at i.
func dartStringEnd(src []byte, i int, raw bool) (int, error) {
	q := src[i]
	n := 1
	if bytes.HasPrefix(src[i:], bytes.Repeat([]byte{q}, 3)) {
		n = 3
	}
	end := bytes.Repeat([]byte{q}, n)
	for j := i + n; j < len(src); j++ {
		switch {
		case bytes.HasPrefix(src[j:], end):
			return j + n, nil
		case raw:
		case src[j] == '\\':
			j++
		case src[j] == '$' && j+1 < len(src) && src[j+1] == '{':
			j++ // the `{`
			for d := 1; d > 0; {
				if j++; j >= len(src) {
					return 0, fmt.Errorf("unterminated interpolation")
				}
				switch src[j] {
				case '{':
					d++
				case '}':
					d--
				case '\'', '"':
					e, err := dartStringEnd(src, j, false)
					if err != nil {
						return 0, err
					}
					j = e - 1
				case '=':
					if j+1 < len(src) && src[j+1] == '>' {
						return 0, fmt.Errorf("`=>` inside a string interpolation cannot be wrapped")
					}
				}
			}
		}
	}
	return 0, fmt.Errorf("unterminated string")
}
