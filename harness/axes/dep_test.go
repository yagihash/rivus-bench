package axes

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// In every pair of variants x and x-own of the dep axis, the flow and control lines differ in nothing but the names by which the code
// of the dependency and its copy in the fixture are reached.
func TestDepOwnLinesAreTheTwins(t *testing.T) {
	tables, err := Load(TablesDir(filepath.Join("..", ".."), "go"))
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]Variant{}
	for _, v := range tables["dep"].Variants {
		byName[v.Name] = v
	}
	own := strings.NewReplacer("flight.Group", "Group{N}", "lane.Run{N}", "Run{N}")
	rename := func(lines []string) []string {
		out := make([]string, len(lines))
		for i, l := range lines {
			out[i] = own.Replace(l)
		}
		return out
	}
	pairs := 0
	for _, name := range depVariants() {
		if strings.HasSuffix(name, "-own") {
			continue
		}
		pairs++
		dep, ok1 := byName[name]
		copied, ok2 := byName[name+"-own"]
		if !ok1 || !ok2 {
			t.Errorf("%s or %s-own is missing", name, name)
			continue
		}
		if !slices.Equal(rename(dep.Flow), copied.Flow) || !slices.Equal(rename(dep.Ctrl), copied.Ctrl) {
			t.Errorf("%s and %s-own differ in more than the names", name, name)
		}
	}
	if pairs == 0 {
		t.Error("no pair was compared")
	}
}
