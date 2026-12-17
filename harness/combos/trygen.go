package combos

// TRY-a: the try contexts (combos/<lang>/try). A fixture is one of the E representatives of templates/<lang>/combos/try/fixtures.json, with its
// control (no I): the body of the base row, with its one sink call, sits inside the exception handling of the context's template
// (templates/<lang>/combos/try/<ctx>.tmpl). The argument direction only. A cell that the language cannot write is n/a (or todo) in
// templates/<lang>/combos/try/na.json (todo.json), `<fixture>@<ctx>` or `<ctx>`, as in the other trees.

// tryGoDir is the Go try set: combos/go/try/fixtures.
func tryGoDir(root string) (goDir, error) {
	d, err := treeGoDir(root, TreeTry, false)
	if err != nil {
		return d, err
	}
	d.pick, err = TryFixtures(root, "go")
	d.hopOrder = map[string][]string{} // the call into the function first, then the functions that its unwind runs, in the text's order
	for _, c := range TryContexts("go") {
		d.hopOrder[c] = []string{"arg-param", "unwind"}
	}
	return d, err
}

// tryDartDir is the Dart try set: combos/dart/try/fixtures.
func tryDartDir(root string) (dartDir, error) {
	d, err := treeDartDir(root, TreeTry, false)
	if err != nil {
		return d, err
	}
	d.imports, d.onceLoop = "", false // sync contexts only
	d.pick, err = TryFixtures(root, "dart")
	return d, err
}

// tryRustDir is the Rust try set: combos/rust/try/fixtures, a crate per fixture.
func tryRustDir(root string) (rustDir, error) {
	d, err := treeRustDir(root, TreeTry, false)
	if err != nil {
		return d, err
	}
	d.pick, err = TryFixtures(root, "rust")
	return d, err
}
