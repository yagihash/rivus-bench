package ptake

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/programs"
)

func TestPickCallee(t *testing.T) {
	p := &Program{Marker: map[string]programs.Marker{"layer b": {Kind: "layer", ID: "b", File: "pipe/s.go", Line: 12, Col: 3}}}
	two := []string{"pipe/agg.go:5:6 Agg.Take", "pipe/store.go:9:6 Store.Take"}
	lits := []string{"pipe/s.go:4:9 func-lit", "pipe/s.go:10:9 func-lit", "pipe/s.go:20:9 func-lit"}
	for _, c := range []struct {
		seen []string
		want string
		got  string // "" means an error
	}{
		{two[:1], "", two[0]},         // one callee: no label needed
		{two[:1], "Agg.Take", two[0]}, // a label that matches
		{two, "Store.Take", two[1]},   // two callees: the row's path uses the second
		{two, "", ""},                 // two callees, no label
		{two, "Push.Take", ""},        // never observed
		{two[:1], "Store.Take", ""},   // a label for a callee the runs did not see
		{nil, "", ""},                 // not a call at all
		{lits, "in:b", lits[1]},       // a function literal, named by the layer inside it
		{lits[2:], "in:b", ""},        // none starts before the marker
		{lits, "in:nope", ""},         // no such layer
		{[]string{"func-lit", "pipe/s.go:4:9 func-lit"}, "in:b", ""}, // a callee with no <file>:<line>:<col>
	} {
		got, err := p.pickCallee(c.seen, c.want)
		if (err != nil) != (c.got == "") || got != c.got {
			t.Errorf("pickCallee(%v, %q) = %q, %v; want %q", c.seen, c.want, got, err, c.got)
		}
	}
}

// A program with an async context in uses.ctxs is taken 3 times; one without, once.
func TestRuns(t *testing.T) {
	for ctxs, want := range map[string]int{"call": 1, "return": 1, "call,chan": 3, "listen": 3, "mpsc": 3, "scope": 3} {
		p := &Program{Reach: &programs.Reach{Uses: programs.Uses{Ctxs: strings.Split(ctxs, ",")}}}
		if got := p.runs(); got != want {
			t.Errorf("ctxs %s: %d runs, want %d", ctxs, got, want)
		}
	}
}

// callAt accepts the id in a matching pair of quotes only, and the call that the marker's kind names.
func TestCallAt(t *testing.T) {
	for _, c := range []struct {
		text, kind string
		typ        string // "" means an error
	}{
		{`source("a")`, "source", "int"},
		{`source('a')`, "source", "int"},
		{`sourceString("a")`, "source", "string"},
		{`source("a')`, "source", ""},
		{`source('a")`, "source", ""},
		{`source("b")`, "source", ""},
		{`sink("a", 1)`, "source", ""},
	} {
		p := &Program{Srcs: map[string][]byte{"f": []byte(c.text)}, Marker: map[string]programs.Marker{c.kind + " a": {Kind: c.kind, ID: "a", File: "f", Line: 1, Col: 1}}}
		_, typ, err := p.callAt(c.kind, "a")
		if (err == nil) != (c.typ != "") || typ != c.typ {
			t.Errorf("%s: got %q, %v", c.text, typ, err)
		}
	}
}
