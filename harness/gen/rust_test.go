package gen

import (
	"github.com/yagihash/rivus-bench/harness/table"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFillProbesRust(t *testing.T) {
	src := "struct T;\nimpl T {\n    fn m(&self, a: i32) -> i32 {\n    " + probe("T::m", "m") + "\n        a\n    }\n}\n\npub fn fixture() {\n    " + probe("fixture") + "\n    let f = |x: i32| {\n        " + probe("closure", "|") + "\n        x\n    };\n}\n"
	out, errs := FillProbesRust([]byte(src))
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if len(strings.Split(string(out), "\n")) != len(strings.Split(src, "\n")) {
		t.Fatal("line count moved")
	}
	for _, w := range []string{`let _a = p("fixture.rs:3:8 T::m");`, `let _a = p("fixture.rs:9:8 fixture");`, `let _a = p("fixture.rs:11:13 closure");`} {
		if !strings.Contains(string(out), w) {
			t.Errorf("missing %s in\n%s", w, out)
		}
	}
}

// A closure with a return type has a block body: it is not taken for one with an expression, and needs its probe.
func TestFillProbesRustReturnType(t *testing.T) {
	src := "fn f() {\n    " + probe("f") + "\n    let g = |x: i32| -> i32 {\n        " + probe("closure", "|") + "\n        x\n    };\n}\n"
	if _, errs := FillProbesRust([]byte(src)); len(errs) > 0 {
		t.Fatal(errs)
	}
}

// A `const fn` cannot call the probe: it has none, and the fn after it still needs one.
func TestFillProbesRustConstFn(t *testing.T) {
	ok := "pub const fn sq(x: i32) -> i32 {\n    x * x\n}\n\nconst unsafe extern \"C\" fn u() {\n}\n"
	if _, errs := FillProbesRust([]byte(ok)); len(errs) > 0 {
		t.Fatal(errs)
	}
	if _, errs := FillProbesRust([]byte(ok + "fn f() {\n    t(1);\n}\n")); len(errs) == 0 {
		t.Error("a plain fn after a const fn still needs a probe")
	}
}

func TestFillProbesRustErrors(t *testing.T) {
	for name, src := range map[string]string{
		"a function without a probe":                "fn f() {\n    t(1);\n}\n",
		"a closure without a probe":                 "fn f() {\n    " + probe("f") + "\n    g(|x| {\n        x\n    });\n}\n",
		"a closure with a return type but no probe": "fn f() {\n    " + probe("f") + "\n    let g = |x: i32| -> i32 {\n        x\n    };\n}\n",
		"a closure with an expression":              "fn f() {\n    " + probe("f") + "\n    let g = |x| x + 1;\n}\n",
		"the token is not found":                    "fn f() {\n    " + probe("f", "zzz") + "\n}\n",
		"the probe does not follow a {":             "fn f()\n    " + probe("f") + "\n",
		"the closing brace shares a line":           "fn f() {\n    " + probe("f") + "\n    t(1); }\n",
		"a string before the token":                 "#[doc = \"hello\"] fn g(x: i32) {\n    " + probe("g") + "\n}\n",
	} {
		if _, errs := FillProbesRust([]byte(src)); len(errs) == 0 {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestCheckRust(t *testing.T) {
	ok := "fn fixture() {\n    t(1);\n    if d() {\n        t(2);\n    }\n    while n < 2 && d() {\n        g();\n    }\n}\n"
	if errs := CheckRust([]byte(ok)); len(errs) != 0 {
		t.Errorf("%v", errs)
	}
	// d() in a loop counts K times: 4 sites in a loop is 8 > 6
	many := "fn fixture() {\n    for i in 0..2 {\n        d();\n        d();\n        d();\n        d();\n    }\n}\n"
	if errs := CheckRust([]byte(many)); len(errs) != 1 || !strings.Contains(errs[0], "d() calls per run") {
		t.Errorf("%v", errs)
	}
	for name, src := range map[string]string{
		"two calls on a line":    "fn fixture() {\n    f(g());\n}\n",
		"a block comment":        "fn fixture() {\n    /* x */ t(1);\n}\n",
		"a raw string":           "fn fixture() {\n    let s = r#\"x\"#;\n}\n",
		"a loop without a block": "fn fixture() {\n    loop\n    {\n    }\n}\n",
	} {
		if errs := CheckRust([]byte(src)); len(errs) == 0 {
			t.Errorf("%s: want an error", name)
		}
	}
	// strings, chars, lifetimes and comments do not count
	// a loop expression bound by let is a loop (its d() counts K times); the pattern of if let / while let is no call
	letLoop := "fn fixture() {\n    let v = loop {\n        d(); d(); d(); d();\n        break 1;\n    };\n}\n"
	if errs := CheckRust([]byte(letLoop)); len(errs) != 1 || !strings.Contains(errs[0], "d() calls per run") {
		t.Errorf("let v = loop: %v", errs)
	}
	if errs := CheckRust([]byte("fn fixture() {\n    while let Some(x) = v.pop() {\n    }\n}\n")); len(errs) != 0 {
		t.Errorf("while let: %v", errs)
	}
	// a let chain: the patterns of the `let`s that follow `&&` are no calls either
	if errs := CheckRust([]byte("fn fixture() {\n    if let Some(a) = v.get(1)\n        && c\n        && let Some(b) = w.get(2)\n    {\n    }\n}\n")); len(errs) != 0 {
		t.Errorf("let chain: %v", errs)
	}
	if errs := CheckRust([]byte("fn fixture<'a>(s: &'a str) {\n    let c = '(';\n    let s = \"f(g()) {\"; // h(i())\n}\n")); len(errs) != 0 {
		t.Errorf("%v", errs)
	}
}

func TestWrappedAndCountRust(t *testing.T) {
	if errs := WrappedRust([]byte("let _a = p(\"x\").guard();\n")); len(errs) != 1 {
		t.Errorf("%v", errs)
	}
	if errs := WrappedRust([]byte("let _a = p(\"x\");\n// .guard()\n")); len(errs) != 0 {
		t.Errorf("%v", errs)
	}
	d, tt, _ := CountRust([]byte("if d() {\n    t(1);\n    t(2); // t(3)\n}\n"))
	if d != 1 || tt != 2 {
		t.Errorf("d %d t %d", d, tt)
	}
}

// TestCodeRustRaw: a raw string without `#` has no escapes (a backslash does not hide the closing quote) and is stripped
// like any string; a word that merely ends in `r` before a quote is not one.
func TestCodeRustRaw(t *testing.T) {
	for in, want := range map[string]string{
		`let v = r"a\";`:        `let v = r"";`,
		`let v = br"a\" + f();`: `let v = br"" + f();`,
		`let v = cr"x(y)";`:     `let v = cr"";`,
		`let v = "a\"(" ;`:      `let v = "" ;`,
	} {
		if got := codeRust(in); got != want {
			t.Errorf("codeRust(%q) = %q, want %q", in, got, want)
		}
	}
	if !unsupportedRust.MatchString(`let v = r#"a"#;`) || unsupportedRust.MatchString(`let v = r"a";`) {
		t.Error("only a raw string with # is unsupported")
	}
}

// A raw identifier is a word, and a pattern with a leading `|` in brackets (`Some(| A | B) => x`) is no closure; a real closure with an
// expression body still is reported.
func TestFillProbesRustRawIdentAndLeadingBar(t *testing.T) {
	ok := "match x {\n    Some(| A | B) => 1,\n    | C | D => 2,\n}\nlet r#type = r#fn(1);\n"
	if _, errs := fillProbesRust([]byte(ok), true); len(errs) != 0 {
		t.Errorf("want no error: %v", errs)
	}
	if e := CheckRust([]byte("fn f() {\n    let r#type = 1;\n}\n")); len(e) != 0 {
		t.Errorf("raw identifier: %v", e)
	}
	for _, bad := range []string{
		"let a = g(|x| x + 1);\n",
		"Some(v) if v.iter().any(|x| x > 0) => 1,\n",
		"A => f(|x| x), B => 2,\n",
		"Some(v) if v.any(|x| x) => 1,\n",
	} {
		if _, errs := fillProbesRust([]byte(bad), false); len(errs) != 1 {
			t.Errorf("%q: a closure with an expression body must still be reported: %v", bad, errs)
		}
	}
}

// An attribute line is no call, and `all`, `any` and `not` of a cfg predicate are not either; two calls on one line still are.
func TestCheckRustAttributeLines(t *testing.T) {
	ok := "#[cfg(all(debug_assertions, not(any())))]\nfn f() {\n    #[cfg_attr(debug_assertions, derive(Clone))]\n    let x = g();\n    if cfg!(not(debug_assertions)) {\n    }\n}\n"
	if errs := CheckRust([]byte(ok)); len(errs) != 0 {
		t.Errorf("attribute lines: %v", errs)
	}
	if errs := CheckRust([]byte("fn f() {\n    let x = twice!(g(1));\n    m!(2);\n}\n")); len(errs) != 0 {
		t.Errorf("a macro invocation and a call: %v", errs)
	}
	if errs := CheckRust([]byte("fn f() {\n    g(h());\n}\n")); len(errs) != 1 || !strings.Contains(errs[0], "call expressions") {
		t.Errorf("two calls: %v", errs)
	}
}

// An import that no line uses is an error: main.rs allows unused_imports for the fixture, so -D warnings would not find it.
func TestCheckRustUnusedImport(t *testing.T) {
	ok := "use crate::rt::{d, p, t};\nuse std::fmt::{self, Write as W};\n\nfn f(_: &mut dyn W) {\n    @@PROBE f|f@@\n    t(1);\n    d();\n    let _ = fmt::Error;\n}\n"
	if errs := CheckRust([]byte(ok)); len(errs) != 0 {
		t.Errorf("all used: %v", errs)
	}
	bad := "use crate::rt::{d, t};\n\nfn f() {\n    t(1);\n}\n"
	if errs := CheckRust([]byte(bad)); len(errs) != 1 || !strings.Contains(errs[0], `"d" is imported and not used`) {
		t.Errorf("unused d: %v", errs)
	}
}

// A Rust fixture can bring a crate in `pm/` (a procedural macro) or `ext/` (a library): the files after `//file:` lines are in the fixture directory,
// and Cargo.toml has a path dependency for each. Any other file is an error.
func TestBuildRustCrates(t *testing.T) {
	const fixture = "pub fn fixture() {\n    @@PROBE fixture|fixture@@\n}\n"
	files, problems := buildRust([]byte(fixture+"\n//file: pm/Cargo.toml\n[package]\n//file: pm/src/lib.rs\nfn f() {}\n"), nil)
	if len(problems) != 0 {
		t.Fatalf("problems: %v", problems)
	}
	if string(files["pm/src/lib.rs"]) != "fn f() {}\n" || files["pm/Cargo.toml"] == nil || files["fixture.rs"] == nil {
		t.Errorf("files: %v", files)
	}
	if _, problems := buildRust([]byte(fixture+"\n//file: other/lib.rs\nfn f() {}\n"), nil); len(problems) != 1 || !strings.Contains(problems[0], "crate directories") {
		t.Errorf("a file outside the crate directories: %v", problems)
	}
	toml := string(cargoToml("x", []string{"ext", "pm"}))
	if !strings.Contains(toml, "[dependencies]\next = { path = \"ext\" }\npm = { path = \"pm\" }\n") {
		t.Errorf("Cargo.toml:\n%s", toml)
	}
	if strings.Contains(string(cargoToml("x", nil)), "[dependencies]") {
		t.Errorf("a fixture with no crate has no dependencies")
	}
}

// No committed Rust fixture holds a wrapper of the runtime: take-truth swaps std's thread entries for them in its copy
// (harness/wrap, §2.7), so a fixture reads as the template wrote it.
func TestCommittedRustFixturesAreWrapperFree(t *testing.T) {
	files, _ := filepath.Glob("../../fixtures/rust/*/fixture.rs")
	if len(files) == 0 {
		t.Fatal("no committed Rust fixtures found")
	}
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range []string{"rt::spawn", "rt::scope", "rt::{d, p, spawn", "spawn, t}", "scope, t}", ".guard()"} {
			if strings.Contains(string(src), m) {
				t.Errorf("%s holds %s", f, m)
			}
		}
	}
}

// The value-flow variants of a Rust row (§4.2): public functions after the marker, each with a probe, and the
// committed driver is the one of a row without variants. A variant with more than MaxDVariant d() sites fails.
func TestBuildRustVariants(t *testing.T) {
	m := table.Meaning{Row: "k#v", Slots: []string{"A", "SINK"}, Control: "A", Body: []string{"let x: i64 = 1;", "{SINK}(x);"},
		Flows: []table.Flow{{ID: "a-b", From: "A", To: "SINK", Via: "assign"}}}
	src := "use crate::rt::{p, t};\n\npub fn fixture() {\n    " + probe("fixture") + "\n    t(1);\n}\n"
	files, errs := buildRust([]byte(src), VariantsOf("rust", m))
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	fx := string(files["fixture.rs"])
	for _, w := range []string{FlowMarker, "pub fn flow_a_b() {", "pub fn ctrl_1() {", `let _a = p("fixture.rs:`, "use crate::rt::{sink};"} {
		if !strings.Contains(fx, w) {
			t.Errorf("missing %q in\n%s", w, fx)
		}
	}
	if d, tt, _ := CountRust([]byte(fx)); d != 0 || tt != 1 {
		t.Errorf("the variants are counted: d=%d t=%d", d, tt)
	}
	plain, _ := buildRust([]byte(src), nil)
	if string(plain["main.rs"]) != string(files["main.rs"]) {
		t.Error("the committed driver differs for a row with variants")
	}
	m.Body = []string{"if d() { if d() { if d() { if d() {", "{SINK}(1);", "}}}}"}
	if _, errs := buildRust([]byte(src), VariantsOf("rust", m)); len(errs) == 0 {
		t.Error("4 d() sites in a variant were accepted")
	}
}

// A Rust string variant (§4.3): `String` for {TYPE}, `"c20".to_string()` for the constants, source_string/sink_string, and the
// imports of exactly the runtime functions that the variants use; an int entry keeps its `i64` and its import line.
func TestRustStringVariants(t *testing.T) {
	m := table.Meaning{Row: "k#v", Slots: []string{"A", "B", "SINK"}, Control: "A",
		Body:  []string{"let mut x: {TYPE} = {A};", "x = {B};", "{SINK}(x);", "let z: {TYPE} = {ZERO};", "let m: {TYPE} = {MARK};"},
		Flows: []table.Flow{{ID: "a", From: "B", To: "SINK", Via: "assign"}, {ID: "a-s", From: "B", To: "SINK", Via: "assign", Type: "string"}}}
	vs := VariantsOf("rust", m)
	got := strings.Join(vs, "\n")
	for _, w := range []string{
		"let mut x: i64 = 10;", "let mut x: String = \"c10\".to_string();", "x = source_string();", "sink_string(x);",
		"let z: String = String::new();", "let m: String = \"mark\".to_string();", "let z: i64 = 0;", "let m: i64 = -5;",
		"let mut x: String = source_string();", "x = \"c20\".to_string();",
	} {
		if !strings.Contains(got, w) {
			t.Errorf("missing %q in\n%s", w, got)
		}
	}
	src := "use crate::rt::{p, t};\n\npub fn fixture() {\n    " + probe("fixture") + "\n    t(1);\n}\n"
	files, errs := buildRust([]byte(src), vs)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if fx := string(files["fixture.rs"]); !strings.Contains(fx, "use crate::rt::{sink, sink_string, source, source_string};") {
		t.Errorf("imports:\n%s", fx)
	}
}

// int selector slots and a `sink_type` in a Rust string variant: the selector keeps its int constant, a string source
// with an int sink writes `sink(` (§4.3).
func TestRustStringSelectorAndSinkType(t *testing.T) {
	m := table.Meaning{Row: "k#v", Slots: []string{"A", "S", "SINK"}, Control: "A", IntSlots: []string{"S"},
		Body:  []string{"let a: {TYPE} = {A};", "let s: i64 = {S};", "let r = if a.len() > 5 && s > 0 { 1 } else { 0 };", "{SINK}(r);"},
		Flows: []table.Flow{{ID: "len", From: "A", To: "SINK", Via: "compare", Type: "string", SinkType: "int"}}}
	got := strings.Join(VariantsOf("rust", m), "\n")
	for _, w := range []string{"let a: String = source_string();", "let s: i64 = 20;", "sink(r);"} {
		if !strings.Contains(got, w) {
			t.Errorf("missing %q in\n%s", w, got)
		}
	}
	if strings.Contains(got, "sink_string(") {
		t.Errorf("the sink is an int sink:\n%s", got)
	}
}

// A program (not a fixture) may write a closure with an expression body: the take wraps it.
func TestFillProbesRustProgramAllowsExprClosure(t *testing.T) {
	src := "fn f() {\n    @@PROBE f|f@@\n    let g = h(move |x| x + 1);\n}\n"
	if _, errs := FillProbesRust([]byte(src)); len(errs) == 0 {
		t.Error("a fixture: want an error")
	}
	if _, errs := FillProbesRustProgram([]byte(src)); len(errs) != 0 {
		t.Errorf("a program: %v", errs)
	}
}

// TestIsArmBarRust pins which lines are an arm with a leading bar: the text in front of the bar is read back to the arm's start, so a guard
// on a line above, or in front of the bar on the same line, or an earlier arm on the same line, is not a leading bar.
func TestIsArmBarRust(t *testing.T) {
	for cl, want := range map[string]bool{
		"Some(| A | B) => 1,":               true,
		"(x, | A | B) => 1,":                true,
		"Some(v) if v.any(|x| x > 0) => 1,": false,
		"Some(v) if ok(| A | B) => 1,":      false, // a guard on the same line
		"1 => 0, Some(| A | B) => 1,":       false, // an earlier arm on the same line
		"let f = foo(|a| a + 1);":           false,
		"ok(| A | B) => 1,":                 true,
	} {
		if got := isArmBarRust(nil, cl); got != want {
			t.Errorf("isArmBarRust(%q) = %v, want %v", cl, got, want)
		}
	}
	for name, c := range map[string]struct {
		above []string
		want  bool
	}{
		"a guard on the line above":   {[]string{"        Some(v) if v.any(x)"}, false},
		"the previous arm ends above": {[]string{"        1 => 0,"}, true},
		"an arm above with a guard":   {[]string{"        1 => 0,", "        Some(v) if ok(v)"}, false},
		"a block ends above":          {[]string{"    match x {"}, true},
		"the guard of an earlier arm": {[]string{"        Some(v) if ok(v) => 1,"}, true},
	} {
		if got := isArmBarRust(c.above, "ok(| A | B) => 1,"); got != c.want {
			t.Errorf("%s: got %v, want %v", name, got, c.want)
		}
	}
}

// `Box::new(` and `AssertUnwindSafe(` are no call of the fixture: the natural catch_unwind and resume_unwind lines are one call each.
func TestCheckRustStdWrappers(t *testing.T) {
	ok := "fn f() {\n    let r = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {\n        std::panic::resume_unwind(Box::new(0u8))\n    }));\n}\n"
	if errs := CheckRust([]byte(ok)); len(errs) != 0 {
		t.Errorf("std wrappers: %v", errs)
	}
	if errs := CheckRust([]byte("fn f() {\n    g(Box::new(h()));\n}\n")); len(errs) != 1 {
		t.Errorf("g and h on one line: %v", errs)
	}
}
