// Package text turns the text of a field into terms: a tokenizer, a stop list and the analyzers that normalise a token. The analyzers
// are three types behind one interface, and For chooses one by its name.
package text

import (
	"slices"
	"strings"
	"unicode"
)

// Analyzer normalises tokens, and remembers the ones it has produced: its vocabulary, which the index writes to the snapshot and the
// suggestions list.
type Analyzer interface {
	Apply(tok string) string
	Vocab() []string
}

// Lower keeps the token as it is, in lower case.
type Lower struct{ seen []string }

// Fold lower-cases and strips the accents of a token.
type Fold struct{ seen []string }

// Stem lower-cases a token and cuts a plural or an -ing ending.
type Stem struct{ seen []string }

var accents = strings.NewReplacer("é", "e", "è", "e", "ü", "u", "ö", "o", "ñ", "n")

func (l *Lower) Apply(tok string) string {
	t := strings.ToLower(tok)
	l.seen = append(l.seen, t)
	return t
}

func (l *Lower) Vocab() []string {
	return l.seen
}

func (f *Fold) Apply(tok string) string {
	t := accents.Replace(strings.ToLower(tok))
	f.seen = append(f.seen, t)
	return t
}

func (f *Fold) Vocab() []string {
	return f.seen
}

func (s *Stem) Apply(tok string) string {
	t := strings.ToLower(tok)
	for _, suf := range []string{"ing", "es", "s"} {
		if len(t) > len(suf)+2 && strings.HasSuffix(t, suf) {
			t = t[:len(t)-len(suf)]
			break
		}
	}
	s.seen = append(s.seen, t)
	return t
}

func (s *Stem) Vocab() []string {
	return s.seen
}

// For is the analyzer called name; an unknown name gets Lower.
func For(name string) Analyzer {
	switch name {
	case "stem":
		return &Stem{}
	case "fold":
		return &Fold{}
	}
	return &Lower{}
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
