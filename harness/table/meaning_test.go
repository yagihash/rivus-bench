package table

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func TestOperatorLexemeInvertsVariant(t *testing.T) {
	for _, lex := range []string{"+", "??=", ">>>=", "~/", "&&", "!="} {
		v, err := OperatorVariant(lex)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := OperatorLexeme(v); err != nil || got != lex {
			t.Errorf("OperatorLexeme(%q) = %q, %v; want %q", v, got, err, lex)
		}
	}
	if _, err := OperatorLexeme("nonsense"); err == nil {
		t.Error("want an error for an unknown symbol name")
	}
}

func TestExpandRows(t *testing.T) {
	ms, err := expandRows([]Meaning{{Rows: []string{"B#plus", "B#lt-lt"}, Body: []string{"x {OP} y"}}})
	if err != nil || len(ms) != 2 || ms[0].Row != "B#plus" || ms[0].Body[0] != "x + y" || ms[1].Body[0] != "x << y" {
		t.Fatalf("got %+v, %v", ms, err)
	}
	if _, err := expandRows([]Meaning{{Row: "B#plus", Rows: []string{"B#minus"}}}); err == nil {
		t.Error("want an error for both row and rows")
	}
}

func TestExpandRowsRustOps(t *testing.T) {
	ms, err := expandRows([]Meaning{
		{Rows: []string{"K.ArithmeticOrLogicalExpression#lt-lt", "K.CompoundAssignmentExpression#plus-eq", "K.NegationExpression#minus"},
			Decls: []string{"impl {TRAIT} {METHOD} {OP}"}, Body: []string{"{TRAIT}"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"Shl shl <<", "AddAssign add_assign +=", "Neg neg -"} {
		if got := ms[i].Decls[0]; got != "impl "+want {
			t.Errorf("row %d: decl %q, want %q", i, got, "impl "+want)
		}
	}
}

func TestExpandRowsTraitNeedsAnOperatorTrait(t *testing.T) {
	if _, err := expandRows([]Meaning{{Rows: []string{"B#eq-eq"}, Body: []string{"{TRAIT}"}}}); err == nil {
		t.Error("want an error for {TRAIT} on an operator with no trait")
	}
}

func TestViaVocabulary(t *testing.T) {
	load := func(via string) error {
		p := filepath.Join(t.TempDir(), "K.json")
		body := `[{"row":"K#a","slots":["A","SINK","U"],"control":"U","body":["x"],"flows":[{"id":"f","from":"A","to":"SINK","via":"` + via + `","implicit":false}]}]`
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		_, err := LoadMeaning(p)
		return err
	}
	if err := load("assign"); err != nil {
		t.Errorf("assign: %v", err)
	}
	if err := load("made-up"); err == nil || !strings.Contains(err.Error(), "unknown via") {
		t.Errorf("made-up: want an unknown via error, got %v", err)
	}
}

// TestViaListInDesign: the list of via values in docs/DESIGN.md §4 (one `- `value` — meaning` per line, sorted, between the via-values
// markers) equals viaValues, so the document cannot drift and two additions are two separate lines.
func TestViaListInDesign(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "docs", "DESIGN.md"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	i, j := strings.Index(s, "<!-- via-values -->\n"), strings.Index(s, "<!-- /via-values -->")
	if i < 0 || j < i {
		t.Fatal("no via-values list in DESIGN.md")
	}
	var got []string
	for _, l := range strings.Split(strings.TrimSpace(s[i+len("<!-- via-values -->"):j]), "\n") {
		rest, ok := strings.CutPrefix(l, "- `")
		v, meaning, ok2 := strings.Cut(rest, "` — ")
		if !ok || !ok2 || meaning == "" {
			t.Errorf("not a `- `value` — meaning` line: %q", l)
			continue
		}
		got = append(got, v)
	}
	if !sort.StringsAreSorted(got) {
		t.Errorf("the list is not sorted: %q", got)
	}
	in := map[string]bool{}
	for _, v := range got {
		in[v] = true
		if !viaValues[v] {
			t.Errorf("DESIGN.md lists %q, which is not in viaValues", v)
		}
	}
	for v := range viaValues {
		if !in[v] {
			t.Errorf("viaValues has %q, which DESIGN.md does not list", v)
		}
	}
}

func TestFlowType(t *testing.T) {
	load := func(typ string) error {
		p := filepath.Join(t.TempDir(), "K.json")
		body := `[{"row":"K#a","slots":["A","SINK","U"],"control":"U","body":["x"],"flows":[{"id":"f","from":"A","to":"SINK","via":"assign","implicit":false` + typ + `}]}]`
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		_, err := LoadMeaning(p)
		return err
	}
	for _, typ := range []string{"", `,"type":"int"`, `,"type":"string"`} {
		if err := load(typ); err != nil {
			t.Errorf("%q: %v", typ, err)
		}
	}
	if err := load(`,"type":"bool"`); err == nil {
		t.Error("want an error for an unknown type")
	}
	mixed := `[{"row":"K#a","slots":["A","SINK","U"],"control":"U","body":["x"],"flows":[{"id":"f","from":"A","to":"SINK","via":"assign","implicit":false,"type":"string"},{"id":"g","from":"A","to":"SINK","via":"assign","implicit":false}]}]`
	p := filepath.Join(t.TempDir(), "K.json")
	if err := os.WriteFile(p, []byte(mixed), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadMeaning(p); err == nil || !strings.Contains(err.Error(), "other flows") {
		t.Errorf("flows of one entry with different types: %v", err)
	}
	if EntryType(Meaning{}) != "int" || EntryType(Meaning{Flows: []Flow{{Type: "string"}}}) != "string" {
		t.Error("EntryType")
	}
	if FlowType(Flow{}) != "int" || FlowType(Flow{Type: "string"}) != "string" {
		t.Error("FlowType: default int")
	}
}
