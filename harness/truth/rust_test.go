package truth

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/gen"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

const rustSrc = `use crate::rt::{d, p, t};

fn helper() -> i32 {
    let _a = p("fixture.rs:3:4 helper");
    t(2);
    1
}

pub fn fixture() {
    let _a = p("fixture.rs:9:8 fixture");
    t(1);
    helper();
    let f = helper;
    f();
}
`

// A qualified path `<Dog as Named>::helper(x)` is an explicit call whose site is the `<` (checked on the toolchain).
func TestResolveRustQualifiedPathCall(t *testing.T) {
	src := "fn f() {\n    let a = <Dog as Named>::helper(&Dog);\n    let b = x < y;\n}\n"
	if res, err := ResolveRust([]byte(src), nil, []Edge{{Line: 2, Col: 13, Callee: "fixture.rs:3:4 helper"}}); err != nil || res[0].Implicit {
		t.Errorf("a qualified path call: %v %v", res, err)
	}
	if _, err := ResolveRust([]byte(src), nil, []Edge{{Line: 3, Col: 13, Callee: "fixture.rs:3:4 helper"}}); err == nil {
		t.Error("`x < y` was read as a call")
	}
}

// A call through a parameter of the enclosing function, `f(1)` in `fn apply<F: Fn(i32) -> i32>(f: F)`, is written as a call: explicit.
func TestResolveRustParamCall(t *testing.T) {
	src := "fn apply<F: Fn(i32) -> i32>(f: F) -> i32 {\n    f(1)\n}\nfn other() {\n    g(2)\n}\n"
	if res, err := ResolveRust([]byte(src), nil, []Edge{{Line: 2, Col: 5, Callee: "fixture.rs:9:4 add"}}); err != nil || res[0].Implicit {
		t.Errorf("a call through a parameter: %v %v", res, err)
	}
	if _, err := ResolveRust([]byte(src), nil, []Edge{{Line: 5, Col: 5, Callee: "fixture.rs:9:4 add"}}); err == nil {
		t.Error("a call of a name that is no parameter of its function was read as explicit")
	}
}

func TestResolveRustExplicitAndFailures(t *testing.T) {
	edges := []Edge{{Line: 12, Col: 5, Callee: "fixture.rs:3:4 helper"}}
	res, err := ResolveRust([]byte(rustSrc), nil, edges)
	if err != nil || len(res) != 1 || res[0].Implicit {
		t.Fatalf("explicit call: %v %v", res, err)
	}
	// a call through a variable that is bound to the callee (`let f = helper; f()`) is written as a call: explicit
	if res, err := ResolveRust([]byte(rustSrc), nil, []Edge{{Line: 14, Col: 5, Callee: "fixture.rs:3:4 helper"}}); err != nil || res[0].Implicit {
		t.Errorf("a call through a function pointer: %v %v", res, err)
	}
	// the variable may be assigned later: `f = helper;` binds it as well
	assign := "fn fixture() {\n    let mut f = other;\n    f = helper;\n    f();\n}\n"
	if res, err := ResolveRust([]byte(assign), nil, []Edge{{Line: 4, Col: 5, Callee: "fixture.rs:3:4 helper"}}); err != nil || res[0].Implicit {
		t.Errorf("a call through a pointer that is assigned: %v %v", res, err)
	}
	// but not when the variable is bound to another function: the call is implicit, and no kind claims it
	if _, err := ResolveRust([]byte(rustSrc), nil, []Edge{{Line: 14, Col: 5, Callee: "fixture.rs:3:4 other"}}); err == nil || !strings.Contains(err.Error(), "need exactly one") {
		t.Errorf("a call that is not written as one: %v", err)
	}
	// a call made from std is implicit whatever the source looks like
	if _, err := ResolveRust([]byte(rustSrc), nil, []Edge{{Line: 12, Col: 5, Callee: "fixture.rs:3:4 helper", Via: "std"}}); err == nil {
		t.Error("a std call was classified without a kind")
	}
	if _, err := ResolveRust([]byte(rustSrc), []string{"nonesuch"}, nil); err == nil || !strings.Contains(err.Error(), "unknown kind") {
		t.Errorf("an unknown kind: %v", err)
	}
	if _, err := ResolveRust([]byte(rustSrc), nil, []Edge{{Line: 99, Col: 1, Callee: "x"}}); err == nil {
		t.Error("a site outside the fixture")
	}
}

