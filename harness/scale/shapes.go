package scale

import (
	"fmt"
	"slices"
	"strings"
)

// The language-neutral tables of the shapes (the packages form reuses chain and dispatch).
// A shape is a short "meaning table": how many sources, sinks, functions and types a size N has, which sinks each unit holds, and
// which source reaches which sink. A renderer writes the code from the same table, and Rows turns the reach into the rows of
// flow.jsonl, so the truth and the code come from one loop. There is no language text here.

// Reach says that source Src reaches sink Sink; Implicit when only a branch on the source carries it.
type Reach struct {
	Src, Sink int
	Implicit  bool
}

// Unit is what one unit of a shape holds: the sink ids it records and the source ids it calls (a shape's entry calls the
// sources that no unit holds).
type Unit struct {
	Sources, Sinks []int
}

// Shape is the meaning table of one shape. All counts are per lane.
type Shape struct {
	Name string
	// Langs are the languages that have the shape; nil for all of them. It is for a shape that is not asked for in a language, not
	// for one the language cannot express or the harness cannot yet write: the entry in ShapeTables that sets it says why, and so
	// does the shape's row in docs/SPEC.md §9.
	Langs     []string
	Functions func(n int) int
	Types     func(n int) int
	Sources   func(n int) int
	Sinks     func(n int) int
	Units     func(n int) []Unit  // the things that grow with N, in order
	Reach     func(n int) []Reach // every pair that flows; the list is complete
	// Pkgs is the packages form (-pkgs P, P > 1): how many packages the program has besides its root (the P unit packages and, for
	// dispatch, the api package) and how many imports run between them. Nil for a shape that cannot be split.
	Pkgs func(p int) (packages, edges int)
	// WithAPI is the table of the same shape for -api m (the API functions the application calls). Nil for a shape without the option.
	WithAPI func(m int) Shape
	// WithKnobs is the table of the same shape for the given size flags (see Knobs). Nil for a shape without them.
	WithKnobs func(k KnobSet) Shape
	// OwnSink is the sink at which source src takes a control when it has no other row, a source whose every write a later one kills.
	// It must be a sink that src does not reach. Nil for a shape in which every source has a row.
	OwnSink func(n, src int) int
	// MaxN is the largest -n of the shape in every language, below the general MaxN; 0 for none. It is written as max_n.
	MaxN int
	// RunMaxN is the largest -n at which a program of the shape may be run; 0 for no limit. A larger one is for static analysis
	// only, and check-scale refuses it. It is written as run_max_n.
	RunMaxN int
	// RunMaxWhy says, in a refusal of check-scale, why a program above RunMaxN is not run.
	RunMaxWhy string
	// Placed says that the shape's library (types and function bodies) stands in the application or in a dependency, as -place
	// says. The application keeps the entry, the construction and every source and sink call, so the rows are the same in both.
	Placed bool
	// WithThrow is the table of the same shape for -throw (whether it throws). Nil for a shape without the option.
	WithThrow func(throw bool) Shape
}

// Has says whether the shape exists in the language.
func (s Shape) Has(lang string) bool { return s.Langs == nil || slices.Contains(s.Langs, lang) }

// only is the refusal of a language the shape does not have: "shape X is Go and Dart only".
func (s Shape) only() error {
	names := map[string]string{"go": "Go", "dart": "Dart", "rust": "Rust"}
	var ls []string
	for _, l := range s.Langs {
		ls = append(ls, names[l])
	}
	return fmt.Errorf("shape %s is %s only", s.Name, strings.Join(ls, " and "))
}

func fixed(v int) func(int) int { return func(int) int { return v } }
func plus(k int) func(int) int  { return func(n int) int { return n + k } }
func ints(lo, hi int) (s []int) {
	for i := lo; i < hi; i++ {
		s = append(s, i)
	}
	return
}

// diagonal is the reach of callsites, dispatch, closure and nest: source i reaches sink i and nothing else. units is how many.
func diagonal(units func(n int) int) (func(n int) []Unit, func(n int) []Reach) {
	return func(n int) (u []Unit) {
			for i := 0; i < units(n); i++ {
				u = append(u, Unit{Sources: []int{i}, Sinks: []int{i}})
			}
			return
		}, func(n int) (r []Reach) {
			for i := 0; i < units(n); i++ {
				r = append(r, Reach{Src: i, Sink: i})
			}
			return
		}
}

func mkDiagonal(name string, functions, types, count func(int) int) Shape {
	u, r := diagonal(count)
	return Shape{Name: name, Functions: functions, Types: types, Sources: count, Sinks: count, Units: u, Reach: r}
}

func withPkgs(s Shape, f func(p int) (int, int)) Shape { s.Pkgs = f; return s }

// ShapeTables are the six shapes of the plan, then bigdep, wide, wrap, recvswap, treewalk, ctxscc, hooks, recclosure, twice, wrapdep, adapters, unwind, tables, funnel, visitor, tostring, cursors and observed.
var ShapeTables = []Shape{
	// chain (§1.3): c0..c(N-1) call each other in a line. Source 0 travels the line (sinks 0..N-1) and reaches sink N+1 by a
	// branch (implicit); source 1 is a second parameter that reaches sink N, recorded by the last function.
	// Split, package k calls package k+1: P packages, P-1 imports.
	{Name: "chain", Pkgs: func(p int) (int, int) { return p, p - 1 }, Functions: plus(0), Types: fixed(0), Sources: fixed(2), Sinks: plus(2),
		Units: func(n int) (u []Unit) {
			for i := 0; i < n; i++ {
				u = append(u, Unit{Sinks: []int{i}})
			}
			u[n-1].Sinks = []int{n - 1, n, n + 1}
			return
		},
		Reach: func(n int) (r []Reach) {
			for i := 0; i < n; i++ {
				r = append(r, Reach{Src: 0, Sink: i})
			}
			return append(r, Reach{Src: 1, Sink: n}, Reach{Src: 0, Sink: n + 1, Implicit: true})
		}},
	// scc (§1.4): r0..r(N-1) in one ring. Source 0 reaches the record of every function and sink N (the returned value); source
	// 1 travels the ring unused and reaches nothing. No condition on a source, so no implicit flow.
	{Name: "scc", Functions: plus(0), Types: fixed(0), Sources: fixed(2), Sinks: plus(1),
		Units: func(n int) (u []Unit) {
			for i := 0; i < n; i++ {
				u = append(u, Unit{Sinks: []int{i}})
			}
			return
		},
		Reach: func(n int) (r []Reach) {
			for i := 0; i <= n; i++ {
				r = append(r, Reach{Src: 0, Sink: i})
			}
			return
		}},
	// callsites (§1.5): one helper and N callers, caller i sinks the helper's result of source i.
	mkDiagonal("callsites", plus(1), fixed(0), func(n int) int { return n }),
	// nest (§1.6): types T0..TN, level i holds source i; read sinks level i's value as sink i. Functions are build and read.
	mkDiagonal("nest", fixed(2), plus(1), plus(1)),
	// dispatch (§1.7): N implementations of one interface, unit i calls implementation i with source i.
	// Split, every unit package imports the api package: P+1 packages, P imports.
	withPkgs(mkDiagonal("dispatch", plus(0), plus(1), func(n int) int { return n }), func(p int) (int, int) { return p + 1, p }),
	// closure (§1.8): one helper and N functions, function i passes a closure over source i to it.
	mkDiagonal("closure", plus(1), fixed(0), func(n int) int { return n }),
	// bigdep (§1.9): N library functions in a separate package; the application calls M of them (-api, default DefaultAPI).
	bigdep(DefaultAPI),
	// wide (§1.10): see wide.
	wide(nil),
	// wrap (§1.11): see wrap.
	wrap(nil),
	// recvswap (§1.12): see recvswap.
	recvswap(nil),
	// treewalk: see treewalk.
	treewalk(),
	// ctxscc: see ctxscc.
	ctxscc(nil),
	// hooks: see hooks.
	hooks(),
	// recclosure: see recclosure.
	recclosure(),
	// twice: see twice.
	twice(),
	wrapdep(),
	adapters(),
	unwind(true),
	// tables: see tables.
	tables(nil),
	// funnel: see funnel.
	funnel(nil),
	// visitor: see visitor.
	visitor(nil),
	// tostring: see tostring.
	tostring(nil),
	// cursors: see cursors.
	cursors(nil),
	// observed: see observed.
	observed(nil),
}

