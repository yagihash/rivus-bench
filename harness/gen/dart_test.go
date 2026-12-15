package gen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/table"
)

func TestFillProbes(t *testing.T) {
	src := "class T {\n  int m(int a) {\n    {{P}}\n    return a;\n  }\n  bool operator ==(Object o) {\n    {{Q}}\n    return true;\n  }\n}\n"
	src = strings.Replace(src, "{{P}}", probe("T.m"), 1)
	src = strings.Replace(src, "{{Q}}", probe("T.==", "=="), 1)
	out, errs := FillProbes([]byte(src))
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	a, b := strings.Split(src, "\n"), strings.Split(string(out), "\n")
	if len(a) != len(b) {
		t.Fatal("line count moved")
	}
	for _, w := range []string{"    p('fixture.dart:2:7 T.m');\n", "    p('fixture.dart:6:17 T.==');\n"} {
		if !strings.Contains(string(out), w) {
			t.Errorf("missing %s in\n%s", w, out)
		}
	}
}

// The token of a constructor's probe is searched in its declaration, not in the calls of its initializer list.
func TestFillProbesInitializerList(t *testing.T) {
	src := "class D extends B {\n  D.other(int v)\n      : super.other(\n            v) {\n" + probe("D.other", "other") + "\n    t(1);\n  }\n}\n"
	out, errs := FillProbes([]byte(src))
	if len(errs) > 0 || !strings.Contains(string(out), "p('fixture.dart:2:5 D.other')") {
		t.Errorf("%v\n%s", errs, out)
	}
}

// The initializer list may start on the line after the header's last parameter: `:` ends the header.
func TestFillProbesInitializerListColonOwnLine(t *testing.T) {
	src := "class D extends B {\n  D.other(int v) :\n      super.other(v) {\n" + probe("D.other", "other") + "\n    t(1);\n  }\n}\n"
	out, errs := FillProbes([]byte(src))
	if len(errs) > 0 || !strings.Contains(string(out), "p('fixture.dart:2:5 D.other')") {
		t.Errorf("%v\n%s", errs, out)
	}
}

// A string literal before the token on the initializer-colon line does not shift the column.
func TestFillProbesStringBeforeToken(t *testing.T) {
	src := "class D extends B {\n  D([String s = 'abcdefgh', int v2 = 0]) : super(v2) {\n" + probe("D", "v2") + "\n    t(1);\n  }\n}\n"
	out, errs := FillProbes([]byte(src))
	if len(errs) > 0 || !strings.Contains(string(out), "p('fixture.dart:2:33 D')") {
		t.Errorf("%v\n%s", errs, out)
	}
	if rawOffset("a('xyz') : b", 6) != 9 {
		t.Error("rawOffset")
	}
}

// The token is searched in the code only: a string literal before the parameter that holds it does not match.
func TestFillProbesTokenInStringBeforeParameter(t *testing.T) {
	src := "class D extends B {\n  D([String s = 'v2', int v2 = 0]) : super(v2) {\n" + probe("D", "v2") + "\n    t(1);\n  }\n}\n"
	out, errs := FillProbes([]byte(src))
	if len(errs) > 0 || !strings.Contains(string(out), "p('fixture.dart:2:27 D')") {
		t.Errorf("%v\n%s", errs, out)
	}
}

