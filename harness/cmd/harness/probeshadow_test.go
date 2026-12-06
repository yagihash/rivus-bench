package main

import "testing"

func TestShadowedProbeIsRejected(t *testing.T) {
	for _, l := range []string{"final p = 1;", "var sink = 2;", "int d = 3;", "let mut t = 1;", "a, p := f()", "t := 1", "Pair p = f();", "List<int> d = [];", "var (p, x) = f();", "final (a, p) = f();", "list.map((p) => p);", "xs.map((p, i) { return i; });", "xs.map(p => 1);", "} catch (p) {", "} on E catch (e, p) {", "f((int p) => 1);", "case [var p, _]:"} {
		if !(shadowed(l) != "") {
			t.Errorf("%q should be rejected", l)
		}
	}
	for _, l := range []string{"p(1);", "final q = p;", "sink(x);", "final s = source();", "x := t(1)", "return p;", "return p(1);", "await d(1);", "x = p;", "foo(p, 1);"} {
		if shadowed(l) != "" {
			t.Errorf("%q should be allowed", l)
		}
	}
}
