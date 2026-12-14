package scale

import (
	"strings"
	"testing"
)

// closure at N = 3 is the sketch; -per-file 5 at N = 12 has the later files call the helper of the first.
func TestRustClosure(t *testing.T) {
	p := rustShapeProg(t, "closure", 3, 250, "int")
	u := rustText(p, "u0000.rs")
	for _, s := range []string{
		"pub fn apply(f: &dyn Fn(i64) -> i64, x: i64) -> i64 { f(x) }\n",
		"pub fn u1() {\n    let k = source(1);\n    sink(1, crate::u0000::apply(&move |x| x + k, 1));\n}\n",
	} {
		if !strings.Contains(u, s) {
			t.Errorf("u0000.rs lacks %q:\n%s", s, u)
		}
	}
	q := rustShapeProg(t, "closure", 12, 5, "both")
	if u := rustText(q, "u0002.rs"); !strings.Contains(u, `crate::u0000::s_apply(&move |x| format!("{}{}", x, k), "a".to_string())`) || strings.Contains(u, "fn apply") {
		t.Errorf("u0002.rs:\n%s", u)
	}
	if len(q.Flows) != 48 {
		t.Errorf("%d rows", len(q.Flows))
	}
}
