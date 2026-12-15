package truth

import (
	"slices"
	"strings"
	"testing"
)

func TestRustEnclosingFnMultiLine(t *testing.T) {
	before := []string{
		"fn other() {", "}",
		"fn run<F>(", "    f: F,", ") -> i32", "where", "    F: Fn(),", "{", "    f();",
	}
	got := rustEnclosingFn(before)
	if !slices.Equal(got, before[2:]) {
		t.Fatalf("enclosing fn = %q, want the lines from `fn run`", got)
	}
	// a declaration with no body (trait) does not enclose the site
	tr := []string{"fn a() {", "    x();", "}", "trait T {", "    fn m(&self);", "    f();"}
	if got := rustEnclosingFn(tr); !slices.Equal(got, tr) {
		t.Fatalf("a bodyless fn enclosed the site: %q", got)
	}
	// a one-line fn of a nested impl does not become the enclosing fn
	nested := []string{"fn main() {", "    let f = |x: i64| x;", "    struct S;", "    impl S {", "        fn get(&self) -> i64 { 1 }", "    }", "    if true {", "        f(1);"}
	if got := rustEnclosingFn(nested); !slices.Equal(got, nested) {
		t.Fatalf("enclosing fn = %q, want the lines from `fn main`", got)
	}
}

func TestRustBlockHeaderWhere(t *testing.T) {
	lines := []string{"impl<T> A for B<T>", "where", "    T: C,", "{"}
	if h := rustBlockHeader(lines, 3); h != lines[0] {
		t.Fatalf("header = %q", h)
	}
	lines = []string{"fn wherever()", "{"}
	if h := rustBlockHeader(lines, 1); h != lines[0] {
		t.Fatalf("header = %q, want the fn line", h)
	}
}

const rustSharedMacro = `use crate::rt::{p};

macro_rules! def_thru {
    ($f:ident, $t:ty) => {
        fn $f(v: $t) -> $t {
            let _a = p("fixture.rs:5:9 thru");
            v
        }
    };
}

def_thru!(thru_int, i64);
def_thru!(thru_vec, Vec<(i64, i64)>);

pub(crate) fn flow() {
    let _a = p("fixture.rs:14:15 flow");
    sink(thru_int(a));
    sink(other(a));
}
`

func TestRustMacroModelBindsInvocations(t *testing.T) {
	m := rustMacros(map[string][]byte{"fixture.rs": []byte(rustSharedMacro)})
	if len(m) != 1 {
		t.Fatalf("modeled %d macros, want 1", len(m))
	}
	d := m.at("fixture.rs", 6)
	if d == nil || d.from != 4 || d.to != 9 {
		t.Fatalf("transcriber = %+v, want lines 4-9", d)
	}
	if got := d.bound("f"); !slices.Equal(got, []string{"thru_int", "thru_vec"}) {
		t.Fatalf("$f bound to %q", got)
	}
	if got := d.bound("t"); !slices.Equal(got, []string{"i64", "Vec<(i64, i64)>"}) {
		t.Fatalf("$t bound to %q", got)
	}
	if m.at("fixture.rs", 12) != nil {
		t.Fatal("a line outside the transcriber is inside a macro")
	}
}

func TestRustMacroModelSkipsWhatItDoesNotModel(t *testing.T) {
	for name, src := range map[string]string{
		"two arms":     "macro_rules! m {\n    ($f:ident) => {\n        fn $f() {}\n    };\n    () => {\n    };\n}\nm!(a);\n",
		"expr kind":    "macro_rules! m {\n    ($f:expr) => {\n        fn x() {}\n    };\n}\nm!(a);\n",
		"repeat first": "macro_rules! m {\n    ($($f:ident),*, $g:ident) => {\n        fn x() {}\n    };\n}\nm!(a, b);\n",
	} {
		if m := rustMacros(map[string][]byte{"fixture.rs": []byte(src)}); len(m) != 0 {
			t.Errorf("%s: modeled", name)
		}
	}
}

