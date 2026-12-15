package main

import "testing"

// check-grammar -set <set> -no-todo checks the set's own cells; an empty tree has none, so it passes. The sets with no such check
// (combos-xmod, whose todo cells are allowed, and stdlib) still refuse the flag, and take-truth never takes it.
func TestNoTodoWithSet(t *testing.T) {
	for _, set := range []string{"combos", "combos-ret", "combos-async", "combos-dyn", "combos-nest", "programs", "axes", "codegen"} {
		if code, msg := runArgs(t, "check-grammar", "-lang", "go", "-set", set, "-root", t.TempDir(), "-no-todo"); code != 0 {
			t.Errorf("-set %s -no-todo on an empty root: code %d: %s", set, code, msg)
		}
	}
	for _, set := range []string{"combos-xmod", "stdlib"} {
		if code, msg := runArgs(t, "check-grammar", "-lang", "go", "-set", set, "-root", t.TempDir(), "-no-todo"); code != 2 {
			t.Errorf("-set %s -no-todo: code %d: %s", set, code, msg)
		}
	}
	if code, msg := runArgs(t, "take-truth", "-lang", "go", "-set", "axes", "-root", t.TempDir(), "-no-todo"); code != 2 {
		t.Errorf("take-truth -set axes -no-todo: code %d: %s", code, msg)
	}
}
