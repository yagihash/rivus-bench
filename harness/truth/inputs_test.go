package truth

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/yagihash/rivus-bench/harness/table"
)

const modPath = "github.com/yagihash/rivus-bench/"

// goFiles lists the non-test .go files of a package directory (relative to the repository), as repository paths.
func goFiles(t *testing.T, dir string) []string {
	t.Helper()
	ents, err := os.ReadDir(filepath.Join("..", "..", dir))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range ents {
		if n := e.Name(); strings.HasSuffix(n, ".go") && !strings.HasSuffix(n, "_test.go") {
			out = append(out, dir+"/"+n)
		}
	}
	return out
}

// TestRustTakeGoFilesAreListed: every Go file of every package that the take imports (harness/truth and, transitively, the packages
// of this module that it imports) is in rustTakeGo or in rustTakeGoNotUsed, and every listed file exists.
func TestRustTakeGoFilesAreListed(t *testing.T) {
	seen := map[string]bool{}
	var walk func(dir string)
	walk = func(dir string) {
		if seen[dir] {
			return
		}
		seen[dir] = true
		for _, f := range goFiles(t, dir) {
			af, err := parser.ParseFile(token.NewFileSet(), filepath.Join("..", "..", f), nil, parser.ImportsOnly)
			if err != nil {
				t.Fatal(err)
			}
			for _, im := range af.Imports {
				p, _ := strconv.Unquote(im.Path.Value)
				if rest, ok := strings.CutPrefix(p, modPath); ok {
					walk(rest)
				}
			}
		}
	}
	walk("harness/truth")
	listed := slices.Concat(rustTakeGo, rustTakeGoNotUsed)
	for dir := range seen {
		for _, f := range goFiles(t, dir) {
			if !slices.Contains(listed, f) {
				t.Errorf("%s is in a package that the take imports (%s) and is on neither rustTakeGo nor rustTakeGoNotUsed (harness/truth/inputs.go)", f, dir)
			}
		}
	}
	for _, f := range listed {
		if _, err := os.Stat(filepath.Join("..", "..", f)); err != nil {
			t.Errorf("listed file %s: %v", f, err)
		}
		if !seen[filepath.ToSlash(filepath.Dir(f))] {
			t.Errorf("listed file %s is in a package that the take does not import", f)
		}
	}
	if slices.ContainsFunc(rustTakeGo, func(f string) bool { return slices.Contains(rustTakeGoNotUsed, f) }) {
		t.Error("a file is on both lists")
	}
}

