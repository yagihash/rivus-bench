package programs

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/testtool"
)

func TestExpand(t *testing.T) {
	text, ms := Expand("a.go", []byte("x\n  {{source \"s\"}}f({{sink \"k\"}}y)\n{{probe}}"))
	if string(text) != "x\n  f(y)\n" {
		t.Fatalf("text %q", text)
	}
	want := []Marker{{"source", "s", "a.go", 2, 3}, {"sink", "k", "a.go", 2, 5}, {"probe", "", "a.go", 3, 1}}
	if len(ms) != 3 || ms[0] != want[0] || ms[1] != want[1] || ms[2] != want[2] {
		t.Fatalf("markers %+v", ms)
	}
}

func TestGenerateTiny(t *testing.T) {
	files, errs, err := Generate("testdata", "go")
	if err != nil || len(errs) > 0 {
		t.Fatal(err, errs)
	}
	for _, p := range []string{"main.go", "program.json", "fakes/conn.go", "sub/s.go"} {
		if _, ok := files[filepath.Join("programs/go/tiny", p)]; !ok {
			t.Errorf("no %s in %v", p, sortedKeys(files))
		}
	}
	if strings.Contains(string(files["programs/go/tiny/main.go"]), "{{") {
		t.Error("a marker is left")
	}
	if !strings.Contains(string(files["programs/go/tiny/program.json"]), `"uses_kinds": "source"`) {
		t.Error("program.json")
	}
	if _, errs, _ := Generate("testdata", "rust"); errs != nil {
		t.Error(errs)
	}
}

func TestCheck(t *testing.T) {
	ms := []Marker{{Kind: "source", ID: "a"}, {Kind: "sink", ID: "b"}, {Kind: "layer", ID: "l"}, {Kind: "layer", ID: "L"}, {Kind: "layer", ID: "l"}}
	r := &Reach{Scenarios: []string{"s"}, Reach: []Entry{
		{Scenario: "s", From: "a", To: "b", Reached: true, Via: []string{"l", "zz"}},
		{Scenario: "t", From: "x", To: "y", Reason: "magic"},
		{Scenario: "s", From: "a", To: "b", Reached: true, Reason: "sanitised"},
	}}
	got := strings.Join(r.Check("dart", ms), "\n")
	for _, w := range []string{`id "L"`, `id "l" is used twice`, `scenario "t"`, `no {{source "x"}}`, `no {{sink "y"}}`, `via "zz"`, `reason "magic"`, `listed twice`, `reached, so no reason`} {
		if !strings.Contains(got, w) {
			t.Errorf("no %q in\n%s", w, got)
		}
	}
}

func TestKindsAndTree(t *testing.T) {
	root := t.TempDir()
	cp := func(rel string) {
		b, err := os.ReadFile(filepath.Join("testdata", rel))
		if err != nil {
			t.Fatal(err)
		}
		os.MkdirAll(filepath.Dir(filepath.Join(root, rel)), 0o755)
		os.WriteFile(filepath.Join(root, rel), b, 0o644)
	}
	for _, f := range []string{"reach.json", "main.go"} {
		cp("templates/go/programs/tiny/" + f)
	}
	if errs := CheckTree(root, "go"); len(errs) == 0 || !strings.Contains(errs[0], "differs from a fresh generation") {
		t.Fatalf("an empty tree: %v", errs)
	}
	files, _, _ := Generate(root, "go")
	if err := Write(root, "go", files); err != nil {
		t.Fatal(err)
	}
	if errs := CheckTree(root, "go"); len(errs) > 0 {
		t.Fatal(errs)
	}
	os.WriteFile(filepath.Join(root, "programs/go/tiny/extra.txt"), nil, 0o644)
	if errs := CheckTree(root, "go"); len(errs) != 1 || !strings.Contains(errs[0], "no template makes it") {
		t.Fatalf("%v", errs)
	}
	// a kind that the text lacks
	r := filepath.Join(root, "templates/go/programs/tiny/reach.json")
	b, _ := os.ReadFile(r)
	os.WriteFile(r, []byte(strings.Replace(string(b), "CallExpr", "SwitchStmt", 1)), 0o644)
	if errs := CheckTree(root, "go"); !strings.Contains(strings.Join(errs, "\n"), "SwitchStmt is not in the program text") {
		t.Fatalf("%v", errs)
	}
	// a template removed: the program directory goes
	os.RemoveAll(filepath.Join(root, "templates/go/programs"))
	files, _, _ = Generate(root, "go")
	if err := Write(root, "go", files); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "programs/go/tiny")); !os.IsNotExist(err) {
		t.Error("stale program kept")
	}
}

