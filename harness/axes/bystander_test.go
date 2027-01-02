package axes

import (
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// In every pair of variants x and x-alone of the bystander axis, nothing differs but the unused type: the flow and control lines are the
// same, and the decls of x are those of x-alone with one block, which starts with the declaration of the type, put in.
func TestBystanderPairsDifferInTheTypeOnly(t *testing.T) {
	typeStart := map[string]string{"go": "type idle{N} ", "dart": "class Idle{N} ", "rust": "struct Idle{N}"}
	for lang, start := range typeStart {
		tables, err := Load(TablesDir(filepath.Join("..", ".."), lang))
		if err != nil {
			t.Fatal(err)
		}
		byName := map[string]Variant{}
		for _, v := range tables["bystander"].Variants {
			byName[v.Name] = v
		}
		var names []string
		for _, p := range PlanFor(lang) {
			if p.Axis == "bystander" {
				names = p.Variants
			}
		}
		if len(names) == 0 {
			t.Errorf("%s: the plan gives no names for the axis bystander", lang)
		}
		for _, name := range names {
			if strings.HasSuffix(name, "-alone") {
				continue
			}
			with, ok1 := byName[name]
			alone, ok2 := byName[name+"-alone"]
			if !ok1 || !ok2 {
				t.Errorf("%s: %s or %s-alone is missing", lang, name, name)
				continue
			}
			if with.NA != alone.NA || !slices.Equal(with.Flow, alone.Flow) || !slices.Equal(with.Ctrl, alone.Ctrl) || !slices.Equal(with.Ctrl2, alone.Ctrl2) ||
				!reflect.DeepEqual(with.ImplicitCalls, alone.ImplicitCalls) || !reflect.DeepEqual(with.SinkIn, alone.SinkIn) {
				t.Errorf("%s: %s and %s-alone differ outside decls and imports", lang, name, name)
			}
			for _, im := range alone.Imports {
				if !slices.Contains(with.Imports, im) {
					t.Errorf("%s: %s-alone imports %s, %s does not", lang, name, im, name)
				}
			}
			if with.NA != "" {
				continue
			}
			// The added block is where the two decls first differ.
			i := 0
			for i < len(alone.Decls) && i < len(with.Decls) && with.Decls[i] == alone.Decls[i] {
				i++
			}
			end := i + len(with.Decls) - len(alone.Decls)
			if end <= i || !slices.Equal(with.Decls[end:], alone.Decls[i:]) {
				t.Errorf("%s: the decls of %s are not those of %s-alone with one block put in", lang, name, name)
				continue
			}
			added := slices.DeleteFunc(slices.Clone(with.Decls[i:end]), func(l string) bool { return l == "" })
			if len(added) == 0 || !strings.HasPrefix(added[0], start) {
				t.Errorf("%s: what %s adds does not start with %q: %q", lang, name, start, added)
			}
		}
	}
}

// PlanFor takes a variant name or a language in Only that is not there as nothing, so a misspelled one is caught here.
func TestPlanOnly(t *testing.T) {
	for _, p := range Plan {
		langs := p.Langs
		if langs == nil {
			langs = []string{"go", "dart", "rust"}
		}
		for name, only := range p.Only {
			if !slices.Contains(p.Variants, name) {
				t.Errorf("%s: Only names %q, which is not a variant of the axis", p.Axis, name)
			}
			for _, l := range only {
				if !slices.Contains(langs, l) {
					t.Errorf("%s: Only[%q] names %q, which is not a language of the axis", p.Axis, name, l)
				}
			}
		}
	}
}
