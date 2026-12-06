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
	if ValueType(Flow{}) != "int" || ValueType(Flow{Type: "string"}) != "string" ||
		ValueType(Flow{Type: "string", SinkType: "int"}) != "string" || ValueType(Flow{SinkType: "string"}) != "string" {
		t.Error("ValueType")
	}
	if FlowType(Flow{}) != "int" || FlowType(Flow{Type: "string"}) != "string" {
		t.Error("FlowType: default int")
	}
}

// The flows of one entry share one sink type; sink_type is written only where it differs; int_slots are slots.
func TestFlowSinkTypeAndIntSlots(t *testing.T) {
	flow := func(id, from, extra string) string {
		return `{"id":"` + id + `","from":"` + from + `","to":"SINK","via":"assign","implicit":false` + extra + `}`
	}
	load := func(intSlots string, flows ...string) error {
		p := filepath.Join(t.TempDir(), "K.json")
		body := `[{"row":"K#a","slots":["A","S","SINK","U"],"control":"U",` + intSlots + `"body":["x"],"flows":[` + strings.Join(flows, ",") + `]}]`
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		_, err := LoadMeaning(p)
		return err
	}
	str, cmp := `,"type":"string"`, `,"type":"string","sink_type":"int"`
	for name, c := range map[string]struct {
		err   string
		slots string
		flows []string
	}{
		"comparison":      {"", "", []string{flow("a", "A", cmp)}},
		"selector":        {"", `"int_slots":["S"],`, []string{flow("a", "A", str), flow("s", "S", `,"type":"int","sink_type":"string"`)}},
		"mixed sinks":     {"sink types", "", []string{flow("a", "A", str), flow("b", "A", cmp)}},
		"int and string":  {"", "", []string{flow("a", "A", ""), flow("b", "A", str)}},
		"sink_type same":  {"already", "", []string{flow("a", "A", `,"type":"string","sink_type":"string"`)}},
		"from int slot":   {"want \"int\"", `"int_slots":["S"],`, []string{flow("a", "A", str), flow("s", "S", str)}},
		"int slot is not": {"int_slots", `"int_slots":["Z"],`, []string{flow("a", "A", str)}},
	} {
		err := load(c.slots, c.flows...)
		if c.err == "" && err != nil || c.err != "" && (err == nil || !strings.Contains(err.Error(), c.err)) {
			t.Errorf("%s: %v, want %q", name, err, c.err)
		}
	}
	e := Meaning{Slots: []string{"A", "S", "SINK"}, Control: "A", IntSlots: []string{"S"}, Flows: []Flow{{ID: "a", Type: "string", SinkType: "int"}}}
	cs := Controls(e)
	if len(cs) != 1 || cs[0] != (Control{"ctrl_1", "ctrl-1", "string", "int"}) || ControlSource(e, cs[0]) != "string" || !IntSlot(e, "S") || Mixed(e) {
		t.Errorf("controls %v", cs)
	}
	e.Control = "S"
	if ControlSource(e, Controls(e)[0]) != "int" {
		t.Error("the control in an int slot is an int")
	}
	e.Flows = append(e.Flows, Flow{ID: "b"})
	if cs := Controls(e); len(cs) != 2 || cs[1] != (Control{"ctrl_2", "ctrl-2", "int", "int"}) || !Mixed(e) {
		t.Errorf("an entry with an int and a string flow has two controls: %v", cs)
	}
}
