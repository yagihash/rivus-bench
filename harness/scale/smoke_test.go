package scale

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// missingRenderers lists where the registry differs from the shapes' languages: a shape has a renderer in exactly the languages it
// has (Shape.Langs).
func missingRenderers(shapes []Shape) (diff []string) {
	for _, s := range shapes {
		for _, l := range Langs {
			if got := renderers[key{l, s.Name}] != nil; got != s.Has(l) {
				diff = append(diff, fmt.Sprintf("%s:%s renderer %v, the shape has the language %v", l, s.Name, got, s.Has(l)))
			}
		}
	}
	return diff
}

// smokeProblem checks the lists that scale_smoke in scripts/ci/lib.sh copies by hand from the shape table: the shapes it builds,
// and the <lang>:<shape> pairs it skips because the shape does not have the language.
func smokeProblem(libsh []byte, shapes []Shape) error {
	// The first `for shape in` of the function is the full list; the later one is the -pkgs builds.
	m := regexp.MustCompile(`(?s)\nscale_smoke\(\) \{.*?\n  local skip="([^"\n]*)".*?\n  for shape in ([^;\n]*); do\n` +
		`    case " \$skip " in \*" \$lang:\$shape "\*\) continue ;; esac\n`).FindSubmatch(libsh)
	if m == nil {
		return fmt.Errorf("no `local skip=`, `for shape in ...; do` and the skipping `case` in scale_smoke of scripts/ci/lib.sh")
	}
	var want, wantSkip []string
	for _, s := range shapes {
		want = append(want, s.Name)
		for _, l := range Langs {
			if !s.Has(l) {
				wantSkip = append(wantSkip, l+":"+s.Name)
			}
		}
	}
	for _, c := range []struct {
		what      string
		got, want []string
	}{{"builds", strings.Fields(string(m[2])), want}, {"skips", strings.Fields(string(m[1])), wantSkip}} {
		slices.Sort(c.got)
		slices.Sort(c.want)
		if !slices.Equal(c.got, c.want) {
			return fmt.Errorf("scale_smoke of scripts/ci/lib.sh %s %v, the shape table says %v", c.what, c.got, c.want)
		}
	}
	return nil
}

func TestShapeRenderers(t *testing.T) {
	for _, d := range missingRenderers(ShapeTables) {
		t.Error(d)
	}
}

func TestScaleSmokeShapes(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(repoRoot(t), "scripts", "ci", "lib.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if err := smokeProblem(b, ShapeTables); err != nil {
		t.Error(err)
	}
}

// TestShapeWithTwoLanguages: a shape that does not have a language is refused there by name, needs no renderer there, and is skipped
// there by scale_smoke. The test makes a shape of its own, so it does not depend on which shapes of the table are such.
func TestShapeWithTwoLanguages(t *testing.T) {
	two := Shape{Name: "two", Langs: []string{"go", "dart"}}
	savedT, savedS := ShapeTables, Shapes
	t.Cleanup(func() { ShapeTables, Shapes = savedT, savedS })
	ShapeTables, Shapes = append(slices.Clip(ShapeTables), two), append(slices.Clip(Shapes), two.Name)
	fake(t, false)
	for _, l := range two.Langs {
		RegisterLang(l, func(string, Meta) error { return nil })
		RegisterShape(l, two.Name, func(Options) (Program, error) { return Program{}, nil })
		if _, err := Generate(Options{Lang: l, Shape: two.Name, N: 3, Root: repoRoot(t)}); err != nil {
			t.Errorf("%s: %v", l, err)
		}
	}
	RegisterLang("rust", func(string, Meta) error { return nil })
	if _, err := Generate(Options{Lang: "rust", Shape: two.Name, N: 3, Root: repoRoot(t)}); err == nil || err.Error() != "shape two is Go and Dart only" {
		t.Errorf("rust: %v", err)
	}
	if d := missingRenderers([]Shape{two}); d != nil {
		t.Errorf("renderers of go and dart are enough: %v", d)
	}
	RegisterShape("rust", two.Name, func(Options) (Program, error) { return Program{}, nil })
	if d := missingRenderers([]Shape{two}); len(d) != 1 {
		t.Errorf("a renderer in a language the shape does not have: %v", d)
	}

	lib := func(skip string) []byte {
		return []byte("\nscale_smoke() {\n  local skip=\"" + skip + "\"\n  for shape in two; do\n" +
			"    case \" $skip \" in *\" $lang:$shape \"*) continue ;; esac\n  done\n}\n")
	}
	if err := smokeProblem(lib("rust:two"), []Shape{two}); err != nil {
		t.Error(err)
	}
	for _, skip := range []string{"", "rust:two go:two"} {
		if err := smokeProblem(lib(skip), []Shape{two}); err == nil || !strings.Contains(err.Error(), "skips") {
			t.Errorf("skip %q: %v", skip, err)
		}
	}
}

// TestDependencyFollowsOptions: an entry of dependencies reads the options of the program, and a check gets the same from meta.json.
func TestDependencyFollowsOptions(t *testing.T) {
	k := key{"go", "sized"}
	dependencies[k] = func(o Options) Dependency { return Dependency{Dir: fmt.Sprint("lib", o.N), Kind: "module"} }
	t.Cleanup(func() { delete(dependencies, k) })
	for _, o := range []Options{{Lang: "go", Shape: "sized", N: 3}, (Meta{Lang: "go", Shape: "sized", N: 12}).dependencyOptions()} {
		if d := dependencyOf(o); d == nil || d.Dir != fmt.Sprint("lib", o.N) {
			t.Errorf("n=%d: %+v", o.N, d)
		}
	}
}

// TestCommittedDependencies: every committed program gets the same dependency from its options, as its renderer does, and from its
// meta.json, as a check does, and every entry of dependencies has such a program.
func TestCommittedDependencies(t *testing.T) {
	root := repoRoot(t)
	seen := map[key]bool{}
	for _, tg := range Committed(root) {
		m, err := ReadMeta(filepath.Join(root, tg.Dir))
		if err != nil {
			t.Fatal(err)
		}
		made, read := dependencyOf(tg.Opts.withDefaults()), dependencyOf(m.dependencyOptions())
		if !reflect.DeepEqual(made, read) {
			t.Errorf("%s: dependency %+v from the options, %+v from %s", tg.Dir, made, read, MetaFile)
		}
		if made != nil {
			seen[key{tg.Opts.Lang, tg.Opts.Shape}] = true
		}
	}
	for k := range dependencies {
		if !seen[k] {
			t.Errorf("no committed program of %s:%s has a dependency", k.lang, k.shape)
		}
	}
}
