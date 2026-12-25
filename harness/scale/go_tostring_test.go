package scale

import (
	"go/format"
	"path/filepath"
	"strings"
	"testing"
)

func tostringProgram(t *testing.T, o Options) Program {
	t.Helper()
	o.Lang, o.Shape, o.Root = "go", "tostring", repoRoot(t)
	p, err := GenerateChecked(o)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestGoTostringProgram: the classes, a place, a bucket, a bucket in part functions and the driver; the text is gofmt text and every
// row points at its tokens.
func TestGoTostringProgram(t *testing.T) {
	p := tostringProgram(t, Options{N: 7, PerFile: 7, Knobs: KnobSet{"places": 750}})
	files := map[string]string{}
	for _, s := range p.Sources {
		files[s.Name] = string(s.Text)
		if strings.HasSuffix(s.Name, ".go") {
			if out, err := format.Source(s.Text); err != nil || string(out) != string(s.Text) {
				t.Errorf("%s is not gofmt text (%v):\n%s", s.Name, err, out)
			}
		}
	}
	for name, parts := range map[string][]string{
		"u0000.go": {"func (c *C0) Num() int {\n\treturn c.v\n}", "func (c *C1) Num() int {\n\treturn 1\n}",
			"func (c *s_C1) String() string {\n\treturn \"a\"\n}",
			"func bucket0(pool []Numer) {\n\tv := 0\n\tv += bucket0_part0(pool)\n\tv += bucket0_part1(pool)\n\tsink(0, v)\n}",
			"func bucket0_part1(pool []Numer) int {\n\tv := 0\n\tv += site700(pool, 0)\n"},
		"sites0000.go": {"func site3(pool []Numer, b int) int {\n\ts := 0\n\tfor j := range 2 {\n\t\ts += pool[(b+j)%7].Num()\n\t}\n\treturn s\n}",
			"func s_site3(pool []fmt.Stringer, b int) string {\n"},
		"drive.go": {"type Numer interface{ Num() int }", "\to5 := &C5{v: source(5)}\n\to5.v = 1\n\tpool[5] = o5\n",
			"\tsink(7, pool[1].Num())\n", "func drive() {\n\tpool := make([]Numer, 7)\n\tbuild0(pool)\n\trun0(pool)\n\tquiet0(pool)\n}"},
	} {
		for _, w := range parts {
			if !strings.Contains(files[name], w) {
				t.Errorf("%s does not have %q:\n%.3000s", name, w, files[name])
			}
		}
	}
	for _, f := range p.Flows {
		source, sink := "source(", "sink("
		if f.Type == "string" {
			source, sink = "sourceString(", "sinkString("
		}
		checkAt(t, files, f.Source, source)
		checkAt(t, files, f.Sink, sink)
	}
	// per lane: 7 methods, 750 places, 7 buckets; two part functions for buckets 0 and 1 (108 places) and for the others (107); build,
	// run, quiet and the driver
	if c := p.Meta.Counts; c.Functions != 2*(764+14+4) || c.Types != 15 || c.Sources != 14 || c.Sinks != 16 {
		t.Errorf("counts %+v", c)
	}
}

// TestGoTostringBuilds builds and runs programs that are not committed and checks their truth: three classes per place with fewer
// and more places than classes, buckets in part functions, and more classes and quiet classes than one part holds.
func TestGoTostringBuilds(t *testing.T) {
	needGo(t)
	for _, o := range []Options{
		{N: 12, PerFile: 5, Knobs: KnobSet{"mixed": 3, "places": 5}},
		{N: 12, PerFile: 5, Knobs: KnobSet{"mixed": 3, "places": 50}},
		{N: 3, Types: "string", Knobs: KnobSet{"mixed": 3, "places": 500}},
		{N: 607, Types: "int", Knobs: KnobSet{"mixed": 1}},
	} {
		dir := filepath.Join(t.TempDir(), "p")
		if err := WriteDir(dir, tostringProgram(t, o)); err != nil {
			t.Fatal(err)
		}
		if err := CheckDir(dir); err != nil {
			t.Fatalf("N=%d %v: %v", o.N, o.Knobs, err)
		}
	}
}