// A call through the alias of `use path::name as alias;` is written as a call of the alias: explicit; another name is not.
func TestResolveRustUseAlias(t *testing.T) {
	src := "use m::helper as first;\n\nfn fixture() {\n    first(1);\n    other(1);\n}\n"
	callee := "fixture.rs:3:4 helper"
	if res, err := ResolveRust([]byte(src), nil, []Edge{{Line: 4, Col: 5, Callee: callee}}); err != nil || res[0].Implicit {
		t.Errorf("a call of the alias: %v %v", res, err)
	}
	if _, err := ResolveRust([]byte(src), nil, []Edge{{Line: 5, Col: 5, Callee: callee}}); err == nil {
		t.Error("a call of a name that is no alias of the callee was taken for explicit")
	}
}

const rustForSrc = `fn next_fn() {
    for x in w.iter() {
    }
    let y = f(for_x);
}
`

// TestResolveRustFor: the three `for` kinds claim the iterable of a loop header and give the loop's `for` as stmt.
func TestResolveRustFor(t *testing.T) {
	kinds := []string{"for-into-iter", "for-next", "for-iter-callback"}
	e := []Edge{
		{Line: 2, Col: 14, Callee: "fixture.rs:5:8 into_iter"},
		{Line: 2, Col: 14, Callee: "fixture.rs:9:8 next"},
		{Line: 2, Col: 14, Callee: "fixture.rs:1:4 g", Via: "std"},
	}
	res, err := ResolveRust([]byte(rustForSrc), kinds, e)
	if err != nil {
		t.Fatal(err)
	}
	for i, k := range kinds {
		r := res[i]
		if r.Kind != k || !r.Implicit || r.Stmt != 2 || r.StmtCol != 5 {
			t.Errorf("%s: %+v", k, r)
		}
	}
	if res[2].ViaSyntax != "for-iteration" || res[0].ViaSyntax != "" {
		t.Errorf("via_syntax: %+v", res)
	}
	// a next that is not called at a loop header is claimed by no kind
	if _, err := ResolveRust([]byte(rustForSrc), kinds, []Edge{{Line: 4, Col: 13, Callee: "fixture.rs:9:8 next"}}); err == nil {
		t.Error("next outside a for header was claimed")
	}
}

const rustTrySrc = `fn run() {
    let v = step()?;
}
`

// TestResolveRustTry: try-from claims a from called through std at the start of an operand that ends in `?`,
// and gives the `?` as stmt; a from that is not made by a `?` is claimed by nobody.
func TestResolveRustTryNestedFails(t *testing.T) {
	src := "fn run() {\n    let v = a()?.b()?;\n}\n"
	_, err := ResolveRust([]byte(src), []string{"try-from"}, []Edge{{Line: 2, Col: 13, Callee: "fixture.rs:9:8 from", Via: "std"}})
	if err == nil || !strings.Contains(err.Error(), "nested") {
		t.Errorf("a nested `?` was not refused: %v", err)
	}
	// two statements on a line are not nested
	src = "fn run() {\n    let v = a()?; let w = b()?;\n}\n"
	if _, err := ResolveRust([]byte(src), []string{"try-from"}, []Edge{{Line: 2, Col: 13, Callee: "fixture.rs:9:8 from", Via: "std"}}); err != nil {
		t.Error(err)
	}
}

func TestResolveRustTry(t *testing.T) {
	kinds := []string{"try-from"}
	res, err := ResolveRust([]byte(rustTrySrc), kinds, []Edge{{Line: 2, Col: 13, Callee: "fixture.rs:9:8 from", Via: "std"}})
	if err != nil {
		t.Fatal(err)
	}
	if r := res[0]; r.Kind != "try-from" || !r.Implicit || r.Stmt != 2 || r.StmtCol != 19 || r.ViaSyntax != "try-operator" {
		t.Errorf("%+v", r)
	}
	for _, e := range []Edge{
		{Line: 2, Col: 13, Callee: "fixture.rs:9:8 into", Via: "std"}, // not a from
		{Line: 2, Col: 13, Callee: "fixture.rs:9:8 from"},             // no std frame: not what `?` makes
	} {
		if _, err := ResolveRust([]byte(rustTrySrc), kinds, []Edge{e}); err == nil {
			t.Errorf("claimed %+v", e)
		}
	}
}