// DefaultAPI is the default of -api: max(2, min(24, N/2)), so n3 gives 2, n12 gives 6, and a large N gives 24.
func DefaultAPI(n int) int { return max(2, min(24, n/2)) }

// APIKind is one of the six kinds of API function. API function i is of kind i mod 6; Flows says that it carries its argument to
// the sink of its unit (a callback kind passes it to the application's closure). Each kind has an int and a string variant.
type APIKind struct {
	Name  string
	Flows bool
}

// APIKinds are the kinds in the order of the cycle: three that carry the value, then three that do not.
var APIKinds = []APIKind{{"pass", true}, {"store", true}, {"callback", true}, {"drop", false}, {"store-other", false}, {"callback-const", false}}

// Family is one family of library filler: a block of 8 filler functions (a family instance) declares Types types and the functions
// Funcs, in order. Filler function f is the f%8-th function of block f/8, and block g is of family g mod 4; the last block may be
// partial. A language's renderer writes the bodies; the names and counts are the same in the three languages.
type Family struct {
	Name  string
	Types int
	Funcs [8]string
}

// Families are the four filler families (the library's syntax tree and visitor, stack and queue, sorted list, hash table).
var Families = [4]Family{
	{"tree", 2, [8]string{"accept", "walk", "eval", "depth", "count", "fold", "negate", "size"}},
	{"queue", 2, [8]string{"push", "pop", "peek", "len", "grow", "drain", "rotate", "clear"}},
	{"list", 1, [8]string{"insert", "find", "remove", "min", "merge", "split", "reverse", "len"}},
	{"table", 1, [8]string{"put", "get", "probe", "resize", "checksum", "remove", "has", "clear"}},
}

// FillerTypes is the number of types of f filler functions.
func FillerTypes(f int) (t int) {
	for g := 0; g*8 < f; g++ {
		t += Families[g%len(Families)].Types
	}
	return
}

// bigdep makes the table of the shape for an API size api(n): unit i is one call of API function i and the one sink of its result;
// the application is the only place with a source or a sink, so source i reaches sink i exactly when API function i carries the value.
// The filler is N-M functions; Functions counts the library and the M application units.
func bigdep(api func(n int) int) Shape {
	units, _ := diagonal(api)
	return Shape{Name: "bigdep", Sources: api, Sinks: api, Units: units,
		Functions: func(n int) int { return n + api(n) },
		Types:     func(n int) int { return FillerTypes(n - api(n)) },
		Reach: func(n int) (r []Reach) {
			for i := 0; i < api(n); i++ {
				if APIKinds[i%len(APIKinds)].Flows {
					r = append(r, Reach{Src: i, Sink: i})
				}
			}
			return
		},
		WithAPI: func(m int) Shape { return bigdep(fixed(m)) }}
}

// wrapdep is a chain of the functions wrap0..wrapN in a dependency: wrap0(f) returns f(), and wrapk(f) hands wrap(k-1) a closure of
// its own that calls f. N is the number of levels, each one closure. The application's one entry gives wrapN a closure that returns
// source 0, and a closure that returns a constant, and sinks both results: sink 0 is reached, sink 1 is dry (its control is source 0).
func wrapdep() Shape {
	return Shape{Name: "wrapdep", Functions: plus(2), Types: fixed(0), Sources: fixed(1), Sinks: fixed(2),
		Units: func(int) []Unit { return []Unit{{Sources: []int{0}, Sinks: []int{0, 1}}} },
		Reach: func(int) []Reach { return []Reach{{Src: 0, Sink: 0}} }}
}

// adaptersRunMaxN is the largest -n of adapters that was run in the three languages; adaptersMaxN is the largest that is built.
const (
	adaptersMaxN    = 10000
	adaptersRunMaxN = 1000
)

// adapters is N classes of one interface, one real one (Real) and N-1 wrappers (Wrap0..), each with -fields F fields. The
// application's build makes the real one and then one wrapper per level around it: N-1+R levels (-rewrap R), level j of class
// Wrap(j mod N-1). Wrapper i is of kind i mod 3: log (hands an injected function its own field 0), defer (queues the call of fn
// and runs it after the inner call) and close (calls fn unless a flag of the call is set); each hands the next one a closure that
// captures fn and reads its other fields into a field that nothing reads. Source 0 is Real's field 0, which reaches fn (sink 0);
// source 1 is every wrapper's field 0, which reaches the log functions (sink 1); source 2 is every other field, which reaches
// nothing.
func adapters() Shape {
	return Shape{Name: "adapters", Functions: plus(3), Types: plus(1), Sources: fixed(3), Sinks: fixed(2),
		Units: func(int) []Unit { return []Unit{{Sources: []int{0, 1, 2}, Sinks: []int{0, 1}}} },
		Reach: func(int) []Reach { return []Reach{{Src: 0, Sink: 0}, {Src: 1, Sink: 1}} },
		MaxN:  adaptersMaxN, RunMaxN: adaptersRunMaxN, RunMaxWhy: "a call runs through every wrapper, and larger chains were not run",
		Placed: true}
}

// unwindMaxN is the largest -n of unwind: at 5000 levels the Dart program overflows its stack.
const unwindMaxN = 1000