// A case label's or a map key's colon above the declaration is not the initializer colon.
func TestFillProbesColonAboveDeclaration(t *testing.T) {
	for name, c := range map[string]struct{ src, want string }{
		"map entry":            {"final m = {\n  'a': () {\n" + probe("m.a", "()") + "\n  },\n};\n", "p('fixture.dart:2:8 m.a')"},
		"case label":           {"void f(int x) {\n" + probe("f", "f") + "\n  switch (x) {\n    case 1:\n      void g() {\n" + probe("g", "g") + "\n      }\n  }\n}\n", "p('fixture.dart:5:12 g')"},
		"object pattern label": {"void f(Object x) {\n" + probe("f", "f") + "\n  switch (x) {\n    case P():\n      void g() {\n" + probe("g", "g") + "\n      }\n  }\n}\n", "p('fixture.dart:5:12 g')"},
		"default label":        {"void f(int x) {\n" + probe("f", "f") + "\n  switch (x) {\n    default:\n      void g() {\n" + probe("g", "g") + "\n      }\n  }\n}\n", "p('fixture.dart:5:12 g')"},
	} {
		out, errs := FillProbes([]byte(c.src))
		if len(errs) > 0 || !strings.Contains(string(out), c.want) {
			t.Errorf("%s: %v\n%s", name, errs, out)
		}
	}
}

func TestFillProbesErrors(t *testing.T) {
	for name, src := range map[string]string{
		"token missing":    "void f() {\n" + probe("g") + "\n}\n",
		"not a decl":       "void f() =>\n" + probe("f") + "\n",
		"not alone":        "void f() {\n  x(); " + probe("f") + "\n}\n",
		"missing probe":    "void f() {\n  g();\n}\n",
		"missing in class": "class A {\n  int get x {\n    return 1;\n  }\n}\n",
		"arrow function":   "int f(int a) => a + 1;\n",
		"arrow getter":     "class A {\n  int get x => 1;\n}\n",
		"arrow async":      "Future<int> f() async => 1;\n",
		"arrow closure":    "void f() {\n" + probe("f") + "\n  var g = (int a) => a;\n}\n",
		"closure":          "void f() {\n" + probe("f") + "\n  var g = (int a) {\n    return a;\n  };\n}\n",
		"closure arg":      "void f() {\n" + probe("f") + "\n  l.sort((a, b) {\n    return a - b;\n  });\n}\n",
		"async closure":    "void f() {\n" + probe("f") + "\n  g(() async {\n    return;\n  });\n}\n",
		"constructor":      "class A {\n  A(int x) : y = x {\n    z();\n  }\n}\n",
		"setter":           "class A {\n  set x(int v) {\n    z();\n  }\n}\n",
	} {
		if _, errs := FillProbes([]byte(src)); len(errs) == 0 {
			t.Errorf("%s: want an error", name)
		}
	}
	// A probed closure and getter are fine; so is "=>" in a string or comment.
	cl := "void f() {\n" + probe("f") + "\n  l.sort((a, b) {\n" + probe("cmp", "(") + "\n    return a - b; // (x) => y\n  });\n  s('=> a');\n}\n"
	if _, errs := FillProbes([]byte(cl)); len(errs) != 0 {
		t.Errorf("%v", errs)
	}
	// Not functions: switch-expression arms, switch expressions, labeled and await-for loops.
	for name, src := range map[string]string{
		"object pattern":  "String f(Object o) {\n" + probe("f") + "\n  return switch (o) {\n    Foo() => 'a',\n    (1, 2) => 'b',\n    _ => 'c'\n  };\n}\n",
		"assigned switch": "void f(Object o) {\n" + probe("f") + "\n  final v = switch (o) {\n    1 => 2,\n    _ => 3\n  };\n}\n",
		"labeled loop":    "void f() {\n" + probe("f") + "\n  outer: for (;;) {\n    break outer;\n  }\n}\n",
		"await for":       "Future<void> f(Stream<int> s) async {\n" + probe("f") + "\n  await for (final x in s) {\n    t(x);\n  }\n}\n",
	} {
		if _, errs := FillProbes([]byte(src)); len(errs) != 0 {
			t.Errorf("%s: %v", name, errs)
		}
	}
	// ... but an arrow after a switch expression is still a function.
	if _, errs := FillProbes([]byte("int f(Object o) {\n" + probe("f") + "\n  final v = switch (o) {\n    _ => 1\n  };\n  return v;\n}\nint g() => 1;\n")); len(errs) != 1 {
		t.Errorf("%v", errs)
	}
	ok := "void f() {\n" + probe("f") + "\n  if (d()) {\n  } else if (d()) {\n  }\n}\n"
	if _, errs := FillProbes([]byte(ok)); len(errs) != 0 {
		t.Errorf("%v", errs)
	}
}