func TestRustProjections(t *testing.T) {
	runs := []rt.Run{{
		Marks: []int{1, 2}, Lines: []int{10, 5}, End: "return", Answered: []bool{},
		Acts: []rt.Act{{Callee: "fixture.rs:9:8 fixture", End: "return"}, {Callee: "fixture.rs:3:4 helper", Entry: 1, End: "return"}},
	}}
	got, err := RustProjections([]byte(rustSrc), runs)
	if err != nil {
		t.Fatal(err)
	}
	if h := got["fixture.rs:3:4 helper"]; len(h) != 1 || len(h[0].Marks) != 1 || h[0].Marks[0] != 2 {
		t.Errorf("helper: %v", h)
	}
	if f := got["fixture.rs:9:8 fixture"]; len(f) != 1 || len(f[0].Marks) != 1 || f[0].Marks[0] != 1 {
		t.Errorf("fixture: %v", f)
	}
	if _, err := RustProjections([]byte("fn f() {\n    t(1);\n    let _a = p(\"x\");\n}\n"), nil); err == nil {
		t.Error("a probe that is not the first statement")
	}
}

// needCargo skips the test without cargo. It uses the toolchain called `stable` whatever rust-toolchain.toml says: the
// tests of the packages run at once (go test ./...), and rustup installing the pinned components in two of them
// at the same time fails. The toolchain a truth is taken with is the one in its _meta.json (TestTakeRustMatchesCommitted).
func needCargo(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("cargo"); err != nil {
		t.Skip("cargo is not on PATH")
	}
	if os.Getenv("RUSTUP_TOOLCHAIN") == "" {
		t.Setenv("RUSTUP_TOOLCHAIN", "stable")
	}
	if os.Getenv("CARGO_HOME") == "" {
		t.Setenv("CARGO_HOME", t.TempDir())
	}
}

// rustTakeRoot generates the fixtures of a root built from the template.
func rustTakeRoot(t *testing.T, tmpl string) string {
	t.Helper()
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
	row := func(variant string, fresh bool) string {
		f := "false"
		if fresh {
			f = "true"
		}
		return `{"kind":"K","variant":"` + variant + `","split":"hand","source":"grammar","state":"template","reason":"x","flow_reason":"todo","template":"k.tmpl","implicit_calls":[],"fresh_process":` + f + `}`
	}
	put("templates/rust/rows/K.json", "["+row("one", false)+","+row("two", true)+"]")
	put("templates/rust/k.tmpl", tmpl)
	abs, err := filepath.Abs("../rt/rust")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "harness", "rt"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(abs, filepath.Join(root, "harness", "rt", "rust")); err != nil {
		t.Fatal(err)
	}
	if errs := gen.Generate(root, "rust"); len(errs) > 0 {
		t.Fatal(errs)
	}
	return root
}

// TestTakeRustCalls takes the truth of a fixture with a helper and a panic, in the process and one process per sequence.
func TestTakeRustCalls(t *testing.T) {
	root := rustTakeRoot(t, `use crate::rt::{d, p, t};

fn helper() -> i32 {
    {{probe "helper"}}
    t(2);
    1
}

pub fn fixture() {
    {{probe "fixture"}}
    t(1);
    helper();
    if d() {
        panic!("boom");
    }
    t(9);
}
`)
	files, err := Take(root, RustLang)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"k--one", "k--two"} {
		calls := string(files[id+".calls.jsonl"])
		want := `{"callee":"fixture.rs:3:4 helper","fixture":"` + id + `","implicit":false,"site":"fixture.rs:12:5"}` + "\n"
		if calls != want {
			t.Errorf("%s calls:\n%s\nwant\n%s", id, calls, want)
		}
		cfg := string(files[id+".cfg.jsonl"])
		for _, w := range []string{
			`"func":"fixture.rs:9:8 fixture","runs":[{"d":[[true]],"end":"panic","marks":[1]},{"d":[[false]],"end":"return","marks":[1,9]}],"scope":"func"`,
			`"func":"fixture.rs:3:4 helper","runs":[{"d":[[false],[true]],"end":"return","marks":[2]}],"scope":"func"`,
		} {
			if !strings.Contains(cfg, w) {
				t.Errorf("%s cfg lacks %s:\n%s", id, w, cfg)
			}
		}
	}
	if m := string(files["_meta.json"]); !strings.Contains(m, `"edition":"2024"`) || !strings.Contains(m, `"lang":"rust"`) {
		t.Errorf("meta: %s", m)
	}
}

