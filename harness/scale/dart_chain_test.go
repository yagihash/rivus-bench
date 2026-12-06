package scale

import (
	"os/exec"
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

// TestDartChainText is the sketch of PLAN §1.3 at N = 3, both lanes.
func TestDartChainText(t *testing.T) {
	p := dartShape(t, "chain", Options{N: 3})
	u := srcText(p, "u0000.dart")
	for _, s := range []string{
		"void c0(int x, int y) {\n  sink(0, x);\n  c1(x, y);\n}\n",
		"void c2(int x, int y) {\n  sink(2, x);\n  sink(3, y);\n  final z = x >= 0 ? 1 : 0;\n  sink(4, z);\n}\n",
		"void s_c2(String x, String y) {\n  sinkString(2, x);\n  sinkString(3, y);\n  final z = x.length > 5 ? 'a' : '';\n  sinkString(4, z);\n}\n",
	} {
		if !strings.Contains(u, s) {
			t.Errorf("u0000.dart lacks %q:\n%s", s, u)
		}
	}
	if r := srcText(p, "run.dart"); !strings.Contains(r, "  c0(source(0), source(1));\n") || !strings.Contains(r, "const intSources = 2;") {
		t.Errorf("run.dart:\n%s", r)
	}
	imp := map[string]Flow{}
	for _, r := range p.Flows {
		imp[r.ID] = r
	}
	if r := imp["int-0-4"]; !r.Flow || !r.Implicit || r.Func != "c2" || r.Sink != "u0000.dart:27:3" || r.Source != "run.dart:8:6" {
		t.Errorf("implicit row %+v", r)
	}
	if r := imp["int-0-3"]; r.Flow || r.Source != "run.dart:8:6" {
		t.Errorf("control row %+v", r)
	}
	if len(p.Flows) != 20 || p.Meta.Counts.Functions != 6 || p.Meta.Counts.Sinks != 10 {
		t.Errorf("rows %d, counts %+v", len(p.Flows), p.Meta.Counts)
	}
}

// TestDartSccText is the sketch of PLAN §1.4 at N = 3.
func TestDartSccText(t *testing.T) {
	p := dartShape(t, "scc", Options{N: 3, Types: "int"})
	u := srcText(p, "u0000.dart")
	if !strings.Contains(u, "int r2(int x, int y, int n) {\n  sink(2, x);\n  if (n > 0) return r0(x, y, n - 1);\n  return x;\n}\n") {
		t.Errorf("u0000.dart:\n%s", u)
	}
	if r := srcText(p, "run.dart"); !strings.Contains(r, "  sink(3, r0(source(0), source(1), 3));\n") {
		t.Errorf("run.dart:\n%s", r)
	}
	for _, r := range p.Flows {
		if r.ID == "int-0-3" && (!r.Flow || r.Func != "run_int" || r.Sink != "run.dart:9:3") {
			t.Errorf("row %+v", r)
		}
	}
	if len(p.Flows) != 8 {
		t.Errorf("rows %d", len(p.Flows))
	}
}

// TestDartRingPerFile5 puts the calls between files: chain at N = 12 calls forward across files, scc closes the ring back to the first.
func TestDartRingPerFile5(t *testing.T) {
	c := dartShape(t, "chain", Options{N: 12, PerFile: 5, Types: "int"})
	for name, want := range map[string]string{"u0000.dart": "import 'u0001.dart';", "u0001.dart": "import 'u0002.dart';"} {
		if !strings.Contains(srcText(c, name), want) {
			t.Errorf("%s lacks %q", name, want)
		}
	}
	if u := srcText(c, "u0002.dart"); strings.Contains(u, "import 'u0") || !strings.Contains(u, "sink(13, z);") {
		t.Errorf("last file:\n%s", u)
	}
	s := dartShape(t, "scc", Options{N: 12, PerFile: 5, Types: "int"})
	if u := srcText(s, "u0002.dart"); !strings.Contains(u, "import 'u0000.dart';") || !strings.Contains(u, "return r0(x, y, n - 1);") {
		t.Errorf("last scc file:\n%s", u)
	}
}

func TestDartRingCheckPasses(t *testing.T) {
	if _, err := exec.LookPath("dart"); err != nil {
		t.Skip("dart not on PATH")
	}
	for _, shape := range []string{"chain", "scc"} {
		m := dartShape(t, shape, Options{N: 3}).Meta
		saved := dartToolchain
		dartToolchain = func() (string, error) { return m.Toolchain, nil }
		dir := t.TempDir()
		if err := WriteDir(dir, dartShape(t, shape, Options{N: 5, PerFile: 2})); err != nil {
			t.Fatal(err)
		}
		err := CheckDir(dir)
		dartToolchain = saved
		if err != nil {
			t.Errorf("%s: %v", shape, err)
		}
	}
}
