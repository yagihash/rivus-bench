package scale

import (
	"strings"
	"testing"
)

// TestRustPkgsLayout is PLAN §1.10 at N = 12, P = 3: the modules, their files, the imports and the places of the rows.
func TestRustPkgsLayout(t *testing.T) {
	for _, shape := range []string{"chain", "dispatch"} {
		p := rustShape(t, shape, Options{N: 12, PerFile: 5, Pkgs: 3})
		for k := 0; k < 3; k++ {
			if m := rustText(p, "p"+string(rune('0'+k))+"/mod.rs"); m != "pub mod u0000;\n" {
				t.Errorf("%s p%d/mod.rs: %q", shape, k, m)
			}
		}
		m := rustText(p, "main.rs")
		if !strings.Contains(m, "mod p0;\nmod p1;\nmod p2;\n") || strings.Contains(m, "mod u0000;") {
			t.Errorf("%s main.rs:\n%s", shape, m)
		}
		for _, r := range p.Flows {
			if !strings.HasPrefix(r.Sink, "p") || r.Sink[2] != '/' {
				t.Errorf("%s row %s: sink %s is not in a package", shape, r.ID, r.Sink)
			}
		}
	}
	c := rustShape(t, "chain", Options{N: 12, PerFile: 5, Pkgs: 3})
	if u := rustText(c, "p0/u0000.rs"); !strings.Contains(u, "crate::p1::u0000::c4(x, y);") {
		t.Errorf("p0/u0000.rs lacks the call into p1:\n%s", u)
	}
	if r := rustText(c, "run.rs"); !strings.Contains(r, "crate::p0::u0000::c0(source(0), source(1));") {
		t.Errorf("run.rs:\n%s", r)
	}
	d := rustShape(t, "dispatch", Options{N: 12, PerFile: 5, Pkgs: 3})
	if a := rustText(d, "api.rs"); !strings.Contains(a, "pub trait Op {") || !strings.Contains(a, "pub trait S_Op {") {
		t.Errorf("api.rs:\n%s", a)
	}
	if u := rustText(d, "p2/u0000.rs"); !strings.Contains(u, "use crate::api::{Op, S_Op};") || strings.Contains(u, "pub trait") || !strings.Contains(u, "pub fn u8()") {
		t.Errorf("p2/u0000.rs:\n%s", u)
	}
	if !strings.Contains(rustText(d, "main.rs"), "mod api;\n") {
		t.Error("main.rs lacks mod api")
	}
}

// -pkgs 5 at N = 12 gives uneven packages (3, 3, 2, 2, 2 units), and a package splits into files.
func TestRustPkgsUneven(t *testing.T) {
	p := rustShape(t, "chain", Options{N: 12, PerFile: 1, Pkgs: 5})
	if rustText(p, "p0/u0002.rs") == "" || rustText(p, "p1/u0002.rs") == "" || rustText(p, "p2/u0002.rs") != "" || rustText(p, "p4/u0000.rs") == "" {
		t.Error("the layout of 12 units in 5 packages of 3, 3, 2, 2, 2")
	}
}

func TestRustPkgsRefused(t *testing.T) {
	o := Options{Lang: "rust", Shape: "scc", N: 12, Pkgs: 2, Root: repoRoot(t)}
	if _, err := Generate(o); err == nil || !strings.Contains(err.Error(), "cycle") {
		t.Errorf("scc: %v", err)
	}
	o.Shape, o.Pkgs = "chain", 13
	if _, err := Generate(o); err == nil || !strings.Contains(err.Error(), "above -n") {
		t.Errorf("pkgs above n: %v", err)
	}
}