// TestTakeRustStdCallbackFails: a call from std is implicit, and no kind of the row claims it, so the take fails
// instead of guessing (via_entry from the Rust source is a later task).
func TestTakeRustStdCallbackFails(t *testing.T) {
	root := rustTakeRoot(t, `use crate::rt::{p, t};

pub fn fixture() {
    {{probe "fixture"}}
    let mut v = [2, 1];
    v.sort_by_key(|a| {
        {{probe "closure" "|"}}
        t(1);
        *a
    });
}
`)
	if _, err := Take(root, RustLang); err == nil || !strings.Contains(err.Error(), "need exactly one") {
		t.Errorf("want the unclaimed implicit call to fail the take: %v", err)
	}
}

// TestTakeRustMatchesCommitted takes the committed Rust truth again, twice.
func TestTakeRustMatchesCommitted(t *testing.T) {
	needCargo(t)
	root := filepath.Join("..", "..")
	// The truth is the one of the toolchain in its _meta.json; with another one (a runner whose stable is newer) the
	// file is retaken by `harness take-truth -lang rust` and not compared here.
	have, err := rustMeta(root)
	if err != nil {
		t.Fatal(err)
	}
	if want, err := os.ReadFile(filepath.Join(root, "truth", "rust", "_meta.json")); err != nil || string(want) != string(have) {
		t.Skipf("the committed truth was not taken with this toolchain (%s)", have)
	}
	a, err := Take(root, RustLang)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Take(root, RustLang)
	if err != nil {
		t.Fatal(err)
	}
	if err := Same(a, b); err != nil {
		t.Fatal(err)
	}
	for n, want := range a {
		got, err := os.ReadFile(filepath.Join(root, "truth", "rust", n))
		if err != nil || string(got) != string(want) {
			t.Errorf("%s: committed truth differs (err %v)", n, err)
		}
	}
}

const rustOpSrc = `fn f() {
    let _q = l + r;
    let _c = l <= r;
    let _x = a && b;
    l += r;
    let _n = -l;
    *w = 7;
    let _i = b[1];
    let _f = w.y;
}
`

// TestResolveRustOperators: op-binary and op-comparison claim a call of the method that the operator at the start of the
// site names, give the operator as stmt and the syntax as via_syntax (with or without a std frame), and nothing else.
func TestResolveRustOperators(t *testing.T) {
	kinds := []string{"op-binary", "op-comparison", "op-compound", "op-unary", "op-deref", "op-index", "auto-deref"}
	for _, c := range []struct {
		e                 Edge
		kind, syntax      string
		stmtLine, stmtCol int
	}{
		{Edge{Line: 2, Col: 14, Callee: "fixture.rs:9:8 add"}, "op-binary", "binary-operator", 2, 16},
		{Edge{Line: 3, Col: 14, Callee: "fixture.rs:9:8 partial_cmp", Via: "std"}, "op-comparison", "comparison-operator", 3, 16},
		{Edge{Line: 5, Col: 5, Callee: "fixture.rs:9:8 add_assign"}, "op-compound", "compound-assignment", 5, 7},
		{Edge{Line: 6, Col: 14, Callee: "fixture.rs:9:8 neg"}, "op-unary", "unary-operator", 6, 14},
		{Edge{Line: 7, Col: 5, Callee: "fixture.rs:9:8 deref_mut"}, "op-deref", "deref-operator", 7, 5},
		{Edge{Line: 8, Col: 15, Callee: "fixture.rs:9:8 index"}, "op-index", "index-operator", 8, 15},
		{Edge{Line: 9, Col: 14, Callee: "fixture.rs:9:8 deref"}, "auto-deref", "auto-deref", 9, 15},
	} {
		res, err := ResolveRust([]byte(rustOpSrc), []string{c.kind}, []Edge{c.e})
		if err != nil {
			t.Fatal(err)
		}
		if r := res[0]; r.Kind != c.kind || !r.Implicit || r.ViaSyntax != c.syntax || r.Stmt != c.stmtLine || r.StmtCol != c.stmtCol {
			t.Errorf("%+v", r)
		}
	}
	for _, e := range []Edge{
		{Line: 2, Col: 14, Callee: "fixture.rs:9:8 sub"},            // not the method of +
		{Line: 3, Col: 14, Callee: "fixture.rs:9:8 eq", Via: "std"}, // not the method of <=
		{Line: 4, Col: 14, Callee: "fixture.rs:9:8 bitand"},         // `&&` is no operator of a fixture impl
		{Line: 5, Col: 5, Callee: "fixture.rs:9:8 add"},             // `+=` calls add_assign, not add
	} {
		if _, err := ResolveRust([]byte(rustOpSrc), kinds, []Edge{e}); err == nil {
			t.Errorf("claimed %+v", e)
		}
	}
}