// TestDartKindsBatch: one lister process serves several programs, and each program is still checked on its own text.
func TestDartKindsBatch(t *testing.T) {
	testtool.Need(t, "dart")
	jobs := []*kindsJob{
		{"a", []string{"ForStatement", "WhileStatement"}, map[string][]byte{"a.dart": []byte("void f() { for (;;) {} }\n")}},
		{"b", []string{"WhileStatement"}, map[string][]byte{"b.dart": []byte("void g() { while (true) {} }\n")}},
	}
	got, err := checkDartKinds("../..", jobs)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || len(got["a"]) != 1 || !strings.Contains(got["a"][0], "WhileStatement is not in the program text") {
		t.Fatalf("%v", got)
	}
}

// The G18 edges are accepted, an unknown edge is not.
func TestCheckEdges(t *testing.T) {
	r := &Reach{Layers: map[string]string{"a": "chan-send", "b": "chan-recv", "c": "stream-add", "d": "stream-event", "e": "then-callback", "f": "return-result", "g": "generic-bind"}}
	for _, e := range r.Check("go", nil) {
		if strings.Contains(e, "has the edge") {
			t.Error(e)
		}
	}
	r = &Reach{Layers: map[string]string{"a": "teleport"}}
	if got := strings.Join(r.Check("dart", nil), "\n"); !strings.Contains(got, `"teleport"`) {
		t.Error(got)
	}
}

// Every layers entry and every {{layer}} marker is named by a via, as a step or as the layer of an "in:" label; each other one is an error.
func TestCheckUnusedLayers(t *testing.T) {
	ms := []Marker{{Kind: "source", ID: "a"}, {Kind: "sink", ID: "b"}, {Kind: "layer", ID: "step"}, {Kind: "layer", ID: "label"}}
	check := func(layers map[string]string, extra ...Marker) string {
		r := &Reach{Scenarios: []string{"s"}, Layers: layers, Reach: []Entry{{Scenario: "s", From: "a", To: "b", Reached: true, Via: []string{"step=in:label"}}}}
		return strings.Join(r.Check("go", append(ms[:len(ms):len(ms)], extra...)), "\n")
	}
	if got := check(map[string]string{"step": "dispatch"}); got != "" {
		t.Errorf("all used: %s", got)
	}
	if got, want := check(map[string]string{"step": "dispatch", "entry": "dispatch"}), `layers: "entry" is used by no via`; got != want {
		t.Errorf("unused entry: got %q, want %q", got, want)
	}
	got := check(map[string]string{"step": "dispatch"}, Marker{Kind: "layer", ID: "mark", File: "x.go", Line: 3})
	if want := `{{layer "mark"}} at x.go:3 is used by no via`; got != want {
		t.Errorf("unused marker: got %q, want %q", got, want)
	}
}

// The four reasons of G25 are in the closed set, and a role other than holdout is refused.
func TestNewReasonsAndRole(t *testing.T) {
	ms := []Marker{{Kind: "source", ID: "a"}, {Kind: "sink", ID: "b"}}
	for _, reason := range []string{"other-call", "other-element", "other-receiver", "other-closure"} {
		r := &Reach{Scenarios: []string{"s"}, Role: RoleHoldout, Reach: []Entry{{Scenario: "s", From: "a", To: "b", Reason: reason}}}
		if errs := r.Check("go", ms); len(errs) != 0 {
			t.Errorf("%s: %v", reason, errs)
		}
	}
	r := &Reach{Role: "tune"}
	if got := strings.Join(r.Check("go", nil), "\n"); !strings.Contains(got, `role "tune"`) {
		t.Errorf("role not refused: %q", got)
	}
}

