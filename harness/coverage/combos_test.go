package coverage

import (
	"encoding/json"
	"strings"
	"testing"
)

// A combos cell carries the `arch` of its base row's fixture, in every matrix; a cell of another fixture, and a missing matrix, are left as they are.
func TestMarkComboArch(t *testing.T) {
	cl := &ComboLang{Rows: []ComboRow{{ID: "rust-a@call", Fixture: "a"}, {ID: "rust-b@call", Fixture: "b"}}}
	markComboArch(cl, map[string]string{"a": "x86_64"})
	markComboArch(nil, map[string]string{"a": "x86_64"})
	if cl.Rows[0].Arch != "x86_64" || cl.Rows[1].Arch != "" {
		t.Errorf("arch: %+v", cl.Rows)
	}
	b, err := json.Marshal(cl.Rows[1])
	if err != nil || strings.Contains(string(b), "arch") {
		t.Errorf("a cell without arch has the field: %s %v", b, err)
	}
}
