package truth

import (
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
		if strings.HasPrefix(c.site, "[1]") {
			off += len("[1].map(h).")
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