// unwind is N levels of nested closures that build a tree through a builder: each level adds -siblings elements and nests the next
// level in the last one. The deepest one takes a name (source 2) and an attribute (source 1) and, unless -throw no, throws a payload
// that holds the builder and the current node; the outermost function catches it. Source 0 is the name of the root. The catch sinks
// the node's attribute (sink 0) and the root's name (sink 1), and the code after it sinks the root's name (sink 2). Without the
// throw the catch never runs: sinks 0 and 1 are dry, their control is source 1, and source 2, which then has no other row, takes a
// control at sink 2.
//
// It is Go and Dart only because no Rust form was asked for; Rust can express it (panic_any, catch_unwind), so it is not n/a.
func unwind(throw bool) Shape {
	s := Shape{Name: "unwind", Langs: []string{"go", "dart"}, Functions: plus(4), Types: fixed(3), Sources: fixed(3), Sinks: fixed(3),
		Units: func(int) []Unit { return []Unit{{Sources: []int{1, 0, 2}, Sinks: []int{0, 1, 2}}} },
		Reach: func(int) []Reach { return []Reach{{Src: 1, Sink: 0}, {Src: 0, Sink: 1}, {Src: 0, Sink: 2}} },
		MaxN:  unwindMaxN, Placed: true, OwnSink: func(int, int) int { return 2 }, WithThrow: unwind}
	if !throw {
		s.Reach = func(int) []Reach { return []Reach{{Src: 0, Sink: 2}} }
	}
	return s
}

// funnel is N call sites of one function of a library, run: site i makes a closure that captures -captures variables, and run wraps
// it once and hands it through -levels functions, the last of which calls it. Sites 0 and N-1 sink what run returns (sinks 0 and 1)
// and their closures return sources 0 and 1; the closure of site 1 returns source 2, and its result goes nowhere. Every other site
// captures constants and sinks nothing. Each closure is a value of its own and nothing is stored, so a source reaches the sink of
// its own site only.
func funnel(k KnobSet) Shape {
	levels := Options{Shape: "funnel", Knobs: k}.knob("levels")
	return Shape{Name: "funnel",
		// a function per call site, run and the levels below it; the closures are not counted
		Functions: func(n int) int { return n + levels + 1 }, Types: fixed(0), Sources: fixed(3), Sinks: fixed(2),
		Units:  func(int) []Unit { return []Unit{{Sources: []int{0, 1, 2}, Sinks: []int{0, 1}}} },
		Reach:  func(int) []Reach { return []Reach{{Src: 0, Sink: 0}, {Src: 1, Sink: 1}} },
		Placed: true, WithKnobs: funnel}
}

// tablesMaxN is the largest -n of tables.
const tablesMaxN = 10000

// tables is N tables, each with an entity, a mutation and the builders Create, Update and Query, over one configuration and one
// execute function that reads the whole spec a builder makes: the fields, the predicates and the edges. Create and Update wrap the
// function that executes in the configuration's hooks, from the last to the first; Query wraps it in the interceptors. The
// application calls all three on every table. -fields is the columns of a table, -hooks the hooks of the configuration and -preds
// the predicates of the one observed query (every other has one). Source 0 is a column that the Create of table 0 sets and reaches
// sink 0, the entity it returns; source 1 is one that the Update of table 1 sets (sink 1); source 2 is the value of a predicate of
// the Query of table 2 (sink 2); source 3 is set and never read. The sizes of the meaning do not depend on any knob.
func tables(k KnobSet) Shape {
	o := Options{Shape: "tables", Knobs: k}
	fields, hooks := o.knob("fields"), o.knob("hooks")
	return Shape{Name: "tables",
		// the library's (tableLibFuncs), and the application's: a unit per table, the hooks, the interceptor, newConfig and the driver's three
		Functions: func(n int) int { return tableLibFuncs(n, fields) + n + hooks + 5 },
		// five per table, and the runtime's Driver, Selector, Pred, Field, Edge, Spec, Mutation, Mutator, Querier, Hook,
		// Interceptor and Config with the application's driver; what only one language declares is not counted
		Types:   func(n int) int { return 5*n + 13 },
		Sources: fixed(tableSources), Sinks: fixed(3),
		Units: func(int) []Unit {
			return []Unit{{Sources: []int{0, 3}, Sinks: []int{0}}, {Sources: []int{1}, Sinks: []int{1}}, {Sources: []int{2}, Sinks: []int{2}}}
		},
		Reach: func(int) []Reach { return []Reach{{Src: 0, Sink: 0}, {Src: 1, Sink: 1}, {Src: 2, Sink: 2}} },
		MaxN:  tablesMaxN, Placed: true, WithKnobs: tables}
}

// adapterLevels is the wrapper class of each level of adapters, from the inside out: n-1+rewrap levels over the n-1 classes.
func adapterLevels(n, rewrap int) []int {
	l := make([]int, n-1+rewrap)
	for j := range l {
		l[j] = j % (n - 1)
	}
	return l
}

// The kinds of wrapper of adapters: wrapper i is of kind i mod adapterKinds.
const (
	adapterLog = iota
	adapterDefer
	adapterClose
	adapterKinds
)

// ShapeByName finds a shape of the table.
func ShapeByName(name string) (Shape, bool) {
	for _, s := range ShapeTables {
		if s.Name == name {
			return s, true
		}
	}
	return Shape{}, false
}

// Rows makes the rows of one lane (its name, "int" or "string") without positions: the positives, one control per sink, and the
// implicit flag of the reach. The control of sink j is the first source after the lowest source that reaches j, in cyclic id
// order, that does not reach j. A source without any of these rows takes one more control, at OwnSink, so that the run of it is
// compared too. A sink that no source reaches (a dry sink) is allowed when a unit holds it: its control is that
// unit's first source, or source 0 when the unit has none. The renderer fills Fixture, Func, Source and Sink from its writer; Generate sorts.
func (s Shape) Rows(n int, lane string) []Flow {
	reach := s.Reach(n)
	reaches := make(map[[2]int]bool) // lookup only, never ranged over
	lowest := make([]int, s.Sinks(n))
	for j := range lowest {
		lowest[j] = -1
	}
	var rows []Flow
	for _, r := range reach {
		if r.Src < 0 || r.Src >= s.Sources(n) || r.Sink < 0 || r.Sink >= len(lowest) {
			panic(fmt.Sprintf("shape %s n=%d: reach %+v is outside %d sources and %d sinks", s.Name, n, r, s.Sources(n), len(lowest)))
		}
		reaches[[2]int{r.Src, r.Sink}] = true
		if lowest[r.Sink] < 0 || r.Src < lowest[r.Sink] {
			lowest[r.Sink] = r.Src
		}
		rows = append(rows, row(lane, r.Src, r.Sink, true, r.Implicit))
	}
	var dry map[int]int // built at the first dry sink, once: Units(n) is as long as the program
	ns := s.Sources(n)
	for j, lo := range lowest {
		if lo < 0 { // a dry sink: its control is the first source of the unit that holds it
			if dry == nil {
				dry = s.drySources(n)
			}
			c, ok := dry[j]
			if !ok {
				panic(fmt.Sprintf("shape %s n=%d: no source reaches sink %d", s.Name, n, j))
			}
			rows = append(rows, row(lane, c, j, false, false))
			continue
		}
		for k := 1; k < ns; k++ {
			c := (lo + k) % ns
			if !reaches[[2]int{c, j}] {
				rows = append(rows, row(lane, c, j, false, false))
				break
			}
		}
	}
	if s.OwnSink != nil {
		held := make([]bool, ns)
		for _, r := range rows {
			held[r.SrcID] = true
		}
		for src, ok := range held {
			if !ok {
				rows = append(rows, row(lane, src, s.OwnSink(n, src), false, false))
			}
		}
	}
	return rows
}

