package truthdiff

import (
	"strings"
	"testing"
)

const axisRow = `{"axis":"ctx","fixture":"ctx--local","flow":true,"func":"flow_int","id":"int--flow","implicit":false,"pair":"ctx--local--int","sink":"fixture.go:12:2","source":"fixture.go:9:21","type":"int","variant":"local"}` + "\n"

const axisCall = `{"callee":"fixture.go:5:6 valueOfInt","fixture":"ctx--call","implicit":false,"site":"fixture.go:17:7"}` + "\n"

var axisKinds = []string{"axis-flow", "axis-calls"}

func axisTree(t *testing.T, flow, calls string) Tree {
	return tree(t, map[string]string{
		"axes/go/truth/ctx--local.flow.jsonl":    flow,
		"axes/go/truth/ctx--call.calls.jsonl":    calls,
		"axes/go/fixtures/ctx--local/fixture.go": "package main", // a fixture file: not truth
		"axes/go/_meta.json":                     "{}",
	})
}

func TestAxisKindsAdded(t *testing.T) {
	cs, err := Diff(tree(t, nil), axisTree(t, axisRow, axisCall), axisKinds)
	if err != nil || len(cs) != 2 {
		t.Fatalf("%v %+v", err, cs)
	}
	for _, c := range cs {
		if c.Class != Added || structure(c, nil, nil) != NewVariant {
			t.Errorf("%+v", c)
		}
	}
	if cs[0].Kind != "axis-calls" || cs[0].Fixture != "ctx--call" {
		t.Errorf("%+v", cs[0])
	}
	flow := cs[1]
	if flow.Key != "go/ctx--local/int--flow" || flow.Fixture != "ctx--local" {
		t.Errorf("key %+v", flow)
	}
	if p := flow.paths(); len(p) != 1 || p[0] != "axes/go/truth/ctx--local.flow.jsonl" {
		t.Errorf("paths %v", p)
	}
}

// A moved source or sink is `moved`; the pair, axis and variant fields are compared, so a change of one is `fields`; the flow is a verdict.
func TestAxisFlowClasses(t *testing.T) {
	diff := func(n string) Change {
		cs, err := Diff(axisTree(t, axisRow, ""), axisTree(t, n, ""), axisKinds)
		if err != nil || len(cs) != 1 {
			t.Fatalf("%v %+v", err, cs)
		}
		return cs[0]
	}
	if c := diff(strings.ReplaceAll(axisRow, "fixture.go:12:2", "fixture.go:13:2")); c.Class != Moved {
		t.Errorf("sink: %+v", c)
	}
	if c := diff(strings.Replace(axisRow, `"pair":"ctx--local--int"`, `"pair":"ctx--local--str"`, 1)); c.Class != Fields {
		t.Errorf("pair: %+v", c)
	}
	if c := diff(strings.Replace(axisRow, `"axis":"ctx"`, `"axis":"field"`, 1)); c.Class != Fields {
		t.Errorf("axis: %+v", c)
	}
	if c := diff(strings.Replace(axisRow, `"flow":true`, `"flow":false`, 1)); c.Class != Verdict {
		t.Errorf("flow: %+v", c)
	}
}

// A lost key fails the key check, and an entry of the fixture allows it.
func TestAxisKeysFollowRules(t *testing.T) {
	check := func(allow []KeyChange) []Change {
		cs, err := Diff(axisTree(t, axisRow, axisCall), axisTree(t, "", ""), axisKinds)
		if err != nil {
			t.Fatal(err)
		}
		return RemovedKeys(cs, allow)
	}
	if got := check(nil); len(got) != 2 {
		t.Fatalf("a lost key must fail: %+v", got)
	}
	allow := []KeyChange{{Kind: "axis-flow", Lang: "go", Fixture: "ctx--local", Reason: "r"}, {Kind: "axis-calls", Lang: "go", Fixture: "ctx--call", Reason: "r"}}
	if got := check(allow); len(got) != 0 {
		t.Fatalf("entries must allow: %+v", got)
	}
}

// A coverage cell has the fixture of its rows, its own fields compared, and is a new variant when added.
func TestAxisCoverageCell(t *testing.T) {
	rows, err := rowsOfJSON([]byte(`{"axes":{"go":{"rows":[{"id":"go-axis-ctx--local","axis":"ctx","variant":"local","state":"template","reason":"","rows":4}]}}}`))
	if err != nil || len(rows) != 1 {
		t.Fatalf("%v %+v", err, rows)
	}
	r := rows[0]
	if r.Lang != "go" || r.Fixture != "ctx--local" || r.Fields["rows"] == nil || r.Fields["axis"] != nil {
		t.Errorf("%+v", r)
	}
	c := Change{Kind: "coverage", Class: Added, Lang: "go", Fixture: "ctx--local", Key: "go-axis-ctx--local"}
	if structure(c, nil, nil) != NewVariant || c.treeKey() != (Change{Kind: "axis-flow", Lang: "go", Fixture: "ctx--local"}).treeKey() {
		t.Errorf("%q %q", structure(c, nil, nil), c.treeKey())
	}
	if !(KeyChange{Kind: "coverage", Lang: "go", Fixture: "axis-ctx--local"}).covers(Change{Kind: "coverage", Key: "go-axis-ctx--local"}) {
		t.Error("an entry does not cover the coverage id")
	}
}

// A tree with no axes/ has the summary and digests it had before.
func TestNoAxesNoChange(t *testing.T) {
	files := map[string]string{"truth/go/f.flow.jsonl": base}
	d, err := Digests(tree(t, files), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range axisKinds {
		if _, ok := d[k]; ok {
			t.Errorf("digest of %s without axes", k)
		}
	}
	files["axes/go/truth/ctx--local.flow.jsonl"] = axisRow
	d2, _ := Digests(tree(t, files), nil)
	if d2["axis-flow"] == "" || d2["flow"] != d["flow"] {
		t.Errorf("%v", d2)
	}
}
