package scale

import (
	"go/format"
	"strings"
	"testing"
)

func goShape(t *testing.T, shape string, o Options) Program {
	t.Helper()
	o.Lang, o.Shape, o.Root = "go", shape, repoRoot(t)
	p, err := GenerateChecked(o)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestGoChainText is the sketch at N = 3, both lanes.
func TestGoChainText(t *testing.T) {
	p := goShape(t, "chain", Options{N: 3})
	u := text(p, "u0000.go")
	for _, s := range []string{
		"func c0(x, y int) {\n\tsink(0, x)\n\tc1(x, y)\n}\n",
		"func c2(x, y int) {\n\tsink(2, x)\n\tsink(3, y)\n\tz := 0\n\tif x >= 0 {\n\t\tz = 1\n\t}\n\tsink(4, z)\n}\n",
		"func s_c2(x, y string) {\n\tsinkString(2, x)\n\tsinkString(3, y)\n\tz := \"\"\n\tif len(x) > 5 {\n\t\tz = \"a\"\n\t}\n\tsinkString(4, z)\n}\n",
	} {
		if !strings.Contains(u, s) {
			t.Errorf("u0000.go lacks %q:\n%s", s, u)
		}
	}
	if r := text(p, "run.go"); !strings.Contains(r, "\tc0(source(0), source(1))\n") || !strings.Contains(r, `{"int", 2, run_int},`) {
		t.Errorf("run.go:\n%s", r)
	}
	rows := map[string]Flow{}
	for _, r := range p.Flows {
		rows[r.ID] = r
	}
	if r := rows["int-0-4"]; !r.Flow || !r.Implicit || r.Func != "c2" || r.Sink != "u0000.go:30:2" || r.Source != "run.go:4:5" {
		t.Errorf("implicit row %+v", r)
	}
	if len(p.Flows) != 20 || p.Meta.Counts.Functions != 6 || p.Meta.Counts.Sinks != 10 {
		t.Errorf("rows %d, counts %+v", len(p.Flows), p.Meta.Counts)
	}
}

// TestGoSccText is the sketch at N = 3.
func TestGoSccText(t *testing.T) {
	p := goShape(t, "scc", Options{N: 3, Types: "int"})
	if u := text(p, "u0000.go"); !strings.Contains(u, "func r2(x, y int, n int) int {\n\tsink(2, x)\n\tif n > 0 {\n\t\treturn r0(x, y, n-1)\n\t}\n\treturn x\n}\n") {
		t.Errorf("u0000.go:\n%s", u)
	}
	if r := text(p, "run.go"); !strings.Contains(r, "\tsink(3, r0(source(0), source(1), 3))\n") {
		t.Errorf("run.go:\n%s", r)
	}
	for _, r := range p.Flows {
		if r.ID == "int-0-3" && (!r.Flow || r.Func != "run_int" || r.Sink != "run.go:4:2") {
			t.Errorf("row %+v", r)
		}
	}
	if len(p.Flows) != 8 {
		t.Errorf("rows %d", len(p.Flows))
	}
}

// TestGoRingPerFile5 puts the calls between files (one package, so no import) and checks gofmt form and the positions.
func TestGoRingPerFile5(t *testing.T) {
	c := goShape(t, "chain", Options{N: 12, PerFile: 5})
	if !strings.Contains(text(c, "u0000.go"), "func c4(x, y int) {\n\tsink(4, x)\n\tc5(x, y)\n}") || !strings.Contains(text(c, "u0001.go"), "func c5(") {
		t.Error("chain: c4 does not call across files into u0001.go")
	}
	if u := text(c, "u0002.go"); !strings.Contains(u, "sink(13, z)") {
		t.Errorf("last file:\n%s", u)
	}
	s := goShape(t, "scc", Options{N: 12, PerFile: 5})
	if u := text(s, "u0002.go"); !strings.Contains(u, "return r0(x, y, n-1)") {
		t.Errorf("last scc file:\n%s", u)
	}
	for _, p := range []Program{c, s} {
		files := map[string]string{}
		for _, f := range p.Sources {
			files[f.Name] = string(f.Text)
			if strings.HasSuffix(f.Name, ".go") {
				if out, err := format.Source(f.Text); err != nil || string(out) != string(f.Text) {
					t.Errorf("%s is not in gofmt form: %v", f.Name, err)
				}
			}
		}
		for _, f := range p.Flows {
			checkAt(t, files, f.Source, map[string]string{"int": "source(", "string": "sourceString("}[f.Type])
			checkAt(t, files, f.Sink, map[string]string{"int": "sink(", "string": "sinkString("}[f.Type])
		}
	}
}

func TestGoRingCheckPasses(t *testing.T) {
	needGo(t)
	for _, shape := range []string{"chain", "scc"} {
		dir := t.TempDir()
		if err := WriteDir(dir, goShape(t, shape, Options{N: 5, PerFile: 2})); err != nil {
			t.Fatal(err)
		}
		if err := CheckDir(dir); err != nil {
			t.Errorf("%s: %v", shape, err)
		}
	}
}

// TestGoPkgs is the layout of -pkgs 3: the line of chain, the star of dispatch, positions in the split files, and
// the refusals.
func TestGoPkgs(t *testing.T) {
	p := goShape(t, "chain", Options{N: 12, PerFile: 5, Pkgs: 3, Types: "int"})
	if u := text(p, "p0/u0000.go"); !strings.Contains(u, "\"scalebench/p1\"") || !strings.Contains(u, "func C3(x, y int) {\n\tbench.Sink(3, x)\n\tp1.C4(x, y)\n}\n") {
		t.Errorf("p0/u0000.go:\n%s", u)
	}
	if u := text(p, "p2/u0000.go"); strings.Contains(u, "scalebench/p") || !strings.Contains(u, "bench.Sink(13, z)") {
		t.Errorf("p2/u0000.go:\n%s", u)
	}
	for _, r := range p.Flows {
		if r.ID == "int-0-5" && (!r.Flow || r.Func != "C5" || r.Sink != "p1/u0000.go:14:2" || r.Source != "run.go:9:8") {
			t.Errorf("row %+v", r)
		}
	}
	if len(p.Flows) != len(goShape(t, "chain", Options{N: 12, PerFile: 5, Types: "int"}).Flows) {
		t.Errorf("the rows are those of the unsplit shape")
	}
	d := goShape(t, "dispatch", Options{N: 12, PerFile: 5, Pkgs: 3, Types: "int"})
	if a := text(d, "api/api.go"); !strings.Contains(a, "type Op interface{ Apply(x int) int }") {
		t.Errorf("api/api.go:\n%s", a)
	}
	if u := text(d, "p1/u0000.go"); !strings.Contains(u, "var o api.Op = A4{c: 14}") {
		t.Errorf("p1/u0000.go:\n%s", u)
	}
	if m, c := p.Meta, p.Meta.Counts; m.Pkgs != 3 || c.Packages != 3 || c.ImportEdges != 2 {
		t.Errorf("chain meta: pkgs %d, %+v", m.Pkgs, c)
	}
	if m, c := d.Meta, d.Meta.Counts; m.Pkgs != 3 || c.Packages != 4 || c.ImportEdges != 3 {
		t.Errorf("dispatch meta: pkgs %d, %+v", m.Pkgs, c)
	}
	if m := goShape(t, "chain", Options{N: 12, PerFile: 5}).Meta; m.Pkgs != 0 || m.Counts.Packages != 0 || strings.Contains(string(MetaJSON(m)), "pkgs") {
		t.Errorf("an unsplit program has no pkgs: %s", MetaJSON(m))
	}
	// -per-file below N/P: p0 holds units 0 to 3 in two files; only the file with the last unit (unit 3, in u0001.go) imports p1.
	q := goShape(t, "chain", Options{N: 12, PerFile: 2, Pkgs: 3, Types: "int"})
	if u := text(q, "p0/u0000.go"); strings.Contains(u, "scalebench/p") {
		t.Errorf("p0/u0000.go imports a package:\n%s", u)
	}
	if u := text(q, "p0/u0001.go"); !strings.Contains(u, "\"scalebench/p1\"") {
		t.Errorf("p0/u0001.go:\n%s", u)
	}
	if _, err := Generate(Options{Lang: "go", Shape: "scc", N: 12, Pkgs: 2, Root: repoRoot(t)}); err == nil || !strings.Contains(err.Error(), "cycle") {
		t.Errorf("scc -pkgs: %v", err)
	}
	if _, err := Generate(Options{Lang: "go", Shape: "chain", N: 12, Pkgs: 13, Root: repoRoot(t)}); err == nil || !strings.Contains(err.Error(), "above -n") {
		t.Errorf("pkgs above n: %v", err)
	}
}
