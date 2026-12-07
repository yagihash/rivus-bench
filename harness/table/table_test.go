package table

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/grammar/rust/lexical"
)

func row(kind, variant, state, reason string) Row {
	return Row{Kind: kind, Variant: variant, Split: "hand", Source: "grammar", State: state, Reason: reason}
}

func TestValidate(t *testing.T) {
	kinds := []string{"A", "B"}
	ok := []Row{row("A", "-", "todo", ""), row("B", "-", "n/a", "not syntax")}
	tests := []struct {
		name string
		rows []Row
		want []string
	}{
		{"ok", ok, nil},
		{"missing kind", ok[:1], []string{"B: listed kind has no source=grammar row"}},
		{"trap row does not cover", []Row{row("A", "-", "todo", ""), {Kind: "B", Variant: "-", Split: "hand", Source: "trap", State: "todo"}},
			[]string{"B: listed kind has no source=grammar row"}},
		{"trap pointing at fixtures", []Row{row("A", "-", "todo", ""), row("B", "-", "todo", ""), {Kind: "t", Variant: "-", Split: "hand", Source: "trap", State: "template", Fixtures: []string{"a"}, Grep: `x+`}}, nil},
		{"trap with fixtures and a template", []Row{row("A", "-", "todo", ""), row("B", "-", "todo", ""), {Kind: "t", Variant: "-", Split: "hand", Source: "trap", State: "template", Template: "x.tmpl", Fixtures: []string{"a"}}},
			[]string{"t: a row with fixtures has state template and no template of its own"}},
		{"grep without fixtures, bad grep", []Row{row("A", "-", "todo", ""), row("B", "-", "todo", ""), {Kind: "t", Variant: "-", Split: "hand", Source: "trap", State: "template", Template: "x.tmpl", Grep: `(`}},
			[]string{"t: grep needs fixtures", "t: grep: error parsing regexp: missing closing ): `(`"}},
		{"grammar row with fixtures", []Row{{Kind: "A", Variant: "-", Split: "hand", Source: "grammar", State: "template", Fixtures: []string{"a"}}, row("B", "-", "todo", "")},
			[]string{"A: fixtures and grep are for trap rows"}},
		{"unlisted kind", append([]Row{row("Z", "-", "todo", "")}, ok...), []string{"Z: kind is not in kinds.txt"}},
		{"n/a no reason", []Row{row("A", "-", "todo", ""), row("B", "-", "n/a", " ")}, []string{"B: n/a without a reason"}},
		{"experimental ok", []Row{row("A", "-", "todo", ""), row("B", "-", "n/a", "experimental anonymous-methods: behind a flag")}, nil},
		{"experimental bad form", []Row{row("A", "-", "todo", ""), row("B", "-", "n/a", "experimental Anonymous Methods: x")}, []string{`B: n/a reason "experimental Anonymous Methods: x" starts with experimental but not in the form "experimental <flag>: <reason>"`}},
		{"n/a hard", []Row{row("A", "-", "todo", ""), row("B", "-", "n/a", "Hard.")}, []string{`B: n/a reason "Hard." is not a reason`}},
		{"nondeterministic ok", []Row{row("A", "-", "todo", ""), {Kind: "B", Variant: "-", Split: "hand", Source: "grammar", State: "nondeterministic", Reason: "interleaving", Template: "b.tmpl"}}, nil},
		{"nondeterministic needs template, reason, no order", []Row{row("A", "-", "todo", ""), {Kind: "B", Variant: "-", Split: "hand", Source: "grammar", State: "nondeterministic", Order: "forced"}},
			[]string{"B: a nondeterministic row has a template of its own", "B: a nondeterministic row has no forced order", "B: nondeterministic without a reason (what the language does not decide)", `B: order is "forced" only on a template row`}},
		{"duplicate", append([]Row{row("A", "-", "todo", "")}, ok...), []string{"A: duplicate row"}},
		{"same kind different variants", append([]Row{row("A", "x", "todo", "meaning")}, row("A", "y", "todo", ""), row("B", "-", "todo", "")), nil},
		{"unsplit and variant rows", []Row{row("A", "-", "todo", "x"), row("A", "y", "todo", "x"), row("B", "-", "todo", "")},
			[]string{"A: has both an unsplit - row and variant rows"}},
		{"hand split without reason", []Row{row("A", "x", "todo", ""), row("A", "y", "todo", ""), row("B", "-", "todo", "")},
			[]string{"A: hand split has no reason on any of its rows"}},
		{"bad enums", []Row{{Kind: "A", Variant: "-", Split: "x", Source: "y", State: "z"}, row("B", "-", "todo", "")},
			[]string{"A: listed kind has no source=grammar row", `A: unknown source "y"`, `A: unknown split "x"`, `A: unknown state "z"`}},
		{"empty variant", []Row{row("A", "", "todo", ""), row("B", "-", "todo", "")},
			[]string{"A#: empty kind or variant (use - for no variant)", "A: hand split has no reason on any of its rows"}},
		{"all problems sorted", []Row{row("Z", "-", "n/a", ""), row("Y", "-", "todo", "")},
			[]string{"A: listed kind has no source=grammar row", "B: listed kind has no source=grammar row", "Y: kind is not in kinds.txt", "Z: kind is not in kinds.txt", "Z: n/a without a reason"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Validate(tc.rows, kinds)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %q\nwant %q", got, tc.want)
			}
		})
	}
}

