package truthdiff

import (
	"fmt"
	"os/exec"
	"testing"
)

func cfgLine(scope, fn, runs string) string {
	return fmt.Sprintf(`{"fixture":"f","func":%q,"runs":%s,"scope":%q}`+"\n", fn, runs, scope)
}

func cfgDiff(t *testing.T, o, n string) []Change {
	t.Helper()
	cs, err := Diff(tree(t, map[string]string{"truth/go/f.cfg.jsonl": o}),
		tree(t, map[string]string{"truth/go/f.cfg.jsonl": n}), []string{"cfg"})
	if err != nil {
		t.Fatal(err)
	}
	return cs
}

const r1 = `[{"d":[[false]],"end":"return","marks":[1,2]}]`

func TestCfgMoved(t *testing.T) {
	cs := cfgDiff(t, cfgLine("func", "fixture.go:5:6 a", r1), cfgLine("func", "fixture.go:9:6 a", r1))
	if len(cs) != 1 || cs[0].Class != Moved {
		t.Fatalf("got %+v", cs)
	}
}

func TestCfgFuncLitAmbiguous(t *testing.T) {
	cs := cfgDiff(t, cfgLine("func", "fixture.go:10:3 func-lit", r1),
		cfgLine("func", "fixture.go:7:3 func-lit", r1)+cfgLine("func", "fixture.go:14:3 func-lit", r1))
	var add, rem int
	for _, c := range cs {
		if !c.Ambiguous {
			t.Errorf("not ambiguous: %+v", c)
		}
		switch c.Class {
		case Added:
			add++
		case Removed:
			rem++
		}
	}
	if add != 2 || rem != 1 {
		t.Fatalf("got %+v", cs)
	}
}

func TestCfgRunsChanged(t *testing.T) {
	r2 := `[{"d":[[false]],"end":"return","marks":[1,2]},{"d":[[true]],"end":"return","marks":[1,3]}]`
	cs := cfgDiff(t, cfgLine("func", "fixture.go:5:6 a", r1), cfgLine("func", "fixture.go:5:6 a", r2))
	if len(cs) != 1 || cs[0].Class != Verdict ||
		len(cs[0].New["runs"].([]string)) != 1 || len(cs[0].Old["runs"].([]string)) != 0 {
		t.Fatalf("got %+v", cs)
	}
}

func TestCfgDIgnored(t *testing.T) {
	d := `[{"d":[[true]],"end":"return","marks":[1,2]}]`
	if cs := cfgDiff(t, cfgLine("func", "fixture.go:5:6 a", r1), cfgLine("func", "fixture.go:5:6 a", d)); len(cs) != 0 {
		t.Fatalf("got %+v", cs)
	}
}

func TestCfgReal(t *testing.T) {
	for _, tag := range []string{"v0.2.0", "v0.3.0"} {
		if err := exec.Command("git", "rev-parse", "--verify", "-q", tag+"^{tree}").Run(); err != nil {
			t.Skipf("no tag %s", tag)
		}
	}
	cs, err := Diff(GitTree{Ref: "v0.2.0", Dir: "../.."}, GitTree{Ref: "v0.3.0", Dir: "../.."}, []string{"cfg"})
	if err != nil {
		t.Fatal(err)
	}
	n := map[string]int{}
	for _, c := range cs {
		n[c.Class]++
	}
	if n[Added] != 29 || n[Removed] != 2 {
		t.Fatalf("got %v", n)
	}
}
