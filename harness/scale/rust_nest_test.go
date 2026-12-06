package scale

import (
	"strings"
	"testing"
)

func rustNestProg(t *testing.T, shape string, n, perFile int, types string) Program {
	t.Helper()
	p, err := GenerateChecked(Options{Lang: "rust", Shape: shape, N: n, PerFile: perFile, Types: types, Root: repoRoot(t)})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// nest at N = 3 is the sketch of PLAN §1.6: four types, build from the inside out, read one level at a time.
func TestRustNestText(t *testing.T) {
	p := rustNestProg(t, "nest", 3, 250, "int")
	want := `use crate::bench::{sink, source};

pub struct T0 {
    pub v: i64,
}

pub struct T1 {
    pub inner: Box<crate::u0000::T0>,
    pub v: i64,
}

pub struct T2 {
    pub inner: Box<crate::u0000::T1>,
    pub v: i64,
}

pub struct T3 {
    pub inner: Box<crate::u0000::T2>,
    pub v: i64,
}

pub fn build() -> crate::u0000::T3 {
    let t0 = crate::u0000::T0 { v: source(0) };
    let t1 = crate::u0000::T1 { inner: Box::new(t0), v: source(1) };
    let t2 = crate::u0000::T2 { inner: Box::new(t1), v: source(2) };
    let t3 = crate::u0000::T3 { inner: Box::new(t2), v: source(3) };
    t3
}

pub fn read(t3: &crate::u0000::T3) {
    sink(3, t3.v);
    let t2: &crate::u0000::T2 = &t3.inner;
    sink(2, t2.v);
    let t1: &crate::u0000::T1 = &t2.inner;
    sink(1, t1.v);
    let t0: &crate::u0000::T0 = &t1.inner;
    sink(0, t0.v);
}
`
	if got := rustText(p, "u0000.rs"); got != want {
		t.Errorf("u0000.rs:\n%s\nwant\n%s", got, want)
	}
	if m := rustText(p, "main.rs"); !strings.HasPrefix(m, "#![recursion_limit = \"131\"]\n") {
		t.Errorf("main.rs:\n%s", m)
	}
	if p.Meta.MaxN != RustNestMaxN || len(p.Flows) != 8 || p.Meta.Counts.Types != 4 {
		t.Errorf("meta %+v, %d rows", p.Meta, len(p.Flows))
	}
	if _, err := Generate(Options{Lang: "rust", Shape: "nest", N: RustNestMaxN + 1, Root: repoRoot(t)}); err == nil {
		t.Error("N above the cap generated")
	}
}

// -per-file 5 at N = 12 spreads the 13 types over three files; build and read are in the last and name types of the others.
func TestRustNestSplitter(t *testing.T) {
	p := rustNestProg(t, "nest", 12, 5, "both")
	if u := rustText(p, "u0002.rs"); !strings.Contains(u, "pub struct T12 {") || !strings.Contains(u, "Box<crate::u0001::T9>") ||
		!strings.Contains(u, "let t0 = crate::u0000::T0 { v: source(0) };") || !strings.Contains(u, "pub fn s_read(t12: &crate::u0002::ST12)") {
		t.Errorf("u0002.rs:\n%s", u)
	}
	if rustText(p, "u0003.rs") != "" || strings.Contains(rustText(p, "u0000.rs"), "fn build") {
		t.Error("build is not only in the last file")
	}
	if r := rustText(p, "run.rs"); !strings.Contains(r, "crate::u0002::read(&crate::u0002::build());") || !strings.Contains(r, "SOURCES_INT: i64 = 13") {
		t.Errorf("run.rs:\n%s", r)
	}
}

// closure at N = 3 is the sketch of PLAN §1.8; -per-file 5 at N = 12 has the later files call the helper of the first.
func TestRustClosure(t *testing.T) {
	p := rustNestProg(t, "closure", 3, 250, "int")
	u := rustText(p, "u0000.rs")
	for _, s := range []string{
		"pub fn apply(f: &dyn Fn(i64) -> i64, x: i64) -> i64 { f(x) }\n",
		"pub fn u1() {\n    let k = source(1);\n    sink(1, crate::u0000::apply(&move |x| x + k, 1));\n}\n",
	} {
		if !strings.Contains(u, s) {
			t.Errorf("u0000.rs lacks %q:\n%s", s, u)
		}
	}
	q := rustNestProg(t, "closure", 12, 5, "both")
	if u := rustText(q, "u0002.rs"); !strings.Contains(u, `crate::u0000::s_apply(&move |x| format!("{}{}", x, k), "a".to_string())`) || strings.Contains(u, "fn apply") {
		t.Errorf("u0002.rs:\n%s", u)
	}
	if len(q.Flows) != 48 {
		t.Errorf("%d rows", len(q.Flows))
	}
}