// drySources gives, for every sink a unit holds, the control it takes when no source reaches it: the first source of the first unit
// that holds the sink, or source 0 when that unit has no source. A sink that no unit holds is absent.
func (s Shape) drySources(n int) map[int]int { // lookup only, never ranged over
	m := make(map[int]int)
	if s.Units == nil {
		return m
	}
	for _, u := range s.Units(n) {
		src := 0
		if len(u.Sources) > 0 {
			src = u.Sources[0]
		}
		for _, sink := range u.Sinks {
			if _, ok := m[sink]; !ok {
				m[sink] = src
			}
		}
	}
	return m
}

func row(lane string, src, sink int, flow, implicit bool) Flow {
	return Flow{ID: fmt.Sprintf("%s-%d-%d", lane, src, sink), Flow: flow, Implicit: implicit, Type: lane, SrcID: src, SinkID: sink}
}

// unitRows is Shape.Rows of the shape `name` for one lane, for the shapes whose unit i is the function <prefix>u<i> that holds sink i:
// the renderer gives the source and sink positions by id.
func unitRows(name string, n int, lane, prefix string, src, sink func(id int) string) []Flow {
	sh, ok := ShapeByName(name)
	if !ok {
		panic("no shape " + name)
	}
	rows := sh.Rows(n, lane)
	for i := range rows {
		rows[i].Func = fmt.Sprintf("%su%d", prefix, rows[i].SinkID)
		rows[i].Source, rows[i].Sink = src(rows[i].SrcID), sink(rows[i].SinkID)
	}
	return rows
}

// WideSize is the size knobs of a wide value: Fields scalar fields per level type, Nest levels below the top type (Nest+1 types),
// Hops pass-through functions, Rebuild field-by-field copies before the hops and Filled slots that hold a caller's source.
type WideSize struct{ Fields, Nest, Hops, Rebuild, Filled int }

func wideSize(k KnobSet) WideSize {
	return WideSize{k.Knob("fields"), k.Knob("nest"), k.Knob("hops"), k.Knob("rebuild"), k.Knob("filled")}
}

// Slots is S, the scalar slots of one value: every field of every level.
func (w WideSize) Slots() int { return (w.Nest + 1) * w.Fields }

// drySlot is the slot after the last one that caller i filled: nothing wrote it, since Filled is less than Slots.
func (w WideSize) drySlot(i int) int { return (i%w.Slots() + w.Filled) % w.Slots() }

// Funcs are the functions of the wide emitter, per lane: new_wide, a setter and a getter per slot, the rebuild functions and
// the hops. Callers are not counted.
func (w WideSize) Funcs() int { return 2*w.Slots() + w.Rebuild + w.Hops + 1 }

// Types are the level types W0..W(Nest).
func (w WideSize) Types() int { return w.Nest + 1 }

// addTo adds the functions and types of the wide value to the counts of a shape: its own units for wide, a whole chain for wrap.
func (w WideSize) addTo(s Shape) Shape {
	functions, types := s.Functions, s.Types
	s.Functions = func(n int) int { return functions(n) + w.Funcs() }
	s.Types = func(n int) int { return types(n) + w.Types() }
	return s
}

// wide makes the table of the shape for the size knobs k (nil is the defaults): N callers, each with its own mutable wide value. Caller i
// writes source i into the K = Filled slots p = i mod S, ..., p+K-1 (mod S), has the value rebuilt Rebuild times and passed through the
// hops, and sinks slot p (sink 2i, reached) and the slot (p+K) mod S,
// which nothing wrote (sink 2i+1, a dry sink of unit i). A field that holds a constant is a real non-flow, found by the run.
func wide(k KnobSet) Shape {
	w := wideSize(k)
	return w.addTo(Shape{Name: "wide", Functions: plus(0), Types: fixed(0), Sources: func(n int) int { return n },
		Sinks: func(n int) int { return 2 * n },
		Units: func(n int) (u []Unit) {
			for i := 0; i < n; i++ {
				u = append(u, Unit{Sources: []int{i}, Sinks: []int{2 * i, 2*i + 1}})
			}
			return
		},
		Reach: func(n int) (r []Reach) {
			for i := 0; i < n; i++ {
				r = append(r, Reach{Src: i, Sink: 2 * i})
			}
			return
		},
		WithKnobs: wide})
}

// wrapOf is the table of a wrap program: wrap, and with -wrap-arg wide also the functions and types of the wide value. The reach, and so
// the rows, are the same.
func wrapOf(o Options) Shape {
	s := wrap(o.Knobs)
	if o.wrapWide() {
		return wideSize(o.Knobs).addTo(s)
	}
	return s
}

// The kinds of handler of wrap, by i mod 3 (WrapKind).
const (
	WrapPass  = iota // the chain hands the request on; the handler sinks it
	WrapConst        // the chain hands the request on; the handler sinks a constant
	WrapCut          // the middle wrapper drops the request; the handler sinks what it got
)

// WrapKind is the kind of handler i.
func WrapKind(i int) int { return i % 3 }

// wrapWideSlot is the slot that handler i of the overlap of wrap with the wide value reads: the first one unit i filled, or for a
// WrapConst handler the one after the last it filled, which nothing wrote.
func wrapWideSlot(ws WideSize, i int) int {
	if WrapKind(i) == WrapConst {
		return ws.drySlot(i)
	}
	return i % ws.Slots()
}

// wrap makes the table of the shape for the size knobs k (nil is the defaults): N handlers, each behind a chain of L = levels wrappers.
// Unit i calls the chain around handler i with source i. Only a WrapPass handler is reached; the other two sinks are dry, so the constant
// and the dropped request are real non-flows, found by the run. Functions: L wrappers, L builders of the whole chain, L builders of the
// cut chain, drop, N handlers and N units.
// Types: the named handler type.
func wrap(k KnobSet) Shape {
	l := k.Knob("levels")
	count := func(n int) int { return n }
	units, _ := diagonal(count)
	return Shape{Name: "wrap", Functions: func(n int) int { return 3*l + 1 + 2*n }, Types: fixed(1), Sources: count, Sinks: count, Units: units,
		Reach: func(n int) (r []Reach) {
			for i := 0; i < n; i++ {
				if WrapKind(i) == WrapPass {
					r = append(r, Reach{Src: i, Sink: i})
				}
			}
			return
		},
		WithKnobs: wrap}
}

