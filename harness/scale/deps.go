package scale

// dependencies says which shape has which dependency, in each language; a (lang, shape) that is not here has none. The renderers
// of wrapdep write its entry to meta.json; bigdep's meta.json has no dependency, and only the checks read its entries. Dir is also
// the name of the module, crate or path package, except for a pub cache. scale_smoke in scripts/ci/lib.sh reads meta.json.
var dependencies = map[key]Dependency{
	{"go", "bigdep"}:    {Dir: "biglib", Kind: "module"},
	{"dart", "bigdep"}:  {Dir: "biglib", Kind: "path"},
	{"rust", "bigdep"}:  {Dir: "biglib", Kind: "crate"},
	{"go", "wrapdep"}:   {Dir: "wraplib", Kind: "module"},
	{"dart", "wrapdep"}: {App: wrapdepApp, Dir: wrapdepCache, Kind: "pub-cache"},
	{"rust", "wrapdep"}: {Dir: "wraplib", Kind: "crate"},
}

// dependencyOf is the entry of dependencies, or nil.
func dependencyOf(lang, shape string) *Dependency {
	d, ok := dependencies[key{lang, shape}]
	if !ok {
		return nil
	}
	return &d
}
