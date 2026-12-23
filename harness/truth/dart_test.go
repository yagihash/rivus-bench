package truth

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"github.com/yagihash/rivus-bench/harness/table"
)

const dartSrc = `void f() {
  g();
  var s = '$x';
  a.b<int>(1);
}
`

func TestResolveDartExplicitAndFailures(t *testing.T) {
	edges := []Edge{
		{Line: 2, Callee: "fixture.dart:9:6 g", Col: 3},
		{Line: 4, Callee: "fixture.dart:9:6 T.b", Col: 5},
	}
	res, err := ResolveDart([]byte(dartSrc), nil, edges)
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 2 || res[0].Implicit || res[1].Implicit || res[1].Col != 5 {
		t.Fatalf("%+v", res)
	}
	// an implicit call needs a listed kind, and a listed kind needs an observed call
	if _, err := ResolveDart([]byte(dartSrc), nil, []Edge{{Line: 3, Callee: "fixture.dart:9:6 toString", Via: "std", ViaEntry: "String.toString", Col: 11}}); err == nil {
		t.Error("an implicit call with no listed kind passed")
	}
	if _, err := ResolveDart([]byte(dartSrc), []string{"nope"}, nil); err == nil {
		t.Error("an unknown kind passed")
	}
	dartConstructs["t-getter"] = func(text string, _ dartEdge) bool { return strings.HasPrefix(text, "'$x'") }
	defer delete(dartConstructs, "t-getter")
	if _, err := ResolveDart([]byte(dartSrc), []string{"t-getter"}, nil); err == nil {
		t.Error("a listed kind that is not observed passed")
	}
	res, err = ResolveDart([]byte(dartSrc), []string{"t-getter"}, []Edge{{Line: 3, Callee: "fixture.dart:9:6 T.toString", Via: "std", ViaEntry: "StringBuffer.write", Col: 11}})
	if err != nil || !res[0].Implicit || res[0].Kind != "t-getter" || res[0].Col != 11 {
		t.Fatalf("%+v %v", res, err)
	}
}

func dartRuns(marks []int, end string, ans ...bool) rt.Run {
	lines := make([]int, len(marks))
	for i := range lines {
		lines[i] = 3 // inside f
	}
	return rt.Run{Marks: marks, Lines: lines, End: end, Answered: ans, Calls: []rt.Call{{Callee: "fixture.dart:1:6 f"}}, Acts: []rt.Act{{Callee: "fixture.dart:1:6 f", End: end}}}
}

var dartFSrc = ("void f() {\n  p('fixture.dart:1:6 f');\n  t(1);\n}\n")

