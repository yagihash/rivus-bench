package main

import "testing"

func TestShadowedProbeIsRejected(t *testing.T) {
	for _, l := range []string{"final p = 1;", "var sink = 2;", "int d = 3;", "let mut t = 1;", "a, p := f()", "t := 1"} {
		if !shadowRe.MatchString(l) {
			t.Errorf("%q should be rejected", l)
		}
	}
	for _, l := range []string{"p(1);", "final q = p;", "sink(x);", "final s = source();", "x := t(1)"} {
		if shadowRe.MatchString(l) {
			t.Errorf("%q should be allowed", l)
		}
	}
}