const rustDropSrc = `fn run() {
    let a = D { id: 1 };
    drop(a);
    (D { id: 2 }).get();
    std::mem::drop(b);
    helper(c)
}

fn assign() {
    a = D { id: 3 };
    s.f = D { id: 4 };
    a == b;
    a += 1;
}
`

// TestResolveRustDrop: `drop` claims the Drop::drop that drop glue calls at the end of a scope (`}`) or of a statement
// (`;`), with no via, and the one that std's `drop` calls, with its via_entry. The cause is the site. Nothing else is claimed.
func TestResolveRustDrop(t *testing.T) {
	kinds := []string{"drop"}
	const callee = "fixture.rs:9:8 drop"
	for _, c := range []struct {
		e        Edge
		viaEntry string
	}{
		{Edge{Line: 7, Col: 1, Callee: callee}, ""},
		{Edge{Line: 4, Col: 24, Callee: callee}, ""},
		{Edge{Line: 6, Col: 13, Callee: callee}, ""}, // the last character of a tail expression
		{Edge{Line: 10, Col: 5, Callee: callee}, ""}, // the start of `a = new`: the old value of the place
		{Edge{Line: 11, Col: 5, Callee: callee}, ""}, // the start of `s.f = new`
		{Edge{Line: 3, Col: 5, Callee: callee, Via: "std"}, "std::mem::drop"},
		{Edge{Line: 5, Col: 5, Callee: callee, Via: "std"}, "std::mem::drop"},
	} {
		res, err := ResolveRust([]byte(rustDropSrc), kinds, []Edge{c.e})
		if err != nil {
			t.Fatalf("%+v: %v", c.e, err)
		}
		if r := res[0]; r.Kind != "drop" || !r.Implicit || r.Stmt != c.e.Line || r.StmtCol != c.e.Col || r.ViaEntry != c.viaEntry {
			t.Errorf("%+v: %+v", c.e, r)
		}
	}
	for _, e := range []Edge{
		{Line: 7, Col: 1, Callee: "fixture.rs:9:8 other"}, // not a drop
		{Line: 6, Col: 5, Callee: callee},                 // not the end of a scope or statement
		{Line: 6, Col: 5, Callee: callee, Via: "std"},     // std's, but not `drop(x)`
		{Line: 7, Col: 1, Callee: callee, Via: "std"},     // a drop that std makes at a scope end (a Vec of values): not read
		{Line: 3, Col: 5, Callee: callee},                 // `drop(a)` with no std frame
		{Line: 12, Col: 5, Callee: callee},                // `a == b` is no assignment
		{Line: 13, Col: 5, Callee: callee},                // `a += 1` is a compound assignment
		{Line: 10, Col: 5, Callee: callee, Via: "std"},    // an assignment, but std made the call
	} {
		if _, err := ResolveRust([]byte(rustDropSrc), kinds, []Edge{e}); err == nil {
			t.Errorf("claimed %+v", e)
		}
	}
	// a listed kind that nothing uses fails
	if _, err := ResolveRust([]byte(rustDropSrc), kinds, nil); err == nil || !strings.Contains(err.Error(), "not observed") {
		t.Errorf("unused kind: %v", err)
	}
}

// Every kind in rustConstructs is a row of the table of implicit-call kinds in docs/DESIGN.md §2.6, so the table cannot drift.
func TestDesignListsEveryRustKind(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "docs", "DESIGN.md"))
	if err != nil {
		t.Fatal(err)
	}
	var table strings.Builder
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "| `") {
			cell, _, _ := strings.Cut(strings.TrimSpace(l)[1:], "|")
			table.WriteString(cell + "\n")
		}
	}
	for k := range rustConstructs {
		if !strings.Contains(table.String(), "`"+k+"`") {
			t.Errorf("kind %q is not in the table of Rust implicit-call kinds in docs/DESIGN.md", k)
		}
	}
}

