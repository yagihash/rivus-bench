package scale

import (
	"os/exec"
	"strings"
	"testing"
)

func rustShape(t *testing.T, shape string, o Options) Program {
	t.Helper()
	o.Lang, o.Shape, o.Root = "rust", shape, repoRoot(t)
	p, err := GenerateChecked(o)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestRustChainText is the sketch of PLAN §1.3 at N = 3, both lanes.
func TestRustChainText(t *testing.T) {
	p := rustShape(t, "chain", Options{N: 3})
	u := rustText(p, "u0000.rs")
	for _, s := range []string{
		"pub fn c0(x: i64, y: i64) {\n    sink(0, x);\n    crate::u0000::c1(x, y);\n}\n",
		"pub fn c2(x: i64, y: i64) {\n    sink(2, x);\n    sink(3, y);\n    let z = if x >= 0 { 1 } else { 0 };\n    sink(4, z);\n}\n",
		"pub fn s_c2(x: &str, y: &str) {\n    sink_string(2, x);\n    sink_string(3, y);\n    let z = if x.len() > 5 { \"a\" } else { \"\" };\n    sink_string(4, z);\n}\n",
	} {
		if !strings.Contains(u, s) {
			t.Errorf("u0000.rs lacks %q:\n%s", s, u)
		}
	}
	if r := rustText(p, "run.rs"); !strings.Contains(r, "    crate::u0000::c0(source(0), source(1));\n") || !strings.Contains(r, "SOURCES_INT: i64 = 2;") {
		t.Errorf("run.rs:\n%s", r)
	}
	byID := map[string]Flow{}
	for _, r := range p.Flows {
		byID[r.ID] = r
	}
	if r := byID["int-0-4"]; !r.Flow || !r.Implicit || r.Func != "c2" || r.Source != "run.rs:7:22" {
		t.Errorf("implicit row %+v", r)
	}
	if r := byID["int-0-3"]; r.Flow || r.Source != "run.rs:7:22" {
		t.Errorf("control row %+v", r)
	}
	if len(p.Flows) != 20 || p.Meta.Counts.Functions != 6 || p.Meta.Counts.Sinks != 10 {
		t.Errorf("rows %d, counts %+v", len(p.Flows), p.Meta.Counts)
	}
}

// TestRustSccText is the sketch of PLAN §1.4 at N = 3.
func TestRustSccText(t *testing.T) {
	p := rustShape(t, "scc", Options{N: 3})
	u := rustText(p, "u0000.rs")
	for _, s := range []string{
		"pub fn r2(x: i64, y: i64, n: i64) -> i64 {\n    sink(2, x);\n    if n > 0 { return crate::u0000::r0(x, y, n - 1); }\n    x\n}\n",
		"    x.to_string()\n}\n",
	} {
		if !strings.Contains(u, s) {
			t.Errorf("u0000.rs lacks %q:\n%s", s, u)
		}
	}
	if r := rustText(p, "run.rs"); !strings.Contains(r, "    sink(3, crate::u0000::r0(source(0), source(1), 3));\n") {
		t.Errorf("run.rs:\n%s", r)
	}
	for _, r := range p.Flows {
		if r.ID == "int-0-3" && (!r.Flow || r.Func != "run_int" || r.Sink != "run.rs:7:5") {
			t.Errorf("row %+v", r)
		}
	}
	if len(p.Flows) != 16 {
		t.Errorf("rows %d", len(p.Flows))
	}
}

// TestRustRingPerFile5: at N = 12 chain calls forward across files, scc closes the ring back to the first file.
func TestRustRingPerFile5(t *testing.T) {
	c := rustShape(t, "chain", Options{N: 12, PerFile: 5, Types: "int"})
	if u := rustText(c, "u0000.rs"); !strings.Contains(u, "crate::u0001::c5(x, y);") || !strings.Contains(u, "crate::u0000::c4(x, y);") {
		t.Errorf("u0000.rs:\n%s", u)
	}
	if u := rustText(c, "u0002.rs"); strings.Contains(u, "crate::u0003") || !strings.Contains(u, "sink(13, z);") {
		t.Errorf("last file:\n%s", u)
	}
	s := rustShape(t, "scc", Options{N: 12, PerFile: 5, Types: "int"})
	if u := rustText(s, "u0002.rs"); !strings.Contains(u, "crate::u0000::r0(x, y, n - 1)") {
		t.Errorf("last scc file:\n%s", u)
	}
}

func TestRustRingCheckPasses(t *testing.T) {
	if _, err := exec.LookPath("rustc"); err != nil {
		t.Skip("rustc not on PATH")
	}
	for _, shape := range []string{"chain", "scc"} {
		dir := t.TempDir()
		if err := WriteDir(dir, rustShape(t, shape, Options{N: 5, PerFile: 2})); err != nil {
			t.Fatal(err)
		}
		if err := CheckDir(dir); err != nil {
			t.Errorf("%s: %v", shape, err)
		}
	}
}
