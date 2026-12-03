package gen

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/table"
)

const head = "package main\n\nimport rt \"x/rt\"\n\n"

func TestID(t *testing.T) {
	cases := []struct{ kind, variant, want string }{
		{"IfStmt", "-", "ifstmt"},
		{"ForStmt", "three-clause", "forstmt--three-clause"},
		{"RangeStmt", "Map Key/x", "rangestmt--map-key-x"},
	}
	for _, c := range cases {
		if got := ID(table.Row{Kind: c.kind, Variant: c.variant}); got != c.want {
			t.Errorf("ID(%s,%s)=%q, want %q", c.kind, c.variant, got, c.want)
		}
	}
}

func TestInsertProbesKeepsPositions(t *testing.T) {
	src := head + "type T struct{}\n\nfunc (t *T) M() {\n\trt.T(1)\n}\n\nfunc fixture() {\n\tvar t T\n\tt.M()\n}\n"
	out, errs := InsertProbes([]byte(src))
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	a, b := strings.Split(src, "\n"), strings.Split(string(out), "\n")
	if len(a) != len(b) {
		t.Fatalf("line count %d -> %d", len(a), len(b))
	}
	probes := 0
	for i := range a {
		if !strings.HasPrefix(b[i], a[i]) { // only text appended after the brace
			t.Errorf("line %d moved: %q -> %q", i+1, a[i], b[i])
		}
		if b[i] != a[i] {
			probes++
		}
	}
	if probes != 2 {
		t.Errorf("%d probes, want 2", probes)
	}
	for _, w := range []string{`rt.P("fixture.go:7:13 T.M")`, `rt.P("fixture.go:11:6 fixture")`} {
		if !strings.Contains(string(out), w) {
			t.Errorf("missing %s in\n%s", w, out)
		}
	}
}

func TestInsertProbesBraceMustEndLine(t *testing.T) {
	_, errs := InsertProbes([]byte(head + "func fixture() { rt.T(1) }\n"))
	if len(errs) != 1 || !strings.Contains(errs[0], "must end its line") {
		t.Fatalf("%v", errs)
	}
}

func TestCheckDLimit(t *testing.T) {
	ok := head + "func fixture() {\n\tfor n := 0; n < 2 && rt.D(); n++ {\n\t}\n\tif rt.D() {\n\t}\n\tif rt.D() {\n\t}\n\tif rt.D() {\n\t}\n}\n" // 2+1+1+1 = 5
	if errs := Check([]byte(ok)); len(errs) != 0 {
		t.Fatalf("%v", errs)
	}
	bad := strings.Replace(ok, "\tif rt.D() {\n\t}\n", "\tif rt.D() {\n\t}\n\tif rt.D() {\n\t}\n", -1) // 8
	if errs := Check([]byte(bad)); len(errs) != 1 || !strings.Contains(errs[0], "8 rt.D() calls") {
		t.Fatalf("%v", errs)
	}
	nested := head + "func fixture() {\n\tfor n := 0; n < 2; n++ {\n\t\tfor m := 0; m < 2 && rt.D(); m++ {\n\t\t}\n\t}\n}\n" // 4
	if errs := Check([]byte(nested)); len(errs) != 0 {
		t.Fatalf("%v", errs)
	}
}

func TestCheckOneCallPerLine(t *testing.T) {
	src := head + "func f() int { return 1 }\n\nfunc fixture() {\n\trt.T(1); rt.T(2)\n\t_ = f() + f()\n\t_ = f()\n\tif rt.D() {\n\t}\n}\n"
	errs := Check([]byte(src))
	if len(errs) != 1 || !strings.HasPrefix(errs[0], "fixture.go:9:") {
		t.Fatalf("%v", errs)
	}
}

func TestRenderParseError(t *testing.T) {
	if _, err := Render("x.tmpl", "{{if}}", table.Row{}); err == nil {
		t.Fatal("want an error")
	}
}

func TestInsertProbesMarksDefer(t *testing.T) {
	src := head + "func g() {\n}\n\nfunc fixture() {\n\tdefer g()\n\tdefer func() {\n\t}()\n}\n"
	out, errs := InsertProbes([]byte(src))
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if n := strings.Count(string(out), "defer rt.S("); n != 1 || !strings.Contains(string(out), "\tdefer g(); defer rt.S(") {
		t.Errorf("want one marker after defer g() and none after the closure:\n%s", out)
	}
	if errs := Check(out); len(errs) != 0 {
		t.Errorf("the marker must not count as a call on the line: %v", errs)
	}
}
