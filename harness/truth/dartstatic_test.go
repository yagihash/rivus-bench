package truth

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/testtool"
)

// one is the sources of a fixture of one file, "f".
func one(src string) map[string][]byte { return map[string][]byte{"f": []byte(src)} }

// needAnalyzer ends a test that asks Dart's analyzer when it cannot run.
func needAnalyzer(t *testing.T) {
	t.Helper()
	testtool.Need(t, "dart")
	if _, err := os.Stat("../../grammar/dart/.dart_tool/package_config.json"); err != nil {
		testtool.Unavailable(t, "run `dart pub get` in grammar/dart first: %v", err)
	}
}

func TestTextViaEntry(t *testing.T) {
	src := `void e() {
  Set<int> xs = {};
  var k = 1;
  xs.sort(c0);
}
Iterable<int> gen() sync* {}
Stream<int> ags() async* {}
List<int> dup() => [];
Set<int> dup() => {};
class C {
  Foo first() => x;
}
void f() {
  var xs = [2, 1];
  xs.sort(cmp);
  List<int> ys = foo();
  ys
      .forEach(g);
  var g1 = gen();
  var a = g1.toList();
  [1].map(h).toList();
  [1].where(h).toList();
  final es = [1];
  es.where(h).toList();
  var s = ags();
  var l = await s.toList();
  var q = zz(1);
  q.sort();
  untyped.sort();
  var m = ags().map(h);
  m.toList(c6);
  var d = dup();
  d.sort(c3);
  var f1 = first();
  f1.sort(c4);
  xs[0].sort(c5);
  final List<int> fl = foo();
  fl.sort(c7);
  late List<int> lt;
  lt.sort(c8);
  xs?.sort(c9);
  var t1 = [1];
  t1.sort(c10);
  Set<int> t2 = {};
  var t2 = [1];
  t2.sort(c11);
}
`
	cases := []struct{ site, want, err string }{
		{"sort(cmp);", "List.sort", ""},
		{"forEach(g);", "List.forEach", ""},
		{"toList();\n  [1]", "Iterable.toList", ""}, // gen().toList() through the variable
		{"[1].map(h).toList()", "Iterable.toList", ""},
		{"[1].where(h).toList()", "Iterable.toList", ""},
		{"es.where(h).toList()", "Iterable.toList", ""}, // an untyped final
		{"await s.toList();", "Stream.toList", ""},
		{"sort();\n  untyped", "", "no declared return type"},
		{"sort();\n  var m", "", "no declaration"},
		{"toList(c6);", "Stream.toList", ""},         // Stream.map stays a Stream
		{"sort(c3);", "", "different return types"},  // two top-level functions of one name
		{"sort(c4);", "", "no declared return type"}, // a method's return type is not a function's
		{"sort(c5);", "", "an index expression"},     // xs[0].sort
		{"sort(c7);", "List.sort", ""},               // typed final
		{"sort(c8);", "List.sort", ""},               // late
		{"sort(c9);", "List.sort", ""},               // ?. receiver
		{"sort(c10);", "List.sort", ""},              // not shadowed by the Set of another function
		{"sort(c11);", "", "different types"},        // two types in one function
	}
	for _, c := range cases {
		off := strings.Index(src, c.site)
		if off < 0 {
			t.Fatalf("site %q not in the source", c.site)
		}
		if strings.Contains(c.site, ").toList") {
			off += strings.Index(c.site, ".toList") + 1
		}
		got, err := textViaEntry(one(src), "f", src[off:], off)
		if c.err != "" {
			if err == nil || !strings.Contains(err.Error(), c.err) {
				t.Errorf("%q: err %v, want %q", c.site, err, c.err)
			}
		} else if err != nil || got != c.want {
			t.Errorf("%q: %q, %v, want %q", c.site, got, err, c.want)
		}
	}
}

