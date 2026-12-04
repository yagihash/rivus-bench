package main

import (
	"bytes"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestProductions(t *testing.T) {
	got, err := productions("testdata/reference")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"loop-expr.InfiniteLoop", "loop-expr.LoopExpression", "sub/inner.A_B1", "sub/inner.InfiniteLoop"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestFailsWithoutProductions(t *testing.T) {
	if _, err := productions("testdata/empty"); err == nil {
		t.Error("no error for a Reference without productions")
	}
	if _, err := productions("testdata/missing"); err == nil {
		t.Error("no error for a missing directory")
	}
}

// TestKinds checks kinds.txt against the toolchain's Reference. It is skipped when
// rust-docs is not installed (rustc or the component missing).
func TestKinds(t *testing.T) {
	dir, err := referenceDir()
	if err != nil {
		t.Skip(err)
	}
	if _, err := os.Stat(dir); err != nil {
		t.Skip(err)
	}
	var buf bytes.Buffer
	if err := write(&buf, ""); err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("kinds.txt")
	if err != nil {
		t.Fatal(err)
	}
	if string(want) != buf.String() {
		t.Error("kinds.txt differs from the lister output; regenerate: go run ./grammar/rust > grammar/rust/kinds.txt")
	}
	if !strings.Contains(buf.String(), ".LoopExpression\n") {
		t.Error("missing LoopExpression")
	}
}
