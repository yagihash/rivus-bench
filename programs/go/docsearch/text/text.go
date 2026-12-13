// Package text turns the text of a field into terms: a tokenizer, a stop list and the analyzers that normalise a token. The analyzers
// are three types behind one interface, and For chooses one by its name.
package text

import (
	"slices"
	"strings"
	"unicode"
)

// Analyzer normalises one token.
type Analyzer interface {
	Apply(tok string) string
}

// Lower keeps the token as it is, in lower case.
type Lower struct{}

// Fold lower-cases and strips the accents of a token.
type Fold struct{}

// Stem lower-cases a token and cuts a plural or an -ing ending.
type Stem struct{}

var accents = strings.NewReplacer("é", "e", "è", "e", "ü", "u", "ö", "o", "ñ", "n")

func (Lower) Apply(tok string) string {
	return strings.ToLower(tok)
}

func (Fold) Apply(tok string) string {
	return accents.Replace(strings.ToLower(tok))
}

func (Stem) Apply(tok string) string {
	t := strings.ToLower(tok)
	for _, suf := range []string{"ing", "es", "s"} {
		if len(t) > len(suf)+2 && strings.HasSuffix(t, suf) {
			return t[:len(t)-len(suf)]
		}
	}
	return t
}

// For is the analyzer called name; an unknown name gets Lower.
func For(name string) Analyzer {
	switch name {
	case "stem":
		return Stem{}
	case "fold":
		return Fold{}
	}
	return Lower{}
}

var stop = []string{"a", "an", "and", "of", "the", "to"}

// Tokens splits s into words: letters, digits and hyphens stay inside a word.
func Tokens(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-'
	})
}

// Term is an analysed token and the position that it had in the text.
type Term struct {
	Text string
	Pos  int
}

// Analyze tokenizes s, applies a to each token and drops the stop words. A dropped word still counts in the positions, as phrase queries need.
func Analyze(a Analyzer, s string) []Term {
	var out []Term
	for i, tok := range Tokens(s) {
		t := a.Apply(tok)
		if !slices.Contains(stop, t) {
			out = append(out, Term{t, i})
		}
	}
	return out
}
