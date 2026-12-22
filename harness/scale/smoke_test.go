package scale

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// TestScaleSmokeShapes: the shape list of scale_smoke in scripts/ci/lib.sh is a copy by hand of the shapes that have a renderer in
// all three languages.
func TestScaleSmokeShapes(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(repoRoot(t), "scripts", "ci", "lib.sh"))
	if err != nil {
		t.Fatal(err)
	}
	// The first `for shape in` of the function is the full list; the later one is the -pkgs builds.
	m := regexp.MustCompile(`(?s)\nscale_smoke\(\) \{\n.*?\n  for shape in ([^;\n]*); do\n`).FindSubmatch(b)
	if m == nil {
		t.Fatal("no `for shape in ...; do` in scale_smoke of scripts/ci/lib.sh")
	}
	got := strings.Fields(string(m[1]))
	var want []string
	for _, s := range Shapes {
		if !slices.ContainsFunc([]string{"go", "dart", "rust"}, func(l string) bool { return renderers[key{l, s}] == nil }) {
			want = append(want, s)
		}
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("scale_smoke of scripts/ci/lib.sh builds %v, the shapes with a renderer in all three languages are %v", got, want)
	}
}
