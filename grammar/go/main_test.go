package main

import (
	"bytes"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestKinds(t *testing.T) {
	var buf bytes.Buffer
	if err := write(&buf); err != nil {
		t.Fatal(err)
	}
	got := buf.String()
	lines := strings.Split(strings.TrimSuffix(got, "\n"), "\n")
	if !slices.IsSorted(lines) {
		t.Error("output is not sorted")
	}
	if len(slices.Compact(slices.Clone(lines))) != len(lines) {
		t.Error("output has duplicates")
	}
	for _, k := range []string{"IfStmt", "RangeStmt", "BranchStmt", "TypeSwitchStmt"} {
		if !slices.Contains(lines, k) {
			t.Errorf("missing %s", k)
		}
	}
	want, err := os.ReadFile("kinds.txt")
	if err != nil {
		t.Fatal(err)
	}
	if string(want) != got {
		t.Error("kinds.txt differs from the lister output; regenerate: go run ./grammar/go > grammar/go/kinds.txt")
	}
}