// Function.apply is an SDK call written as a static call (G22 D4); a dynamic call has no via and no trampoline, so it is explicit (D3).
func TestResolveDartFunctionApplyAndDynamicCall(t *testing.T) {
	b, err := os.ReadFile("testdata/dynamic/fixture.dart")
	if err != nil {
		t.Fatal(err)
	}
	// the edges a real run reports for this file (a scratch take of it)
	edges := []Edge{
		{Line: 18, Col: 12, Callee: "fixture.dart:11:5 add", Via: "std"},
		{Line: 20, Col: 5, Callee: "fixture.dart:5:7 K.m"},
		{Line: 25, Col: 4, Callee: "fixture.dart:21:19 func-lit"},
	}
	got, err := ResolveDart(b, []string{"std-callback"}, edges)
	if err != nil {
		t.Fatal(err)
	}
	if r := got[0]; !r.Implicit || r.Kind != "std-callback" || r.ViaEntry != "Function.apply" {
		t.Errorf("Function.apply: %+v", r)
	}
	for _, r := range got[1:] {
		if r.Implicit || r.Via != "" {
			t.Errorf("dynamic call: %+v", r)
		}
	}
	if _, err := ResolveDart(b, nil, edges[:1]); err == nil {
		t.Error("Function.apply passed with std-callback not listed")
	}
	// another receiver named apply keeps its own type
	src := "import 'dart:core' as core;\nvoid f() {\n  var xs = [1];\n  xs.apply(c);\n  Function.apply(c, []);\n  core.Function.apply(c, []);\n  other.Function.apply(c, []);\n}\n"
	for _, c := range []struct{ site, want, err string }{
		{"apply(c, [])", "Function.apply", ""},
		{"apply(c);", "List.apply", ""},
		{"apply(c, []);\n  other", "Function.apply", ""}, // an import prefix of the file
		{"apply(c, []);\n}", "", "static type"},          // not an import prefix of the file
	} {
		off := strings.Index(src, c.site)
		got, err := textViaEntry(one(src), "f", src[off:], off)
		if c.err == "" && (err != nil || got != c.want) || c.err != "" && (err == nil || !strings.Contains(err.Error(), c.err)) {
			t.Errorf("%q: %q, %v", c.site, got, err)
		}
	}
}

// A member that the fixture may declare is not typed from the text: the analyzer decides.
func TestTextViaEntryRefusesFixtureMembers(t *testing.T) {
	const call = "void f() {\n  final H h = H();\n  await h.all();\n}\n"
	const ext = "void f() {\n  final xs = [1];\n  xs.mine();\n}\n"
	for _, c := range []struct {
		name, src, other, site string
	}{
		{"own class", "class H {}\n" + call, "", "await h"},
		{"class of another file", call, "class H {}\n", "await h"},
		{"own extension", "extension E on List<int> {}\n" + ext, "", "mine();"},
		{"extension of another file", ext, "extension on List<int> {}\n", "mine();"},
	} {
		off := strings.Index(c.src, c.site)
		got, err := textViaEntry(map[string][]byte{"f": []byte(c.src), "g": []byte(c.other)}, "f", c.src[off:], off)
		if err == nil || !strings.Contains(err.Error(), "may not be of the SDK") {
			t.Errorf("%s: %q, %v", c.name, got, err)
		}
	}
}

