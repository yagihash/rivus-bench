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
	return Nest(o, i, ret)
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
