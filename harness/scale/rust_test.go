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

func srcText(p Program, name string) string {
	for _, s := range p.Sources {
		if s.Name == name {
			return string(s.Text)
		}
	}
	return ""
}

// The lanes of Rust: names and the two bodies that differ (PLAN §5a).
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

// callsites at N = 3 is the sketch of PLAN §1.5: one helper, one function per source, nothing else.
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
	if got := srcText(p, "u0000.rs"); got != want {
		t.Errorf("u0000.rs:\n%s\nwant\n%s", got, want)
	}
	if got := srcText(p, "main.rs"); !strings.Contains(got, "mod bench;\nmod run;\nmod u0000;\n") || strings.Contains(got, "u0001") {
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
		if srcText(p, f) == "" {
			t.Errorf("no %s", f)
		}
	}
	if srcText(p, "u0003.rs") != "" {
		t.Error("u0003.rs")
	}
	if u := srcText(p, "u0002.rs"); !strings.Contains(u, "pub fn u11()") || strings.Contains(u, "pub fn id(") || !strings.Contains(u, "crate::u0000::s_id(source_string(11))") {
		t.Errorf("u0002.rs:\n%s", u)
	}
	if r := srcText(p, "run.rs"); !strings.Contains(r, "crate::u0001::s_u9();") || !strings.Contains(r, "SOURCES_INT: i64 = 12") {
		t.Errorf("run.rs:\n%s", r)
	}
	if m := srcText(p, "main.rs"); !strings.Contains(m, "mod u0002;") {
		t.Errorf("main.rs:\n%s", m)
	}
}

func TestRustCheckPasses(t *testing.T) {
	dir := t.TempDir()
	write := func(flows, out string) error {
		os.WriteFile(filepath.Join(dir, FlowFile), []byte(flows), 0o644)
		return checkPasses(dir, []byte(out))
	}
	row := `{"flow":true,"id":"int-0-0","type":"int"}` + "\n" + `{"flow":false,"id":"int-0-1","type":"int"}` + "\n"
	ok := `{"int":{"0":{"1":{"0":1},"2":{"0":2}}}}`
	if err := write(row, ok); err != nil {
		t.Error(err)
	}
	for name, out := range map[string]string{
		"flow not observed":     `{"int":{"0":{"1":{"0":1},"2":{"0":1}}}}`,
		"control changes":       `{"int":{"0":{"1":{"0":1,"1":1},"2":{"0":2,"1":2}}}}`,
		"sink with no row":      `{"int":{"0":{"1":{"0":1,"5":1},"2":{"0":2,"5":2}}}}`,
		"source with no row":    `{"int":{"0":{"1":{"0":1},"2":{"0":2}},"1":{"1":{}}}}`,
		"unreached is a change": `{"int":{"0":{"1":{"0":1},"2":{}}}}`,
	} {
		err := write(row, out)
		if name == "unreached is a change" {
			if err != nil {
				t.Errorf("%s: %v", name, err)
			}
			continue
		}
		if err == nil {
			t.Errorf("%s: not refused", name)
		}
	}
}

func rustEnvOK(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("rustc"); err != nil {
		t.Skip("rustc not on PATH")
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
