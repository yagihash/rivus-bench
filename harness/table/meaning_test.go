package table

import (
	"os"
	"path/filepath"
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