// data_dependent is for a control with a reason: a reached row, a mark without a reason and a reason without a mark are refused.
func TestCheckDataDependent(t *testing.T) {
	ms := []Marker{{Kind: "source", ID: "a"}, {Kind: "source", ID: "a2"}, {Kind: "source", ID: "a3"}, {Kind: "sink", ID: "b"}}
	r := &Reach{Scenarios: []string{"s"}, Reach: []Entry{
		{Scenario: "s", From: "a", To: "b", Reached: true, DataDependent: true, DataReason: "r"},
		{Scenario: "s", From: "a2", To: "b", Reason: "dead-branch", DataDependent: true},
		{Scenario: "s", From: "a3", To: "b", Reason: "dead-branch", DataReason: "r"},
	}}
	got := strings.Join(r.Check("go", ms), "\n")
	for _, w := range []string{"is for a control", "needs a data_reason", "data_reason without data_dependent"} {
		if !strings.Contains(got, w) {
			t.Errorf("no %q in\n%s", w, got)
		}
	}
	// Errors of an earlier case of the reason checks must not hide these: a row with both is reported twice.
	both := &Reach{Scenarios: []string{"s"}, Reach: []Entry{{Scenario: "s", From: "a", To: "b", Reason: "dead-branch", Via: []string{"x"}, DataDependent: true}}}
	gb := strings.Join(both.Check("go", ms), "\n")
	for _, w := range []string{"unreached, so no via", "needs a data_reason"} {
		if !strings.Contains(gb, w) {
			t.Errorf("both errors: no %q in\n%s", w, gb)
		}
	}
	ok := &Reach{Scenarios: []string{"s"}, Reach: []Entry{{Scenario: "s", From: "a", To: "b", Reason: "dead-branch", DataDependent: true, DataReason: "r"}}}
	if errs := ok.Check("go", ms); len(errs) != 0 {
		t.Errorf("a marked control: %v", errs)
	}
}

// also_axes is for a control, and holds only known axes, each once.
func TestCheckAlsoAxes(t *testing.T) {
	ms := []Marker{{Kind: "source", ID: "a"}, {Kind: "source", ID: "a2"}, {Kind: "source", ID: "a3"}, {Kind: "source", ID: "a4"}, {Kind: "sink", ID: "b"}}
	r := &Reach{Scenarios: []string{"s"}, Reach: []Entry{
		{Scenario: "s", From: "a", To: "b", Reached: true, AlsoAxes: []string{"lookup"}},
		{Scenario: "s", From: "a2", To: "b", Reason: "other-field", AlsoAxes: []string{"index"}},
		{Scenario: "s", From: "a3", To: "b", Reason: "other-field", AlsoAxes: []string{"lookup", "lookup"}},
		// a row with a reason error as well as two also_axes errors: the reason error must not hide the also_axes ones (Check returns sorted errors)
		{Scenario: "s", From: "a4", To: "b", Reached: true, Reason: "x", AlsoAxes: []string{"index"}},
	}}
	want := []string{
		"reach s--a--b: also_axes is for a control, and this row is reached",
		"reach s--a2--b: also_axes [index] is not a set of [lookup depth combo alias]",
		"reach s--a3--b: also_axes [lookup lookup] is not a set of [lookup depth combo alias]",
		"reach s--a4--b: also_axes [index] is not a set of [lookup depth combo alias]",
		"reach s--a4--b: also_axes is for a control, and this row is reached",
		"reach s--a4--b: reached, so no reason",
	}
	if errs := r.Check("go", ms); !reflect.DeepEqual(errs, want) {
		t.Errorf("errors:\n%s\nwant:\n%s", strings.Join(errs, "\n"), strings.Join(want, "\n"))
	}
	ok := &Reach{Scenarios: []string{"s"}, Reach: []Entry{{Scenario: "s", From: "a", To: "b", Reason: "other-field", AlsoAxes: []string{"lookup"}}}}
	if errs := ok.Check("go", ms); len(errs) != 0 {
		t.Errorf("a marked control: %v", errs)
	}
}

