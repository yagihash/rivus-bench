package scale

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func rustTreeProgram(t *testing.T, o Options) Program {
	t.Helper()
	o.Lang, o.Shape, o.Root = "rust", "treewalk", repoRoot(t)
	p, err := GenerateChecked(o)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// TestRustTreewalkProgram: a live, a plain and a dead kind, the Rc and Weak references, and every row points at its tokens.
func TestRustTreewalkProgram(t *testing.T) {
	p := rustTreeProgram(t, Options{N: 4, PerFile: 2, Types: "int"})
	files := map[string]string{}
	for _, s := range p.Sources {
		files[s.Name] = string(s.Text)
	}
	for name, want := range map[string][]string{
		"u0000.rs": {"        let mut r = x + source(0);\n        sink(0, r);\n        self.each(&mut |ch| r = ch.walk(r));\n",
			"        let mut r = x + 11;\n        sink(1, r);\n",
			"        *self.left.borrow_mut() = Some(parts[3].clone());\n        *self.parent.borrow_mut() = Some(Rc::downgrade(&parts[0]));\n"},
		"u0001.rs": {"use crate::u0000::{Part};\n", "        self.spare.replace(source(2));\n        let mut r = x + 13;\n        sink(3, self.own);\n"},
		"run.rs": {"    let k3 = std::rc::Rc::new(crate::u0001::K3 { own: 13, ..Default::default() });\n", "    k0.link(&parts);\n",
			"    parts[0].walk(0);\n"},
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

// TestRustTreewalkBuilds generates sizes that are not committed, builds and runs them and checks their truth.
func TestRustTreewalkBuilds(t *testing.T) {
	if _, err := exec.LookPath("rustc"); err != nil {
		t.Skip("rustc not on PATH")
	}
	for _, n := range []int{50, 100, 300} {
		dir := filepath.Join(t.TempDir(), "p")
		if err := WriteDir(dir, rustTreeProgram(t, Options{N: n, PerFile: 25})); err != nil {
			t.Fatal(err)
		}
		if err := CheckDir(dir); err != nil {
			t.Fatalf("n=%d: %v", n, err)
		}
	}
}
