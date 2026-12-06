package scale

import (
	"os/exec"
	"strings"
	"testing"
)

func dartGen(t *testing.T, o Options) Program {
	t.Helper()
	o.Lang, o.Shape, o.Root = "dart", "callsites", repoRoot(t)
	p, err := GenerateChecked(o)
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

func TestDartLanes(t *testing.T) {
	for _, c := range []struct {
		l                         Lane
		typ, src, sink, step, con string
	}{
		{DartInt, "int", "source", "sink", "x + 1", "x >= 0"},
		{DartString, "String", "sourceString", "sinkString", "x + '1'", "x.length > 5"},
	} {
		if c.l.Type != c.typ || c.l.Source != c.src || c.l.Sink != c.sink || c.l.Step("x", "1") != c.step || c.l.Cond("x") != c.con {
			t.Errorf("lane %s: %+v", c.l.Name, c.l)
		}
	}
}

// TestDartCallsitesText is the sketch of PLAN §1.5 at N = 3, the int lane.
func TestDartCallsitesText(t *testing.T) {
	p := dartGen(t, Options{N: 3, Types: "int"})
	want := "import 'bench.dart';\n\nint id(int x) => x;\n\nvoid u0() {\n  sink(0, id(source(0)));\n}\n\nvoid u1() {\n  sink(1, id(source(1)));\n}\n\nvoid u2() {\n  sink(2, id(source(2)));\n}\n"
	if got := srcText(p, "u0000.dart"); got != want {
		t.Errorf("u0000.dart:\n%s", got)
	}
	run := srcText(p, "run.dart")
	for _, s := range []string{"const intSources = 3;", "const stringSources = 0;", "  u2();\n", "void run_string() {\n}"} {
		if !strings.Contains(run, s) {
			t.Errorf("run.dart lacks %q:\n%s", s, run)
		}
	}
	if r := p.Flows[0]; r.ID != "int-0-0" || !r.Flow || r.Source != "u0000.dart:6:14" || r.Sink != "u0000.dart:6:3" || r.Func != "u0" {
		t.Errorf("row %+v", r)
	}
	if len(p.Flows) != 6 || p.Meta.Counts.Functions != 4 || p.Meta.Counts.Sources != 3 {
		t.Errorf("rows %d, counts %+v", len(p.Flows), p.Meta.Counts)
	}
}

func TestDartSplitAtPerFile5(t *testing.T) {
	p := dartGen(t, Options{N: 12, PerFile: 5})
	var names []string
	for _, s := range p.Sources {
		names = append(names, s.Name)
	}
	if got := strings.Join(names, " "); got != "bench.dart run.dart u0000.dart u0001.dart u0002.dart" {
		t.Errorf("files %s", got)
	}
	if u := srcText(p, "u0002.dart"); !strings.Contains(u, "import 'u0000.dart';") || !strings.Contains(u, "void s_u11()") || strings.Contains(u, "void u9()") {
		t.Errorf("u0002.dart:\n%s", u)
	}
	// the control of sink 11 is source 0, which lives in the first file
	for _, r := range p.Flows {
		if r.ID == "int-0-11" && (r.Flow || !strings.HasPrefix(r.Source, "u0000.dart:") || !strings.HasPrefix(r.Sink, "u0002.dart:")) {
			t.Errorf("control %+v", r)
		}
	}
}

func TestDartCheckPasses(t *testing.T) {
	if _, err := exec.LookPath("dart"); err != nil {
		t.Skip("dart not on PATH")
	}
	m := dartGen(t, Options{N: 3}).Meta
	saved := dartToolchain
	defer func() { dartToolchain = saved }()
	dartToolchain = func() (string, error) { return m.Toolchain, nil }
	dir := t.TempDir()
	p := dartGen(t, Options{N: 3})
	if err := WriteDir(dir, p); err != nil {
		t.Fatal(err)
	}
	if err := CheckDir(dir); err != nil {
		t.Fatal(err)
	}
	dartToolchain = func() (string, error) { return "0.0.0 (stable)", nil }
	if err := CheckDir(dir); err == nil || !strings.Contains(err.Error(), "toolchain") {
		t.Errorf("another toolchain: %v", err)
	}
}