// The directory of the analyzer process is removed when the process does not start or ends without an answer. A script
// stands for `dart`.
func TestTypeServerRemovesItsDirectory(t *testing.T) {
	for name, script := range map[string]string{"never starts": "", "ends without an answer": "#!/bin/sh\nexit 1\n"} {
		t.Run(name, func(t *testing.T) {
			bin, tmp := t.TempDir(), t.TempDir()
			if script != "" {
				if err := os.WriteFile(filepath.Join(bin, "dart"), []byte(script), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv("PATH", bin)
			t.Setenv("TMPDIR", tmp)
			var s dartTypeServer
			if _, err := s.ask(one("void f() {}\n"), "f", 0, false); err == nil {
				t.Fatal("no error")
			}
			left, err := os.ReadDir(tmp)
			if err != nil || len(left) != 0 {
				t.Errorf("left %v, %v", left, err)
			}
		})
	}
}

// An analyzer that does not start is named first, with its output; the text matching's message comes after it. A script
// stands for `dart`.
func TestStaticViaEntryNamesAnalyzerFailureFirst(t *testing.T) {
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "dart"), []byte("#!/bin/sh\necho 'Creation failed: pub cache is read-only' >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	dartTypes.Lock() // a process that an earlier test left running would answer in place of the script
	if dartTypes.cmd != nil {
		dartTypes.stop()
	}
	dartTypes.Unlock()
	src := "void f() {\n  x.add(1);\n}\n"
	off := strings.Index(src, ".add")
	_, err := staticViaEntry(one(src), "f", src[off:], off)
	if err == nil {
		t.Fatal("no error")
	}
	msg := err.Error()
	if !strings.HasPrefix(msg, "the Dart analyzer (receiver_types.dart) gave no answer (run `dart pub get` in grammar/dart first): ") {
		t.Errorf("does not begin with the analyzer's failure: %s", msg)
	}
	out, text := strings.Index(msg, "pub cache is read-only"), strings.Index(msg, "no declaration of x before the call")
	if out < 0 || text < out {
		t.Errorf("want the analyzer's output, then the text matching's message: %s", msg)
	}
}

// Named constructors and static methods of SDK classes give the class; getters of Stream are entries at an await site.
func TestTextViaEntrySDKStaticsAndGetters(t *testing.T) {
	src := `class Set {}
Stream<int> ags() async* {}
void f() {
  final s = Stream.fromIterable([1]);
  await s.first;
  final g = Stream<List<int>>.value([1]);
  await g.toList(c1);
  var w = Future.wait<int>([]);
  w.then(c2);
  var m = Stream.fromIterable([1]).map(h);
  await m.last;
  await ags().single;
  var ys = List.generate(2, h).where(h);
  await ys.isNotEmpty;
  var u = Stream.nope();
  u.toList(c3);
  var v = Set.of([1]);
  v.sort(c4);
  var x = other.Stream.fromIterable([1]);
  x.toList(c5);
  await s.isBroadcast;
  await s.nope;
  Foo k;
  await k.first;
  await s;
  final xs = [1];
  final n = await s.length + xs.length;
  await s.first == xs.first;
  await s.toList() + xs.toList();
  await s.first as int;
  await s.map(h)
      .toList(c6);
  await s.map(h)
      .single;
  await xs.first;
}
`
	cases := []struct{ site, want, err string }{
		{"await s.first;", "Stream.first", ""},
		{"toList(c1)", "Stream.toList", ""},
		{"then(c2)", "Future.then", ""},
		{"await m.last;", "Stream.last", ""},
		{"await ags().single;", "Stream.single", ""},
		{"await ys.isNotEmpty;", "", "not a known getter"}, // a synchronous getter
		{"await xs.first;", "", "not a known getter"},
		{"await s.length + xs.length;", "", "not one method call or getter"},
		{"await s.first == xs.first;", "", "not one method call or getter"},
		{"await s.toList() + xs.toList();", "", "not one method call or getter"},
		{"await s.first as int;", "", "not one method call or getter"},
		{"await s.map(h)\n      .toList(c6);", "Stream.toList", ""}, // the expression goes on
		{"await s.map(h)\n      .single;", "Stream.single", ""},
		{"toList(c3)", "", "Stream.nope is not known"},
		{"sort(c4)", "", "no declaration of Set"}, // the file declares a Set of its own
		{"toList(c5)", "", "a receiver that is not a plain variable"},
		{"await s.isBroadcast;", "", "not a known getter"},
		{"await s.nope;", "", "not a known getter"},
		{"await k.first;", "", "not a known getter"},
		{"await s;", "", "not a method call or a getter"},
	}
	for _, c := range cases {
		off := strings.Index(src, c.site)
		if off < 0 {
			t.Fatalf("site %q not in the source", c.site)
		}
		got, err := textViaEntry(one(src), "f", src[off:], off)
		if c.err != "" {
			if err == nil || !strings.Contains(err.Error(), c.err) {
				t.Errorf("%q: %q, %v, want error %q", c.site, got, err, c.err)
			}
		} else if err != nil || got != c.want {
			t.Errorf("%q: %q, %v, want %q", c.site, got, err, c.want)
		}
	}
}

// A take of both forms: an `await` of an SDK getter whose source is an async* function, and a receiver that is a named
// constructor without a written type.
func TestTakeDartStaticsAndGetters(t *testing.T) {
	needAnalyzer(t)
	root := dartTakeRoot(t, "await-std", `import 'package:rivus_bench_rt/rt.dart';

Stream<int> gen() async* {
  p('fixture.dart:3:13 gen');
  yield 1;
}

Future<void> fixture() async {
  p('fixture.dart:8:14 fixture');
  final s = gen();
  await s.first;
  final u = Stream.fromIterable([1]);
  await u.firstWhere(odd);
}

bool odd(int x) {
  p('fixture.dart:16:6 odd');
  return true;
}
`)
	files, err := Take(root, DartLang)
	if err != nil {
		t.Fatal(err)
	}
	calls := string(files["x.calls.jsonl"])
	for _, w := range []string{`"via_entry":"Stream.first"`, `"via_entry":"Stream.firstWhere"`} {
		if !strings.Contains(calls, w) {
			t.Errorf("calls lack %s: %s", w, calls)
		}
	}
}

// analyzerSrc has the forms that the text matching does not type, and some that both type. A `// <name>` comment marks a line.
const analyzerSrc = `import 'dart:collection';
import 'dart:convert';
import 'package:rivus_bench_rt/rt.dart';

class H {
  H();
  H.make();
  Future<int> first() => Stream.fromIterable([1]).first;
  Future<List<int>> get all => Future.value([1]);
}

class L extends ListBase<int> {
  int length = 0;
  int operator [](int i) => 0;
  void operator []=(int i, int v) {}
}

class Box {
  final H h = H();
  final L l = L();
}

class Node {
  List<Node> kids = [];
  List<int>? maybe;
}

extension E on List<int> {
  void mine() {}
}

int cmp(int a, int b) => a - b;
void use(Object? x) {}

Future<void> f(List<int> param, Node node, dynamic dyn, Object? obj, Stream<int> s) async {
  final xs = [3, 1];
  final lists = [xs];
  List<int>? late1;
  [...xs]..sort(cmp); // spread
  xs
    ..add(1)
    ..sort(cmp); // two
  node.kids.forEach(use); // field
  lists[0].sort(cmp); // index
  param.sort(cmp); // param
  (xs).sort(cmp); // paren
  node.maybe?.sort(cmp); // null-aware
  if (obj is List<int>) {
    obj.sort(cmp); // is
  }
  late1 = [1];
  late1.sort(cmp); // promoted
  'é😀'.runes.forEach(use); // wide
  List.generate(2, (i) => i); // constructor
  Future.wait([]); // static
  await s.first == 1; // getter
  dyn.sort(cmp); // dynamic
  obj.nope(); // unknown
  await xs.first; // sync getter
  use(cmp); // no receiver
  jsonDecode('1', reviver: (k, v) => v); // top-level
  final h = H();
  await h.first(); // own local
  await Box().h.first(); // own field
  await Box().h.all; // own getter
  H.make(); // own constructor
  Box().l.sort(cmp); // inherited
  final H th = H();
  await th.first(); // typed own
  final L tl = L();
  tl.sort(cmp); // typed inherited
  xs.mine(); // own extension
}
`

// siteIn is the site that a take would have for the member text on the marked line.
func siteIn(t *testing.T, src, mark, member string) int {
	t.Helper()
	end := strings.Index(src, "// "+mark+"\n")
	if end < 0 {
		t.Fatalf("no line %q", mark)
	}
	start := strings.LastIndexByte(src[:end], '\n') + 1
	i := strings.LastIndex(src[start:end], member)
	if i < 0 {
		t.Fatalf("no %q on line %q", member, mark)
	}
	return start + i
}

func TestDartAnalyzerViaEntry(t *testing.T) {
	needAnalyzer(t)
	srcs := map[string][]byte{"fixture.dart": []byte(analyzerSrc)}
	for _, c := range []struct{ mark, member, want, err string }{
		{"spread", "..sort", "List.sort", ""},
		{"spread", "sort", "List.sort", ""},
		{"two", "..sort", "List.sort", ""},
		{"field", ".forEach", "List.forEach", ""},
		{"index", "sort", "List.sort", ""},
		{"param", "sort", "List.sort", ""},
		{"paren", "sort", "List.sort", ""},
		{"null-aware", "?.sort", "List.sort", ""},
		{"is", "sort", "List.sort", ""},
		{"promoted", "sort", "List.sort", ""},
		{"wide", "forEach", "Runes.forEach", ""},
		{"constructor", "generate", "List.generate", ""},
		{"static", "wait", "Future.wait", ""},
		{"getter", "await ", "Stream.first", ""},
		{"dynamic", "sort", "", "static type: dynamic"},
		{"unknown", "nope", "", "has no member nope"},
		{"sync getter", "await ", "", "not a known getter"},
		{"no receiver", "use", "", "has no receiver"},
		{"top-level", "jsonDecode", "jsonDecode", ""},
		{"own local", "await ", "", "H.first is not declared in the SDK"},
		{"own field", "await ", "", "H.first is not declared in the SDK"},
		{"own getter", "await ", "", "H.all is not declared in the SDK"},
		{"inherited", "sort", "L.sort", ""},
		{"typed own", "await ", "", "H.first is not declared in the SDK"},
		{"typed inherited", "sort", "L.sort", ""},
		{"own extension", "mine", "", "List.mine is not declared in the SDK"},
	} {
		off := siteIn(t, analyzerSrc, c.mark, c.member)
		got, err := staticViaEntry(srcs, "fixture.dart", analyzerSrc[off:], off)
		if c.err != "" {
			if err == nil || !strings.Contains(err.Error(), c.err) {
				t.Errorf("%s: %q, %v, want error %q", c.mark, got, err, c.err)
			}
		} else if err != nil || got != c.want {
			t.Errorf("%s %s: %q, %v, want %q", c.mark, c.member, got, err, c.want)
		}
	}
}

// The text matching types a named constructor, so the analyzer's answer for a fixture's own one is asked for directly.
func TestDartAnalyzerOwnConstructor(t *testing.T) {
	needAnalyzer(t)
	srcs := map[string][]byte{"fixture.dart": []byte(analyzerSrc)}
	off := siteIn(t, analyzerSrc, "own constructor", "make")
	got, err := analyzerViaEntry(srcs, "fixture.dart", analyzerSrc[off:], off)
	if err == nil || !strings.Contains(err.Error(), "H.make is not declared in the SDK") {
		t.Errorf("%q, %v", got, err)
	}
}

// On the forms that the text matching types, the analyzer gives the same entry.
func TestDartViaEntryPathsAgree(t *testing.T) {
	needAnalyzer(t)
	const src = `import 'dart:async';

Stream<int> ags() async* {}
Iterable<int> gen() sync* {}
int twice(int x) => 2 * x;
bool odd(int x) => true;

Future<void> f() async {
  final xs = [2, 1];
  final fl = <int>[];
  var g = gen();
  var m = ags().map(twice);
  final s = Stream.fromIterable([1]);
  xs.sort(); // literal
  fl.forEach(twice); // typed
  xs?.sort(); // null-aware
  g.toList(); // call
  [1].map(twice).toList(); // map
  [1].where(odd).toList(); // where
  m.toList(); // stream map
  await s.first; // getter
  await s.toList(); // await call
  await ags().single; // await single
  Function.apply(twice, [1]); // apply
}
`
	srcs := map[string][]byte{"fixture.dart": []byte(src)}
	for mark, member := range map[string]string{
		"literal": "sort", "typed": "forEach", "null-aware": "sort", "call": "toList", "map": "toList", "where": "toList",
		"stream map": "toList", "getter": "await ", "await call": "await ", "await single": "await ", "apply": "apply",
	} {
		off := siteIn(t, src, mark, member)
		text, err := textViaEntry(one(src), "f", src[off:], off)
		if err != nil {
			t.Errorf("%s: text: %v", mark, err)
		}
		ana, err := analyzerViaEntry(srcs, "fixture.dart", src[off:], off)
		if err != nil || ana != text {
			t.Errorf("%s: analyzer %q, %v; text %q", mark, ana, err, text)
		}
	}
}

// A take of a fixture with a cascade, which only the analyzer types.
func TestTakeDartCascade(t *testing.T) {
	needAnalyzer(t)
	root := dartTakeRoot(t, "std-callback", `import 'package:rivus_bench_rt/rt.dart';

int cmp(int a, int b) {
  p('fixture.dart:3:5 cmp');
  return a - b;
}

void fixture() {
  p('fixture.dart:8:6 fixture');
  final xs = [2, 1];
  [...xs]..sort(cmp);
}
`)
	files, err := Take(root, DartLang)
	if err != nil {
		t.Fatal(err)
	}
	if calls := string(files["x.calls.jsonl"]); !strings.Contains(calls, `"via_entry":"List.sort"`) {
		t.Errorf("calls lack List.sort: %s", calls)
	}
}

// dartTakeRoot is a repository in a temporary directory with one Dart fixture, x, whose row lists the implicit call kind.
func dartTakeRoot(t *testing.T, kind, fixture string) string {
	t.Helper()
	root := t.TempDir()
	rtSrc, err := os.ReadFile("../rt/dart/lib/rt.dart")
	if err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"harness/rt/dart/lib/rt.dart":  string(rtSrc),
		"harness/rt/dart/pubspec.yaml": "name: rivus_bench_rt\nenvironment:\n  sdk: ^3.14.0\n",
		"grammar/dart/pubspec.yaml":    "environment:\n  sdk: ^3.14.0\n",
		"templates/dart/rows/X.json":   `[{"kind":"X","variant":"-","split":"hand","source":"grammar","state":"template","reason":"","template":"x","implicit_calls":["` + kind + `"],"fresh_process":true}]`,
		"fixtures/dart/x/main.dart":    "import 'package:rivus_bench_rt/rt.dart';\nimport 'fixture.dart';\n\nFuture<void> main(List<String> args) => runDriver(args, fixture);\n",
		"fixtures/dart/x/fixture.dart": fixture,
	} {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}
