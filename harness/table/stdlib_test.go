package table

import (
	"fmt"
	"os"
	"path/filepath"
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
		ic, ierr := StdImplicitCalls(p)
		if err != nil || ierr != nil || len(ms) != 1 || len(ic[c.row]) != 1 {
			t.Errorf("%s: got %v, %v, %v, %v", c.row, ms, err, ic, ierr)
		}
	}
}
