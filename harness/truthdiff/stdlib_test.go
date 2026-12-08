package truthdiff

import (
	"strings"
	"testing"
)

const stdRow = `{"fixture":"strings","id":"go-stdlib-strings.ToUpper","flow":true,"implicit":false,"type":"string","source":"a.go:3:1","sink":"a.go:9:1","std_func":"strings.ToUpper","std_pkg":"strings","std_kind":"strings","carry":"derived","verbatim":false}` + "\n"

const stdCall = `{"fixture":"strings","site":"a.go:4:2","callee":"a.go:4:9 ToUpper","implicit":false,"kind":"static"}` + "\n"

var stdKinds = []string{"std-flow", "std-calls"}

func stdTree(t *testing.T, flow, calls string) Tree {
	return tree(t, map[string]string{
		"stdlib/go/truth/strings.flow.jsonl":  flow,
		"stdlib/go/truth/strings.calls.jsonl": calls,
		"stdlib/go/strings/main.go":           "package main", // a fixture file: not truth
		"stdlib/go/_meta.json":                "{}",
	})
}

func TestStdAddedReasons(t *testing.T) {
	cs, err := Diff(tree(t, nil), stdTree(t, stdRow, stdCall), stdKinds)
	if err != nil || len(cs) != 2 {
		t.Fatalf("%v %+v", err, cs)
	}
	for _, c := range cs {
		if c.Class != Added || structure(c, nil, nil) != NewProgram {
			t.Errorf("%+v", c)
		}
	}
	if cs[1].Key != "go/strings/go-stdlib-strings.ToUpper" {
		t.Errorf("key %+v", cs[1])
	}
	if p := cs[1].paths(); len(p) != 1 || p[0] != "stdlib/go/truth/strings.flow.jsonl" {
		t.Errorf("paths %v", p)
	}
	// A function added to an existing kind fixture is a new variant.
	c := Change{Kind: "std-flow", Class: Added, Lang: "go", Fixture: "strings"}
	if got := structure(c, map[string]bool{"stdlib/go/": true, "stdlib/go/strings": true}, nil); got != NewVariant {
		t.Errorf("variant: %s", got)
	}
	cov := Change{Kind: "coverage", Class: Added, Lang: "go", Key: "go-std-strings--strings.ToUpper"}
	if structure(cov, nil, nil) != NewProgram {
		t.Error("coverage cell")
	}
}

func TestStdCarryVerdictAndToolchain(t *testing.T) {
	diff := func(n string) Change {
		cs, err := Diff(stdTree(t, stdRow, ""), stdTree(t, n, ""), stdKinds)
		if err != nil || len(cs) != 1 {
			t.Fatalf("%v %+v", err, cs)
		}
		return cs[0]
	}
	if c := diff(strings.Replace(stdRow, `"derived"`, `"none"`, 1)); c.Class != Verdict {
		t.Errorf("carry: %+v", c)
	}
	if c := diff(strings.Replace(stdRow, "a.go:9:1", "a.go:10:1", 1)); c.Class != Moved {
		t.Errorf("sink: %+v", c)
	}
	if c := diff(strings.Replace(stdRow, `"verbatim":false`, `"verbatim":true`, 1)); c.Class != Fields {
		t.Errorf("verbatim: %+v", c)
	}
	c := diff(strings.Replace(stdRow, `"derived"`, `"none"`, 1))
	if structure(c, nil, map[string]bool{"go": true}) != ToolchainUpdate {
		t.Error("carry change under a new toolchain")
	}
}

func TestStdKeysFollowRules(t *testing.T) {
	cs, err := Diff(stdTree(t, stdRow, stdCall), stdTree(t, "", ""), stdKinds)
	if err != nil {
		t.Fatal(err)
	}
	if got := RemovedKeys(cs, nil); len(got) != 2 {
		t.Fatalf("a lost key must fail: %+v", got)
	}
	allow := []KeyChange{{Kind: "std-flow", Lang: "go", Fixture: "strings", Reason: "r"}, {Kind: "std-calls", Lang: "go", Fixture: "strings", Reason: "r"}}
	if got := RemovedKeys(cs, allow); len(got) != 0 {
		t.Fatalf("entries must allow: %+v", got)
	}
}

// A tree with no stdlib/ has the summary and digests it had before.
func TestNoStdlibNoChange(t *testing.T) {
	files := map[string]string{"truth/go/f.flow.jsonl": base}
	d, err := Digests(tree(t, files), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range stdKinds {
		if _, ok := d[k]; ok {
			t.Errorf("digest of %s without stdlib", k)
		}
	}
	files["stdlib/go/truth/strings.flow.jsonl"] = stdRow
	d2, _ := Digests(tree(t, files), nil)
	if d2["std-flow"] == "" || d2["flow"] != d["flow"] {
		t.Errorf("%v", d2)
	}
}
