package scale

import (
	"go/format"
	"path/filepath"
	"strings"
	"testing"
)

func ctxProgram(t *testing.T, o Options) Program {
	t.Helper()
	o.Lang, o.Shape, o.Root = "go", "ctxscc", repoRoot(t)
	p, err := GenerateChecked(o)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestGoCtxsccProgram: a direct and a closure ring call, the extra calls of -calls, the driver, the text is gofmt text and every row
// points at its tokens.
func TestGoCtxsccProgram(t *testing.T) {
	p := ctxProgram(t, Options{N: 4, PerFile: 2, Knobs: KnobSet{"calls": 3}})
	files := map[string]string{}
	for _, s := range p.Sources {
		files[s.Name] = string(s.Text)
		if strings.HasSuffix(s.Name, ".go") {
			if out, err := format.Source(s.Text); err != nil || string(out) != string(s.Text) {
				t.Errorf("%s is not gofmt text (%v):\n%s", s.Name, err, out)
			}
		}
	}
	for name, want := range map[string][]string{
		"u0000.go": {"\tif n > 0 {\n\t\tf1(c, n-1)\n\t\tf1(c, n-4)\n\t\tf2(c, n-4)\n\t\tf3(c, n-4)\n\t}\n",
			"\t\teach(1, func(int) { f2(c, n-1) })\n\t\tf0(c, n-4)\n\t\tf0(c, n-4)\n\t}\n"},
		"ctx.go": {"\tc.w[source(8)] = true\n\tc.w = map[int]bool{1: true}\n\tfor r := 0; r < 8; r++ {\n\t\tf0(c, 4)\n\t}\n",
			"\tsink(9, sum(c.spare))\n", `c.w = map[string]bool{"a": true}`, "sinkString(8, s_join(c.w))"},
		"run.go": {"func run_string() {\n\ts_drive()\n}"},
	} {
		for _, w := range want {
			if !strings.Contains(files[name], w) {
				t.Errorf("%s does not have %q:\n%s", name, w, files[name])
			}
		}
	}
	for _, f := range p.Flows {
		checkAt(t, files, f.Source, "source")
		checkAt(t, files, f.Sink, "sink")
	}
	if c := p.Meta.Counts; c.Functions != 16 || c.Types != 2 || c.Sources != 18 || c.Sinks != 20 || c.Rows != 88 {
		t.Errorf("counts %+v", c)
	}
}

// TestGoCtxsccBuilds builds and runs programs that are not committed and checks their truth: every ring edge through a closure, and
// the largest -calls.
func TestGoCtxsccBuilds(t *testing.T) {
	needGo(t)
	for _, o := range []Options{
		{N: 12, PerFile: 5, Knobs: KnobSet{"closures": 12}},
		{N: 12, PerFile: 5, Knobs: KnobSet{"calls": 8}},
	} {
		dir := filepath.Join(t.TempDir(), "p")
		if err := WriteDir(dir, ctxProgram(t, o)); err != nil {
			t.Fatal(err)
		}
		if err := CheckDir(dir); err != nil {
			t.Fatalf("%v: %v", o.Knobs, err)
		}
	}
}
