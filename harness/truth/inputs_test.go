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
	listed := slices.Concat(rustTakeGo, rustTakeGoNotUsed, rustGroupCalls, rustGroupFlow, rustTakeGoByName)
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
	if slices.ContainsFunc(slices.Concat(rustTakeGo, rustGroupCalls, rustGroupFlow, rustTakeGoByName), func(f string) bool { return slices.Contains(rustTakeGoNotUsed, f) }) {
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
	for _, f := range slices.Concat(rustTakeGo, rustGroupCalls, rustGroupFlow, rustTakeGoByName, []string{"harness/rt/rust/Cargo.toml", "harness/rt/rust/src/rt.rs"}) {
		put(f, "x")
	}
	put("fixtures/rust/a/fixture.rs", "fn a() {}")
	put("fixtures/rust/a/main.rs", "m")
	put("fixtures/rust/b/fixture.rs", "fn b() {}")
	sharedHash := func() string {
		t.Helper()
		sh, _, err := RustInputs(root)
		if err != nil {
			t.Fatal(err)
		}
		return sh
	}
	hash := func(id string, row table.Row, m *table.Meaning) string {
		t.Helper()
		_, f, err := RustInputs(root)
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
	_, f, err := RustInputs(root)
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
	// The shared inputs move the shared hash and no fixture hash.
	sh := sharedHash()
	moves := func(why string) {
		t.Helper()
		same(why, hash("a", row, nil))
		if sharedHash() == sh {
			t.Errorf("%s did not change the shared hash", why)
		}
		sh = sharedHash()
	}
	put("harness/rt/rust/src/rt.rs", "y")
	moves("rt.rs")
	put("harness/truth/rust.go", "y")
	moves("a harness file")
	put("harness/truth/golang.go", "y") // not on the list
	same("a Go-only file", hash("a", row, nil))
	if sharedHash() != sh {
		t.Error("a Go-only file changed the shared hash")
	}
	t.Setenv("CARGO_PROFILE_DEV_OVERFLOW_CHECKS", "false")
	moves("the overflow-checks flag")
	put("fixtures/rust/a/main.rs", "m2")
	if sharedHash() != sh {
		t.Error("a fixture file changed the shared hash")
	}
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
	for _, f := range slices.Concat(rustTakeGo, rustGroupCalls, rustGroupFlow) {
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
	_, idx, err := ReadInputs(root, "rust")
	if err != nil || len(idx) != 2 || idx["k--one"] == "" || idx["k--one"] == idx["k--two"] {
		t.Fatalf("index %v %v", idx, err)
	}
	if s := take(TakeOptions{Skip: true}); s.Taken != 0 || s.Left != 2 {
		t.Errorf("unchanged tree: %+v", s)
	}
	// The audit takes fixtures that Skip keeps: one of two; it passes while the truth agrees, and names the fixture when a hash misses an input
	// (here the committed truth of both is damaged, which a take on the same inputs cannot reproduce).
	if s := take(TakeOptions{Skip: true, Audit: 1, AuditSeed: "head"}); s.Taken != 1 || s.Left != 1 {
		t.Errorf("audit of one: %+v", s)
	}
	for _, id := range []string{"k--one", "k--two"} {
		if err := os.WriteFile(filepath.Join(root, "truth", "rust", id+".calls.jsonl"), []byte("stale\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := TakeWith(root, RustLang, TakeOptions{Index: true, Skip: true, Audit: 2, AuditSeed: "head"}); err == nil || !strings.Contains(err.Error(), "audit of the input hash") {
		t.Errorf("audit of a stale truth: %v", err)
	}
	if err := WriteLang(root, "rust", mustTake(t, root)); err != nil { // restore
		t.Fatal(err)
	}
	fx := filepath.Join(root, "fixtures", "rust", "k--two", "fixture.rs")
	b, _ := os.ReadFile(fx)
	if err := os.WriteFile(fx, append(b, "// edit\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	if s := take(TakeOptions{Skip: true}); s.Taken != 1 {
		t.Errorf("one fixture changed: %+v", s)
	}
	_, after, _ := ReadInputs(root, "rust")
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
	if _, again, _ := ReadInputs(root, "rust"); again["k--two"] != after["k--two"] {
		t.Errorf("Only changed the recorded hash of a fixture it did not take: %v", again)
	}
	// A change of a shared input takes every fixture and leaves the fixture hashes as they are.
	before, _, _ := ReadInputs(root, "rust")
	_, hashes, _ := ReadInputs(root, "rust")
	if err := os.WriteFile(filepath.Join(root, rustTakeGo[0]), []byte("y"), 0o644); err != nil {
		t.Fatal(err)
	}
	if s := take(TakeOptions{Skip: true}); s.Taken != 2 {
		t.Errorf("shared input changed: %+v", s)
	}
	nowShared, now, _ := ReadInputs(root, "rust")
	if nowShared == before || now["k--one"] != hashes["k--one"] { // (k--two was restored above, so only k--one has the same inputs as before)
		t.Errorf("shared %q -> %q, fixtures %v -> %v", before, nowShared, hashes, now)
	}
	// The hash of a fixture is in its own file, one line.
	if b, err := os.ReadFile(filepath.Join(root, "truth", "rust", "k--one"+InputsExt)); err != nil || string(b) != now["k--one"]+"\n" {
		t.Errorf("k--one.inputs: %q %v", b, err)
	}
	// An index of schema 2 (the hashes in it) is still read.
	if err := os.WriteFile(filepath.Join(root, "truth", "rust", InputsFile), []byte(`{"fixtures":{"k--one":"ab"},"schema":2,"shared":"cd"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if sh, idx, err := ReadInputs(root, "rust"); err != nil || sh != "cd" || idx["k--one"] != "ab" || len(idx) != 1 {
		t.Errorf("schema 2: %q %v %v", sh, idx, err)
	}
	// An index of schema 1 reads as empty: everything is stale.
	old := `{"fixtures":{"k--one":"00"},"schema":1}`
	if err := os.WriteFile(filepath.Join(root, "truth", "rust", InputsFile), []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	if sh, idx, err := ReadInputs(root, "rust"); err != nil || sh != "" || len(idx) != 0 {
		t.Errorf("schema 1: %q %v %v", sh, idx, err)
	}
	if err := os.WriteFile(filepath.Join(root, "truth", "rust", InputsFile), []byte(`{"fixtures":{},"schema":99}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := ReadInputs(root, "rust"); err == nil || !strings.Contains(err.Error(), "schema 99") {
		t.Errorf("unknown schema: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "truth", "rust", InputsFile), []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	if s := take(TakeOptions{Skip: true}); s.Taken != 2 {
		t.Errorf("schema 1 index: %+v", s)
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
	for _, f := range slices.Concat(rustTakeGo, rustGroupCalls, rustGroupFlow) {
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
	shared, _, _ := ReadInputs(root, "rust")
	js, _ := inputsJSON(shared)
	if err := os.WriteFile(filepath.Join(root, "truth", "rust", InputsFile), js, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, "truth", "rust", "k--two"+InputsExt)); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "truth", "rust", "gone"+InputsExt), []byte("00\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	msgs, err := VerifyInputs(root, RustLang)
	if err != nil || len(msgs) != 3 {
		t.Fatalf("msgs %q %v", msgs, err)
	}
	// A moved shared hash makes every fixture stale.
	if err := os.WriteFile(filepath.Join(root, rustTakeGo[0]), []byte("y"), 0o644); err != nil {
		t.Fatal(err)
	}
	if msgs, err = VerifyInputs(root, RustLang); err != nil || len(msgs) != 3 || !strings.Contains(msgs[1], "shared inputs") {
		t.Errorf("shared changed: %q %v", msgs, err)
	}
	if err := os.WriteFile(filepath.Join(root, rustTakeGo[0]), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	msgs, _ = VerifyInputs(root, RustLang)
	for i, w := range []string{"gone: truth/rust/gone.inputs exists", "k--one: its inputs changed", "k--two: no hash file"} {
		if !strings.HasPrefix(msgs[i], w) {
			t.Errorf("msg %d = %q, want prefix %q", i, msgs[i], w)
		}
	}
}

// TestRustInputsGroups: a file of a group moves the hash of the fixtures that read the group and no other (the calls group: every fixture; the
// flow group: a fixture with a meaning table), and a std entry moves the hash of a fixture that calls it by name and no other.
func TestRustInputsGroups(t *testing.T) {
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
	for _, f := range slices.Concat(rustTakeGo, rustGroupCalls, rustGroupFlow, rustTakeGoByName, []string{"harness/rt/rust/Cargo.toml", "harness/rt/rust/src/rt.rs"}) {
		put(f, "x")
	}
	put("fixtures/rust/plain/fixture.rs", "fn a() { v.iter().for_each(f); let n = v.iter().count(); }")
	put("fixtures/rust/other/fixture.rs", "fn a() { let s: i32 = v.iter().sum::<i32>(); }")
	row := table.Row{Kind: "K", Variant: "v"}
	hash := func(id string, m *table.Meaning) string {
		t.Helper()
		_, f, err := RustInputs(root)
		if err != nil {
			t.Fatal(err)
		}
		h, err := f(id, row, m)
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
	meaning := &table.Meaning{Row: "K#v"}
	base, baseOther, baseFlow := hash("plain", nil), hash("other", nil), hash("plain", meaning)
	for _, f := range rustGroupCalls {
		put(f, "y")
		if hash("plain", nil) == base || hash("other", nil) == baseOther {
			t.Errorf("%s (group calls) did not change every fixture's hash", f)
		}
		put(f, "x")
	}
	for _, f := range rustGroupFlow {
		put(f, "y")
		if hash("plain", nil) != base {
			t.Errorf("%s (group flow) changed a fixture with no flow", f)
		}
		if hash("plain", meaning) == baseFlow {
			t.Errorf("%s (group flow) did not change a fixture with flow", f)
		}
		put(f, "x")
	}
	for _, f := range rustTakeGo { // the base: every fixture
		put(f, "y")
		if hash("plain", nil) != base {
			t.Errorf("%s changed a fixture hash: it belongs in the shared hash only", f)
		}
		if sh, _, _ := RustInputs(root); sh == "" {
			t.Fatal("no shared hash")
		}
		put(f, "x")
	}
	if got := rustStdNamesIn("a.for_each(f); b.count (); c.sum::<i32>(); my_fold(1); x.fold"); !slices.Equal(got, []string{"count", "for_each", "sum"}) {
		t.Errorf("names = %v", got)
	}
	saved := rustStdEntries["sum"]
	rustStdEntries["sum"] = "Iterator::sum2"
	defer func() { rustStdEntries["sum"] = saved }()
	if hash("plain", nil) != base {
		t.Error("an entry the fixture does not call changed its hash")
	}
	if hash("other", nil) == baseOther {
		t.Error("an entry the fixture calls did not change its hash")
	}
	rustStdEntries["count"] = "Iterator::count2"
	if hash("plain", nil) == base {
		t.Error("a called entry did not change the hash")
	}
	rustStdEntries["count"] = "Iterator::count"
}

// TestRustStdGuard: the resolver fails with "input not in hash" for an entry that the hash does not cover.
func TestRustStdGuard(t *testing.T) {
	if err := rustStdGuard("at", "fold(0, f)", []string{"fold"}); err != nil {
		t.Error(err)
	}
	if err := rustStdGuard("at", "fold(0, f)", nil); err == nil || !strings.Contains(err.Error(), "input not in hash") {
		t.Errorf("err = %v", err)
	}
	if err := rustStdGuard("at", "mine(0)", nil); err != nil {
		t.Error(err)
	}
}

// mustTake takes every fixture of the tree again, with the index.
func mustTake(t *testing.T, root string) map[string][]byte {
	t.Helper()
	files, err := TakeWith(root, RustLang, TakeOptions{Index: true})
	if err != nil {
		t.Fatal(err)
	}
	return files
}