// A name with a `$` (a generator's `_$CellFromJson`) is one name: `x$t(` is a call of x$t, not of t.
func TestCheckDartDollarName(t *testing.T) {
	if errs := CheckDart([]byte("void f() {\n  var x = _$A(1) + y$t(2);\n}\n")); len(errs) != 1 || !strings.Contains(errs[0], ":2:") {
		t.Errorf("two calls on one line, got %v", errs)
	}
	if errs := CheckDart([]byte("void f() {\n  var x = _$A(t(1));\n}\n")); len(errs) != 0 {
		t.Errorf("one call and t: %v", errs)
	}
}

func TestCheckDart(t *testing.T) {
	if errs := CheckDart([]byte("void f() {\n  g(1, 'a(b)'); // h()\n  if (d()) {}\n}\n")); len(errs) != 0 {
		t.Errorf("%v", errs)
	}
	if errs := CheckDart([]byte("void f() {\n  var x = g() + h();\n}\n")); len(errs) != 1 || !strings.Contains(errs[0], ":2:") {
		t.Errorf("%v", errs)
	}
	if errs := CheckDart([]byte(strings.Repeat("if (d()) {}\n", 7))); len(errs) != 1 || !strings.Contains(errs[0], "7 d()") {
		t.Errorf("%v", errs)
	}
}

func TestCheckDartLoops(t *testing.T) {
	has := func(src, want string) {
		t.Helper()
		errs := CheckDart([]byte(src))
		if want == "" && len(errs) != 0 || want != "" && (len(errs) != 1 || !strings.Contains(errs[0], want)) {
			t.Errorf("%q: %v (want %q)", src, errs, want)
		}
	}
	// 3 sites in a loop count 6; a 4th outside makes 7.
	has("for (var i = 0; i < 2; i++) {\n  if (d()) {}\n  if (d()) {}\n  if (d()) {}\n}\n", "")
	has("if (d()) {}\nfor (var i = 0; i < 2; i++) {\n  if (d()) {}\n  if (d()) {}\n  if (d()) {}\n}\n", "7 d()")
	// nesting multiplies, and a block inside a loop is still in it
	has("for (;;) {\n  while (x) {\n    if (d()) {}\n  }\n}\n", "")
	has("for (;;) {\n  while (x) {\n    if (d()) {}\n    if (d()) {}\n  }\n}\n", "8 d()")
	has("for (;;) {\n  if (x) {\n    if (d()) {}\n  } else {\n    if (d()) {}\n  }\n  if (d()) {}\n}\n", "")
	has("for (;;) {\n  if (x) {\n    if (d()) {}\n  }\n  if (d()) {}\n}\nif (d()) {}\nif (d()) {}\n", "")
	has("for (;;) {\n  if (x) {\n    if (d()) {}\n  }\n  if (d()) {}\n}\nif (d()) {}\nif (d()) {}\nif (d()) {}\n", "d() calls per run")
	has("await for (final x in s) {\n  if (d()) {}\n  if (d()) {}\n  if (d()) {}\n}\n", "")
	has("await for (final x in s) {\n  if (d()) {}\n  if (d()) {}\n  if (d()) {}\n  if (d()) {}\n}\n", "8 d()")
	// `} while (d());` after a for body is not a do-while tail
	has("for (;;) {\n  t(1);\n}\nwhile (d());\n", "loop body must be a block")
	// the loop header and a do-while condition run once per iteration
	has("for (var i = 0; d(); i++) {\n  if (d()) {}\n}\nif (d()) {}\nif (d()) {}\nif (d()) {}\n", "d() calls per run")
	has("do {\n  t(1);\n} while (d());\nif (d()) {}\nif (d()) {}\nif (d()) {}\nif (d()) {}\n", "")
	has("do {\n  t(1);\n} while (d());\nif (d()) {}\nif (d()) {}\nif (d()) {}\nif (d()) {}\nif (d()) {}\n", "d() calls per run")
	has("outer: for (;;) {\n  if (d()) {}\n  if (d()) {}\n  if (d()) {}\n  if (d()) {}\n}\n", "d() calls per run")
	has("for (;;) { if (d()) {} }\nif (d()) {}\nif (d()) {}\nif (d()) {}\nif (d()) {}\n", "")
	// braces in strings and comments do not count; a brace-less loop body is rejected
	has("for (;;) {\n  s('}');\n}\nif (d()) {}\nif (d()) {}\nif (d()) {}\nif (d()) {}\nif (d()) {}\nif (d()) {}\n", "")
	has("for (;;)\n  t(1);\n", "loop body must be a block")
}