func TestParseRejectsUnknownField(t *testing.T) {
	if _, err := Parse([]byte(`[{"kind":"A","bogus":1}]`)); err == nil {
		t.Error("want error for unknown field")
	}
}

func TestParseRejectsTrailingContent(t *testing.T) {
	for _, in := range []string{`[] []`, `[] x`, `[]{}`} {
		if _, err := Parse([]byte(in)); err == nil {
			t.Errorf("want error for %q", in)
		}
	}
	if _, err := Parse([]byte("[]\n")); err != nil {
		t.Error(err)
	}
}

func TestCommittedTable(t *testing.T) {
	rows, err := LoadDir("../../templates/go/rows")
	if err != nil {
		t.Fatal(err)
	}
	kinds, err := LoadKinds("../../grammar/go/kinds.txt")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range Validate(rows, kinds) {
		t.Error(e)
	}
}

func TestValidateOperators(t *testing.T) {
	ops, err := ParseOperators([]byte("BinaryExpression +\nBinaryExpression ??\nAssignmentExpression ??=\n"))
	if err != nil {
		t.Fatal(err)
	}
	m := func(k, v string) Row { r := row(k, v, "todo", ""); r.Split = "machine"; return r }
	rows := []Row{m("BinaryExpression", "plus"), m("BinaryExpression", "question-question"), m("AssignmentExpression", "question-question-eq"),
		row("AssignmentExpression", "assign", "todo", "hand rows are not checked")}
	if got := ValidateOperators(rows, ops); got != nil {
		t.Errorf("ok case: %v", got)
	}
	got := ValidateOperators(append(rows[1:], m("BinaryExpression", "minus")), ops)
	want := []string{
		"BinaryExpression#minus: machine row names an operator that is not in operators.txt",
		`BinaryExpression#plus: operator "+" has no machine row`,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
	if _, err := ParseOperators([]byte("BinaryExpression\n")); err == nil {
		t.Error("bad line accepted")
	}
	if v, err := OperatorVariant("break:label"); err != nil || v != "break-label" {
		t.Errorf("break:label: %q %v", v, err)
	}
	if _, err := OperatorVariant("$"); err == nil {
		t.Error("unnamed symbol accepted")
	}
}

func TestFlowReasonValues(t *testing.T) {
	rows := []Row{
		{Kind: "A", Variant: "-", Split: "machine", Source: "grammar", State: "template", FlowReason: "hard"},
		{Kind: "B", Variant: "-", Split: "machine", Source: "grammar", State: "n/a", Reason: "x", FlowReason: "todo"},
		{Kind: "C", Variant: "-", Split: "machine", Source: "grammar", State: "template", FlowReason: "no-value"},
	}
	got := strings.Join(Validate(rows, []string{"A", "B", "C"}), "\n")
	if !strings.Contains(got, "A: flow_reason \"hard\" is not one of") || !strings.Contains(got, "B: flow_reason \"todo\" on an n/a row") || strings.Contains(got, "C:") {
		t.Errorf("got:\n%s", got)
	}
}

func TestValidateLexical(t *testing.T) {
	lex := func(kind, state, reason string) Row {
		r := row(kind, "-", state, reason)
		r.Source = "grammar"
		return r
	}
	good := []Row{
		lex("tokens.CHAR_LITERAL", "n/a", lexical.Reason),
		lex("tokens.RESERVED_TOKEN", "n/a", lexical.ReservedReason),
		lex("keywords.RESERVED_KEYWORDS", "n/a", lexical.ReservedReason),
		lex("expressions/if-expr.IfExpression", "todo", ""),
		lex("types/never.NeverType", "n/a", "own reason"),
	}
	if errs := ValidateLexical(good); len(errs) != 0 {
		t.Fatalf("good table: %v", errs)
	}
	for name, rows := range map[string][]Row{
		"hand-edited reason":                 {lex("tokens.CHAR_LITERAL", "n/a", "my own reason")},
		"todo in a lexical one":              {lex("comments.LINE_COMMENT", "todo", "")},
		"reserved reason on an ordinary one": {lex("tokens.CHAR_LITERAL", "n/a", lexical.ReservedReason)},
		"lexical reason outside":             {lex("patterns.Pattern", "n/a", lexical.Reason)},
	} {
		if errs := ValidateLexical(rows); len(errs) != 1 {
			t.Errorf("%s: got %v, want one problem", name, errs)
		}
	}
}

func TestOperatorVariantTokenName(t *testing.T) {
	for lexeme, want := range map[string]string{"CHAR_LITERAL": "char-literal", "RAW_C_STRING_LITERAL": "raw-c-string-literal", "true": "true", "<<=": "lt-lt-eq"} {
		if got, err := OperatorVariant(lexeme); err != nil || got != want {
			t.Errorf("%s: got %q, %v; want %q", lexeme, got, err, want)
		}
	}
}

// TestRustMachineRows runs the check on the committed Rust table: it passes, and fails when a
// machine variant row is removed, when one is added, and when a kind gets a hand or unsplit row.
func TestRustMachineRows(t *testing.T) {
	rows, err := LoadDir("../../templates/rust/rows")
	if err != nil {
		t.Fatal(err)
	}
	ops, err := LoadOperators("../../grammar/rust/operators.txt")
	if err != nil {
		t.Fatal(err)
	}
	check := func(rows []Row) int { return len(ValidateOperators(rows, ops)) + len(ValidateMachineKinds(rows, ops)) }
	if n := check(rows); n != 0 {
		t.Fatalf("committed table: %d problems: %v %v", n, ValidateOperators(rows, ops), ValidateMachineKinds(rows, ops))
	}
	var plus Row
	for i, r := range rows {
		if r.Kind == "expressions/operator-expr.ArithmeticOrLogicalExpression" && r.Variant == "plus" {
			plus = r
			if check(append(append([]Row{}, rows[:i]...), rows[i+1:]...)) == 0 {
				t.Error("a removed variant row is not found")
			}
		}
	}
	if plus.Kind == "" {
		t.Fatal("no plus row")
	}
	extra := plus
	extra.Variant = "tilde"
	if check(append(append([]Row{}, rows...), extra)) == 0 {
		t.Error("an added variant row is not found")
	}
	hand := plus
	hand.Variant, hand.Split = "-", "hand"
	if check(append(append([]Row{}, rows...), hand)) == 0 {
		t.Error("a hand row of a machine-split kind is not found")
	}
}

func TestValidatePartReasons(t *testing.T) {
	r := func(kind, variant, state, reason string) Row {
		x := row(kind, variant, state, reason)
		x.Source = "grammar"
		x.Structural = strings.HasPrefix(reason, "part of ") || reason == AlternationReason || strings.HasPrefix(reason, "alternation")
		return x
	}
	base := []Row{
		r("e.Match", "basic", "todo", "x"),
		r("e.Match", "guard", "todo", "x"),
		r("e.Arm", "-", "n/a", PartReason("e.Match")),
		r("e.Guard", "-", "n/a", PartReason("e.Match#guard")),
		r("e.Any", "-", "n/a", AlternationReason),
		r("e.Gone", "-", "n/a", "own reason"),
		r("e.Match", "dead", "n/a", "own reason"),
	}
	if errs := ValidatePartReasons(base); len(errs) != 0 {
		t.Fatalf("good table: %v", errs)
	}
	for name, bad := range map[string]Row{
		"missing kind":        r("e.P", "-", "n/a", PartReason("e.Nothing")),
		"n/a kind":            r("e.P", "-", "n/a", PartReason("e.Gone")),
		"missing variant":     r("e.P", "-", "n/a", PartReason("e.Match#nothing")),
		"n/a variant":         r("e.P", "-", "n/a", PartReason("e.Match#dead")),
		"itself":              r("e.P", "-", "n/a", PartReason("e.P")),
		"worded by hand":      r("e.P", "-", "n/a", "part of e.Match: it is inside"),
		"alternation by hand": r("e.P", "-", "n/a", "alternation of things"),
		"free reason that looks structural": func() Row {
			x := r("e.P", "-", "n/a", PartReason("e.Match"))
			x.Structural = false
			return x
		}(),
		"structural without the form": func() Row {
			x := r("e.P", "-", "n/a", "own reason")
			x.Structural = true
			return x
		}(),
		"structural on a todo row": func() Row {
			x := r("e.P", "-", "todo", "")
			x.Structural = true
			return x
		}(),
	} {
		if errs := ValidatePartReasons(append(append([]Row{}, base...), bad)); len(errs) != 1 {
			t.Errorf("%s: got %v, want one problem", name, errs)
		}
	}
}

func TestValidatePartCovers(t *testing.T) {
	rhs := map[string]string{
		"c.Top":  `<a href="c.html#grammar-Mid">Mid</a>`,
		"c.Mid":  `<a href="c.html#grammar-Leaf">Leaf</a>`,
		"c.Leaf": `x`,
		"c.Lone": `x`,
	}
	part := func(kind, covers string) Row {
		x := row(kind, "-", "n/a", PartReason(covers))
		x.Source, x.Structural = "grammar", true
		return x
	}
	if errs := ValidatePartCovers([]Row{part("c.Mid", "c.Top"), part("c.Leaf", "c.Top#v"), part("c.Leaf", "c.Mid")}, rhs); len(errs) != 0 {
		t.Errorf("direct and indirect use: %v", errs)
	}
	// Two chapters define Leaf; Top links only to c's, so a part row of d.Leaf is not covered by it (and c.Leaf is).
	two := map[string]string{
		"c.Top":  `<a href="c.html#grammar-Leaf">Leaf</a>`,
		"c.Leaf": `x`,
		"d.Leaf": `x`,
	}
	if errs := ValidatePartCovers([]Row{part("c.Leaf", "c.Top")}, two); len(errs) != 0 {
		t.Errorf("the linked chapter: %v", errs)
	}
	if errs := ValidatePartCovers([]Row{part("d.Leaf", "c.Top")}, two); len(errs) != 1 {
		t.Errorf("a same-named production of another chapter: got %v, want one problem", errs)
	}
	for name, bad := range map[string]Row{
		"not used":     part("c.Lone", "c.Top"),
		"not a kind":   part("c.Mid", "c.Nothing"),
		"used by part": part("c.Top", "c.Mid"),
	} {
		if errs := ValidatePartCovers([]Row{bad}, rhs); len(errs) != 1 {
			t.Errorf("%s: got %v, want one problem", name, errs)
		}
	}
}

func TestLoadReferenceRHS(t *testing.T) {
	dir := t.TempDir()
	html := `<p><span class="grammar-production" id="grammar-A">A</span> → <a href="x.html#grammar-B">B</a></p><p><span id="grammar-B">B</span> → y</p>`
	if err := os.WriteFile(filepath.Join(dir, "x.html"), []byte(html), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := LoadReferenceRHS(dir)
	if err != nil || len(got) != 2 || !strings.Contains(got["x.A"], "#grammar-B") {
		t.Errorf("got %v, %v", got, err)
	}
	if _, err := LoadReferenceRHS(t.TempDir()); err == nil {
		t.Error("no error for a Reference without productions")
	}
}

// ComboKinds is the row's implicit_calls then its flow_implicit_calls, each kind once.
func TestComboKinds(t *testing.T) {
	r := Row{ImplicitCalls: []string{"getter", "setter"}, FlowImplicitCalls: []string{"setter", "await-for"}}
	if got := strings.Join(r.ComboKinds(), ","); got != "getter,setter,await-for" {
		t.Errorf("ComboKinds = %s", got)
	}
	if got := r.ImplicitCalls; len(got) != 2 {
		t.Errorf("ComboKinds changed ImplicitCalls: %v", got)
	}
}