func TestRustMacroFnCall(t *testing.T) {
	srcs := map[string][]byte{"fixture.rs": []byte(rustSharedMacro)}
	m := rustMacros(srcs)
	files := map[string][]string{"fixture.rs": strings.Split(rustSharedMacro, "\n")}
	probe := Edge{Callee: "fixture.rs:5:9 thru"}
	for text, want := range map[string]bool{
		"thru_int(a));": true,
		"thru_vec(a));": true,
		"other(a));":    false, // a name that no invocation binds to $f
		"thru(a));":     false, // the probe's own name is not bound
	} {
		if got := rustMacroFnCall(m, files, probe, text); got != want {
			t.Errorf("call %q: got %v, want %v", text, got, want)
		}
	}
	// a callee that is not a `fn $f` of a transcriber is not paired
	if rustMacroFnCall(m, files, Edge{Callee: "fixture.rs:14:15 flow"}, "thru_int(a)") {
		t.Error("a probe outside a transcriber was paired")
	}
}

// The resolver takes the shared macro's call as explicit, and a call of a name that is not bound stays implicit (an error: no kind claims it).
func TestRustResolveSharedMacro(t *testing.T) {
	src := []byte(rustSharedMacro)
	good := Edge{Callee: "fixture.rs:5:9 thru", Line: 17, Col: 10}
	out, err := ResolveRust(src, nil, []Edge{good})
	if err != nil || out[0].Implicit {
		t.Fatalf("shared macro call: %+v, %v", out, err)
	}
	bad := Edge{Callee: "fixture.rs:5:9 thru", Line: 18, Col: 10}
	if _, err := ResolveRust(src, nil, []Edge{bad}); err == nil {
		t.Fatal("a call of an unbound name was taken as explicit")
	}
}

const rustDispatchMacro = `use crate::rt::{p};

macro_rules! def_get {
    ($f:ident, $a:ident, $b:ident) => {
        fn $f(c: i64, name: &str) -> i64 {
            let _a = p("fixture.rs:5:9 get");
            match name {
                "alpha" => $a(c),
                "beta" => $b(c),
                _ => panic!("no such name"),
            }
        }
    };
}

def_get!(get_int, alpha_int, beta_int);

fn alpha_int(c: i64) -> i64 {
    let _a = p("fixture.rs:18:4 alpha_int");
    c
}

fn gamma(c: i64) -> i64 {
    let _a = p("fixture.rs:23:4 gamma");
    c
}
`

func TestRustResolveMetavariableCall(t *testing.T) {
	src := []byte(rustDispatchMacro)
	// `$a(c)` at line 8 is a call of the name that the invocation binds to $a
	out, err := ResolveRust(src, nil, []Edge{{Callee: "fixture.rs:18:4 alpha_int", Line: 8, Col: 28}})
	if err != nil || out[0].Implicit {
		t.Fatalf("$a(c): %+v, %v", out, err)
	}
	// the call through $b has no callee in the edges, but a callee that no invocation binds to $a is not explicit
	if _, err := ResolveRust(src, nil, []Edge{{Callee: "fixture.rs:23:4 gamma", Line: 8, Col: 28}}); err == nil {
		t.Fatal("a callee that $a is not bound to was taken as explicit")
	}
	// a callee bound to $a, called at a site that is not a metavariable call
	if _, err := ResolveRust(src, nil, []Edge{{Callee: "fixture.rs:18:4 alpha_int", Line: 7, Col: 13}}); err == nil {
		t.Fatal("a site that is no call was taken as explicit")
	}
}

func TestRustMatchCloseSkipsLiteralsAndComments(t *testing.T) {
	for name, s := range map[string]string{
		"string":        `{ "}" }`,
		"char quote":    `{ '"' }`,
		"char brace":    `{ '{' '}' }`,
		"char escape":   `{ '\'' '}' }`,
		"lifetime":      `{ fn f<'a>(x: &'a str) {} }`,
		"block comment": `{ /* } " */ }`,
		"nested block":  `{ /* a /* } */ } */ }`,
		"line comment":  "{ // }\n }",
	} {
		if got := rustMatchClose(s, 0); got != len(s)-1 {
			t.Errorf("%s: closes at %d, want %d", name, got, len(s)-1)
		}
	}
	if rustMatchClose(`{ '}' `, 0) != -1 || rustMatchClose(`{ /* } `, 0) != -1 {
		t.Error("an unclosed bracket was closed by a literal or a comment")
	}
}

