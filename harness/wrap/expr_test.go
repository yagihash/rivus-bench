package wrap

import (
	"strings"
	"testing"
)

// text of an ExprBody's expression and the head's first byte, for a test
func parts(t *testing.T, src string, bs []ExprBody) (exprs, heads []string) {
	t.Helper()
	lines := strings.Split(src, "\n")
	for _, b := range bs {
		var e string
		if b.From.Line == b.To.Line {
			e = lines[b.From.Line-1][b.From.Off:b.To.Off]
		} else {
			e = lines[b.From.Line-1][b.From.Off:] + "\n"
			for l := b.From.Line + 1; l < b.To.Line; l++ {
				e += lines[l-1] + "\n"
			}
			e += lines[b.To.Line-1][:b.To.Off]
		}
		exprs = append(exprs, e)
		heads = append(heads, lines[b.Head.Line-1][b.Head.Off:][:1])
	}
	return
}

func eq(t *testing.T, got, want []string) {
	t.Helper()
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestScanRust(t *testing.T) {
	src := `fn main() {
    let a = xs.iter().map(|x| x + 1).collect::<Vec<_>>();
    let b = f(move |x, y| g(x, y), 2);
    let c = || h("a,b", ',', 'c');
    let d = |x: i32| -> i32 { x };
    let e = |x| {
        x
    };
    let f = |x| |y| x + y;
    let g = xs.map(|x| {
        let h = |z| z * 2; // not a , closure
        h(x)
    });
    let i = |x| x.parse::<HashMap<K, V>>().unwrap();
    let j = |x| match x {
        1 => 2,
        _ => 3,
    };
    let k = a || b;
    let l = |s: &'a str| s.len() > 1 || r#"|x| ,"#.is_empty();
    let m = k(|x|
        x
            + 1,
    );
}
`
	bs, err := ScanRust([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	ex, heads := parts(t, src, bs)
	eq(t, ex, []string{
		"x + 1", "g(x, y)", `h("a,b", ',', 'c')`, "|y| x + y", "x + y", "z * 2",
		"x.parse::<HashMap<K, V>>().unwrap()", "match x {\n        1 => 2,\n        _ => 3,\n    }",
		`s.len() > 1 || r#"|x| ,"#.is_empty()`, "x\n            + 1",
	})
	eq(t, heads, []string{"|", "m", "|", "|", "|", "|", "|", "|", "|", "|"})
}

func TestScanRustEdits(t *testing.T) {
	src := "fn f() {\n    let a = xs.map(move |x| x\n        + g(x));\n    let b = |x| |y| x + y;\n}\n"
	bs, err := ScanRust([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	var edits []Edit
	for i, b := range bs {
		edits = append(edits, b.RustEdits(string(rune('a'+i)))...)
	}
	out, m, err := Apply([]byte(src), edits)
	if err != nil {
		t.Fatal(err)
	}
	want := "fn f() {\n    let a = xs.map(move |x| { let _a = p(\"a\").guard(); x\n        + g(x) });\n" +
		"    let b = |x| { let _a = p(\"b\").guard(); |y| { let _a = p(\"c\").guard(); x + y } };\n}\n"
	if string(out) != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
	// `g` on the third line moved by the text inserted before it on its line: none
	if col, err := m.Back(3, 11); err != nil || col != 11 {
		t.Errorf("Back = %d, %v", col, err)
	}
	// `x` of `x + y` in the inner closure of line 4 is at 4+len(texts) in the wrapped line
	w := strings.Index(strings.Split(want, "\n")[3], "x + y")
	if col, err := m.Back(4, w+1); err != nil || col != strings.Index("    let b = |x| |y| x + y;", "x + y")+1 {
		t.Errorf("Back = %d, %v", col, err)
	}
}

// A raw identifier is a word, and a match arm with a leading `|` is no closure; a closure next to an arm still is one.
func TestScanRustRawIdentAndLeadingBar(t *testing.T) {
	src := `fn main() {
    let r#type = f(|r#fn| r#fn + 1);
    match x {
        | A | B => 1,
        | C => g(|y| y),
        r#match => 3,
    }
    let k = h(|z| z, 2);
}
`
	bs, err := ScanRust([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	ex, _ := parts(t, src, bs)
	eq(t, ex, []string{"r#fn + 1", "y", "z"})
}

func TestScanRustErrors(t *testing.T) {
	for name, src := range map[string]string{
		"no end":          "fn f() { let a = |x| x\n",
		"empty":           "fn f() { g(|x| ) }\n",
		"no body":         "fn f() { let a = |x|",
		"open comment":    "fn f() { /* \n",
		"open string":     "fn f() { \"a\n",
		"open turbofish":  "fn f() { let a = |x| g::<A, B(x); }\n",
		"open raw string": "fn f() { r#\"a\" }\n",
	} {
		if _, err := ScanRust([]byte(src)); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestScanDart(t *testing.T) {
	src := `class C {
  int get g => 1 + 2;
  int f(int a) => a * 2;
  bool operator ==(Object o) => o is C;
  T id<T>(T x) => x;
  C.make() : v = 0;
  factory C.of() => C.make();
}
int top(int a) =>
    a +
        1;
void main() {
  var a = xs.map((x) => x + 1).toList();
  var b = (int x, int y) => x < y;
  var c = f((x) => g(x, 'a,b ${h('=,')}'), 2);
  var d = (x) => (y) => x + y;
  var e = switch (n) { 1 => 'a', 2 => (x) => x, _ => foo((z) => z) };
  var f = () async => await g();
  var g = [(x) => x, 1];
  var h = {'k': (x) => x};
  print(/* => */ 'x'); // => y
  var r = r'$ => ${';
}
`
	bs, err := ScanDart([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	ex, heads := parts(t, src, bs)
	eq(t, ex, []string{
		"1 + 2", "a * 2", "o is C", "x", "C.make()", "a +\n        1",
		"x + 1", "x < y", "g(x, 'a,b ${h('=,')}')", "(y) => x + y", "x + y",
		"x", "z", "await g()", "x", "x",
	})
	eq(t, heads, []string{"g", "f", "o", "i", "o", "t", "(", "(", "(", "(", "(", "(", "(", "(", "(", "("})
	if !bs[13].Async || bs[12].Async {
		t.Error("async flags")
	}
	if !bs[2].Closure && bs[0].Closure || !bs[6].Closure {
		t.Error("closure flags")
	}
}

func TestScanDartEdits(t *testing.T) {
	src := "int f(int a) =>\n    a +\n        1;\nvar g = h((x) => x, 2);\n"
	bs, err := ScanDart([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	var edits []Edit
	for i, b := range bs {
		edits = append(edits, b.DartEdits(string(rune('a'+i)))...)
	}
	out, m, err := Apply([]byte(src), edits)
	if err != nil {
		t.Fatal(err)
	}
	want := "int f(int a) =>\n    px(p('a'), () => a +\n        1);\nvar g = h((x) => px(p('b'), () => x), 2);\n"
	if string(out) != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
	w := strings.Index(strings.Split(want, "\n")[3], ", 2") + 1
	if col, err := m.Back(4, w); err != nil || col != strings.Index("var g = h((x) => x, 2);", ", 2")+1 {
		t.Errorf("Back = %d, %v", col, err)
	}
}

func TestScanDartErrors(t *testing.T) {
	for name, src := range map[string]string{
		"generics with a comma":  "var a = f((x) => Map<String, int>.of(x), 1);\n",
		"arrow in interpolation": "var a = 'x ${(y) => y}';\n",
		"no end":                 "int f() => 1\n",
		"empty":                  "var a = f(() => );\n",
		"open string":            "var a = 'x;\n",
		"unknown head":           "var a = 1 => 2;\n",
	} {
		if _, err := ScanDart([]byte(src)); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
	// a comparison is not a generic
	if _, err := ScanDart([]byte("var a = f((x) => x < y, z);\n")); err != nil {
		t.Error(err)
	}
}

// An expression that is only a literal is not empty.
func TestScanLiteralBody(t *testing.T) {
	src := "String f() => '$a=$b';\nvar g = f(() => \"x\");\n"
	bs, err := ScanDart([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	ex, _ := parts(t, src, bs)
	eq(t, ex, []string{"'$a=$b'", `"x"`})
	rs := "fn f() { g(|x| \"a\", |y| 'c'); }\n"
	bs, err = ScanRust([]byte(rs))
	if err != nil {
		t.Fatal(err)
	}
	ex, _ = parts(t, rs, bs)
	eq(t, ex, []string{`"a"`, "'c'"})
}

// The cases of a switch statement have no arms: a function there is found. A switch that may be either is an error.
func TestScanDartSwitchStatement(t *testing.T) {
	src := "void m(int v) {\n  switch (v) {\n    case 1:\n      var f = (x) => x + 1;\n      int g(int x) => x;\n  }\n  var s = switch (v) { 1 => 'a', _ => 'b' };\n}\n"
	bs, err := ScanDart([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	ex, _ := parts(t, src, bs)
	eq(t, ex, []string{"x + 1", "x"})
	for _, src := range []string{
		"void m(int v) {\n  if (v > 0) {} else switch (v) { case 1: var f = (x) => x + 1; }\n}\n",
		"void m(int v) {\n  do switch (v) { case 1: var f = (x) => x + 1; } while (false);\n}\n",
	} {
		bs, err := ScanDart([]byte(src))
		if err != nil || len(bs) != 1 {
			t.Errorf("%q: %v %v", src, bs, err)
		}
	}
	if _, err := ScanDart([]byte("void m(int v) {\n  case 1: switch (v) { 1 => 2 }\n}\n")); err == nil {
		t.Error("an ambiguous switch: want an error")
	}
}
