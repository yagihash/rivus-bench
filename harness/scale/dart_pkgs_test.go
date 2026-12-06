package scale

import (
	"os/exec"
	"strings"
	"testing"
)

// TestDartPkgsLayout is the line of PLAN §1.10 at N = 12, P = 3, 5 units per file: p0..p2 with 4 units each.
func TestDartPkgsLayout(t *testing.T) {
	p := dartShape(t, "chain", Options{N: 12, PerFile: 5, Pkgs: 3, Types: "int"})
	if u := srcText(p, "p0/u0000.dart"); !strings.HasPrefix(u, "import '../bench.dart';\nimport '../p1/u0000.dart';\n") || !strings.Contains(u, "  c4(x, y);\n") {
		t.Errorf("p0/u0000.dart:\n%s", u)
	}
	if u := srcText(p, "p2/u0000.dart"); strings.Contains(u, "import '../p") || !strings.Contains(u, "sink(13, z);") {
		t.Errorf("p2/u0000.dart:\n%s", u)
	}
	if r := srcText(p, "run.dart"); !strings.Contains(r, "import 'p1/u0000.dart';") {
		t.Errorf("run.dart:\n%s", r)
	}
	for _, r := range p.Flows {
		if r.ID == "int-0-6" && (r.Sink != "p1/u0000.dart:15:3" || !r.Flow) {
			t.Errorf("row %+v", r)
		}
	}
	// Uneven split: 7 units over 3 packages are 3, 2, 2.
	q := dartShape(t, "chain", Options{N: 7, Pkgs: 3, Types: "int"})
	if !strings.Contains(srcText(q, "p0/u0000.dart"), "void c2(") || strings.Contains(srcText(q, "p1/u0000.dart"), "void c5(") {
		t.Error("uneven split")
	}
}

// TestDartPkgsDispatchLayout is the star: api holds the interface, each package imports it.
func TestDartPkgsDispatchLayout(t *testing.T) {
	p := dartShape(t, "dispatch", Options{N: 12, PerFile: 5, Pkgs: 3, Types: "int"})
	if a := srcText(p, "api/api.dart"); !strings.Contains(a, "abstract class Op {") {
		t.Errorf("api:\n%s", a)
	}
	for _, f := range []string{"p0/u0000.dart", "p1/u0000.dart", "p2/u0000.dart"} {
		u := srcText(p, f)
		if !strings.Contains(u, "import '../api/api.dart';") || strings.Contains(u, "abstract class") {
			t.Errorf("%s:\n%s", f, u)
		}
	}
	if r := srcText(p, "run.dart"); !strings.Contains(r, "import 'p2/u0000.dart';") || !strings.Contains(r, "  u11();") {
		t.Errorf("run.dart:\n%s", r)
	}
	if len(p.Flows) != 24 {
		t.Errorf("rows %d", len(p.Flows))
	}
}

func TestDartPkgsRefusals(t *testing.T) {
	for _, o := range []Options{{Shape: "scc", N: 6, Pkgs: 2}, {Shape: "chain", N: 3, Pkgs: 4}, {Shape: "nest", N: 6, Pkgs: 2}} {
		o.Lang, o.Root = "dart", repoRoot(t)
		if _, err := Generate(o); err == nil {
			t.Errorf("%s -pkgs %d: no error", o.Shape, o.Pkgs)
		}
	}
	if _, err := Generate(Options{Lang: "dart", Shape: "scc", N: 6, Pkgs: 2, Root: repoRoot(t)}); err == nil || !strings.Contains(err.Error(), "cycle") {
		t.Errorf("scc refusal: %v", err)
	}
}

func TestDartPkgsCheckPasses(t *testing.T) {
	if _, err := exec.LookPath("dart"); err != nil {
		t.Skip("dart not on PATH")
	}
	for _, shape := range []string{"chain", "dispatch"} {
		m := dartShape(t, shape, Options{N: 3}).Meta
		saved := dartToolchain
		dartToolchain = func() (string, error) { return m.Toolchain, nil }
		dir := t.TempDir()
		err := WriteDir(dir, dartShape(t, shape, Options{N: 7, PerFile: 2, Pkgs: 3}))
		if err == nil {
			err = CheckDir(dir)
		}
		dartToolchain = saved
		if err != nil {
			t.Errorf("%s: %v", shape, err)
		}
	}
}
