package truth

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/testtool"
)

func TestStaticViaEntry(t *testing.T) {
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
		got, err := staticViaEntry(src, src[off:], off)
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
		got, err := staticViaEntry(src, src[off:], off)
		if c.err == "" && (err != nil || got != c.want) || c.err != "" && (err == nil || !strings.Contains(err.Error(), c.err)) {
			t.Errorf("%q: %q, %v", c.site, got, err)
		}
	}
}

// Named constructors and static methods of SDK classes give the class; getters of Stream are entries at an await site.
func TestStaticViaEntrySDKStaticsAndGetters(t *testing.T) {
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
		got, err := staticViaEntry(src, src[off:], off)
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
	testtool.Need(t, "dart")
	root := t.TempDir()
	rtSrc, err := os.ReadFile("../rt/dart/lib/rt.dart")
	if err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"harness/rt/dart/lib/rt.dart":  string(rtSrc),
		"harness/rt/dart/pubspec.yaml": "name: rivus_bench_rt\nenvironment:\n  sdk: ^3.14.0\n",
		"grammar/dart/pubspec.yaml":    "environment:\n  sdk: ^3.14.0\n",
		"templates/dart/rows/X.json":   `[{"kind":"X","variant":"-","split":"hand","source":"grammar","state":"template","reason":"","template":"x","implicit_calls":["await-std"],"fresh_process":true}]`,
		"fixtures/dart/x/main.dart":    "import 'package:rivus_bench_rt/rt.dart';\nimport 'fixture.dart';\n\nFuture<void> main(List<String> args) => runDriver(args, fixture);\n",
		"fixtures/dart/x/fixture.dart": `import 'package:rivus_bench_rt/rt.dart';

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
`,
	} {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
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
