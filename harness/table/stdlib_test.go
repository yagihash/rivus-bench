package table

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"
)

// A row may name a function and an operand with hyphens (`map-value-write@range-values-ptr`, `json.Unmarshal@outside-a`), and an entry
// may list the implicit-call kinds of its call.
func TestLoadStdlibHyphenRowsAndImplicitCalls(t *testing.T) {
	const entry = `[{"row": %q, "std": %q, "pkg": "maps", "kind": "collections", "slots": ["S", "X", "SINK"], "control": "X", "body": ["s := {S}", "{SINK}(s)"], "implicit_calls": ["std-callback"], "flows": [{"id": "a", "from": "S", "to": "SINK", "via": "std-call", "type": "string", "carry": "whole"}]}]`
	for _, c := range []struct{ row, std string }{
		{"map-value-write@range-values-ptr", "map-value-write"},
		{"json.Unmarshal@outside-a", "json.Unmarshal"},
	} {
		p := filepath.Join(t.TempDir(), "collections.json")
		if err := os.WriteFile(p, []byte(fmt.Sprintf(entry, c.row, c.std)), 0o644); err != nil {
			t.Fatal(err)
		}
		ms, err := LoadStdlib(p, "collections")
		ic, ierr := StdImplicitCalls(p, ms)
		if err != nil || ierr != nil || len(ms) != 1 || len(ic[c.row]) != 1 {
			t.Errorf("%s: got %v, %v, %v, %v", c.row, ms, err, ic, ierr)
		}
	}
}

// The Rust stdlib crate is named after the kind (cargoToml in harness/gen), so a kind must be a valid Cargo package name that is not a
// crate of the standard distribution.
func TestStdKindsAreCargoNames(t *testing.T) {
	re := regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)
	for _, k := range StdKinds {
		if !re.MatchString(k) || slices.Contains([]string{"std", "core", "alloc", "test", "proc_macro"}, k) {
			t.Errorf("kind %q is not usable as the name of a Cargo package", k)
		}
	}
}

// The row form stays bounded: a `-` may not start or end an operand, and an operand may not be empty.
func TestStdRowReBounds(t *testing.T) {
	for _, row := range []string{"f@-a", "f@a-", "f@", "f@A", "f@a b", "@a"} {
		if stdRowRe.MatchString(row) {
			t.Errorf("%q is accepted", row)
		}
	}
	for _, row := range []string{"f@a-b", "map-value-write@range-values-ptr", "json.Unmarshal@outside-a", "String.*@s"} {
		if !stdRowRe.MatchString(row) {
			t.Errorf("%q is rejected", row)
		}
	}
}

// A row name of `implicit_calls` or `html_pass` that matches no entry of the table fails, and does not pass unnoticed.
func TestStdExtrasFailOnUnknownRow(t *testing.T) {
	const entry = `[{"row": "a", "std": "a", "pkg": "maps", "kind": "collections", "slots": ["S", "X", "SINK"], "control": "X", "body": ["s := {S}", "{SINK}(s)"], "implicit_calls": ["std-callback"], "html_pass": true, "flows": [{"id": "a", "from": "S", "to": "SINK", "via": "std-call", "type": "string", "carry": "whole"}]}]`
	p := filepath.Join(t.TempDir(), "collections.json")
	if err := os.WriteFile(p, []byte(entry), 0o644); err != nil {
		t.Fatal(err)
	}
	ms, err := LoadStdlib(p, "collections")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := StdImplicitCalls(p, ms); err != nil {
		t.Errorf("a known row: %v", err)
	}
	if _, err := StdHTMLPass(p, ms); err != nil {
		t.Errorf("a known row: %v", err)
	}
	other := []Meaning{{Row: "b", Flows: ms[0].Flows}}
	if _, err := StdImplicitCalls(p, other); err == nil {
		t.Error("implicit_calls on an unknown row passed")
	}
	if _, err := StdHTMLPass(p, other); err == nil {
		t.Error("html_pass on an unknown row passed")
	}
}