func TestCountDart(t *testing.T) {
	d, m, _ := CountDart([]byte("t(1);\nif (d()) { t(2); } // d() t(3)\n"))
	if d != 1 || m != 2 {
		t.Errorf("d=%d t=%d", d, m)
	}
}

// The runtime package's constraint is written by hand; the language version in package_config.json comes from DartSDK, so they must agree.
func TestRuntimePubspecMatchesDartSDK(t *testing.T) {
	g, err := os.ReadFile("../rt/dart/pubspec.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if got := pubspecSDK(string(g)); got != DartSDK {
		t.Errorf("DartSDK %s differs from harness/rt/dart/pubspec.yaml (%q)", DartSDK, got)
	}
}

// pubspecSDK returns the value of `sdk:` under `environment:`, without quotes, comment and \r.
func pubspecSDK(s string) string {
	in := false
	for _, l := range strings.Split(s, "\n") {
		l = strings.TrimRight(l, "\r")
		if l != "" && l[0] != ' ' && l[0] != '\t' && l[0] != '#' {
			in = strings.TrimSpace(l) == "environment:"
			continue
		}
		if k, v, ok := strings.Cut(strings.TrimSpace(l), ":"); in && ok && k == "sdk" {
			if i := strings.Index(v, " #"); i >= 0 {
				v = v[:i]
			}
			return strings.Trim(strings.TrimSpace(v), `"'`)
		}
	}
	return ""
}

func TestPubspecSDK(t *testing.T) {
	for _, s := range []string{"environment:\n  sdk: ^3.1.0\n", "environment:\r\n  sdk: \"^3.1.0\"\r\n", "name: x\nenvironment:\n  sdk: '^3.1.0' # c\n"} {
		if got := pubspecSDK(s); got != "^3.1.0" {
			t.Errorf("%q: %q", s, got)
		}
	}
	if got := pubspecSDK("sdk: ^1\nenvironment:\n  flutter: 1\n"); got != "" {
		t.Errorf("outside environment: %q", got)
	}
}

func TestPubspecMatchesGrammar(t *testing.T) {
	g, err := os.ReadFile("../../grammar/dart/pubspec.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(g), "sdk: "+DartSDK) {
		t.Errorf("DartSDK %s differs from grammar/dart/pubspec.yaml", DartSDK)
	}
}

