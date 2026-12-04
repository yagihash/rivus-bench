package table

import "testing"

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
	ms, err = expandRows([]Meaning{{Rows: []string{"B#-", "C#async"}, Body: []string{"x"}}})
	if err != nil || len(ms) != 2 || ms[1].Row != "C#async" {
		t.Fatalf("rows without {OP}: got %+v, %v", ms, err)
	}
	if _, err := expandRows([]Meaning{{Row: "B#plus", Rows: []string{"B#minus"}}}); err == nil {
		t.Error("want an error for both row and rows")
	}
}