// RecvWindow is W of recvswap: the spine nodes one call of put walks.
const RecvWindow = 3

// DefaultDepth is the default of -depth: max(2, N/2).
func DefaultDepth(n int) int { return max(2, n/2) }

// recvStarts are the spine nodes, lo to hi, whose calls cover node j; a call starts at a node below d. The range is empty (lo > hi) for
// a node that no call reaches.
func recvStarts(d, j int) (lo, hi int) { return max(0, j-RecvWindow+1), min(j, d-1) }

// recvLastCall is the last of the n calls that covers spine node j, or -1.
func recvLastCall(n, d, j int) int {
	last := -1
	for s, hi := recvStarts(d, j); s <= hi; s++ {
		last = max(last, s+(n-1-s)/d*d)
	}
	return last
}

// recvBCalls are the calls that cover spine node j and append a source (every third call).
func recvBCalls(n, d, j int) (calls []int) {
	for s, hi := recvStarts(d, j); s <= hi; s++ {
		for k := s; k < n; k += d {
			if k%3 == 0 {
				calls = append(calls, k)
			}
		}
	}
	return
}

// The source ids of recvswap: the a-sources of the even calls in call order, then the b-sources of every third call.
func recvASource(k int) int    { return k / 2 }
func recvBSource(n, k int) int { return (n+1)/2 + k/3 }

// recvswap makes the table of the shape for the size knobs k (nil is the default depth): call i of n is spine[i mod D].put(a, b, W),
// which writes s = a and appends b to l at W nodes from there down; a is a source when i is even, b when i mod 3 = 0. After all calls,
// spine node j of D+W has the sinks 3j (s: only the last call that covers it, a strong update), 3j+1 (l: every covering call) and
// 3j+2 (the s of its side leaf, which is never written: a dry sink). The sinks are in one unit without a source, so a dry one takes
// source 0 as its control.
//
// Some sinks have more than one control: an a-source whose writes later calls all overwrite, and that no other row names, takes a
// control at the s sink of the first node it wrote, 3(i mod D). It adds a check of that kill and loosens none.
//
// Functions are put, build and readout. A renderer adds the drivers and, in every language, splits readout by -per-file spine nodes,
// each part calling the next, so the functions of the meta also grow with D; every sink id keeps one call site.
func recvswap(k KnobSet) Shape {
	depth := func(n int) int { return Options{N: n, Knobs: k}.knob("depth") }
	sinks := func(n int) int { return 3 * (depth(n) + RecvWindow) }
	return Shape{Name: "recvswap", Functions: fixed(3), Types: fixed(1), Sinks: sinks,
		Sources: func(n int) int { return (n+1)/2 + (n+2)/3 },
		Units: func(n int) (u []Unit) {
			for i := 0; i < n; i++ {
				var c Unit
				if i%2 == 0 {
					c.Sources = append(c.Sources, recvASource(i))
				}
				if i%3 == 0 {
					c.Sources = append(c.Sources, recvBSource(n, i))
				}
				u = append(u, c)
			}
			return append(u, Unit{Sinks: ints(0, sinks(n))})
		},
		Reach: func(n int) (r []Reach) {
			d := depth(n)
			for j := 0; j < d+RecvWindow; j++ {
				if c := recvLastCall(n, d, j); c >= 0 && c%2 == 0 {
					r = append(r, Reach{Src: recvASource(c), Sink: 3 * j})
				}
				for _, c := range recvBCalls(n, d, j) {
					r = append(r, Reach{Src: recvBSource(n, c), Sink: 3*j + 1})
				}
			}
			return
		},
		OwnSink: func(n, src int) int {
			k := 2 * src // the call of the source
			if a := (n + 1) / 2; src >= a {
				k = 3 * (src - a)
			}
			return 3 * (k % depth(n))
		},
		WithKnobs: recvswap}
}

// TreewalkMaxN is the cap of treewalk: its positive rows grow as N squared.
const TreewalkMaxN = 1000

// treeDead says that kind i of n records a constant instead of the walked value, so its sink is dry, and that its source is not used.
func treeDead(n, i int) bool { return i%10 == 9 || i == n-1 }

// treeHasSource says that kind i of n calls source: the live kinds (even and not dead) and the dead ones.
func treeHasSource(n, i int) bool { return i%2 == 0 || treeDead(n, i) }

// treePreorder are the kinds in the order walk visits them: depth first from part 0, child 2i+1 before child 2i+2. The reference to
// the parent meets a part that is already done, so it adds nothing to the order.
func treePreorder(n int) []int {
	order := make([]int, 0, n)
	var walk func(i int)
	walk = func(i int) {
		if i < n {
			order = append(order, i)
			walk(2*i + 1)
			walk(2*i + 2)
		}
	}
	walk(0)
	return order
}

// treeUnits are the kinds 0 to n-1: kind i holds sink i and, when it calls source, the next source id.
func treeUnits(n int) (u []Unit) {
	src := 0
	for i := range n {
		c := Unit{Sinks: []int{i}}
		if treeHasSource(n, i) {
			c.Sources = []int{src}
			src++
		}
		u = append(u, c)
	}
	return
}

// treewalk makes the table of the shape: N kinds of one interface, part i with the references to parts 2i+1, 2i+2 (below N) and to its
// parent, and one walk from part 0 that visits each part once. walk adds the kind's k to the value, records it at sink i, passes the
// kind's references to a callback that walks them with the value, and returns it. k is a source in a live kind and a constant in the
// others, so the source of a live kind reaches its own sink and every sink walked after it, except the dead ones. A dead kind takes
// its source into a field that nothing reads: that source reaches nothing, and is the control of the kind's dry sink.
//
// Each kind has three functions (each, walk, link); a renderer adds the driver. The types are the interface and the N kinds.
func treewalk() Shape {
	return Shape{Name: "treewalk", MaxN: TreewalkMaxN,
		Functions: func(n int) int { return 3 * n }, Types: plus(1), Sinks: plus(0),
		Sources: func(n int) (k int) {
			for i := range n {
				if treeHasSource(n, i) {
					k++
				}
			}
			return
		},
		Units: treeUnits,
		Reach: func(n int) (r []Reach) {
			units, order := treeUnits(n), treePreorder(n)
			for at, j := range order {
				if treeDead(n, j) || !treeHasSource(n, j) {
					continue
				}
				for _, i := range order[at:] {
					if !treeDead(n, i) {
						r = append(r, Reach{Src: units[j].Sources[0], Sink: i})
					}
				}
			}
			return
		}}
}

// The caps of ctxscc: -n (the run time of a language's deepest form) and -fields (run and check time grow with its powers).
const (
	CtxsccMaxN      = 3000
	CtxsccMaxFields = 64
)

// DefaultClosures is the default of -closures: N/2.
func DefaultClosures(n int) int { return n / 2 }