func TestVariants(t *testing.T) {
	m := table.Meaning{Slots: []string{"A", "COND", "U", "SINK"}, Control: "U", Body: []string{"var x = {A};", "if ({COND} > 0) {", "  x = 1;", "}", "{SINK}(x);"},
		Flows: []table.Flow{{ID: "a-b", From: "A", To: "SINK", Via: "assign"}}}
	vs := Variants(m)
	if len(vs) != 2 || !strings.Contains(vs[0], "void flow_a_b() {\n  @@PROBE flow_a_b|flow_a_b@@\n  var x = source();\n  if (20 > 0) {") ||
		!strings.Contains(vs[0], "  sink(x);\n}\n") || !strings.HasPrefix(vs[1], "void ctrl_1() {") {
		t.Errorf("variants: %q", vs)
	}
	_, errs := buildDart([]byte("void fixture() {\n  "+probe("fixture")+"\n}\n"), vs)
	if len(errs) != 0 {
		t.Errorf("buildDart: %v", errs)
	}
	if d, _, _ := CountDart([]byte("if (d()) {}\n" + FlowMarker + "\nif (d()) {}\n")); d != 1 {
		t.Errorf("CountDart counted %d d() sites past the marker", d)
	}
}

func TestVariantsString(t *testing.T) {
	m := table.Meaning{Slots: []string{"A", "B", "U", "SINK"}, Control: "U", Body: []string{"var x = {B};", "x = {A};", "{SINK}(x);", "var u = {U};"},
		Flows: []table.Flow{{ID: "a", From: "A", To: "SINK", Via: "assign", Type: "string"}}}
	vs := Variants(m)
	if len(vs) != 2 || !strings.Contains(vs[0], "var x = \"c20\";\n  x = sourceString();\n  sinkString(x);\n  var u = \"c30\";") ||
		!strings.Contains(vs[1], "x = \"c10\";") || !strings.Contains(vs[1], "var u = sourceString();") || !strings.Contains(vs[1], "sinkString(x);") {
		t.Errorf("string variants (the control is a string variant too): %q", vs)
	}
}

func TestVariantsPlaceholders(t *testing.T) {
	m := table.Meaning{Slots: []string{"A", "S", "SINK", "U"}, Control: "U", IntSlots: []string{"S"},
		Body:  []string{"{TYPE} z = {ZERO}; var m = {MARK}; var s = {S}; var a = {A};", "{SINK}(z);"},
		Flows: []table.Flow{{ID: "a", From: "A", To: "SINK", Via: "assign", Type: "string"}, {ID: "s", From: "S", To: "SINK", Via: "control", Type: "int", SinkType: "string"}}}
	vs := Variants(m)
	if !strings.Contains(vs[0], `String z = ""; var m = "mark"; var s = 20; var a = sourceString();`) || !strings.Contains(vs[1], "var s = source(); var a = \"c10\";") ||
		!strings.Contains(vs[2], "var s = 20; var a = \"c10\";") || !strings.Contains(vs[0], "sinkString(z);") {
		t.Errorf("placeholders and int slots: %q", vs)
	}
	i := table.Meaning{Slots: []string{"A", "SINK", "U"}, Control: "U", Body: []string{"{TYPE} z = {ZERO}; var m = {MARK};"}, Flows: []table.Flow{{ID: "a", From: "A", To: "SINK", Via: "assign"}}}
	if v := Variants(i)[0]; !strings.Contains(v, "int z = 0; var m = -5;") {
		t.Errorf("int placeholders: %q", v)
	}
	if v := VariantsOf("go", m)[0]; !strings.Contains(v, `var z string = ""`) && !strings.Contains(v, "string z") {
		t.Errorf("Go type name: %q", v)
	}
}

func TestFillProbesExpressionBody(t *testing.T) {
	src := "int f(int a) => (" + eprobe("f") + ", a + 1).$2;\nvar g = (int a) => (" + eprobe("func-lit", "(int a)") + ", a).$2;\n"
	out, errs := FillProbes([]byte(src))
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	want := "int f(int a) => a + 1; // @p 16-21 fixture.dart:1:5 f\nvar g = (int a) => a; // @p 19-20 fixture.dart:2:9 func-lit\n"
	if string(out) != want {
		t.Errorf("got  %q\nwant %q", out, want)
	}
	for name, src := range map[string]string{
		"token after the probe": "int f(int a) => (" + eprobe("f", "a + 1") + ", a + 1).$2;\n",
		"not a function":        "var x = (" + eprobe("f") + ", 1);\n",
		"two probes":            "int f() => (" + eprobe("f") + ", () => (" + eprobe("g") + ", 1).$2).$2;\n",
		"a comment":             "int f() => (" + eprobe("f") + ", 1).$2; // x\n",
	} {
		if _, errs := FillProbes([]byte(src)); len(errs) == 0 {
			t.Errorf("%s: want an error", name)
		}
	}
}

