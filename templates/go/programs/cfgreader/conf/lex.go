package conf

import "strings"

// The kinds of token.
const (
	Word = iota + 1
	Eq
	NL
)

// Tok is one token of the text.
type Tok struct {
	Kind int
	Text string
}

// Lex splits the text of a file into words, "=" signs and line ends. A comment runs from "#" to the end of its line.
func Lex(src string) []Tok {
	var toks []Tok
	i := 0
	for i < len(src) {
		c := src[i]
		switch {
		case c == '#':
			for i < len(src) && src[i] != '\n' {
				i++
			}
			continue
		case c == ' ' || c == '\t':
			i++
			continue
		case c == '\n':
			toks = append(toks, Tok{Kind: NL})
		case c == '=':
			toks = append(toks, Tok{Kind: Eq})
		default:
			j := i
			for j < len(src) && !strings.ContainsRune(" \t\n=#", rune(src[j])) {
				j++
			}
			toks = append(toks, Tok{Kind: Word, Text: src[i:j]})
			i = j
			continue
		}
		i++
	}
	return toks
}