// ctxSplit cuts the F value fields of ctxscc into the a fields of the cycle and the b fields of the chain.
func ctxSplit(f int) (a, b int) { a = (f + 1) / 2; return a, f - a }

// ctxWrite adds all of the set in field From to the set in field To. A field's id is its sink id: a0..a(F-1) are 0..F-1, w is F
// and spare, which nothing writes, is F+1.
type ctxWrite struct{ From, To int }

// ctxFieldName is the name of the field with id j of a context with f value fields: a0..a(f-1), then w and spare.
func ctxFieldName(f, j int) string {
	switch j {
	case f:
		return "w"
	case f + 1:
		return "spare"
	}
	return fmt.Sprintf("a%d", j)
}

// ctxWriteList are the writes for F fields: the cycle a0->a1->...->a(a-1)->a0 (none for a = 1, where it is a write of a0 to itself),
// the bridge a0->a(a+b/2), the chain a(a)->...->a(F-1), and w->a(a).
func ctxWriteList(f int) (ws []ctxWrite) {
	a, b := ctxSplit(f)
	if a > 1 {
		for i := range a {
			ws = append(ws, ctxWrite{i, (i + 1) % a})
		}
	}
	ws = append(ws, ctxWrite{0, a + b/2})
	for i := a; i < f-1; i++ {
		ws = append(ws, ctxWrite{i, i + 1})
	}
	return append(ws, ctxWrite{f, a})
}

// ctxWrites are the writes of each of the n functions, in the order the function makes them: the list, reversed (so a value needs
// several rounds to get through), dealt round-robin. With more functions than writes, the writes are repeated, so every function
// writes.
func ctxWrites(n, f int) [][]ctxWrite {
	list := ctxWriteList(f)
	slices.Reverse(list)
	out := make([][]ctxWrite, n)
	for j := range max(n, len(list)) {
		out[j%n] = append(out[j%n], list[j%len(list)])
	}
	return out
}

// ctxClosureEdge says that the ring call of function i, to function (i+1)%n, is made from a closure that the loop helper runs.
// Exactly c of the n ring calls are, evenly spaced. It changes how a call is made, never whether it exists.
func ctxClosureEdge(n, c, i int) bool { return (i+1)*c/n > i*c/n }

// ctxExtraCalls are the functions that function i of n calls besides its ring call at -calls k, all directly. None at k = 1. Above
// that function 0 is the hub: it calls every other function once, and every other function calls it k-1 times. A renderer puts them
// under the same `if n > 0` as the ring call and passes n - N (N a literal), so the callee writes and stops: run time stays linear.
func ctxExtraCalls(n, k, i int) []int {
	switch {
	case k < 2:
		return nil
	case i == 0:
		return ints(1, n)
	}
	return make([]int, k-1) // k-1 times function 0
}

// ctxscc makes the table of the shape for the size knobs k (nil is the defaults): N functions in one ring share one context with F
// set-valued fields, w and spare, and each copies some fields into others (ctxWrites). The driver puts source j into a_j (j < F) and
// source F into w, replaces w with a literal, runs the ring F rounds, which is enough for every value to reach every field it can, and
// then records field j at sink j. So a source of the cycle reaches the cycle and, over the bridge, the chain from a(a+b/2); a source of
// the chain reaches the fields from its own on; source F, overwritten, reaches nothing. N, -closures and -calls do not change it.
//
// Functions are the N of the ring and the loop helper; a renderer adds the constructor, the driver and what reads a set. The type is
// the context.
func ctxscc(k KnobSet) Shape {
	f := k.Knob("fields")
	return Shape{Name: "ctxscc", MaxN: CtxsccMaxN, Functions: plus(1), Types: fixed(1), Sources: fixed(f + 1), Sinks: fixed(f + 2),
		Units: func(int) []Unit { return []Unit{{Sinks: ints(0, f+2)}} },
		Reach: func(int) (r []Reach) {
			a, b := ctxSplit(f)
			for src := range f {
				var sinks []int
				if src < a {
					sinks = append(ints(0, a), ints(a+b/2, f)...)
				} else {
					sinks = ints(src, f)
				}
				for _, j := range sinks {
					r = append(r, Reach{Src: src, Sink: j})
				}
			}
			return
		},
		WithKnobs: ctxscc}
}

// The program of hooks: a hub holds a list of N closures, closure i made by the factory of unit i, which writes its argument into a
// deep field of object i. The owner's methods are add, fire(i, x), swap(a, b) and all(x). The driver, in this order:
//
//  1. vals[i] = source(i), and builds object i and adds its closure.
//  2. x := source(N+1), then the stirring calls of hookStir with x.
//  3. swap(3m, 3m+1) for every even m with 3m+1 < N.
//  4. fire(i, vals[i]) for i = 2, 5, 8, ...: every one is overwritten by the next step.
//  5. all(source(N)).
//  6. fire(i, vals[i]) for every other i.
//
// Then it records the written field of object i at sink i and its spare field, which nothing writes, at sink N+i. The loops of steps
// 3, 4 and 6 are loops of the program, so these four places are the only calls of the owner's methods besides the stirring and add:
// the calling places depend on -places alone. The per-unit statements are in part functions of hookPart units.

// hookPart is the number of units of one part function, and the most calls one function of the tree above the parts makes.
const hookPart = 100

// hookOp is the owner's method a stirring call runs.
type hookOp int

const (
	hookSwap hookOp = iota // swap(A, B)
	hookFire               // fire(A, x)
	hookAll                // all(x)
)

// hookCall is one stirring call, with the literal indices it takes.
type hookCall struct {
	Op   hookOp
	A, B int
}

// hookStir are the p calls of the stirring phase, in order, which a renderer cuts into functions of -per-func calls. Block k of four
// is swap(a, b), fire(a, x), swap(a, b), all(x) with a = k%n and b = (k+1)%n; the calls of an incomplete last block are all
// fire(a, x), so that the swaps cancel in pairs.
func hookStir(n, p int) []hookCall {
	calls := make([]hookCall, p)
	for i := range calls {
		k := i / 4
		a, b := k%n, (k+1)%n
		c := hookCall{Op: hookFire, A: a}
		if k < p/4 {
			switch i % 4 {
			case 0, 2:
				c = hookCall{Op: hookSwap, A: a, B: b}
			case 3:
				c = hookCall{Op: hookAll}
			}
		}
		calls[i] = c
	}
	return calls
}

// hookOverwritten says that closure i is fired in step 4, before all(source(N)), and not in step 6.
func hookOverwritten(i int) bool { return i%3 == 2 }

// hookPartner is the position that the closure of object i has after the swaps of step 3, which is also the object whose closure is
// at position i.
func hookPartner(n, i int) int {
	if m := i / 3; m%2 == 0 && 3*m+1 < n && i%3 < 2 {
		return 3*m + 1 - i%3
	}
	return i
}