// A closure has no name to look for: its call `f(x)` is explicit when an earlier line binds the variable to a closure,
// and a closure that std calls (or one that the variable is not bound to) is not.
func TestResolveRustClosureCall(t *testing.T) {
	src := "let mut f = move |x| {\n    let _a = p(\"fixture.rs:1:15 closure\");\n};\nf(1);\ng(2);\n"
	e := Edge{Line: 4, Col: 1, Callee: "fixture.rs:1:15 closure"}
	if res, err := ResolveRust([]byte(src), nil, []Edge{e}); err != nil || res[0].Implicit {
		t.Errorf("a call of a closure through its variable: %v %v", res, err)
	}
	for _, e := range []Edge{{Line: 5, Col: 1, Callee: e.Callee}, {Line: 4, Col: 1, Callee: e.Callee, Via: "std"}} {
		if _, err := ResolveRust([]byte(src), nil, []Edge{e}); err == nil {
			t.Errorf("%+v was taken for an explicit call", e)
		}
	}
}

// std-callback: the call is made from std (`via: "std"`), the site is the call that runs the closure, and via_entry is that call as
// std documents it, read from the source. A name that is not in the table, a call std makes for a `for` loop and a call with no `via` are not claimed.
func TestResolveRustStdCallback(t *testing.T) {
	src := "let n = wi.fold(0, |acc, x| {\nlet r = o.map(|x| {\nlet r = o.and_then(|x| {\nfor x in wi.map(double) {\n"
	kinds := []string{"std-callback"}
	e := Edge{Line: 1, Col: 12, Callee: "fixture.rs:1:24 closure", Via: "std"}
	res, err := ResolveRust([]byte(src), kinds, []Edge{e})
	if err != nil || !res[0].Implicit || res[0].Kind != "std-callback" || res[0].ViaEntry != "Iterator::fold" || res[0].ViaSyntax != "" {
		t.Errorf("fold: %+v %v", res, err)
	}
	if res, err := ResolveRust([]byte(src), kinds, []Edge{{Line: 2, Col: 11, Callee: "fixture.rs:2:18 closure", Via: "std"}}); err != nil || res[0].ViaEntry != "Option::map" {
		t.Errorf("Option::map: %+v %v", res, err)
	}
	for _, e := range []Edge{{Line: 3, Col: 11, Callee: "x closure", Via: "std"}, {Line: 4, Col: 10, Callee: "fixture.rs:9:4 double", Via: "std"}} {
		if _, err := ResolveRust([]byte(src), kinds, []Edge{e}); err == nil {
			t.Errorf("%+v was claimed", e)
		}
	}
}

// async-poll and await-poll: the body of an async fn runs from the executor's `poll(` call, and an `.await` that polls a future
// is at the `await` keyword. Both are calls with no `via` (the glue between them and the body is skipped).
func TestResolveRustAsync(t *testing.T) {
	src := "let step = this.poll(&mut cx);\nlet got = Yield { ready: false }.await;\n"
	kinds := []string{"async-poll", "await-poll"}
	p := Edge{Line: 1, Col: 17, Callee: "fixture.rs:9:10 step"}
	a := Edge{Line: 2, Col: 34, Callee: "fixture.rs:5:8 poll"}
	res, err := ResolveRust([]byte(src), kinds, []Edge{p, a})
	if err != nil || res[0].Kind != "async-poll" || res[1].Kind != "await-poll" || !res[0].Implicit || !res[1].Implicit {
		t.Errorf("%+v %v", res, err)
	}
	// std between the executor and the body is a call of std's, which no kind here claims
	p.Via = "std"
	if _, err := ResolveRust([]byte(src), kinds, []Edge{p, a}); err == nil {
		t.Error("a call with via std was claimed")
	}
	if _, err := ResolveRust([]byte(src), kinds, []Edge{a}); err == nil || !strings.Contains(err.Error(), "not observed") {
		t.Errorf("a kind that is not observed: %v", err)
	}
}

// TestRustMetaOverflowChecks: _meta.json records overflow_checks, taken from the build profile.
func TestRustMetaOverflowChecks(t *testing.T) {
	if !gen.RustOverflowChecks() {
		t.Fatal("the fixture profile turns overflow checks off")
	}
	b, err := os.ReadFile(filepath.Join("..", "..", "truth", "rust", "_meta.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"overflow_checks":true`) {
		t.Fatalf("truth/rust/_meta.json has no overflow_checks:true: %s", b)
	}
}

// With the setting off in the environment and not in the committed _meta.json, the meta fails.
func TestRustMetaOverflowChecksOff(t *testing.T) {
	needCargo(t)
	t.Setenv("CARGO_PROFILE_DEV_OVERFLOW_CHECKS", "false")
	if _, err := rustMeta(filepath.Join("..", "..")); err == nil || !strings.Contains(err.Error(), "overflow") {
		t.Fatalf("want an overflow_checks error, got %v", err)
	}
}