func TestDartFixtureModes(t *testing.T) {
	a := []rt.Run{dartRuns([]int{1}, "throw", false), dartRuns([]int{1, 2}, "return", true)}
	cfg, _, err := Fixture(DartLang, "x--y", dartFSrc, table.Row{}, [][]rt.Run{a, a})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(cfg), "modes") {
		t.Errorf("equal modes recorded as modes: %s", cfg)
	}
	b := []rt.Run{{Marks: []int{1, 2}, Lines: []int{3, 3}, End: "return", Answered: []bool{}, Calls: a[0].Calls, Acts: []rt.Act{{Callee: "fixture.dart:1:6 f", End: "return"}}}}
	cfg, _, err = Fixture(DartLang, "x--y", dartFSrc, table.Row{}, [][]rt.Run{a, b})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"fixture":"x--y","func":"fixture.dart:1:6 f","modes":{"asserts":[{"d":[[false]],"end":"throw","marks":[1]},{"d":[[true]],"end":"return","marks":[1,2]}],"no_asserts":[{"d":[[]],"end":"return","marks":[1,2]}]},"runs":[{"d":[[false]],"end":"throw","marks":[1]},{"d":[[true]],"end":"return","marks":[1,2]}],"scope":"run"}
{"fixture":"x--y","func":"fixture.dart:1:6 f","runs":[{"d":[[false]],"end":"throw","marks":[1]},{"d":[[true]],"end":"return","marks":[1,2]}],"scope":"func"}` + "\n"
	if string(cfg) != want {
		t.Errorf("got  %s\nwant %s", cfg, want)
	}
}

// TestTakeDartAssert takes the truth of a fixture whose assert changes the control flow.
func TestTakeDartAssert(t *testing.T) {
	if _, err := exec.LookPath("dart"); err != nil {
		t.Skip("dart is not on PATH")
	}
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
	rtSrc, err := os.ReadFile("../rt/dart/lib/rt.dart")
	if err != nil {
		t.Fatal(err)
	}
	put("harness/rt/dart/lib/rt.dart", string(rtSrc))
	put("harness/rt/dart/pubspec.yaml", "name: rivus_bench_rt\nenvironment:\n  sdk: ^3.14.0\n")
	put("grammar/dart/pubspec.yaml", "environment:\n  sdk: ^3.14.0\n")
	put("templates/dart/rows/AssertStatement.json", `[{"kind":"AssertStatement","variant":"-","split":"hand","source":"grammar","state":"template","reason":"","template":"x","implicit_calls":[],"fresh_process":true}]`)
	put("fixtures/dart/assertstatement/fixture.dart", ("import 'package:rivus_bench_rt/rt.dart';\n\nvoid fixture() {\n  p('fixture.dart:3:6 fixture');\n  t(1);\n  assert(d());\n  t(2);\n}\n"))
	put("fixtures/dart/assertstatement/main.dart", "import 'package:rivus_bench_rt/rt.dart';\nimport 'fixture.dart';\n\nFuture<void> main(List<String> args) => runDriver(args, fixture);\n")
	files, err := Take(root, DartLang)
	if err != nil {
		t.Fatal(err)
	}
	cfg := string(files["assertstatement.cfg.jsonl"])
	for _, w := range []string{`"modes":{"asserts":[`, `"no_asserts":[{"d":[[]],"end":"return","marks":[1,2]}]`, `"runs":[{"d":[[false]],"end":"throw","marks":[1]}`} {
		if !strings.Contains(cfg, w) {
			t.Errorf("cfg lacks %s: %s", w, cfg)
		}
	}
}

// TestTakeDartMatchesCommitted takes the committed Dart truth again, twice.
func TestTakeDartMatchesCommitted(t *testing.T) {
	if _, err := exec.LookPath("dart"); err != nil {
		t.Skip("dart is not on PATH")
	}
	root := filepath.Join("..", "..")
	a, err := Take(root, DartLang)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Take(root, DartLang)
	if err != nil {
		t.Fatal(err)
	}
	if err := Same(a, b); err != nil {
		t.Fatal(err)
	}
	// the calls to constructors without a body are read from the source and added by take-truth (docs/SPEC.md §2.2)
	derived, err := DartDerivedCalls(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := MergeDerivedCalls(a, derived); err != nil {
		t.Fatal(err)
	}
	for n, want := range a {
		got, err := os.ReadFile(filepath.Join(root, "truth", "dart", n))
		if err != nil || string(got) != string(want) {
			t.Errorf("%s: committed truth differs (err %v)", n, err)
		}
	}
}

// dartProbed has a helper and a closure; a brace in a string and a comment must not count.
const dartProbed = `void f() {
  p('fixture.dart:1:6 f');
  t(1);
  var s = '}{ \${1}'; // {
  g(1);
  var h = () {
    p('fixture.dart:6:11 f');
    t(2);
  };
  h();
  t(3);
}

void g(int x) {
  p('fixture.dart:13:6 g');
  t(10);
}
`

func TestDartProjections(t *testing.T) {
	spans, err := dartFuncSpans([]byte((dartProbed)))
	if err != nil {
		t.Fatal(err)
	}
	if len(spans) != 3 {
		t.Fatalf("%+v", spans)
	}
	calls := []rt.Call{{Callee: "fixture.dart:1:6 f"}, {File: "fixture.dart", Line: 5, Callee: "fixture.dart:13:6 g"}, {File: "fixture.dart", Line: 10, Callee: "fixture.dart:6:11 f"}}
	run := rt.Run{Marks: []int{1, 10, 2, 3}, Lines: []int{3, 15, 8, 11}, End: "return", Answered: []bool{}, Calls: calls, Acts: []rt.Act{{Callee: "fixture.dart:1:6 f", End: "return"}, {Callee: "fixture.dart:13:6 g", Entry: 1, End: "return"}, {Callee: "fixture.dart:6:11 f", Entry: 2, End: "return"}}}
	proj, err := DartProjections([]byte((dartProbed)), []rt.Run{run})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string][]int{}
	for id, rs := range proj {
		got[id] = rs[0].Marks
	}
	want := map[string][]int{"fixture.dart:1:6 f": {1, 3}, "fixture.dart:13:6 g": {10}, "fixture.dart:6:11 f": {2}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
	if _, err := dartFuncSpans([]byte("void f() {\n  t(1);\n  final $a = p('x'); try {\n}\n")); err == nil {
		t.Error("a probe that is not first: want an error")
	}
}

// The site of a call of a function value (a closure or a tear-off held in a variable) is
// the "(" of its arguments; an object's call() stays implicit, and so does a call with a via.
func TestResolveDartCallOfFunctionValue(t *testing.T) {
	const src = "var xs = [2, 1]; void f() {\n  g(1);\n  (() {})();\n  h<int>(2);\n  o(3);\n  xs.sort(cmp);\n}\n"
	edges := []Edge{
		{Line: 2, Col: 4, Callee: "fixture.dart:20:5 func-lit"},
		{Line: 3, Col: 10, Callee: "fixture.dart:21:5 func-lit"},
		{Line: 4, Col: 4, Callee: "fixture.dart:3:5 cmp"},
	}
	res, err := ResolveDart([]byte(src), nil, edges)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range res {
		if r.Implicit {
			t.Errorf("a call of a function value is implicit: %+v", r)
		}
	}
	if _, err := ResolveDart([]byte(src), nil, []Edge{{Line: 5, Col: 4, Callee: "fixture.dart:9:3 T.call"}}); err == nil {
		t.Error("the call() of an object was made explicit")
	}
	// The site of an implicit call can start like a call: the iterator of `C()` in a for-in.
	forIn := "void f() {\n  for (var x in C()) {\n  }\n}\n"
	it := Edge{Line: 2, Col: 17, Callee: "fixture.dart:9:3 It.moveNext"}
	if _, err := ResolveDart([]byte(forIn), nil, []Edge{it}); err == nil {
		t.Error("an implicit call whose site starts like a call was made explicit")
	}
	// A name the fixture never uses as a value is not a tear-off.
	if _, err := ResolveDart([]byte(src), nil, []Edge{{Line: 5, Col: 4, Callee: "fixture.dart:9:3 never"}}); err == nil {
		t.Error("a call of an expression was made explicit for a callee that is no tear-off")
	}
	cb := Edge{Line: 6, Col: 6, Callee: "fixture.dart:3:5 cmp", Via: "std"}
	if _, err := ResolveDart([]byte(src), nil, []Edge{cb}); err == nil {
		t.Error("a call with a via was made explicit")
	}
	res, err = ResolveDart([]byte(src), []string{"std-callback"}, []Edge{cb})
	if err != nil || !res[0].Implicit || res[0].Kind != "std-callback" {
		t.Fatalf("%+v %v", res, err)
	}
}

// A constructor called through a redirect has the site of the
// creation expression, the name of the constructor (after the dot of a named one).
func TestResolveDartDepCallback(t *testing.T) {
	src := []byte("void flow() {\n  run(() => held);\n}\n")
	cb := Edge{Line: 2, Col: 3, Callee: "fixture.dart:2:7 func-lit", Via: "dep"}
	res, err := ResolveDart(src, []string{"dep-callback"}, []Edge{cb})
	if err != nil || !res[0].Implicit || res[0].Kind != "dep-callback" {
		t.Errorf("a callback the dependency calls: %+v %v", res, err)
	}
	if _, err := ResolveDart(src, []string{"std-callback"}, []Edge{cb}); err == nil {
		t.Error("std-callback claimed a call from the dependency")
	}
	cb.Via = "std"
	if _, err := ResolveDart(src, []string{"dep-callback"}, []Edge{cb}); err == nil {
		t.Error("dep-callback claimed a call from the SDK")
	}
}

func TestResolveDartRedirectCtor(t *testing.T) {
	const src = "void f() {\n  var a = Dot(1);\n  a = Dot.big(2);\n  a.n;\n}\n"
	for _, e := range []Edge{{Line: 2, Col: 11, Callee: "fixture.dart:9:3 Dot._"}, {Line: 3, Col: 11, Callee: "fixture.dart:9:3 Dot.named"}} {
		res, err := ResolveDart([]byte(src), []string{"redirect-ctor"}, []Edge{e})
		if err != nil || !res[0].Implicit || res[0].Kind != "redirect-ctor" {
			t.Errorf("%+v: %+v %v", e, res, err)
		}
	}
	if _, err := ResolveDart([]byte(src), []string{"redirect-ctor"}, []Edge{{Line: 4, Col: 5, Callee: "fixture.dart:9:3 Dot.n"}}); err == nil {
		t.Error("a getter was claimed as a redirect")
	}
}

// The implicit super() is at the subclass constructor's name in its declaration (the part after the dot of a named
// one), or at the class name when the class has no written constructor (§2.3).
func TestResolveDartSuperCtorSite(t *testing.T) {
	const src = "class A extends Base {\n  A();\n  A.n(this.x);\n}\nclass B extends Base {}\nfinal class C extends Base {\n  int v = 1;\n}\n"
	for _, c := range []struct {
		ctor      string
		line, col int
	}{{"A", 2, 3}, {"A.n", 3, 5}, {"B", 5, 7}, {"C", 6, 13}} {
		res, err := ResolveDart([]byte(src), []string{"super-ctor"}, []Edge{{Callee: "fixture.dart:1:1 Base", Ctor: c.ctor}})
		if err != nil || len(res) != 1 || res[0].Kind != "super-ctor" || res[0].Line != c.line || res[0].Col != c.col || res[0].Stmt != c.line || res[0].StmtCol != c.col {
			t.Errorf("%s: %+v %v", c.ctor, res, err)
		}
	}
	if _, err := ResolveDart([]byte(src), []string{"super-ctor"}, []Edge{{Callee: "fixture.dart:1:1 Base", Ctor: "Z"}}); err == nil {
		t.Error("a class that is not in the fixture was accepted")
	}
}

// The constructs of generators: what starts a generator body is told by the source at the site and by the std entry.
func TestDartGeneratorConstructs(t *testing.T) {
	src := []byte("Stream<int> s = null; Iterable<int> gen(int n) sync* {}\nfor (var x in gen(1)) {\nawait for (var y in g()) {\nyield* inner(n);\nvar l = await s.toList();\n")
	cases := []struct {
		kind string
		e    Edge
	}{
		{"sync-star-iterate", Edge{Line: 2, Col: 15, Callee: "fixture.dart:1:37 gen", Via: "std"}},
		{"await-for", Edge{Line: 3, Col: 1, Callee: "fixture.dart:1:1 g"}},
		{"yield-star", Edge{Line: 4, Col: 1, Callee: "fixture.dart:1:1 inner"}},
		{"await-std", Edge{Line: 5, Col: 9, Callee: "fixture.dart:1:1 g", Via: "std"}},
	}
	for _, c := range cases {
		res, err := ResolveDart(src, []string{c.kind}, []Edge{c.e})
		if err != nil || !res[0].Implicit || res[0].Kind != c.kind {
			t.Errorf("%s: %+v %v", c.kind, res, err)
		}
	}
	// the natural shape `for (x in f(a))` with std-callback also listed: the for-in context picks sync-star-iterate
	res, err := ResolveDart(src, []string{"std-callback", "sync-star-iterate"}, []Edge{cases[0].e})
	var notObserved *NotObservedError // a listed kind that is not observed is allowed
	if err != nil && !errors.As(err, &notObserved) || len(res) != 1 || res[0].Kind != "sync-star-iterate" {
		t.Errorf("for-in iterable with std-callback listed: %+v %v", res, err)
	}
	// a for-in over an SDK call with a plain callback is std-callback's, even when sync-star-iterate is listed
	cb := []byte("int f(int x) => x;\nvoid g() {\n  List<int> xs = [];\n  for (var x in xs.map(f)) {}\n}\n")
	e := Edge{Line: 4, Col: 20, Callee: "fixture.dart:1:5 f", Via: "std"}
	res, err = ResolveDart(cb, []string{"std-callback", "sync-star-iterate"}, []Edge{e})
	if err != nil && !errors.As(err, &notObserved) || len(res) != 1 || res[0].Kind != "std-callback" {
		t.Errorf("for-in over xs.map(f): %+v %v", res, err)
	}
	if _, err := ResolveDart(cb, []string{"sync-star-iterate"}, []Edge{e}); err == nil {
		t.Error("a plain callback was claimed as sync-star-iterate")
	}
	// an edge that no listed kind claims fails
	if _, err := ResolveDart(src, []string{"yield-star"}, []Edge{cases[1].e}); err == nil {
		t.Error("an await for was claimed as yield*")
	}
}

// A getter and a setter of one name at one site (`x.v += 1`) are told apart by the callee's declaration.
func TestResolveDartSetterVersusGetter(t *testing.T) {
	src := "class B {\n  int get v => 1;\n  set v(int x) {}\n}\nvoid f(B b) {\n  b.v += 2;\n}\n"
	edges := []Edge{
		{Line: 6, Col: 5, Callee: "fixture.dart:2:11 B.v"},
		{Line: 6, Col: 5, Callee: "fixture.dart:3:7 B.v"},
	}
	res, err := ResolveDart([]byte(src), []string{"getter", "setter"}, edges)
	if err != nil {
		t.Fatal(err)
	}
	if res[0].Kind != "getter" || res[1].Kind != "setter" {
		t.Errorf("kinds = %q, %q; want getter, setter", res[0].Kind, res[1].Kind)
	}
}

// A creation expression with type arguments before the constructor name is an explicit call.
func TestExplicitCallTypeArgsBeforeName(t *testing.T) {
	for _, text := range []string{"Pair<int>.of(2);", "new Pair<int>.of(2);", "Pair<int, String>.of(2);"} {
		if !explicitCall("", text, "fixture.dart:9:3 Pair.of", "", "") {
			t.Errorf("%q: not an explicit call", text)
		}
	}
}

// A call of a torn-off unnamed constructor (`var f = Box.new; f(1)`) is an explicit call.
func TestTornOffUnnamedConstructor(t *testing.T) {
	src := "var f = Box.new;\nvar p = Pair<int>.new;\n"
	for _, c := range []string{"Box", "Pair"} {
		if !explicitCall(src, "(1);", "fixture.dart:9:3 "+c, "", "") {
			t.Errorf("%s: the call of the tear-off is implicit", c)
		}
	}
}

// `super(...)` and `this(...)` in an initializer list are explicit calls of an unnamed constructor of the
// superclass and of the class itself, and of no other class.
func TestExplicitCallSuperThisKeyword(t *testing.T) {
	cases := []struct {
		text, callee string
		want         bool
	}{
		{"super(1)", "fixture.dart:1:1 Base", true},
		{"this(1)", "fixture.dart:1:1 Sub", true},
		{"super.named(1)", "fixture.dart:1:1 Base.named", true},
		{"super(1)", "fixture.dart:1:1 helper", false},
		{"super(1)", "fixture.dart:1:1 Other", false},
		{"this(1)", "fixture.dart:1:1 Base", false},
		{"super(1)", "fixture.dart:1:1 Sub", false},
	}
	for _, c := range cases {
		if got := explicitCall("", c.text, c.callee, "Sub", "Base"); got != c.want {
			t.Errorf("%q for %s: explicit = %v, want %v", c.text, c.callee, got, c.want)
		}
	}
}

// The classes `this(` and `super(` can call are those around the site.
func TestCtorOwners(t *testing.T) {
	lines := strings.Split("class A<T> extends Base<T> {\n  A(int v) : this.n(v);\n}\nvoid f() {\n  x();\n}\nclass B {}\n", "\n")
	for _, c := range []struct {
		line       int
		cls, super string
	}{{2, "A", "Base"}, {5, "", ""}, {7, "B", ""}} {
		if cls, super := ctorOwners(lines, c.line); cls != c.cls || super != c.super {
			t.Errorf("line %d: %q, %q; want %q, %q", c.line, cls, super, c.cls, c.super)
		}
	}
}

// ctorSite stops at the end of a one-line class and takes only a declaration at member level.
func TestCtorSiteBoundaries(t *testing.T) {
	src := "class B extends Base {}\nclass C extends Base {\n  void m() {\n    C(1);\n  }\n  C(this.x);\n}\nclass D extends Base {\n  B();\n}\n"
	lines := strings.Split(src, "\n")
	for _, c := range []struct {
		ctor      string
		line, col int
	}{{"B", 1, 7}, {"C", 6, 3}, {"D", 8, 7}} {
		if l, col, err := ctorSite(lines, c.ctor); err != nil || l != c.line || col != c.col {
			t.Errorf("%s: %d:%d %v; want %d:%d", c.ctor, l, col, err, c.line, c.col)
		}
	}
}

// TestDartSiteAfterExpressionBody: the call at the end of `(() => 1)();` is made from a line
// the wrapper rewrote (`=> px(p(..), () => 1)`); the truth holds its column in the committed
// fixture, where it is the `(` of the arguments.
func TestDartSiteAfterExpressionBody(t *testing.T) {
	const id = "functionexpressioninvocation"
	src, err := os.ReadFile("../../fixtures/dart/" + id + "/fixture.dart")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(src), "px(") || strings.Contains(string(src), "pe(") {
		t.Fatal("the committed fixture holds the wrapper")
	}
	truth, err := os.ReadFile("../../truth/dart/" + id + ".calls.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(src), "\n")
	found := false
	for _, l := range strings.Split(string(truth), "\n") {
		if !strings.Contains(l, `"callee":"fixture.dart:7:4 func-lit"`) {
			continue
		}
		var line, col int
		i := strings.Index(l, `"site":"fixture.dart:`)
		if _, err := fmt.Sscanf(l[i:], `"site":"fixture.dart:%d:%d"`, &line, &col); err != nil {
			t.Fatal(err)
		}
		if lines[line-1][col-1:col+1] != "()" {
			t.Errorf("site %d:%d is %q, want the call's \"()\"", line, col, lines[line-1][col-1:])
		}
		found = true
	}
	if !found {
		t.Error("no call of the closure in the truth")
	}
}

// The list of constructors without a body is read from the committed fixtures; the file in truth/dart is the same.
func TestDartBodilessCtorsMatchCommitted(t *testing.T) {
	if _, err := exec.LookPath("dart"); err != nil {
		t.Skip("no dart")
	}
	if _, err := os.Stat("../../grammar/dart/.dart_tool/package_config.json"); err != nil {
		t.Skip("run `dart pub get` in grammar/dart first")
	}
	got, err := DartBodilessCtors("../..")
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("../../truth/dart/" + BodilessCtorsFile)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Errorf("%s is stale: run `harness take-truth -lang dart`", BodilessCtorsFile)
	}
	for _, kind := range []string{"implicit-default", "bodiless", "initializer-list", "extension-type-representation"} {
		if !strings.Contains(string(want), `"kind":"`+kind+`"`) {
			t.Errorf("no entry of kind %s", kind)
		}
	}
}

// The `primary` path (a bodiless primary constructor) and the forwarding constructors of a mixin application
// are not in any committed fixture; a small source pins them, so that an analyzer upgrade cannot break them unseen.
func TestDartBodilessCtorsPrimaryAndMixinApplication(t *testing.T) {
	if _, err := exec.LookPath("dart"); err != nil {
		t.Skip("no dart")
	}
	if _, err := os.Stat("../../grammar/dart/.dart_tool/package_config.json"); err != nil {
		t.Skip("run `dart pub get` in grammar/dart first")
	}
	abs, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "fixtures", "dart", "x"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "grammar"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(abs, "grammar", "dart"), filepath.Join(root, "grammar", "dart")); err != nil {
		t.Fatal(err)
	}
	src := "class P(final int x);\nclass S {\n  S();\n  S.named();\n}\nmixin M on S {}\nclass SM = S with M;\n"
	if err := os.WriteFile(filepath.Join(root, "fixtures", "dart", "x", "fixture.dart"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := DartBodilessCtors(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`"kind":"primary","line":1,"name":"P","type":"P"`,
		`"kind":"mixin-application","line":7,"name":"SM","type":"SM"`,
		`"kind":"mixin-application","line":7,"name":"SM.named","type":"SM"`,
	} {
		if !strings.Contains(string(got), want) {
			t.Errorf("missing %s in:\n%s", want, got)
		}
	}
}

// dartScratchRoot is a root with grammar/dart (linked) and one fixture, x, of the given source.
func dartScratchRoot(t *testing.T, src string) string {
	t.Helper()
	if _, err := exec.LookPath("dart"); err != nil {
		t.Skip("no dart")
	}
	if _, err := os.Stat("../../grammar/dart/.dart_tool/package_config.json"); err != nil {
		t.Skip("run `dart pub get` in grammar/dart first")
	}
	abs, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	for _, d := range []string{"fixtures/dart/x", "grammar"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(abs, "grammar", "dart"), filepath.Join(root, "grammar", "dart")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "fixtures", "dart", "x", "fixture.dart"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

// The sites and kinds of the derived calls, one case of each form (positions are those the VM reports for a probed
// constructor; the analyzer script's --all mode compared them with every probed call of the fixtures).
func TestDartDerivedCallsForms(t *testing.T) {
	src := `class B {
  B();
  B.n();
}
class S extends B {
  S() : super();
  S.a() : super.n();
  S.b();
}
class T extends B {}
class R {
  R();
  R.n() : this();
  factory R.f() = R;
}
enum E {
  a,
  b.n();
  const E();
  const E.n();
}
class G<X> {
  G();
  G.n();
}
D d() => .n();
void f() {
  B();
  new B();
  B.n();
  new B.n();
  const B();
  G<int>.n();
  R.f();
  final D x = .new();
}
class D { D(); }
// --- value-flow variants (templates/<lang>/meaning.json) ---
void flow() {
  B();
}
`
	got, err := DartDerivedCalls(dartScratchRoot(t, src))
	if err != nil {
		t.Fatal(err)
	}
	var sites []string
	for _, l := range got["x"] {
		var r map[string]any
		if err := json.Unmarshal([]byte(l), &r); err != nil {
			t.Fatal(err)
		}
		if r["derived"] != "static" {
			t.Errorf("no derived field: %s", l)
		}
		k, _ := r["kind"].(string)
		sites = append(sites, strings.TrimPrefix(r["callee"].(string), "fixture.dart:")+" <- "+strings.TrimPrefix(r["site"].(string), "fixture.dart:")+" "+k)
	}
	want := []string{
		"2:3 B <- 10:7 super-ctor",     // class T extends B {}: at the class name
		"12:3 R <- 13:11 ",             // this() at `this`
		"19:9 E <- 17:3 ",              // an enum constant, at its name
		"20:11 E.n <- 18:5 ",           // b.n(): the name after the dot
		"2:3 B <- 28:3 ",               // B()
		"2:3 B <- 29:7 ",               // new B(): the type name
		"3:5 B.n <- 30:5 ",             // B.n(): the name after the dot
		"3:5 B.n <- 31:7 ",             // new B.n(): the type name
		"2:3 B <- 32:9 ",               // const B()
		"24:5 G.n <- 33:3 ",            // G<int>.n(): the type name
		"12:3 R <- 34:5 redirect-ctor", // R.f() = R: the target, at the creation
		"37:11 D <- 35:15 ",            // .new(): the period
		"2:3 B <- 6:9 ",                // super(): the keyword
		"3:5 B.n <- 7:17 ",             // super.n(): the name after the dot
		"2:3 B <- 8:5 super-ctor",      // S.b(): the implicit super() at the constructor's name
	}
	sort.Strings(sites)
	sort.Strings(want)
	if !reflect.DeepEqual(sites, want) {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(sites, "\n"), strings.Join(want, "\n"))
	}
}

func TestDartCheckDerived(t *testing.T) {
	ok := `{"callee":"fixture.dart:1:7 B","derived":"static","fixture":"x","implicit":false,"site":"fixture.dart:5:3"}` + "\n" +
		`{"callee":"fixture.dart:1:7 B","fixture":"x","implicit":false,"site":"fixture.dart:6:3"}` + "\n"
	if err := CheckDerived("x.calls.jsonl", []byte(ok)); err != nil {
		t.Error(err)
	}
	bad := strings.Replace(ok, `"static"`, `"guess"`, 1)
	if err := CheckDerived("x.calls.jsonl", []byte(bad)); err == nil || !strings.Contains(err.Error(), "x.calls.jsonl:1") {
		t.Errorf("a derived value other than static is accepted: %v", err)
	}
}

// The merge takes the derived rows a file already has, adds the current ones and keeps the lines sorted, so a take of a
// fixture and a fixture left as committed give the same file.
func TestDartMergeDerivedCalls(t *testing.T) {
	taken := `{"callee":"fixture.dart:9:6 f","fixture":"x","implicit":false,"site":"fixture.dart:20:3"}` + "\n"
	d1 := `{"callee":"fixture.dart:2:3 B","derived":"static","fixture":"x","implicit":false,"site":"fixture.dart:10:3"}` + "\n"
	d2 := `{"callee":"fixture.dart:2:3 B","derived":"static","fixture":"x","implicit":false,"site":"fixture.dart:30:3"}` + "\n"
	files := map[string][]byte{"x.calls.jsonl": []byte(taken + d2), "y.calls.jsonl": nil, "_meta.json": []byte("{}")}
	if err := MergeDerivedCalls(files, map[string][]string{"x": {d2, d1}}); err != nil {
		t.Fatal(err)
	}
	if want := d1 + d2 + taken; string(files["x.calls.jsonl"]) != want {
		t.Errorf("got %q want %q", files["x.calls.jsonl"], want)
	}
	if len(files["y.calls.jsonl"]) != 0 {
		t.Errorf("a fixture with no derived rows changed: %q", files["y.calls.jsonl"])
	}
}

// The derived rows of the committed truth are what the source gives now, and none has another `derived` value.
func TestDartDerivedCallsMatchCommitted(t *testing.T) {
	root := "../.."
	if _, err := exec.LookPath("dart"); err != nil {
		t.Skip("no dart")
	}
	if _, err := os.Stat("../../grammar/dart/.dart_tool/package_config.json"); err != nil {
		t.Skip("run `dart pub get` in grammar/dart first")
	}
	derived, err := DartDerivedCalls(root)
	if err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(root + "/truth/dart/*.calls.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if err := CheckDerived(filepath.Base(f), b); err != nil {
			t.Error(err)
		}
		var have []string
		for _, l := range strings.SplitAfter(string(b), "\n") {
			if strings.Contains(l, `"derived":"static"`) {
				have = append(have, l)
			}
		}
		id := strings.TrimSuffix(filepath.Base(f), ".calls.jsonl")
		if !reflect.DeepEqual(have, derived[id]) && !(len(have) == 0 && len(derived[id]) == 0) {
			t.Errorf("%s: the derived rows are stale: run `harness take-truth -lang dart`", id)
		}
		n += len(have)
	}
	if n == 0 {
		t.Error("no derived row in the committed truth")
	}
}

// A probe may name a setter `s=`; the setter kind claims the assignment at `s`, not at a word `s=`.
func TestResolveDartSetterProbeName(t *testing.T) {
	src := "class B {\n  set s(int x) {}\n}\nvoid f(B o) {\n  o.s = 2;\n}\n"
	res, err := ResolveDart([]byte(src), []string{"setter"}, []Edge{{Line: 5, Col: 5, Callee: "fixture.dart:2:7 B.s="}})
	if err != nil || res[0].Kind != "setter" {
		t.Errorf("%+v %v", res, err)
	}
}

// A tear-off named in another library than the call (a factory registers it, the call is in the library that runs it) is
// still a tear-off: the call is explicit, not an implicit kind.
func TestResolveDartFilesTearOffInOtherLibrary(t *testing.T) {
	srcs := map[string][]byte{
		"fixture.dart": []byte("import 'lib.dart';\nvoid main() {\n  run(sink);\n}\n"),
		"lib.dart":     []byte("void run(void Function(int) f) {\n  f(1);\n}\n"),
	}
	e := Edge{File: "lib.dart", Line: 2, Col: 4, Callee: "fixture.dart:5:6 sink"}
	got, err := ResolveDartFiles(srcs, "fixture.dart", nil, []Edge{e})
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Implicit {
		t.Errorf("got %+v, want an explicit call", got[0])
	}
	// the registration in another file than the call, as in programs/dart/plugins
	srcs = map[string][]byte{
		"main.dart": []byte("import 'reg.dart';\nvoid main() {\n  r.register('file', m.file);\n}\n"),
		"reg.dart":  []byte("class R {\n  void go(void Function(String) h) {\n    h('x');\n  }\n}\n"),
	}
	e = Edge{File: "reg.dart", Line: 3, Col: 6, Callee: "mod.dart:3:8 M.file"}
	got, err = ResolveDartFiles(srcs, "main.dart", nil, []Edge{e})
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Implicit {
		t.Errorf("plugins shape: got %+v, want an explicit call", got[0])
	}
}

// A call by the name of a type is read as a creation (the derivation has no types), so a function, method, variable or parameter of
// that name fails the derivation instead of being taken for a constructor call.
func TestDartDerivedCallsShadowedTypeFails(t *testing.T) {
	for _, src := range []string{
		"class B { B(); }\nvoid B2() {}\nvoid f() {\n  void B() {}\n  B();\n}\n",
		"class B { B(); }\nvoid f(int B) {}\n",
		"class B { B(); }\nvoid f() {\n  var B = 1;\n}\n",
		"class B { B(); }\nclass C {\n  void B() {}\n}\n", // a method
		"class B { B(); }\nvoid f() {\n  try {} catch (B) {}\n}\n",
		"class B { B(); }\nvoid f(List<int> xs) {\n  for (var B in xs) {}\n}\n",
		"class B { B(); }\nvoid f(Object o) {\n  if (o case int B) {}\n}\n",
		"class B { B(); }\nvoid f(int B()) {}\n", // a function-typed parameter
	} {
		_, err := DartDerivedCalls(dartScratchRoot(t, src))
		if err == nil || !strings.Contains(err.Error(), "is a type and also a function") {
			t.Errorf("%q: err = %v", src, err)
		}
	}
	if _, err := DartDerivedCalls(dartScratchRoot(t, "class B { B(); }\nvoid f() {\n  B();\n}\n")); err != nil {
		t.Errorf("no shadow: %v", err)
	}
}

// declaredSyncStar sees a `sync*` getter (no parameter list) and a function, and not a plain one.
func TestDeclaredSyncStarGetter(t *testing.T) {
	files := map[string][]string{"a.dart": {"Iterable<int> get g sync* { yield 1; }", "Iterable<int> f() sync* { yield 1; }", "int get h { return 1; }", "int k() { return 1; }"}}
	for _, c := range []struct {
		callee string
		want   bool
	}{{"a.dart:1:19 g", true}, {"a.dart:2:15 f", true}, {"a.dart:3:9 h", false}, {"a.dart:4:5 k", false}} {
		if got := declaredSyncStar(files, c.callee); got != c.want {
			t.Errorf("declaredSyncStar(%q) = %v, want %v", c.callee, got, c.want)
		}
	}
}

// prefixedFunction counts only a prefix of `dart:core` (SPEC: Function.apply through `core.Function`).
func TestPrefixedFunctionDartCoreOnly(t *testing.T) {
	core := "import 'dart:core' as core;\nimport 'dart:async' as a;\nimport 'package:p/p.dart' as p;\n"
	for _, c := range []struct {
		recv string
		want bool
	}{{"x = core.Function", true}, {"a.Function", false}, {"p.Function", false}, {"q.Function", false}, {"core.Function.", false}} {
		if got := prefixedFunction(core, c.recv); got != c.want {
			t.Errorf("prefixedFunction(%q) = %v, want %v", c.recv, got, c.want)
		}
	}
	if prefixedFunction("", "core.Function") {
		t.Error("a prefix with no import was read")
	}
}

func TestResolveDartForInReceiverChain(t *testing.T) {
	src := "Iterable<int> outer() sync* {\n  yield 1;\n}\nint f(int x) => x;\nvoid fixture() {\n  List<int> xs = [];\n  for (var x in h.outer()) {}\n  for (var x in xs.map(f)) {}\n}\n"
	// the callee is a sync* method called on a receiver: the site follows `in h.`
	res, err := ResolveDart([]byte(src), []string{"sync-star-iterate"}, []Edge{{Line: 7, Col: 19, Callee: "fixture.dart:1:15 outer", Via: "std"}})
	if err != nil || len(res) != 1 || res[0].Kind != "sync-star-iterate" {
		t.Fatalf("%+v %v", res, err)
	}
	// f is an ordinary function that the SDK calls: still std-callback
	res, err = ResolveDart([]byte(src), []string{"std-callback"}, []Edge{{Line: 8, Col: 19, Callee: "fixture.dart:4:5 f", Via: "std", ViaEntry: "Iterable.map"}})
	if err != nil || len(res) != 1 || res[0].Kind != "std-callback" {
		t.Fatalf("%+v %v", res, err)
	}
}
