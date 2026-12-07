package truthdiff

import (
	"os/exec"
	"strings"
	"testing"
)

// The reasons of the real tags (DESIGN.md section 10, "G12 check"). A checkout without the
// tags (a shallow one) skips the test.
func TestRealTagsReasons(t *testing.T) {
	root := "../.."
	if out, _ := exec.Command("git", "-C", root, "rev-parse", "--is-shallow-repository").Output(); strings.TrimSpace(string(out)) != "false" {
		t.Skip("shallow checkout: the merge commits of the tags have no parents")
	}
	for _, ref := range []string{"v0.2.0", "v0.3.0", "v0.3.1", "v0.4.0"} {
		if err := exec.Command("git", "-C", root, "rev-parse", "--verify", "--quiet", ref+"^{commit}").Run(); err != nil {
			t.Skipf("no tag %s", ref)
		}
	}
	over, err := LoadReasons(root + "/release/reasons.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range [][2]string{{"v0.2.0", "v0.3.0"}, {"v0.3.1", "v0.4.0"}} {
		o, n := TreeOf(p[0], root), TreeOf(p[1], root)
		cs, _, err := DiffW(o, n, nil)
		if err != nil {
			t.Fatal(err)
		}
		ctx := Context{Old: o, New: n, OldRef: p[0], NewRef: p[1], Toolchains: FingerprintReader{}, Git: ExecGitLog{Dir: root}, Overrides: over}
		if err := Classify(cs, ctx); err != nil {
			t.Fatal(err)
		}
		for _, c := range cs {
			if c.Reason == Unknown {
				t.Errorf("%s..%s: unknown: %s %s", p[0], p[1], c.Kind, c.Key)
			}
			if p[0] == "v0.2.0" && c.Kind == "flow" && c.Key == "dart/adjacentstrings/joined" && c.Reason != TemplateFix {
				t.Errorf("adjacentstrings|joined reads %s", c.Reason)
			}
		}
	}
}

func TestPathsOfRowsWithoutATruthFile(t *testing.T) {
	cov := Change{Kind: "coverage", Lang: "dart", Fixture: "typeliteral--x", Key: "dart-typeliteral--x"}
	got := cov.paths()
	want := []string{"truth/dart/typeliteral--x.*", "fixtures/dart/typeliteral--x", ":(icase)templates/dart/rows/typeliteral.json",
		":(icase)templates/dart/meaning/typeliteral.json", ":(icase)templates/dart/typeliteral.tmpl", ":(exclude)truth/dart/typeliteral--x.inputs"}
	if len(got) != len(want) {
		t.Fatalf("%q", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("%d: %q, want %q", i, got[i], want[i])
		}
	}
	b := Change{Kind: "bodiless", Lang: "dart", Fixture: "f"}.paths()
	if len(b) != 1 || b[0] != "truth/dart/_bodiless_ctors.json" {
		t.Errorf("%q", b)
	}
}