// TestRustInputs: the hash of a fixture changes with the fixture's files, its row, its meaning table and its flags, and not with another fixture.
func TestRustInputs(t *testing.T) {
	needCargo(t)
	root := t.TempDir()
	put := func(name, content string) {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range slices.Concat(rustTakeGo, []string{"harness/rt/rust/Cargo.toml", "harness/rt/rust/src/rt.rs"}) {
		put(f, "x")
	}
	put("fixtures/rust/a/fixture.rs", "fn a() {}")
	put("fixtures/rust/a/main.rs", "m")
	put("fixtures/rust/b/fixture.rs", "fn b() {}")
	hash := func(id string, row table.Row, m *table.Meaning) string {
		t.Helper()
		f, err := RustInputs(root)
		if err != nil {
			t.Fatal(err)
		}
		h, err := f(id, row, m)
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
	row := table.Row{Kind: "K", Variant: "v"}
	base := hash("a", row, nil)
	if base != hash("a", row, nil) {
		t.Error("the hash is not stable")
	}
	same := func(why, h string) {
		t.Helper()
		if h != base {
			t.Errorf("%s changed the hash", why)
		}
	}
	differs := func(why, h string) {
		t.Helper()
		if h == base {
			t.Errorf("%s did not change the hash", why)
		}
	}
	put("fixtures/rust/b/fixture.rs", "fn b2() {}")
	same("another fixture", hash("a", row, nil))
	differs("the id", hash("b", row, nil))
	differs("the row", hash("a", table.Row{Kind: "K", Variant: "w"}, nil))
	differs("a meaning table", hash("a", row, &table.Meaning{Row: "K#v"}))
	put("fixtures/rust/a/main.rs", "m2")
	differs("a fixture file", hash("a", row, nil))
	put("fixtures/rust/a/main.rs", "m")
	same("a restored file", hash("a", row, nil))
	f, err := RustInputs(root)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 8 { // the take calls it from many goroutines
		wg.Add(1)
		go func() {
			defer wg.Done()
			if h, err := f("a", row, nil); err != nil || h != base {
				t.Errorf("parallel call: %v %v", h, err)
			}
		}()
	}
	wg.Wait()
	put("harness/rt/rust/src/rt.rs", "y")
	differs("rt.rs", hash("a", row, nil))
	put("harness/rt/rust/src/rt.rs", "x")
	put("harness/truth/rust.go", "y")
	differs("a harness file", hash("a", row, nil))
	put("harness/truth/rust.go", "x")
	put("harness/truth/golang.go", "y") // not on the list
	same("a Go-only file", hash("a", row, nil))
	t.Setenv("CARGO_PROFILE_DEV_OVERFLOW_CHECKS", "false")
	differs("the overflow-checks flag", hash("a", row, nil))
}

// TestTakeRustSkipUnchanged: the first take records the hashes; the next one with Skip takes nothing; changing one fixture's file takes
// that fixture only; a missing truth file takes its fixture; Only keeps the recorded hash of the fixtures it did not take.
func TestTakeRustSkipUnchanged(t *testing.T) {
	root := rustTakeRoot(t, `use crate::rt::{p, t};

pub fn fixture() {
    {{probe "fixture"}}
    t(1);
}
`)
	for _, f := range rustTakeGo {
		p := filepath.Join(root, f)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	take := func(opt TakeOptions) *TakeStats {
		t.Helper()
		opt.Index, opt.Stats = true, &TakeStats{}
		files, err := TakeWith(root, RustLang, opt)
		if err != nil {
			t.Fatal(err)
		}
		if err := WriteLang(root, "rust", files); err != nil {
			t.Fatal(err)
		}
		return opt.Stats
	}
	if s := take(TakeOptions{}); s.Taken != 2 {
		t.Fatalf("first take: %+v", s)
	}
	idx, err := ReadInputs(root, "rust")
	if err != nil || len(idx) != 2 || idx["k--one"] == "" || idx["k--one"] == idx["k--two"] {
		t.Fatalf("index %v %v", idx, err)
	}
	if s := take(TakeOptions{Skip: true}); s.Taken != 0 || s.Left != 2 {
		t.Errorf("unchanged tree: %+v", s)
	}
	fx := filepath.Join(root, "fixtures", "rust", "k--two", "fixture.rs")
	b, _ := os.ReadFile(fx)
	if err := os.WriteFile(fx, append(b, "// edit\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	if s := take(TakeOptions{Skip: true}); s.Taken != 1 {
		t.Errorf("one fixture changed: %+v", s)
	}
	after, _ := ReadInputs(root, "rust")
	if after["k--one"] != idx["k--one"] || after["k--two"] == idx["k--two"] {
		t.Errorf("index after the edit: %v, before %v", after, idx)
	}
	if err := os.Remove(filepath.Join(root, "truth", "rust", "k--one.calls.jsonl")); err != nil {
		t.Fatal(err)
	}
	if s := take(TakeOptions{Skip: true}); s.Taken != 1 {
		t.Errorf("a missing truth file: %+v", s)
	}
	if err := os.WriteFile(fx, b, 0o644); err != nil { // k--two changed back: its hash differs from the recorded one
		t.Fatal(err)
	}
	if s := take(TakeOptions{Only: []string{"k--one"}}); s.Taken != 1 {
		t.Errorf("only: %+v", s)
	}
	if again, _ := ReadInputs(root, "rust"); again["k--two"] != after["k--two"] {
		t.Errorf("Only changed the recorded hash of a fixture it did not take: %v", again)
	}
}

// TestVerifyInputs: the index of a take agrees with the tree; a changed fixture, a missing entry and a stale entry are each reported.
func TestVerifyInputs(t *testing.T) {
	root := rustTakeRoot(t, `use crate::rt::{p, t};

pub fn fixture() {
    {{probe "fixture"}}
    t(1);
}
`)
	for _, f := range rustTakeGo {
		p := filepath.Join(root, f)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	files, err := TakeWith(root, RustLang, TakeOptions{Index: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := WriteLang(root, "rust", files); err != nil {
		t.Fatal(err)
	}
	if msgs, err := VerifyInputs(root, RustLang); err != nil || len(msgs) != 0 {
		t.Fatalf("a fresh take: %v %v", msgs, err)
	}
	fx := filepath.Join(root, "fixtures", "rust", "k--one", "fixture.rs")
	b, _ := os.ReadFile(fx)
	if err := os.WriteFile(fx, append(b, "// edit\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	idx, _ := ReadInputs(root, "rust")
	delete(idx, "k--two")
	idx["gone"] = "00"
	js, _ := inputsJSON(idx)
	if err := os.WriteFile(filepath.Join(root, "truth", "rust", InputsFile), js, 0o644); err != nil {
		t.Fatal(err)
	}
	msgs, err := VerifyInputs(root, RustLang)
	if err != nil || len(msgs) != 3 {
		t.Fatalf("msgs %q %v", msgs, err)
	}
	for i, w := range []string{"gone: entry", "k--one: its inputs changed", "k--two: no entry"} {
		if !strings.HasPrefix(msgs[i], w) {
			t.Errorf("msg %d = %q, want prefix %q", i, msgs[i], w)
		}
	}
}