// The declaration of a constructor with an initializer list spans lines (one call per line):
// the probe takes its position from the name on the first line.
func TestFillProbesMultiLineHeader(t *testing.T) {
	src := "class T {\n  T(int v)\n      : a = f(),\n        b = g() {\n    " + probe("T") + "\n  }\n}\n"
	out, errs := FillProbes([]byte(src))
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if !strings.Contains(string(out), "p('fixture.dart:2:3 T');") {
		t.Errorf("wrong position:\n%s", out)
	}
	// The header stops at the line that ends the previous member.
	bad := "class T {\n  int x = 1;\n      : a = f() {\n    " + probe("T") + "\n  }\n}\n"
	if _, errs := FillProbes([]byte(bad)); len(errs) == 0 {
		t.Error("a token on a line of another member was found")
	}
}

// The record of an expression probe ends at its own parenthesis, not at a later `).$2`.
func TestFillProbesRecordEnd(t *testing.T) {
	src := "int f(int a) => (" + eprobe("f") + ", g(a, ')')).$2 + (1, 2).$2;\n"
	out, errs := FillProbes([]byte(src))
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	want := "int f(int a) => g(a, ')') + (1, 2).$2; // @p 16-25 fixture.dart:1:5 f\n"
	if string(out) != want {
		t.Errorf("got  %q\nwant %q", out, want)
	}
	if _, errs := FillProbes([]byte("int f() => (" + eprobe("f") + ", 1);\n")); len(errs) == 0 {
		t.Error("a record without .$2 must fail")
	}
}

func TestFillProbesSwitchArms(t *testing.T) {
	arm := func(rest string) string {
		return "int f(int a) {\n  " + probe("f") + "\n  return switch (a) {\n    " + rest + "\n  };\n}\n"
	}
	if _, errs := FillProbes([]byte(arm("_ => a,"))); len(errs) != 0 {
		t.Errorf("an arm's own => is no function: %v", errs)
	}
	if _, errs := FillProbes([]byte(arm("_ => (x) => x,"))); len(errs) == 0 {
		t.Error("a closure with an expression body in an arm needs an eprobe")
	}
	ok := arm("_ => (int x) => (" + eprobe("func-lit", "(int x)") + ", x).$2,")
	if _, errs := FillProbes([]byte(ok)); len(errs) != 0 {
		t.Errorf("probed closure in an arm: %v", errs)
	}
	// a labeled switch statement is not a switch expression: its => closures need probes
	lbl := "void f(int a) {\n  " + probe("f") + "\n  lbl: switch (a) {\n    case 1:\n      var g = (int x) => x;\n  }\n}\n"
	if _, errs := FillProbes([]byte(lbl)); len(errs) == 0 {
		t.Error("a closure in a labeled switch statement needs an eprobe")
	}
}

func TestCheckDartUnsupported(t *testing.T) {
	for _, l := range []string{"/* c */ t(1);", "var s = '''a''';", `var s = """a""";`, `var s = 'a${m['k']}';`} {
		if errs := CheckDart([]byte(l)); len(errs) == 0 {
			t.Errorf("%q: want an error", l)
		}
	}
	if errs := CheckDart([]byte("var s = 'a${m}'; // x\n")); len(errs) != 0 {
		t.Errorf("plain interpolation: %v", errs)
	}
}

