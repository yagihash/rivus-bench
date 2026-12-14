package combos

import (
	"strings"
)

// G23: the nest contexts (combos/<lang>/nest). A context is a pair <outer>+<inner> of sync contexts, and its template is not written: the
// inner context's template is rendered into the {BODY} of the outer's by Nest, from the templates of the base set (the argument direction)
// and of the return set (templates/<lang>/combos/ret). The fixtures are the ones of templates/<lang>/combos/nest/fixtures.json, each with
// its E representative and its control; a fixture whose `pkg` cell is n/a has no fixture here either. The return direction is generated into
// the same tree, in <fixture>--ret, like the async one.

// nestTemplate loads <outer>+<inner> as the composition of the two contexts' templates.
func nestTemplate(root, lang, pair string, ret bool) (*Template, error) {
	load := LoadTemplate
	if ret {
		load = LoadRetTemplate
	}
	outer, inner, _ := strings.Cut(pair, "+")
	o, err := load(root, lang, outer)
	if err != nil {
		return nil, err
	}
	i, err := load(root, lang, inner)
	if err != nil {
		return nil, err
	}
	return nestIn(lang == "rust", o, i, ret)
}

// nestGoDir is the Go nest set: combos/go/nest/fixtures, one package like a base fixture, in the argument direction or (ret) the return
// one, whose fixtures are <fixture>--ret. The cells of templates/go/combos/nest/na.json and todo.json (`<fixture>@<ctx>` or `<ctx>`, with
// `:ret` for the return direction) are skipped.
func nestGoDir(root string, ret bool) (goDir, error) {
	d, err := treeGoDir(root, TreeNest, ret)
	if err != nil {
		return d, err
	}
	if d.pick, err = NestFixtures(root, "go"); err != nil {
		return d, err
	}
	d.ctxs = NestContexts("go")
	d.load = func(root, lang, ctx string) (*Template, error) { return nestTemplate(root, lang, ctx, ret) }
	d.hopOrder = nil // the composed template has the order of its hops (Marker.Rank)
	return d, nil
}

// nestDartDir is the Dart nest set: combos/dart/nest/fixtures. The cells of templates/dart/combos/nest/na.json and todo.json are read as
// in the other trees. NestContexts returns every pair for Dart too: its `ref` pairs are cells that na.json marks n/a, with the reason of `ref`.
func nestDartDir(root string, ret bool) (dartDir, error) {
	d, err := treeDartDir(root, TreeNest, ret)
	if err != nil {
		return d, err
	}
	if d.pick, err = NestFixtures(root, "dart"); err != nil {
		return d, err
	}
	d.ctxs = d.ctxs[:0]
	for _, c := range NestContexts("dart") {
		if d.na[c] == "" {
			d.ctxs = append(d.ctxs, c)
		}
	}
	d.load = func(root, lang, ctx string) (*Template, error) { return nestTemplate(root, lang, ctx, ret) }
	d.hopOrder, d.imports, d.onceLoop = nil, "", false // sync contexts only; the composed template has the order of its hops (Marker.Rank)
	return d, nil
}

// nestRustDir is the Rust nest set: combos/rust/nest/fixtures, a crate per fixture.
func nestRustDir(root string, ret bool) (rustDir, error) {
	d, err := treeRustDir(root, TreeNest, ret)
	if err != nil {
		return d, err
	}
	if d.pick, err = NestFixtures(root, "rust"); err != nil {
		return d, err
	}
	d.ctxs = d.ctxs[:0]
	for _, c := range NestContexts("rust") {
		if d.na[c] == "" && d.todo[c] == "" {
			d.ctxs = append(d.ctxs, c)
		}
	}
	d.load = func(root, lang, ctx string) (*Template, error) { return nestTemplate(root, lang, ctx, ret) }
	return d, nil
}
