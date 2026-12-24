package scale

// dependencies says which shape has which dependency, in each language; a (lang, shape) that is not here has none. An entry reads
// the options, so a dependency may follow a size flag; a check has only meta.json, from which Meta.dependencyOptions gives it what an
// entry reads. The renderers of wrapdep, adapters, unwind, tables and funnel write their entry to meta.json; bigdep's meta.json has no dependency, and only the checks
// read its entries. Dir is also the name of the module, crate or path package, except for a cache (pub cache or Go module cache). scale_smoke in
// scripts/ci/lib.sh reads meta.json.
var dependencies = map[key]func(Options) Dependency{
	{"go", "bigdep"}:     always(Dependency{Dir: "biglib", Kind: "module"}),
	{"dart", "bigdep"}:   always(Dependency{Dir: "biglib", Kind: "path"}),
	{"rust", "bigdep"}:   always(Dependency{Dir: "biglib", Kind: "crate"}),
	{"go", "wrapdep"}:    always(Dependency{Dir: "wraplib", Kind: "module"}),
	{"dart", "wrapdep"}:  always(Dependency{App: pubApp, Dir: pubCache, Kind: "pub-cache"}),
	{"rust", "wrapdep"}:  always(Dependency{Dir: "wraplib", Kind: "crate"}),
	{"go", "adapters"}:   placedDep(Dependency{Dir: goCacheDir, Kind: "module-cache"}),
	{"dart", "adapters"}: placedDep(Dependency{App: pubApp, Dir: pubCache, Kind: "pub-cache"}),
	{"rust", "adapters"}: placedDep(Dependency{Dir: adapterLib, Kind: "crate"}),
	{"go", "unwind"}:     placedDep(Dependency{Dir: goCacheDir, Kind: "module-cache"}),
	{"dart", "unwind"}:   placedDep(Dependency{App: pubApp, Dir: pubCache, Kind: "pub-cache"}),
	{"go", "tables"}:     placedDep(Dependency{Dir: goCacheDir, Kind: "module-cache"}),
	{"dart", "tables"}:   placedDep(Dependency{App: pubApp, Dir: pubCache, Kind: "pub-cache"}),
	{"rust", "tables"}:   placedDep(Dependency{Dir: tableLib, Kind: "crate"}),
	{"go", "funnel"}:     placedDep(Dependency{Dir: goCacheDir, Kind: "module-cache"}),
	{"dart", "funnel"}:   placedDep(Dependency{App: pubApp, Dir: pubCache, Kind: "pub-cache"}),
	{"rust", "funnel"}:   placedDep(Dependency{Dir: funnelLib, Kind: "crate"}),
}

// placedDep is the entry of a placed shape: the dependency with -place dep, and none with app.
func placedDep(d Dependency) func(Options) Dependency {
	return func(o Options) Dependency {
		if o.Place != PlaceDep {
			return Dependency{}
		}
		return d
	}
}

// always is an entry that no option changes.
func always(d Dependency) func(Options) Dependency { return func(Options) Dependency { return d } }

// dependencyOf is the dependency of the program of the options, or nil.
func dependencyOf(o Options) *Dependency {
	entry, ok := dependencies[key{o.Lang, o.Shape}]
	if !ok {
		return nil
	}
	d := entry(o)
	if d == (Dependency{}) {
		return nil
	}
	return &d
}

// dependencyOptions are the options of a generated program as far as an entry of dependencies reads them, for a check. An entry that
// comes to read another option needs it here, from a key of meta.json.
func (m Meta) dependencyOptions() Options {
	return Options{Lang: m.Lang, Shape: m.Shape, N: m.N, Place: m.Place}
}