// depth, combo and alias need an also_reason; lookup does not take one; the mark stays a control's.
func TestCheckAlsoReason(t *testing.T) {
	ms := []Marker{{Kind: "source", ID: "a"}, {Kind: "source", ID: "a2"}, {Kind: "source", ID: "a3"}, {Kind: "source", ID: "a4"}, {Kind: "sink", ID: "b"}}
	r := &Reach{Scenarios: []string{"s"}, Reach: []Entry{
		{Scenario: "s", From: "a", To: "b", Reason: "other-field", AlsoAxes: []string{"lookup", "depth"}},
		{Scenario: "s", From: "a2", To: "b", Reason: "other-field", AlsoAxes: []string{"lookup"}, AlsoReason: "x"},
		{Scenario: "s", From: "a3", To: "b", Reason: "other-field", AlsoReason: "x"},
		{Scenario: "s", From: "a4", To: "b", Reason: "other-field", AlsoAxes: []string{"combo", "alias"}, AlsoReason: "fld-4 through h.file.inode.meta.owner"},
	}}
	want := []string{
		"reach s--a--b: also_axes [lookup depth] needs an also_reason",
		"reach s--a2--b: also_reason without depth, combo or alias in also_axes",
		"reach s--a3--b: also_reason without depth, combo or alias in also_axes",
	}
	if errs := r.Check("go", ms); !reflect.DeepEqual(errs, want) {
		t.Errorf("errors:\n%s\nwant:\n%s", strings.Join(errs, "\n"), strings.Join(want, "\n"))
	}
}

// A source, sink or layer marker with an empty id is a problem; the probe and fakes markers have no id and are fine.
func TestCheckEmptyID(t *testing.T) {
	_, ms := Expand("a.go", []byte(`{{source ""}}x {{sink ""}}y {{layer ""}}z {{probe}}{{fakes}}`))
	got := (&Reach{}).Check("go", ms)
	if len(got) != 3 {
		t.Fatalf("want 3 problems, got %v", got)
	}
	for i, k := range []string{"layer", "sink", "source"} {
		if !strings.Contains(got[i], k+" marker at a.go:1 has an empty id") {
			t.Errorf("problem %d: %s", i, got[i])
		}
	}
}

func TestGenerateRejects(t *testing.T) {
	for name, tc := range map[string]struct {
		prog  string
		files map[string]string
		want  string
	}{
		"truth":     {"truth", nil, "cannot be named truth"},
		"dup":       {"p", map[string]string{"x.go": "package p", "x.go.tmpl": "package p"}, "two files make x.go"},
		"own fakes": {"p", map[string]string{"fakes/f.go": "package fakes"}, "_fakes"},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			dir := filepath.Join(root, "templates", "go", "programs", tc.prog)
			files := map[string]string{"reach.json": "{}"}
			for k, v := range tc.files {
				files[k] = v
			}
			for k, v := range files {
				if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, k)), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, k), []byte(v), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			_, _, err := Generate(root, "go")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
		})
	}
}

func TestCheckKindsEmpty(t *testing.T) {
	for _, lang := range []string{"go", "rust"} {
		errs, _ := checkKinds("", lang, "p", &Meta{}, nil)
		if len(errs) != 1 || !strings.Contains(errs[0], "uses.kinds: empty") {
			t.Fatal(lang, errs)
		}
	}
}

func TestRustKindNames(t *testing.T) {
	root := t.TempDir()
	for f, text := range map[string]string{
		"grammar/rust/kinds.txt":               "expressions/if-expr.IfExpression\n",
		"templates/rust/programs/p/reach.json": `{"uses": {"kinds": ["IfExpression", "IfLetExpression"]}}`,
	} {
		p := filepath.Join(root, f)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	_, errs, err := Generate(root, "rust")
	if err != nil {
		t.Fatal(err)
	}
	all := strings.Join(errs, "\n")
	if !strings.Contains(all, "programs/rust/p: uses.kinds: IfLetExpression is not a kind") || strings.Contains(all, "IfExpression is not") {
		t.Fatal(all)
	}
}
