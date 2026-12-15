package truthdiff

import (
	"strings"
	"testing"
)

const cgRow = `{"fixture":"encode--macro-rules","flow":true,"func":"flow_int_alpha","gen":"fixture.rs:3:1","id":"int--alpha--flow","implicit":false,"key":"alpha","mechanism":"macro-rules","pair":"encode--macro-rules--int--alpha","shape":"encode","sink":"fixture.rs:12:2","source":"fixture.rs:9:21","type":"int"}` + "\n"

const cgCall = `{"callee":"fixture_gen.go:5:6 copyInt","fixture":"passthru--generate-func","implicit":false,"site":"fixture.go:17:7"}` + "\n"

var cgKinds = []string{"codegen-flow", "codegen-calls"}

func cgTree(t *testing.T, flow, calls string) Tree {
	return tree(t, map[string]string{
		"codegen/rust/truth/encode--macro-rules.flow.jsonl":    flow,
		"codegen/go/truth/passthru--generate-func.calls.jsonl": calls,
		"codegen/rust/fixtures/encode--macro-rules/fixture.rs": "fn main() {}", // a fixture file: not truth
		"codegen/rust/_meta.json":                              "{}",
	})
}

func TestCodegenKindsAdded(t *testing.T) {
	cs, err := Diff(tree(t, nil), cgTree(t, cgRow, cgCall), cgKinds)
	if err != nil || len(cs) != 2 {
		t.Fatalf("%v %+v", err, cs)
	}
	for _, c := range cs {
		if c.Class != Added || structure(c, nil, nil) != NewVariant {
			t.Errorf("%+v", c)
		}
	}
	flow := cs[1]
	if flow.Kind != "codegen-flow" || flow.Key != "rust/encode--macro-rules/int--alpha--flow" || flow.Fixture != "encode--macro-rules" {
		t.Errorf("key %+v", flow)
	}
	if p := flow.paths(); len(p) != 1 || p[0] != "codegen/rust/truth/encode--macro-rules.flow.jsonl" {
		t.Errorf("paths %v", p)
	}
}

// The position of the generated code moves like the source and the sink; the shape, mechanism, pair and key are compared fields; the flow
// is the verdict.
func TestCodegenFlowClasses(t *testing.T) {
	diff := func(n string) Change {
		cs, err := Diff(cgTree(t, cgRow, ""), cgTree(t, n, ""), cgKinds)
		if err != nil || len(cs) != 1 {
			t.Fatalf("%v %+v", err, cs)
		}
		return cs[0]
	}
	for name, c := range map[string]struct {
		row  string
		want string
	}{
		"gen":       {strings.Replace(cgRow, "fixture.rs:3:1", "fixture.rs:4:1", 1), Moved},
		"sink":      {strings.Replace(cgRow, "fixture.rs:12:2", "fixture.rs:13:2", 1), Moved},
		"mechanism": {strings.Replace(cgRow, `"mechanism":"macro-rules"`, `"mechanism":"derive"`, 1), Fields},
		"key":       {strings.Replace(cgRow, `"key":"alpha"`, `"key":"beta"`, 1), Fields},
		"flow":      {strings.Replace(cgRow, `"flow":true`, `"flow":false`, 1), Verdict},
	} {
		if got := diff(c.row); got.Class != c.want {
			t.Errorf("%s: %+v", name, got)
		}
	}
}

// A lost key fails the key check, and an entry of the fixture allows it.
func TestCodegenKeysFollowRules(t *testing.T) {
	cs, err := Diff(cgTree(t, cgRow, cgCall), cgTree(t, "", ""), cgKinds)
	if err != nil {
		t.Fatal(err)
	}
	if got := RemovedKeys(cs, nil); len(got) != 2 {
		t.Fatalf("a lost key must fail: %+v", got)
	}
	allow := []KeyChange{{Kind: "codegen-flow", Lang: "rust", Fixture: "encode--macro-rules", Reason: "r"}, {Kind: "codegen-calls", Lang: "go", Fixture: "passthru--generate-func", Reason: "r"}}
	if got := RemovedKeys(cs, allow); len(got) != 0 {
		t.Fatalf("entries must allow: %+v", got)
	}
}

// A coverage cell has the fixture of its rows, its own fields compared, and is a new variant when added.
func TestCodegenCoverageCell(t *testing.T) {
	rows, err := rowsOfJSON([]byte(`{"codegen":{"rust":{"rows":[{"id":"rust-codegen-encode--macro-rules","shape":"encode","mechanism":"macro-rules","state":"template","reason":"","rows":8}]}}}`))
	if err != nil || len(rows) != 1 {
		t.Fatalf("%v %+v", err, rows)
	}
	r := rows[0]
	if r.Lang != "rust" || r.Fixture != "encode--macro-rules" || r.Fields["rows"] == nil || r.Fields["shape"] != nil {
		t.Errorf("%+v", r)
	}
	c := Change{Kind: "coverage", Class: Added, Lang: "rust", Fixture: "encode--macro-rules", Key: "rust-codegen-encode--macro-rules"}
	if structure(c, nil, nil) != NewVariant || c.treeKey() != (Change{Kind: "codegen-flow", Lang: "rust", Fixture: "encode--macro-rules"}).treeKey() {
		t.Errorf("%q %q", structure(c, nil, nil), c.treeKey())
	}
	if !(KeyChange{Kind: "coverage", Lang: "rust", Fixture: "codegen-encode--macro-rules"}).covers(Change{Kind: "coverage", Key: "rust-codegen-encode--macro-rules"}) {
		t.Error("an entry does not cover the coverage id")
	}
}

// A tree with no codegen/ has the summary and digests it had before.
func TestNoCodegenNoChange(t *testing.T) {
	files := map[string]string{"truth/go/f.flow.jsonl": base}
	d, err := Digests(tree(t, files), nil)
	if err != nil {
		t.Fatal(err)
	}
	files["codegen/rust/truth/encode--macro-rules.flow.jsonl"] = cgRow
	d2, _ := Digests(tree(t, files), nil)
	if d2["codegen-flow"] == "" || d2["flow"] != d["flow"] {
		t.Errorf("%v", d2)
	}
}
