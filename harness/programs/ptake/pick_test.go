package ptake

import (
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

// A program that declares an async implicit call or layer is taken 3 times; one without, once.
func TestRuns(t *testing.T) {
	for _, c := range []struct {
		kind, edge string
		want       int
	}{
		{"call", "return-result", 1}, {"std-callback", "capture", 1},
		{"go", "", 3}, {"thread-spawn", "", 3}, {"thread-scope", "", 3}, {"await-std", "", 3},
		{"", "chan-send", 3}, {"", "chan-recv", 3}, {"", "stream-add", 3}, {"", "stream-event", 3}, {"", "then-callback", 3},
	} {
		p := &Program{Reach: &programs.Reach{ImplicitCalls: []string{c.kind}, Layers: map[string]string{"a": c.edge}}}
		if got := p.runs(); got != c.want {
			t.Errorf("kind %q edge %q: %d runs, want %d", c.kind, c.edge, got, c.want)
		}
	}
}

// The committed programs that declared an async context, when reach.json still did (uses.ctxs), are still taken 3 times.
func TestRunsCommitted(t *testing.T) {
	for _, lang := range []string{"go", "dart", "rust"} {
		r, err := programs.LoadReach("../../../templates/" + lang + "/programs/eventbus/reach.json")
		if err != nil {
			t.Fatal(err)
		}
		if got := (&Program{Reach: r}).runs(); got != 3 {
			t.Errorf("%s eventbus: %d runs, want 3", lang, got)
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