// hooks makes the table of the shape. Source i (below N) reaches the sink of the object whose closure is at position i when step 6
// fires it; the overwritten ones reach nothing. Source N, the value of all, reaches the sinks of the overwritten positions. Source
// N+1, the stirring value, is always overwritten and reaches nothing. The spare sinks are dry. No size flag changes this.
//
// Functions are the N factories and the four methods of the hub; a renderer adds the drivers and the parts. The types are the hub
// and the type of each object.
func hooks() Shape {
	return Shape{Name: "hooks", Functions: plus(4), Types: plus(1), Sources: plus(2),
		Sinks: func(n int) int { return 2 * n },
		Units: func(n int) (u []Unit) {
			for i := range n {
				u = append(u, Unit{Sources: []int{i}, Sinks: []int{i, n + i}})
			}
			return
		},
		Reach: func(n int) (r []Reach) {
			for i := range n {
				if hookOverwritten(i) {
					r = append(r, Reach{Src: n, Sink: i})
				} else {
					r = append(r, Reach{Src: i, Sink: hookPartner(n, i)})
				}
			}
			return
		},
		// Asked only for a source without a row: one that reaches nothing, an overwritten one or N+1.
		OwnSink: func(n, src int) int {
			if src < n {
				return src
			}
			return 0
		}}
}

// recclosure: N independent copies, each with its own type and its own method read, which at every level of a recursion reads the
// fields of its receiver, stores a closure over them and over the receiver's next in its argument, calls itself on the argument with
// a new object, and returns the first field. The closure is never called, and it is stored before the recursive call, on every path.
// Source 2i goes into all the fields of copy i's object n, source 2i+1 into those of the object m that n.next holds, and sink i
// records n.read(n, 2): source 2i reaches sink i, and source 2i+1 reaches nothing. -fields (F) changes what is read and captured,
// not the table. Functions are the copy's unit and its read.
func recclosure() Shape {
	return Shape{Name: "recclosure",
		Functions: func(n int) int { return 2 * n }, Types: plus(0), Sources: func(n int) int { return 2 * n }, Sinks: plus(0),
		Units: func(n int) (u []Unit) {
			for i := range n {
				u = append(u, Unit{Sources: []int{2 * i, 2*i + 1}, Sinks: []int{i}})
			}
			return
		},
		Reach: func(n int) (r []Reach) {
			for i := range n {
				r = append(r, Reach{Src: 2 * i, Sink: i})
			}
			return
		}}
}

// twiceRunMaxN is the largest -n of twice that is run: a run of the program makes about 2^(n+1) calls per value.
const twiceRunMaxN = 24

// twice is the functions f0..fn: f0(s) returns s, and fk(s) returns f(k-1)(f(k-1)(s)), so a value goes through every level twice.
// The entry u0 gives fn(source(0)) to sink 0, and calls fn(source(1)) and drops the result. f0 is the identity, and if f(k-1) is
// the identity then so is fk: the rows do not depend on n, so they hold at the sizes that cannot be run too.
func twice() Shape {
	return Shape{Name: "twice", Functions: plus(2), Types: fixed(0), Sources: fixed(2), Sinks: fixed(1), RunMaxN: twiceRunMaxN,
		RunMaxWhy: "the run time of the program doubles with each level",
		Reach:     func(int) []Reach { return []Reach{{Src: 0, Sink: 0}} }}
}

// The program of visitor: K node classes (-kinds), accept(v, x) of kind k calling the method of v for kind k, and N visitor classes,
// each with all K methods. The tree is a fixed chain of one node of each kind, from kind 0 down, ending in a leaf that returns x, so the
// recursion is 2K calls deep at any N; by declared types the methods of all visitors and kinds form one group.
//
// Every method calls accept of its node's child with its own receiver. In visitor i only the method of kind visitorKind(i, K) is the
// active one, the others return what the child returns. The active one takes r from the child, records r at sink i and its spare
// field, which nothing writes, at sink visitorSpare(n, i), and returns r + source(i), or, in a dead visitor, source(i) alone. The
// driver takes x := source(n), walks the tree with visitor 0 to n-1, each from the value the one before returned, and records the
// last value at sink visitorFinal(n).
//
// With -switch 1 the visitor changes at every node: a method hands its child not its receiver but the next one (visitorNext), and
// every accept and method also takes t, the visitor whose active method does its work. Walk i starts at visitor visitorStart(i, K)
// with t = i, so visitor i meets the node of its kind. Before those walks, one walk from each visitor with t = -1 and a literal
// value, the result dropped, so that every method runs.

// maxVisitorMethods caps -n times -kinds of visitor, the visit methods of one lane.
const maxVisitorMethods = 100000

// visitorKind is the kind of the one active method of visitor i of k kinds.
func visitorKind(i, k int) int { return i % k }

// visitorDead says that the active method of visitor i drops the value of its child.
func visitorDead(i int) bool { return i%5 == 1 }

// visitorStart is the visitor that walk i starts at with -switch 1.
func visitorStart(i, k int) int { return i - i%k }

// visitorNext is the visitor that visitor i of n hands its child with -switch 1.
func visitorNext(n, i int) int { return (i + 1) % n }

// visitorFinal is the sink of the value the last walk returns, and visitorSpare the sink of the spare field of visitor i. Source i
// (below n) is visitor i's, sink i too, and source n is the value the first walk starts from.
func visitorFinal(n int) int    { return n }
func visitorSpare(n, i int) int { return n + 1 + i }

// visitor makes the table of the shape for the size knobs k (nil is the defaults). Sink i, and the final sink as sink n, takes the
// value as it is after the walks of visitors 0 to i-1, so it is reached by the sources d to i-1, d the last dead visitor below i, and
// without one by the sources 0 to i-1 and source n. The spare sinks are dry. Neither -kinds nor -switch changes this.
//
// Functions are the n*K visit methods and the accept of the K node classes and of the leaf; a renderer adds the drivers. The types are
// the two interfaces, the n visitors, the K node classes and the leaf.
func visitor(k KnobSet) Shape {
	kinds := k.Knob("kinds")
	return Shape{Name: "visitor",
		Functions: func(n int) int { return n*kinds + kinds + 1 }, Types: func(n int) int { return n + kinds + 3 },
		Sources: plus(1), Sinks: func(n int) int { return 2*n + 1 },
		Units: func(n int) (u []Unit) {
			for i := range n {
				u = append(u, Unit{Sources: []int{i}, Sinks: []int{i, visitorSpare(n, i)}})
			}
			return
		},
		Reach: func(n int) (r []Reach) {
			dead := -1
			for i := range n + 1 { // sink i; i = n is the final one
				if dead < 0 {
					r = append(r, Reach{Src: n, Sink: i})
				}
				for src := max(dead, 0); src < i; src++ {
					r = append(r, Reach{Src: src, Sink: i})
				}
				if i < n && visitorDead(i) {
					dead = i
				}
			}
			return
		},
		WithKnobs: visitor}
}

