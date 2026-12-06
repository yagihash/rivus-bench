package scale

import (
	"strings"
	"testing"
)

func dartShape(t *testing.T, shape string, o Options) Program {
	t.Helper()
	o.Lang, o.Shape, o.Root = "dart", shape, repoRoot(t)
	p, err := GenerateChecked(o)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestDartNestText is the sketch of PLAN §1.6 at N = 3, the int lane.
func TestDartNestText(t *testing.T) {
	p := dartShape(t, "nest", Options{N: 3, Types: "int"})
	want := "import 'bench.dart';\n\nclass T0 {\n  final int v;\n  T0(this.v);\n}\n\nclass T1 {\n  final T0 inner;\n  final int v;\n  T1(this.inner, this.v);\n}\n\n" +
		"class T2 {\n  final T1 inner;\n  final int v;\n  T2(this.inner, this.v);\n}\n\nclass T3 {\n  final T2 inner;\n  final int v;\n  T3(this.inner, this.v);\n}\n\n" +
		"T3 build() {\n  final t0 = T0(source(0));\n  final t1 = T1(t0, source(1));\n  final t2 = T2(t1, source(2));\n  return T3(t2, source(3));\n}\n\n" +
		"void read(T3 t3) {\n  final d2 = t3.inner;\n  final d1 = d2.inner;\n  final d0 = d1.inner;\n  sink(3, t3.v);\n  sink(2, d2.v);\n  sink(1, d1.v);\n  sink(0, d0.v);\n}\n"
	if got := srcText(p, "u0000.dart"); got != want {
		t.Errorf("u0000.dart:\n%s", got)
	}
	if run := srcText(p, "run.dart"); !strings.Contains(run, "const intSources = 4;") || !strings.Contains(run, "  read(build());\n") {
		t.Errorf("run.dart:\n%s", run)
	}
	if len(p.Flows) != 8 || p.Meta.Counts.Functions != 2 || p.Meta.Counts.Types != 4 || p.Flows[0].Func != "read" {
		t.Errorf("rows %d, counts %+v", len(p.Flows), p.Meta.Counts)
	}
}

// TestDartClosureText is the sketch of PLAN §1.8 at N = 3, the int lane, and its string lane.
func TestDartClosureText(t *testing.T) {
	p := dartShape(t, "closure", Options{N: 3})
	u := srcText(p, "u0000.dart")
	for _, s := range []string{"int apply(int Function(int) f, int x) => f(x);", "String s_apply(String Function(String) f, String x) => f(x);",
		"void u0() {\n  final k = source(0);\n  sink(0, apply((int x) => x + k, 1));\n}", "  sinkString(2, s_apply((String x) => x + k, 'a'));"} {
		if !strings.Contains(u, s) {
			t.Errorf("u0000.dart lacks %q:\n%s", s, u)
		}
	}
	if r := p.Flows[0]; r.ID != "int-0-0" || !r.Flow || r.Source != "u0000.dart:8:13" || r.Sink != "u0000.dart:9:3" {
		t.Errorf("row %+v", r)
	}
	if len(p.Flows) != 12 || p.Meta.Counts.Functions != 8 {
		t.Errorf("rows %d, counts %+v", len(p.Flows), p.Meta.Counts)
	}
}

// TestDartNestClosureCrossFile is -per-file 5 at N = 12: where the references between files are.
func TestDartNestClosureCrossFile(t *testing.T) {
	p := dartShape(t, "nest", Options{N: 12, PerFile: 5, Types: "int"})
	u0, u1, u2 := srcText(p, "u0000.dart"), srcText(p, "u0001.dart"), srcText(p, "u0002.dart")
	// T5 is the first class of file 1 and holds a T4 of file 0; the last file holds build and read and imports both
	if strings.Contains(u0, "import") || !strings.Contains(u1, "import 'u0000.dart';") || !strings.Contains(u1, "class T5 {\n  final T4 inner;") {
		t.Errorf("u0000:\n%s\nu0001:\n%s", u0, u1)
	}
	if !strings.Contains(u2, "import 'u0000.dart';\nimport 'u0001.dart';") || !strings.Contains(u2, "T12 build()") || strings.Contains(u1, "build") {
		t.Errorf("u0002.dart:\n%s", u2)
	}
	for _, r := range p.Flows {
		if r.Flow && !strings.HasPrefix(r.Source, "u0002.dart:") {
			t.Errorf("row %+v", r)
		}
	}
	c := dartShape(t, "closure", Options{N: 12, PerFile: 5, Types: "int"})
	if u := srcText(c, "u0002.dart"); !strings.Contains(u, "import 'u0000.dart';") || !strings.Contains(u, "void u11()") || strings.Contains(u, "void u9()") {
		t.Errorf("closure u0002.dart:\n%s", u)
	}
}
