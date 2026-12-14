package coverage

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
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

// The base rows with an asm combos fixture are the ones whose cells carry `arch`: SPEC §3 says the cells "whose fixtures contain `asm!(`" do,
// while the code takes `arch` from the base row. In every combos tree of the repository, a base row has the arch cells exactly when one
// of its combos fixtures (<base fixture>--...) contains `asm!(`.
func TestComboArchIsAsmFixtures(t *testing.T) {
	sum, err := BuildSummary("../..")
	if err != nil {
		t.Fatal(err)
	}
	cl := sum.Combos["rust"]
	if cl == nil {
		t.Skip("no rust combos")
	}
	bases := map[string]bool{}
	for _, r := range cl.Rows {
		bases[r.Fixture] = true
	}
	asm := map[string]bool{}
	err = filepath.WalkDir("../../combos/rust", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Name() != "fixture.rs" {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil || !bytes.Contains(b, []byte("asm!(")) {
			return err
		}
		name, best := filepath.Base(filepath.Dir(p)), ""
		for f := range bases {
			if (name == f || strings.HasPrefix(name, f+"--")) && len(f) > len(best) {
				best = f
			}
		}
		if best == "" {
			t.Errorf("%s: no base fixture", p)
			return nil
		}
		asm[best] = true
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(asm) == 0 {
		t.Fatal("no combos fixture with asm!( found: the walk is wrong")
	}
	for name, m := range map[string]*ComboLang{"combos": sum.Combos["rust"], "return": sum.CombosRet["rust"], "xmod": sum.CombosXmod["rust"], "async": sum.CombosAsync["rust"], "dyn": sum.CombosDyn["rust"], "nest": sum.CombosNest["rust"]} {
		if m == nil {
			continue
		}
		for _, r := range m.Rows {
			if got := r.Arch != ""; got != asm[r.Fixture] {
				t.Errorf("%s cell %s: arch=%q, but the base row has an asm combos fixture: %v", name, r.ID, r.Arch, asm[r.Fixture])
			}
		}
	}
}
