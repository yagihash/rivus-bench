package scale

import (
	"encoding/json"
	"go/format"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/testtool"
)

// TestWrapdepRows: the outside value reaches the first sink and not the second, whatever -n is.
func TestWrapdepRows(t *testing.T) {
	for _, n := range []int{3, 1000, MaxN} {
		var got []Reach
		var flow []bool
		for _, r := range shape(t, "wrapdep").Rows(n, "int") {
			got = append(got, Reach{Src: r.SrcID, Sink: r.SinkID})
			flow = append(flow, r.Flow)
		}
		if !slices.Equal(got, []Reach{{Src: 0, Sink: 0}, {Src: 0, Sink: 1}}) || !slices.Equal(flow, []bool{true, false}) {
			t.Errorf("n=%d: rows %v flow %v", n, got, flow)
		}
	}
}

// TestWrapdepForm: in each language, the dependency holds wrap0, which calls the callback, and wrapk, which hands a closure of its
// own to wrap(k-1) (across files too); the application, apart from it, gives wrapN the held value and a constant.
func TestWrapdepForm(t *testing.T) {
	const cache = "pub-cache/hosted/example.invalid/wraplib-1.0.0/"
	for lang, c := range map[string]struct {
		dep   Dependency
		files map[string][]string
	}{
		"go": {Dependency{Dir: "wraplib", Kind: "module"}, map[string][]string{
			"go.mod":           {"require wraplib v0.0.0", "replace wraplib => ./wraplib"},
			"wraplib/go.mod":   {"module wraplib"},
			"wraplib/l0000.go": {"func Wrap0(f func() int) int {\n\treturn f()\n}", "return SWrap0(func() string { return f() })"},
			"wraplib/l0001.go": {"func Wrap2(f func() int) int {\n\treturn Wrap1(func() int { return f() })\n}"},
			"u0000.go": {"held := source(0)\n\tsink(0, wraplib.Wrap3(func() int { return held }))\n\tsink(1, wraplib.Wrap3(func() int { return 1 }))",
				"sinkString(1, wraplib.SWrap3(func() string { return \"a\" }))"},
		}},
		"dart": {Dependency{App: "app", Dir: "pub-cache", Kind: "pub-cache"}, map[string][]string{
			"app/pubspec.yaml":           {"wraplib:\n    hosted: https://example.invalid\n    version: 1.0.0"},
			"app/pubspec.lock":           {"url: \"https://example.invalid\""},
			cache + "lib/wraplib.dart":   {"export 'src/l0000.dart';\nexport 'src/l0001.dart';"},
			cache + "lib/src/l0000.dart": {"int wrap0(int Function() f) => f();", "String s_wrap1(String Function() f) => s_wrap0(() => f());"},
			cache + "lib/src/l0001.dart": {"int wrap2(int Function() f) => wrap1(() => f());"},
			"app/u0000.dart": {"final held = source(0);\n  sink(0, wrap3(() => held));\n  sink(1, wrap3(() => 1));",
				"sinkString(1, s_wrap3(() => 'a'));"},
		}},
		"rust": {Dependency{Dir: "wraplib", Kind: "crate"}, map[string][]string{
			"Cargo.toml":           {"wraplib = { path = \"wraplib\" }"},
			"wraplib/src/lib.rs":   {"pub mod l0001;\npub use l0001::*;"},
			"wraplib/src/l0000.rs": {"pub fn wrap0(f: Box<dyn Fn() -> i64>) -> i64 {\n    f()\n}", "s_wrap0(Box::new(move || f()))"},
			"wraplib/src/l0001.rs": {"pub fn wrap2(f: Box<dyn Fn() -> i64>) -> i64 {\n    wrap1(Box::new(move || f()))\n}"},
			"u0000.rs": {"let held = source(0);\n    sink(0, wraplib::wrap3(Box::new(move || held)));\n    sink(1, wraplib::wrap3(Box::new(|| 1)));",
				"Box::new(move || held.clone())"},
		}},
	} {
		p, err := GenerateChecked(Options{Lang: lang, Shape: "wrapdep", N: 3, PerFile: 2, Root: repoRoot(t)})
		if err != nil {
			t.Fatal(err)
		}
		files := map[string]string{}
		for _, s := range p.Sources {
			files[s.Name] = string(s.Text)
			if strings.HasSuffix(s.Name, ".go") {
				if out, err := format.Source(s.Text); err != nil || string(out) != string(s.Text) {
					t.Errorf("%s is not gofmt text (%v):\n%s", s.Name, err, out)
				}
			}
		}
		for _, f := range p.Flows {
			checkAt(t, files, f.Source, "source")
			checkAt(t, files, f.Sink, "sink")
		}
		for file, want := range c.files {
			for _, w := range want {
				if !strings.Contains(files[file], w) {
					t.Errorf("%s: %s does not have %q:\n%s", lang, file, w, files[file])
				}
			}
		}
		if p.Meta.Dependency == nil || *p.Meta.Dependency != c.dep {
			t.Errorf("%s: dependency %+v, want %+v", lang, p.Meta.Dependency, c.dep)
		}
		if got := p.Meta.Counts.LibFuncs; got != 8 {
			t.Errorf("%s: library_functions %d", lang, got)
		}
	}
}

// wrapdepTaken checks that at two sizes the rows of the table are what running the program gives (CheckPasses): one level a file
// and several. The check must not write into the program's directory (Dart resolves the dependency on a copy).
func wrapdepTaken(t *testing.T, lang string) {
	t.Helper()
	for _, o := range []Options{{N: 4, PerFile: 1}, {N: 40, PerFile: 7}} {
		o.Lang, o.Shape, o.Root = lang, "wrapdep", repoRoot(t)
		p, err := Generate(o)
		if err != nil {
			t.Fatal(err)
		}
		dir := t.TempDir()
		if err := WriteDir(dir, p); err != nil {
			t.Fatal(err)
		}
		if err := checkUnwritten(t, dir); err != nil {
			t.Errorf("-n %d: %v", o.N, err)
		}
	}
}

func TestWrapdepTableIsTaken(t *testing.T) {
	t.Run("go", func(t *testing.T) {
		needGo(t)
		wrapdepTaken(t, "go")
	})
	t.Run("rust", func(t *testing.T) {
		rustEnvOK(t)
		wrapdepTaken(t, "rust")
	})
}

// TestWrapdepDartTableIsTaken is named for the Dart job of CI (-run Dart). It resolves the hosted dependency offline, from the
// program's own pub cache.
func TestWrapdepDartTableIsTaken(t *testing.T) {
	testtool.Need(t, "dart")
	wrapdepTaken(t, "dart")
}

// TestWrapdepCheckDependency: check-scale refuses a wrapdep program whose meta.json names another dependency than the language's, or
// none, and says both. It fails before anything is built, so it needs no toolchain.
func TestWrapdepCheckDependency(t *testing.T) {
	const table = `the shape table says {"dir":"wraplib","kind":"module"} for go`
	for name, c := range map[string]struct {
		dep  *Dependency
		want string
	}{
		"wrong value": {&Dependency{Dir: "wraplib", Kind: "crate"}, `dependency is {"dir":"wraplib","kind":"crate"}, ` + table},
		"none":        {nil, "dependency is null, " + table},
	} {
		dir := t.TempDir()
		meta, err := json.Marshal(Meta{Schema: Schema, Shape: "wrapdep", Lang: "go", N: 3, Dependency: c.dep})
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, MetaFile), meta, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := CheckDir(dir); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %v, want %q", name, err, c.want)
		}
	}
}
