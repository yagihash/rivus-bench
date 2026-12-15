package truth

import (
	"slices"
	"testing"
)

func TestRustEnclosingFnMultiLine(t *testing.T) {
	before := []string{
		"fn other() {", "}",
		"fn run<F>(", "    f: F,", ") -> i32", "where", "    F: Fn(),", "{", "    f();",
	}
	got := rustEnclosingFn(before)
	if !slices.Equal(got, before[2:]) {
		t.Fatalf("enclosing fn = %q, want the lines from `fn run`", got)
	}
	// a declaration with no body (trait) does not enclose the site
	tr := []string{"fn a() {", "    x();", "}", "trait T {", "    fn m(&self);", "    f();"}
	if got := rustEnclosingFn(tr); len(got) != 0 && got[0] == "    fn m(&self);" {
		t.Fatalf("a bodyless fn enclosed the site: %q", got)
	}
}

func TestRustBlockHeaderWhere(t *testing.T) {
	lines := []string{"impl<T> A for B<T>", "where", "    T: C,", "{"}
	if h := rustBlockHeader(lines, 3); h != lines[0] {
		t.Fatalf("header = %q", h)
	}
	lines = []string{"fn wherever()", "{"}
	if h := rustBlockHeader(lines, 1); h != lines[0] {
		t.Fatalf("header = %q, want the fn line", h)
	}
}
