package truth

import (
	"os"
	"strings"
	"testing"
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