// The program of tostring: N classes that implement one method (the standard string method of the language, and an int method of
// its own for the int lane), P places (-places), each one call expression of the method in a function of its own, and a pool that
// holds one object of each class. A place receives M classes at run time (-mixed): called for bucket b, it calls the method of the
// objects b to b+M-1 (mod N) and joins the results. Bucket b (one per class) calls the places p with p%N == b and, without one (b >=
// P), the place b%P, and records the joined value at sink b. Object i holds source i in a field, which its method returns. A quiet
// class (tostringQuiet) returns a literal instead and is also called directly, at a sink of its own (tostringQuietSink); the field
// of an overwritten class (tostringOverwritten) gets a literal before any call. So no function grows with a knob but a bucket, whose
// calls are split into part functions of hookPart.

// tostringQuiet says that the method of class i does not read the field.
func tostringQuiet(i int) bool { return i%6 == 1 }

// tostringOverwritten says that the field of object i is overwritten with a literal before any call.
func tostringOverwritten(i int) bool { return i%6 == 5 }

// tostringQuietSink is the sink of the direct call of the quiet class i of n. Sink b below n is bucket b's, and source i object i's.
func tostringQuietSink(n, i int) int { return n + i/6 }

// tostringPlaces are the places that bucket b of n calls, of p places, in the order of the calls.
func tostringPlaces(n, p, b int) (places []int) {
	for q := b; q < p; q += n {
		places = append(places, q)
	}
	if b >= p {
		places = append(places, b%p)
	}
	return
}

// tostring makes the table of the shape for the size knobs k (nil is the defaults). Source c reaches bucket sink b when c is one of
// the M classes from b and is neither quiet nor overwritten; the sinks of the direct calls are dry. -places does not change this. A
// source without a row (a quiet or overwritten one that is no sink's control) gets a control at sink c.
//
// Functions are the N methods, the P places and the N buckets; a renderer adds the part functions and the drivers. Types are the N
// classes; a renderer adds the interface of a method that the language does not have.
func tostring(k KnobSet) Shape {
	mixed, places := k.Knob("mixed"), k.Knob("places")
	return Shape{Name: "tostring",
		Functions: func(n int) int { return 2*n + places }, Types: plus(0),
		Sources: plus(0), Sinks: func(n int) int { return n + (n+4)/6 },
		Units: func(n int) (u []Unit) {
			for i := range n {
				sinks := []int{i}
				if tostringQuiet(i) {
					sinks = append(sinks, tostringQuietSink(n, i))
				}
				u = append(u, Unit{Sources: []int{i}, Sinks: sinks})
			}
			return
		},
		Reach: func(n int) (r []Reach) {
			for c := range n {
				if tostringQuiet(c) || tostringOverwritten(c) {
					continue
				}
				for j := range mixed {
					r = append(r, Reach{Src: c, Sink: (c - j + n) % n})
				}
			}
			return
		},
		OwnSink:   func(n, src int) int { return src },
		WithKnobs: tostring}
}

// The program of cursors: N calling places, a function use_i(c) each, and I implementations (-impls) of a cursor interface, with a
// call that advances and a call that reads the current element. The interface is the program's own in Go (Next and Value) and in
// Rust (the trait Cursor, advance and current; std's Iterator::next does both), and Iterator of dart:core in Dart (moveNext and
// current). Every implementation yields the same sequence
// through different storage and different code: (0) an array and an index, (1) linked nodes, (2) two fields and a state number,
// (3) a ring buffer with a head offset, (4) a reversed array read from the end, (5) a front and a back stack with a refill, (6) two
// arrays for the even and the odd positions, (7) a data array behind an index table, (8) an array of chunks.
//
// The driver builds, in place, a cursor of implementation cursorsImpl(i, I) over [source(i), a literal] and calls use_i with it.
// use_i, by cursorsCase(i): 0 advances once and records the current element at sink i; 1 advances twice and records it, the literal,
// so the source is skipped; 2 advances until the end, sums or concatenates the elements and records the result.

// cursorsImpl is the implementation, of impls, of the cursor of place i.
func cursorsImpl(i, impls int) int { return (i + i/impls) % impls }

// cursorsCase is what use_i does with its cursor: 0 reads the first element, 1 the second, 2 all of them.
func cursorsCase(i int) int { return i % 3 }

// cursors makes the table of the shape for the size knobs k (nil is the defaults). Source i reaches sink i, except in case 1. -impls
// does not change this.
//
// Functions are the N places and the two methods of each implementation; a renderer adds the drivers. Types are the interface, the I
// implementations and the node of the linked one. That is the count of a lane in Go and Rust; the Dart renderer counts one type
// less, since its interface is not a type of the program.
func cursors(k KnobSet) Shape {
	impls := k.Knob("impls")
	return Shape{Name: "cursors",
		Functions: func(n int) int { return n + 2*impls }, Types: fixed(impls + 2),
		Sources: plus(0), Sinks: plus(0),
		Units: func(n int) (u []Unit) {
			for i := range n {
				u = append(u, Unit{Sources: []int{i}, Sinks: []int{i}})
			}
			return
		},
		Reach: func(n int) (r []Reach) {
			for i := range n {
				if cursorsCase(i) != 1 {
					r = append(r, Reach{Src: i, Sink: i})
				}
			}
			return
		},
		OwnSink:   func(n, src int) int { return src },
		WithKnobs: cursors}
}

// The program of observed: values that can be observed, and their subscribers. An Item holds a value and a list of Followers; its
// setter returns when the value does not change, and else calls refresh on every follower. N columns, a function column_i each: a
// value written from outside (base), a chain of C (-chain) computed values over it and a Watch, a subscriber that records the last
// value at sink i. Every computed value is an instance of a class of its own (N*C classes), which is an Item and a Follower: its
// getter assigns through the inherited setter on first use, and its refresh assigns again. With -reads 2 a computed value adds (or
// concatenates) a second value, other, an Item of the column that holds a constant. So the getters, the setter and the refresh
// methods call each other, and the group of functions that do so grows with N. column_i writes source(i) into its base, and no
// function grows with N.

// observed makes the table of the shape for the size knobs k (nil is the defaults). Source i reaches sink i and nothing else;
// neither -chain nor -reads changes this.
//
// Functions are the N columns, the getter and refresh of every computed value, and follow, the getter and setter of Item and
// refresh of Watch; a renderer adds the drivers. Types are Follower, Item, Watch and the N*C classes of the computed values.
//
// The shape is for Go and Dart for now: Rust is not written yet.
func observed(k KnobSet) Shape {
	chain := k.Knob("chain")
	s := mkDiagonal("observed", func(n int) int { return n*(2*chain+1) + 4 }, func(n int) int { return n*chain + 3 }, plus(0))
	s.Langs = []string{"go", "dart"}
	s.OwnSink = func(n, src int) int { return src }
	s.WithKnobs = observed
	return s
}
