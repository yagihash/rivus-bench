package truth

import (
	"strings"
	"testing"
)

func TestStaticViaEntry(t *testing.T) {
	src := "Iterable<int> gen() sync* {}\nStream<int> ags() async* {}\nvoid f() {\n  var xs = [2, 1];\n  xs.sort(cmp);\n  List<int> ys = foo();\n  ys\n      .forEach(g);\n  var g1 = gen();\n  var a = g1.toList();\n  [1].map(h).toList();\n  var s = ags();\n  var l = await s.toList();\n  var q = zz(1);\n  q.sort();\n  untyped.sort();\n}\n"
	cases := []struct{ site, want, err string }{
		{"sort(cmp);", "List.sort", ""},
		{"forEach(g);", "List.forEach", ""},
		{"toList();\n  [1]", "Iterable.toList", ""}, // gen().toList() through the variable
		{"[1].map(h).toList()", "Iterable.toList", ""},
		{"await s.toList();", "Stream.toList", ""},
		{"sort();\n  untyped", "", "no declared return type"},
		{"sort();\n}", "", "no declaration"},
	}
	for _, c := range cases {
		off := strings.Index(src, c.site)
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