// A class header with a primary constructor ends in `) {` but is not a function body; the
// constructor's body is the `this : ... {` member, which takes the probe.
func TestFillProbesPrimaryConstructor(t *testing.T) {
	src := "class Q(final int x) {\n  this : assert(x > 0) {\n    " + probe("Q", "this") + "\n  }\n}\n"
	out, errs := FillProbes([]byte(src))
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if !strings.Contains(string(out), "p('fixture.dart:2:3 Q');") {
		t.Errorf("wrong position:\n%s", out)
	}
}

func TestVariantsDeclsAsync(t *testing.T) {
	m := table.Meaning{Slots: []string{"A", "U", "SINK"}, Control: "U", Async: true,
		Decls: []string{"class C{V} {}"}, Body: []string{"final c = C{V}();", "{SINK}({A});"},
		Flows: []table.Flow{{ID: "a-b", From: "A", To: "SINK", Via: "x"}}}
	vs := Variants(m)
	if len(vs) != 2 || !strings.HasPrefix(vs[0], "class Cflow_a_b {}\n\nFuture<void> flow_a_b() async {") || !strings.Contains(vs[1], "class Cctrl_1 {}") ||
		variantName(vs[0]) != "flow_a_b" || variantName(vs[1]) != "ctrl_1" {
		t.Errorf("variants: %q", vs)
	}
	m.Decls = []string{"class C {}"}
	if vs = Variants(m); strings.Count(strings.Join(vs, ""), "class C {}") != 1 {
		t.Errorf("shared decls written more than once: %q", vs)
	}
}

// No committed Dart fixture holds the end-recording wrapper, and each has at least one probe.
func TestCommittedDartFixturesAreWrapperFree(t *testing.T) {
	files, _ := filepath.Glob("../../fixtures/dart/*/fixture.dart")
	if len(files) == 0 {
		t.Fatal("no committed Dart fixtures found")
	}
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if errs := Wrapped(src); len(errs) > 0 {
			t.Errorf("%s: %v", f, errs)
		}
		if !strings.Contains(string(src), "p('") {
			t.Errorf("%s has no probe", f)
		}
	}
	if len(Wrapped([]byte("void f() {\n  final $a = p('x'); try {\n}\n"))) != 1 || len(Wrapped([]byte("int f() => px(p('x'), () => 1);\n"))) != 1 {
		t.Error("the wrapper was not detected")
	}
}

func TestVariantsLiteralSink(t *testing.T) {
	m := table.Meaning{Slots: []string{"A", "SINK", "U"}, Control: "U", Body: []string{"var x = {A};", "sink(x);"},
		Flows: []table.Flow{{ID: "a", From: "A", To: "SINK", Via: "assign", Type: "string"}}}
	if vs := Variants(m); !strings.Contains(vs[0], "  sinkString(x);") || strings.Contains(vs[0], "sinkStringString") {
		t.Errorf("a literal sink( of a string variant is the string sink: %q", vs[0])
	}
}

func TestFillProbesFileNamesTheFile(t *testing.T) {
	src := "int f() {\n  @@PROBE f|f@@\n  return 1;\n}\n"
	out, errs := FillProbesFile([]byte(src), "sub/fixture.dart")
	if len(errs) != 0 || !strings.Contains(string(out), "p('sub/fixture.dart:1:") {
		t.Errorf("errs %v, out %s", errs, out)
	}
}

// A program (not a fixture) may write `=>` without an expression probe: the take wraps it.
func TestFillProbesProgramAllowsArrow(t *testing.T) {
	src := "int twice(int a) => a * 2;\n"
	if _, errs := FillProbes([]byte(src)); len(errs) == 0 {
		t.Error("a fixture: want an error")
	}
	if out, errs := FillProbesProgram([]byte(src), "a.dart"); len(errs) != 0 || string(out) != src {
		t.Errorf("a program: %q %v", out, errs)
	}
}
