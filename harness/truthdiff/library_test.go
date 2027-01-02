package truthdiff

import (
	"strings"
	"testing"
)

const libRow = `{"fixture":"ctor--main","flow":true,"func":"RunFlowInt","id":"int--flow","sink":"gate/gate.go:20:3","source":"gate/gate.go:14:7","type":"int"}` + "\n"

const libCell = `{"library":{"go":{"rows":[{"id":"go-library-ctor--main","way":"ctor","placement":"main","state":"template","reason":"","rows":6}]}}}`

var libKinds = []string{"library-flow"}

func libTree(t *testing.T, flow string) Tree {
	return tree(t, map[string]string{
		"library/go/truth/ctor--main.flow.jsonl": flow,
		// not truth, though named like it
		"library/go/fixtures/ctor--main/x.flow.jsonl": "not JSON",
		"library/go/users/ctor--main/x.flow.jsonl":    "not JSON",
		"library/go/deps/ctor--main/x.flow.jsonl":     "not JSON",
		"library/go/_meta.json":                       "{}",
	})
}

func TestLibraryKindAdded(t *testing.T) {
	cs, err := Diff(tree(t, nil), libTree(t, libRow), libKinds)
	if err != nil || len(cs) != 1 {
		t.Fatalf("%v %+v", err, cs)
	}
	c := cs[0]
	if c.Class != Added || structure(c, nil, nil) != NewVariant {
		t.Errorf("%+v", c)
	}
	if c.Kind != "library-flow" || c.Key != "go/ctor--main/int--flow" || c.Fixture != "ctor--main" {
		t.Errorf("key %+v", c)
	}
	if p := c.paths(); len(p) != 1 || p[0] != "library/go/truth/ctor--main.flow.jsonl" {
		t.Errorf("paths %v", p)
	}
}

func TestLibraryFlowClasses(t *testing.T) {
	for name, c := range map[string]struct{ row, want string }{
		"sink": {strings.Replace(libRow, "gate.go:20:3", "gate.go:21:3", 1), Moved},
		"func": {strings.Replace(libRow, "RunFlowInt", "Run", 1), Fields},
		"flow": {strings.Replace(libRow, `"flow":true`, `"flow":false`, 1), Verdict},
	} {
		cs, err := Diff(libTree(t, libRow), libTree(t, c.row), libKinds)
		if err != nil || len(cs) != 1 || cs[0].Class != c.want {
			t.Errorf("%s: %v %+v", name, err, cs)
		}
	}
}

// A lost key fails the key check, and an entry of the fixture allows it.
func TestLibraryKeys(t *testing.T) {
	cs, err := Diff(libTree(t, libRow), libTree(t, ""), libKinds)
	if err != nil {
		t.Fatal(err)
	}
	if got := RemovedKeys(cs, nil); len(got) != 1 {
		t.Fatalf("a lost key must fail: %+v", got)
	}
	allow := []KeyChange{{Kind: "library-flow", Lang: "go", Fixture: "ctor--main", Reason: "r"}}
	if got := RemovedKeys(cs, allow); len(got) != 0 {
		t.Fatalf("an entry must allow: %+v", got)
	}
}

// A coverage cell has the fixture of its rows, its own fields compared, and is a new variant when added.
func TestLibraryCoverageCell(t *testing.T) {
	rows, err := rowsOfJSON([]byte(libCell))
	if err != nil || len(rows) != 1 {
		t.Fatalf("%v %+v", err, rows)
	}
	r := rows[0]
	if r.Lang != "go" || r.Fixture != "ctor--main" || r.Fields["rows"] == nil || r.Fields["way"] != nil || r.Fields["placement"] != nil {
		t.Errorf("%+v", r)
	}
	c := Change{Kind: "coverage", Class: Added, Lang: "go", Fixture: "ctor--main", Key: "go-library-ctor--main"}
	if structure(c, nil, nil) != NewVariant || c.treeKey() != (Change{Kind: "library-flow", Lang: "go", Fixture: "ctor--main"}).treeKey() {
		t.Errorf("%q %q", structure(c, nil, nil), c.treeKey())
	}
	if p := c.paths(); len(p) != 1 || p[0] != "library/go/truth/ctor--main.*" {
		t.Errorf("paths %v", p)
	}
	if p := c.fallbackPaths(); len(p) != 2 || p[0] != "library/go/fixtures/ctor--main" || p[1] != "templates/go/library/ctor.json" {
		t.Errorf("fallback %v", p)
	}
}

// A tree with no library/, as every older tag, has no library rows and the digests it had before.
func TestNoLibraryNoChange(t *testing.T) {
	files := map[string]string{"truth/go/f.flow.jsonl": base}
	d, err := Digests(tree(t, files), nil)
	if err != nil {
		t.Fatal(err)
	}
	if cs, err := Diff(tree(t, files), tree(t, files), libKinds); err != nil || len(cs) != 0 {
		t.Fatalf("%v %+v", err, cs)
	}
	files["library/go/truth/ctor--main.flow.jsonl"] = libRow
	d2, err := Digests(tree(t, files), nil)
	if err != nil || d["library-flow"] != "" || d2["library-flow"] == "" || d2["flow"] != d["flow"] {
		t.Errorf("%v %v %v", err, d, d2)
	}
}
