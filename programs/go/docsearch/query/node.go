package query

import (
	"slices"
	"sort"
	"strings"

	"github.com/yagihash/rivus-bench/programs/go/docsearch/index"
	"github.com/yagihash/rivus-bench/programs/go/docsearch/model"
	"github.com/yagihash/rivus-bench/programs/go/docsearch/text"
)

// Node is a part of a query tree. Match gives the postings that satisfy it: the documents, and the positions that matched.
type Node interface {
	Match(ix *index.Index) []model.Posting
}

// Term matches the documents that have an analysed word.
type Term struct{ Text string }

// Phrase matches the documents that have its words one after the other, at the distances that they have in the query.
type Phrase struct{ Terms []text.Term }

// Any matches what one of its nodes matches, and adds up the positions of a document.
type Any struct{ Nodes []Node }

// Filter drops the documents of an author from what its node matches.
type Filter struct {
	In   Node
	Skip string
}

func (t Term) Match(ix *index.Index) []model.Posting {
	return ix.Postings("terms", t.Text)
}

func (p Phrase) Match(ix *index.Index) []model.Posting {
	var out []model.Posting
	var firsts []model.Posting = ix.Postings("terms", p.Terms[0].Text)
	for _, first := range firsts {
		var at []int
		var poss []int = first.Pos
		for _, pos := range poss {
			if p.follows(ix, first.Doc, pos) {
				at = append(at, pos)
			}
		}
		if len(at) > 0 {
			out = append(out, model.Posting{Doc: first.Doc, Pos: at})
		}
	}
	return out
}

// follows says whether the other words of the phrase come after the first one at pos, in the document.
func (p Phrase) follows(ix *index.Index, doc, pos int) bool {
	for _, t := range p.Terms[1:] {
		if !has(ix.Postings("terms", t.Text), doc, pos+t.Pos-p.Terms[0].Pos) {
			return false
		}
	}
	return true
}

func has(ps []model.Posting, doc, pos int) bool {
	for _, p := range ps {
		if p.Doc == doc && slices.Contains(p.Pos, pos) {
			return true
		}
	}
	return false
}

func (a Any) Match(ix *index.Index) []model.Posting {
	var all []model.Posting
	for _, n := range a.Nodes {
		all = append(all, n.Match(ix)...)
	}
	sort.SliceStable(all, func(i, j int) bool {
		return all[i].Doc < all[j].Doc
	})
	var out []model.Posting
	for _, p := range all {
		if k := len(out) - 1; k >= 0 && out[k].Doc == p.Doc {
			out[k].Pos = append(out[k].Pos, p.Pos...)
		} else {
			out = append(out, model.Posting{Doc: p.Doc, Pos: slices.Clone(p.Pos)})
		}
	}
	return out
}

func (f Filter) Match(ix *index.Index) []model.Posting {
	var out []model.Posting
	for _, p := range f.In.Match(ix) {
		if ix.Doc(p.Doc).Author != f.Skip {
			out = append(out, p)
		}
	}
	return out
}

// Parse reads a query: bare words are terms, and the words between double quotes are a phrase. An is the analyzer of the words.
func Parse(q string, an text.Analyzer) []Node {
	var nodes []Node
	for i, part := range strings.Split(q, "\"") {
		var ts []text.Term = text.Analyze(an, part)
		if i%2 == 1 && len(ts) > 1 {
			nodes = append(nodes, Phrase{ts})
			continue
		}
		for _, t := range ts {
			nodes = append(nodes, Term{t.Text})
		}
	}
	return nodes
}

// Walk calls visit for n and for every node below it.
func Walk(n Node, visit func(Node)) {
	visit(n)
	switch v := n.(type) {
	case Any:
		for _, c := range v.Nodes {
			Walk(c, visit)
		}
	case Filter:
		Walk(v.In, visit)
	}
}

// Words lists the words of the terms and phrases of a tree, in order and once.
func Words(n Node) []string {
	var ws []string
	Walk(n, func(m Node) {
		switch v := m.(type) {
		case Term:
			ws = append(ws, v.Text)
		case Phrase:
			for _, t := range v.Terms {
				ws = append(ws, t.Text)
			}
		}
	})
	sort.Strings(ws)
	return slices.Compact(ws)
}
