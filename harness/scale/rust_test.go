package scale

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func rustProgram(t *testing.T, n, perFile int, types string) Program {
	t.Helper()
	p, err := GenerateChecked(Options{Lang: "rust", Shape: "callsites", N: n, PerFile: perFile, Types: types, Root: repoRoot(t)})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func rustText(p Program, name string) string {
	for _, s := range p.Sources {
		if s.Name == name {
			return string(s.Text)
		}
	}
	return ""
}

// The lanes of Rust: names and the two bodies that differ.
func TestRustLanes(t *testing.T) {
	for _, c := range []struct {
		l                Lane
		prefix, src, snk string
		step, cond       string
	}{
		{rustInt, "", "source", "sink", "x + 3", "x >= 0"},
		{rustString, "s_", "source_string", "sink_string", `format!("{}{}", x, 3)`, "x.len() > 5"},
	} {
		if c.l.Prefix != c.prefix || c.l.Source != c.src || c.l.Sink != c.snk || c.l.Step("x", "3") != c.step || c.l.Cond("x") != c.cond {
			t.Errorf("lane %s: %+v", c.l.Name, c.l)
		}
	}
}

// callsites at N = 3 is the sketch: one helper, one function per source, nothing else.
func TestRustCallsitesText(t *testing.T) {
	p := rustProgram(t, 3, 250, "int")
	want := `use crate::bench::{sink, source};

pub fn id(x: i64) -> i64 { x }

pub fn u0() {
    sink(0, crate::u0000::id(source(0)));
}

pub fn u1() {
    sink(1, crate::u0000::id(source(1)));
}

pub fn u2() {
    sink(2, crate::u0000::id(source(2)));
}
`
	if got := rustText(p, "u0000.rs"); got != want {
		t.Errorf("u0000.rs:\n%s\nwant\n%s", got, want)
	}
	if got := rustText(p, "main.rs"); !strings.Contains(got, "mod bench;\nmod run;\nmod u0000;\n") || strings.Contains(got, "u0001") {
		t.Errorf("main.rs:\n%s", got)
	}
	if len(p.Flows) != 6 || p.Meta.Counts.Rows != 6 || p.Meta.Counts.Functions != 4 {
		t.Errorf("rows %d, meta %+v", len(p.Flows), p.Meta)
	}
	// the position of a row points at its token
	lines := strings.Split(want, "\n")
	for _, f := range p.Flows {
		var l, c int
		var file string
		for _, at := range []string{f.Sink, f.Source} {
			parts := strings.Split(at, ":")
			file = parts[0]
			l, c = atoi(parts[1]), atoi(parts[2])
			tok := lines[l-1][c-1:]
			if file != "u0000.rs" || !(strings.HasPrefix(tok, "sink(") || strings.HasPrefix(tok, "source(")) {
				t.Errorf("row %s: %s points at %q", f.ID, at, tok)
			}
		}
	}
}

func atoi(s string) int {
	n := 0
	for _, c := range s {
		n = n*10 + int(c-'0')
	}
	return n
}

// -per-file 5 at N = 12 makes three unit files; units of the later files call the helper of the first across files.
func TestRustSplitter(t *testing.T) {
	p := rustProgram(t, 12, 5, "both")
	for _, f := range []string{"u0000.rs", "u0001.rs", "u0002.rs"} {
		if rustText(p, f) == "" {
			t.Errorf("no %s", f)
		}
	}
	if rustText(p, "u0003.rs") != "" {
		t.Error("u0003.rs")
	}
	if u := rustText(p, "u0002.rs"); !strings.Contains(u, "pub fn u11()") || strings.Contains(u, "pub fn id(") || !strings.Contains(u, "crate::u0000::s_id(source_string(11))") {
		t.Errorf("u0002.rs:\n%s", u)
	}
	if r := rustText(p, "run.rs"); !strings.Contains(r, "crate::u0001::s_u9();") || !strings.Contains(r, "SOURCES_INT: i64 = 12") {
		t.Errorf("run.rs:\n%s", r)
	}
	if m := rustText(p, "main.rs"); !strings.Contains(m, "mod u0002;") {
		t.Errorf("main.rs:\n%s", m)
	}
}

func rustEnvOK(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("rustc"); err != nil {
		t.Skip("rustc not on PATH")
	}
	// rustc may be there while linking fails (a macOS host with no SDK reachable): then the build tests cannot run.
	dir := t.TempDir()
	src := filepath.Join(dir, "main.rs")
	if err := os.WriteFile(src, []byte("fn main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("rustc", "--edition=2024", "-o", filepath.Join(dir, "x"), src).CombinedOutput(); err != nil {
		t.Skipf("rustc cannot build a program here: %v\n%s", err, out)
	}
}

// The committed programs build, run and have the truth they claim (CI runs this through check-scale as well).
func TestRustCommittedCheck(t *testing.T) {
	rustEnvOK(t)
	for _, tg := range Committed(repoRoot(t)) {
		if tg.Opts.Lang != "rust" {
			continue
		}
		if err := CheckDir(filepath.Join(repoRoot(t), tg.Dir)); err != nil {
			t.Errorf("%s: %v", tg.Dir, err)
		}
	}
}

// TestRustDispatchText is the sketch at N = 3, the int lane; at N = 12 with -per-file 5 the trait stays in u0000.rs and
// the later files use it.
func TestRustDispatchText(t *testing.T) {
	gen := func(o Options) Program {
		o.Lang, o.Shape, o.Root = "rust", "dispatch", repoRoot(t)
		p, err := GenerateChecked(o)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	p := gen(Options{N: 3, Types: "int"})
	u := srcText(p, "u0000.rs")
	for _, s := range []string{"pub trait Op {\n    fn apply(&self, x: i64) -> i64;\n}", "impl Op for A1 {\n    fn apply(&self, x: i64) -> i64 { x + self.c }\n}", "pub fn u2() {\n    let o: &dyn Op = &A2 { c: 12 };\n    sink(2, o.apply(source(2)));\n}"} {
		if !strings.Contains(u, s) {
			t.Errorf("u0000.rs lacks %q:\n%s", s, u)
		}
	}
	if r := p.Flows[0]; r.ID != "int-0-0" || p.Meta.Counts.Types != 4 || p.Meta.Counts.Functions != 3 {
		t.Errorf("row %+v counts %+v", r, p.Meta.Counts)
	}
	p = gen(Options{N: 12, PerFile: 5})
	u = srcText(p, "u0002.rs")
	if !strings.Contains(u, "use crate::u0000::{Op, S_Op};") || !strings.Contains(u, "impl S_Op for S_A11 {") || strings.Contains(u, "pub trait") {
		t.Errorf("u0002.rs:\n%s", u)
	}
	for _, r := range p.Flows {
		if r.ID == "int-0-11" && (r.Flow || !strings.HasPrefix(r.Source, "u0000.rs:") || !strings.HasPrefix(r.Sink, "u0002.rs:")) {
			t.Errorf("control %+v", r)
		}
	}
}