func TestRustSplitArgsArrow(t *testing.T) {
	got := rustSplitArgs("a, fn(i64) -> i64, Vec<u8>")
	if len(got) != 3 || got[1] != "fn(i64) -> i64" || got[2] != "Vec<u8>" {
		t.Errorf("got %q", got)
	}
}

func TestRustMacroFnCallBadColumn(t *testing.T) {
	srcs := map[string][]byte{"fixture.rs": []byte(rustSharedMacro)}
	m := rustMacros(srcs)
	files := map[string][]string{"fixture.rs": strings.Split(rustSharedMacro, "\n")}
	for _, c := range []string{"fixture.rs:5:0 thru", "fixture.rs:0:9 thru"} {
		if rustMacroFnCall(m, files, Edge{Callee: c}, "thru_int(a)") {
			t.Errorf("%s was paired", c)
		}
	}
}

const rustRepeatMacro = `macro_rules! def_names {
    ($f:ident, $($n:literal),*) => {
        fn $f() -> &'static [&'static str] {
            let _a = p("fixture.rs:3:9 names");
            &[$($n),*]
        }
    };
}

def_names!(names_a, "v", "w");
def_names!(names_b, "x");
`

// A macro whose last matcher is a repetition `$($n:lit),*` is modeled: the plain `$f` is bound by every invocation, whatever the number of the repeated arguments.
func TestRustMacroRepetition(t *testing.T) {
	m := rustMacros(map[string][]byte{"fixture.rs": []byte(rustRepeatMacro)})
	if len(m) != 1 {
		t.Fatalf("modeled %d macros, want 1", len(m))
	}
	if got := m[0].bound("f"); len(got) != 2 || got[0] != "names_a" || got[1] != "names_b" {
		t.Errorf("$f is bound to %q", got)
	}
	files := map[string][]string{"fixture.rs": strings.Split(rustRepeatMacro, "\n")}
	probe := Edge{Callee: "fixture.rs:3:9 names"}
	if !rustMacroFnCall(m, files, probe, "names_a()[0]") || rustMacroFnCall(m, files, probe, "other()") {
		t.Error("the call of a bound name was not paired, or an unbound one was")
	}
}

func TestRustMacroRepetitionNotModeled(t *testing.T) {
	for name, src := range map[string]string{
		"repeat first":  "macro_rules! m {\n    ($($n:literal),*, $f:ident) => {\n        fn $f() {}\n    };\n}\nm!(1, a);\n",
		"repeat only":   "macro_rules! m {\n    ($($f:ident),*) => {\n        fn x() {}\n    };\n}\nm!(a);\n",
		"no quantifier": "macro_rules! m {\n    ($f:ident, $($n:literal),) => {\n        fn $f() {}\n    };\n}\nm!(a);\n",
	} {
		m := rustMacros(map[string][]byte{"fixture.rs": []byte(src)})
		if name != "repeat only" && len(m) != 0 {
			t.Errorf("%s: modeled", name)
		}
		for _, d := range m { // a repetition alone is read, but binds nothing
			if len(d.bound("f")) != 0 {
				t.Errorf("%s: $f bound", name)
			}
		}
	}
	// too few arguments for the plain parameters: the invocation is not bound
	short := "macro_rules! m {\n    ($f:ident, $($n:literal)+) => {\n        fn $f() {}\n    };\n}\nm!(a);\n"
	if m := rustMacros(map[string][]byte{"fixture.rs": []byte(short)}); len(m) != 1 || len(m[0].bound("f")) != 0 {
		t.Errorf("an invocation without the `+` repetition was bound")
	}
}
