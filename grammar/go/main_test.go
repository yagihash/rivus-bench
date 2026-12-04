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

func TestOperators(t *testing.T) {
	var buf bytes.Buffer
	if err := writeOperators(&buf); err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("operators.txt")
	if err != nil {
		t.Fatal(err)
	}
	if string(want) != buf.String() {
		t.Error("operators.txt differs from the lister output; regenerate: go run ./grammar/go -operators > grammar/go/operators.txt")
	}
	for _, l := range []string{"BranchStmt goto:label", "BranchStmt fallthrough", "BinaryExpr &^", "BinaryExpr &&", "UnaryExpr <-", "UnaryExpr ~"} {
		if !strings.Contains(buf.String(), l+"\n") {
			t.Errorf("missing %s", l)
		}
	}
	for _, l := range []string{"BranchStmt goto\n", "BranchStmt fallthrough:label", "UnaryExpr *", "UnaryExpr &&", "BinaryExpr <-", "BinaryExpr ~"} {
		if strings.Contains(buf.String(), l) {
			t.Errorf("Go does not allow %q", l)
		}
	}
}
