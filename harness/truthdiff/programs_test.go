package truthdiff

import (
	"strings"
	"testing"
)

const progRow = `{"fixture":"shop","id":"req-ok--r-body--k-audit","flow":true,"implicit":false,"type":"int","source":"a.go:3:1","sink":"a.go:9:1","prog":"go-prog-shop","hops":[{"edge":"arg-param","site":"a.go:5:2","callee":"svc"}]}` + "\n"

const progCall = `{"fixture":"shop","prog":"go-prog-shop","site":"a.go:4:2","callee":"a.go:4:9 g","implicit":false,"kind":"static"}` + "\n"

var progKinds = []string{"prog-flow", "prog-calls"}

func progTree(t *testing.T, flow, calls string) Tree {
	return tree(t, map[string]string{
		"programs/go/truth/shop.flow.jsonl":  flow,
		"programs/go/truth/shop.calls.jsonl": calls,
		"programs/go/shop/main.go":           "package main", // a program file: not truth
		"programs/go/_meta.json":             "{}",
	})
}

func TestProgKindsAdded(t *testing.T) {
	cs, err := Diff(tree(t, nil), progTree(t, progRow, progCall), progKinds)
	if err != nil || len(cs) != 2 {
		t.Fatalf("%v %+v", err, cs)
	}
	for _, c := range cs {
		if c.Class != Added || structure(c, nil, nil) != NewProgram {
			t.Errorf("%+v", c)
		}
	}
	if cs[1].Key != "go/shop/req-ok--r-body--k-audit" || cs[1].Fixture != "shop" {
		t.Errorf("key %+v", cs[1])
	}
	if p := cs[1].paths(); len(p) != 1 || p[0] != "programs/go/truth/shop.flow.jsonl" {
		t.Errorf("paths %v", p)
	}
}

func TestProgFlowMovedAndVerdict(t *testing.T) {
	diff := func(n string) Change {
		cs, err := Diff(progTree(t, progRow, ""), progTree(t, n, ""), progKinds)
		if err != nil || len(cs) != 1 {
			t.Fatalf("%v %+v", err, cs)
		}
		return cs[0]
	}
	if c := diff(strings.ReplaceAll(progRow, "a.go:5:2", "a.go:6:2")); c.Class != Moved {
		t.Errorf("hop site: %+v", c)
	}
	if c := diff(strings.Replace(progRow, `"flow":true`, `"flow":false,"reason":"sanitized"`, 1)); c.Class != Verdict {
		t.Errorf("flow: %+v", c)
	}
	if c := diff(strings.Replace(progRow, `"arg-param"`, `"dispatch"`, 1)); c.Class != Fields {
		t.Errorf("edge: %+v", c)
	}
}

// axis and shared_pair are derived fields, not verdicts: a change of only one is `fields`.
// With a toolchain change of the language, rule 1 still gives toolchain-update (it covers verdict and fields alike).
func TestProgAxisSharedPairAreFields(t *testing.T) {
	base := strings.Replace(progRow, `"prog"`, `"axis":"ctx","shared_pair":"a--b","prog"`, 1)
	for _, ch := range [][2]string{{`"axis":"ctx"`, `"axis":"field"`}, {`"shared_pair":"a--b"`, `"shared_pair":"a--c"`}} {
		cs, err := Diff(progTree(t, base, ""), progTree(t, strings.Replace(base, ch[0], ch[1], 1), ""), progKinds)
		if err != nil || len(cs) != 1 {
			t.Fatalf("%v %+v", err, cs)
		}
		if cs[0].Class != Fields {
			t.Errorf("%s: %+v", ch[0], cs[0])
		}
		if got := structure(cs[0], nil, nil); got != "" {
			t.Errorf("%s: structure %q", ch[0], got)
		}
		if got := structure(cs[0], nil, map[string]bool{"go": true}); got != ToolchainUpdate {
			t.Errorf("%s with toolchain change: %q", ch[0], got)
		}
	}
}

func TestProgKeysFollowRules(t *testing.T) {
	check := func(allow []KeyChange) []Change {
		cs, err := Diff(progTree(t, progRow, progCall), progTree(t, "", ""), progKinds)
		if err != nil {
			t.Fatal(err)
		}
		return RemovedKeys(cs, allow)
	}
	if got := check(nil); len(got) != 2 {
		t.Fatalf("a lost key must fail: %+v", got)
	}
	allow := []KeyChange{{Kind: "prog-flow", Lang: "go", Fixture: "shop", Reason: "r"}, {Kind: "prog-calls", Lang: "go", Fixture: "shop", Reason: "r"}}
	if got := check(allow); len(got) != 0 {
		t.Fatalf("entries must allow: %+v", got)
	}
}

func TestProgCoverageIdIsAddedProgram(t *testing.T) {
	c := Change{Kind: "coverage", Class: Added, Lang: "go", Fixture: "prog-shop", Key: "go-prog-shop"}
	if structure(c, nil, nil) != NewProgram {
		t.Error("coverage id go-prog-shop is not a new program")
	}
	if !(KeyChange{Kind: "coverage", Lang: "go", Fixture: "prog-shop"}).covers(Change{Kind: "coverage", Key: "go-prog-shop"}) {
		t.Error("an entry does not cover the coverage id")
	}
}

// A tree with no programs/ has the summary and digests it had before.
func TestNoProgramsNoChange(t *testing.T) {
	files := map[string]string{"truth/go/f.flow.jsonl": base}
	d, err := Digests(tree(t, files), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range progKinds {
		if _, ok := d[k]; ok {
			t.Errorf("digest of %s without programs", k)
		}
	}
	files["programs/go/truth/shop.flow.jsonl"] = progRow
	d2, _ := Digests(tree(t, files), nil)
	if d2["prog-flow"] == "" || d2["flow"] != d["flow"] {
		t.Errorf("%v", d2)
	}
}
