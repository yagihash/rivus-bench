// Package rank scores and orders hits. A scorer is a closure that a maker returns: the maker captures its weight or boost, so two scorers
// of one maker differ only in what they captured. Top keeps the best hits and Snippet cuts the text around a word.
package rank

import (
	"slices"
	"sort"
	"strings"

	"github.com/yagihash/rivus-bench/programs/go/docsearch/model"
	"github.com/yagihash/rivus-bench/programs/go/docsearch/text"
)

// Scorer gives the score of a hit.
type Scorer func(h model.Hit) int

// Weight scores a hit as its term frequency times w.
func Weight(w int) Scorer {
	return func(h model.Hit) int {
		return h.Score * w
	}
}

// Boost scores a hit as its term frequency plus by.
func Boost(by int) Scorer {
	return func(h model.Hit) int {
		return h.Score + by
	}
}

// Label makes the function that shows a hit as its title under a tag.
func Label(tag string) func(h model.Hit) string {
	return func(h model.Hit) string {
		return tag + ":" + h.Title
	}
}

// Highlight is the words of s, with the ones that stem to a word of the query in brackets.
func Highlight(s string, words []string) string {
	var out []string
	var toks []string = text.Tokens(s)
	for _, t := range toks {
		if slices.Contains(words, text.For("stem").Apply(t)) {
			t = "[" + t + "]"
		}
		out = append(out, t)
	}
	return strings.Join(out, " ")
}

// Top keeps the k best hits by sc, the lower document first among equals.
func Top(hs []model.Hit, k int, sc Scorer) []model.Hit {
	out := append([]model.Hit{}, hs...)
	sort.SliceStable(out, func(i, j int) bool {
		a := sc(out[i])
		b := sc(out[j])
		return a > b || a == b && out[i].Doc < out[j].Doc
	})
	if len(out) > k {
		out = out[:k]
	}
	return out
}

// Snippet is the words of body around the first word that stems to w, width words on each side; a body without w starts at its first word.
func Snippet(body, w string, width int) string {
	var ws []string = text.Tokens(body)
	at := 0
	for i, t := range ws {
		if text.For("stem").Apply(t) == w {
			at = i
			break
		}
	}
	return strings.Join(ws[max(0, at-width):min(len(ws), at+width+1)], " ")
}
