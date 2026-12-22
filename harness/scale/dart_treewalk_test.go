package scale

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func dartTreeProgram(t *testing.T, o Options) Program {
	t.Helper()
	o.Lang, o.Shape, o.Root = "dart", "treewalk", repoRoot(t)
	p, err := GenerateChecked(o)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestDartTreewalkProgram: a live, a plain and a dead kind, the wiring, and every row points at its tokens.
func TestDartTreewalkProgram(t *testing.T) {
	p := dartTreeProgram(t, Options{N: 4, PerFile: 2, Types: "int"})
	files := map[string]string{}
	for _, s := range p.Sources {
		files[s.Name] = string(s.Text)
	}
	for name, want := range map[string][]string{
		"u0000.dart": {"    var r = x + source(0);\n    sink(0, r);\n    each((ch) => r = ch.walk(r));\n",
			"    var r = x + 11;\n    sink(1, r);\n", "    left = parts[3];\n    parent = parts[0];\n"},
		"u0001.dart": {"import 'u0000.dart';\n", "    spare = source(2);\n    var r = x + 13;\n    sink(3, own);\n"},
		"run.dart":   {"  final k3 = K3(13);\n", "  k0.link(parts);\n", "  parts[0].walk(0);\n"},
	} {
		for _, w := range want {
			if !strings.Contains(files[name], w) {
				t.Errorf("%s does not have %q:\n%s", name, w, files[name])
			}
		}
	}
	for _, f := range p.Flows {
		checkAt(t, files, f.Source, "source(")
		checkAt(t, files, f.Sink, "sink(")
	}
	if c := p.Meta.Counts; c.Functions != 13 || c.Types != 5 || c.Sources != 3 || c.Sinks != 4 {
		t.Errorf("counts %+v", c)
	}
}

// TestDartTreewalkBuilds generates sizes that are not committed, builds and runs them and checks their truth.
func TestDartTreewalkBuilds(t *testing.T) {
	if _, err := exec.LookPath("dart"); err != nil {
		t.Skip("dart not on PATH")
	}
	for _, n := range []int{50, 100, 300} {
		dir := filepath.Join(t.TempDir(), "p")
		if err := WriteDir(dir, dartTreeProgram(t, Options{N: n, PerFile: 25})); err != nil {
			t.Fatal(err)
		}
		if err := CheckDir(dir); err != nil {
			t.Fatalf("n=%d: %v", n, err)
		}
	}
}
