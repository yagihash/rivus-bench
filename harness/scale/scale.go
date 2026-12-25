// Package scale generates programs of a chosen shape and size N, with value-flow truth. Go standard library
// only, plus the exported constants of harness/truth; harness/truth must never import this package (the Rust shared input hash
// covers harness/truth and what it imports). Languages and shapes register themselves (RegisterLang, RegisterShape, RegisterPkgs
// from an init in <lang>.go and <lang>_<shape>.go), so adding one edits no central list.
package scale

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/yagihash/rivus-bench/harness/truth"
)

// Schema is the version of meta.json.
const Schema = 1

// Langs and Shapes are the names the CLI accepts.
var (
	Langs  = []string{"go", "dart", "rust"}
	Shapes = []string{"chain", "scc", "callsites", "nest", "dispatch", "closure", "bigdep", "wide", "wrap", "recvswap", "treewalk", "ctxscc", "hooks", "recclosure", "twice", "wrapdep", "adapters", "unwind", "tables", "funnel", "visitor", "tostring", "cursors", "observed"}
)

// The values of -place.
const (
	PlaceApp = "app"
	PlaceDep = "dep"
)

// The values of -throw.
const (
	ThrowYes = "yes"
	ThrowNo  = "no"
)

// Limits of -n. A shape may have a lower upper limit (Shape.MaxN).
const (
	MinN = 3
	MaxN = 100000
)

// Source is one generated file.
type Source struct {
	Name string
	Text []byte
}

// Flow is one row of flow.jsonl. The fields are in the alphabetical order of their keys, so the encoding has sorted keys. SrcID and
// SinkID sort the rows and are not written. sink_type is not used by G11.
type Flow struct {
	Fixture  string `json:"fixture"`
	Flow     bool   `json:"flow"`
	Func     string `json:"func"`
	ID       string `json:"id"` // <lane>-<source id>-<sink id>
	Implicit bool   `json:"implicit"`
	Sink     string `json:"sink"`   // file:line:col of the sink( token
	Source   string `json:"source"` // file:line:col of the source( token
	Type     string `json:"type"`   // the lane: "int" or "string"
	SrcID    int    `json:"-"`
	SinkID   int    `json:"-"`
}

// Counts are what a user plots a measurement against.
type Counts struct {
	Files       int `json:"files"`
	Functions   int `json:"functions"`
	ImportEdges int `json:"import_edges,omitempty"`      // -pkgs only: imports between the packages (see Shape.Pkgs)
	LibFiles    int `json:"library_files,omitempty"`     // bigdep, wrapdep and a placed shape with -place dep only: the files of the dependency
	LibFuncs    int `json:"library_functions,omitempty"` // bigdep, wrapdep and a placed shape with -place dep only: the functions of the dependency, which Functions includes
	Lines       int `json:"lines"`
	Packages    int `json:"packages,omitempty"` // -pkgs only: the packages the units are split into, and the api package of dispatch
	Rows        int `json:"rows"`
	Sinks       int `json:"sinks"`
	Slots       int `json:"slots,omitempty"` // wide only: S = (nest+1)*fields, the scalar slots of one value
	Sources     int `json:"sources"`
	Types       int `json:"types"`
}

// Dependency is where the dependency of a program is, in meta.json.
type Dependency struct {
	App  string `json:"app,omitempty"` // the application's directory, when it is not the whole program (Dart)
	Dir  string `json:"dir"`           // Kind "pub-cache": what PUB_CACHE names; else the directory of the dependency
	Kind string `json:"kind"`          // "module" or "module-cache" (Go), "crate" (Rust), "pub-cache" or "path" (Dart; "path" is not in meta.json)
}

// Meta is meta.json (keys in alphabetical order, see Flow).
type Meta struct {
	API         int         `json:"api,omitempty"`      // bigdep only: -api M, the API functions the application calls
	Calls       int         `json:"calls,omitempty"`    // ctxscc only: -calls K, when not 1
	Captures    int         `json:"captures,omitempty"` // funnel only: -captures M
	Chain       int         `json:"chain,omitempty"`    // observed only: -chain C
	Closures    *int        `json:"closures,omitempty"` // ctxscc only: -closures C (a pointer, since 0 is a value)
	Complete    bool        `json:"complete"`
	Counts      Counts      `json:"counts"`
	Dependency  *Dependency `json:"dependency,omitempty"` // wrapdep and a placed shape with -place dep only
	Depth       *int        `json:"depth,omitempty"`      // wide and wrap -wrap-arg wide: -nest D, as of hooks (a pointer, since 0 is a value); recvswap: -depth D
	Fields      int         `json:"fields,omitempty"`     // wide, wrap -wrap-arg wide, ctxscc, recclosure, adapters and tables: -fields F
	Filled      int         `json:"filled,omitempty"`     // wide and wrap -wrap-arg wide: -filled K, when not 1
	FlowSources []int       `json:"flow_sources"`
	Hooks       int         `json:"hooks,omitempty"` // tables only: -hooks H
	Hops        int         `json:"hops,omitempty"`  // wide and wrap -wrap-arg wide: -hops H
	Impls       int         `json:"impls,omitempty"` // cursors only: -impls I
	Kinds       int         `json:"kinds,omitempty"` // visitor only: -kinds K
	Lang        string      `json:"lang"`
	LangVersion string      `json:"lang_version"`
	Levels      int         `json:"levels,omitempty"` // wrap and funnel: -levels L
	MaxN        int         `json:"max_n,omitempty"`  // the largest N the language builds (a cap), 0 for none
	Mixed       int         `json:"mixed,omitempty"`  // tostring only: -mixed M
	N           int         `json:"n"`
	PerFile     int         `json:"per_file"`
	PerFunc     int         `json:"per_func,omitempty"`  // hooks only: -per-func Q, when not 100
	Pkgs        int         `json:"pkgs,omitempty"`      // -pkgs P, only when the program is split (P > 1)
	Place       string      `json:"place,omitempty"`     // adapters, unwind, tables and funnel: -place, "app" or "dep"
	Places      int         `json:"places,omitempty"`    // hooks and tostring: -places P
	Preds       int         `json:"preds,omitempty"`     // tables only: -preds Q
	Reads       int         `json:"reads,omitempty"`     // observed only: -reads R
	Rebuild     int         `json:"rebuild,omitempty"`   // wide and wrap -wrap-arg wide: -rebuild R
	Rewrap      *int        `json:"rewrap,omitempty"`    // adapters only: -rewrap R (a pointer, since 0 is a value)
	RunMaxN     int         `json:"run_max_n,omitempty"` // the largest N at which the program may be run, 0 for no limit
	Schema      int         `json:"schema"`
	Shape       string      `json:"shape"`
	Siblings    int         `json:"siblings,omitempty"` // unwind only: -siblings W
	Switch      int         `json:"switch,omitempty"`   // visitor only: -switch 1, left out at 0
	Throw       string      `json:"throw,omitempty"`    // unwind only: -throw, "yes" or "no"
	Toolchain   string      `json:"toolchain"`
	Types       []string    `json:"types"`
	Window      int         `json:"window,omitempty"`   // recvswap only: W, the nodes one call walks
	WrapArg     string      `json:"wrap_arg,omitempty"` // wrap only: "wide" for -wrap-arg wide
}

// Program is one generated directory: the named sources, the truth and its meta.
type Program struct {
	Sources []Source
	Flows   []Flow
	Meta    Meta
}

// Options of one program. The zero Types is "both", PerFile 250, Pkgs 1, Root ".".
type Options struct {
	Lang, Shape string
	N           int
	Types       string // int, string or both
	PerFile     int
	Pkgs        int
	API         int     // -api M (bigdep only); 0 is the default, DefaultAPI(N)
	Knobs       KnobSet // the per-shape size flags that were given (see Knobs)
	WrapArg     string  // -wrap-arg (wrap only): what the request is, "lane" (also "") or "wide"
	Place       string  // -place (a placed shape only): where the library stands, "app" (also "") or "dep"
	Throw       string  // -throw (unwind only): whether the deepest element throws, "yes" (also "") or "no"
	Root        string  // where truth/<lang>/_meta.json is read
}

// Lanes are the lane names of the options, in order.
func (o Options) Lanes() []string {
	switch o.Types {
	case "int":
		return []string{"int"}
	case "string":
		return []string{"string"}
	}
	return []string{"int", "string"}
}

// APIOrDefault is -api M of a shape that has the option (bigdep): the option, or DefaultAPI(N).
func (o Options) APIOrDefault() int {
	if o.API != 0 {
		return o.API
	}
	return DefaultAPI(o.N)
}

func (o Options) withDefaults() Options {
	if o.Types == "" {
		o.Types = "both"
	}
	if o.PerFile == 0 {
		o.PerFile = 250
	}
	if o.Pkgs == 0 {
		o.Pkgs = 1
	}
	if o.Root == "" {
		o.Root = "."
	}
	if sh, ok := ShapeByName(o.Shape); ok && sh.Placed && o.Place == "" {
		o.Place = PlaceApp
	}
	if sh, ok := ShapeByName(o.Shape); ok && sh.WithThrow != nil && o.Throw == "" {
		o.Throw = ThrowYes
	}
	return o
}

// Validate refuses what the generator does not make; it does not look at the registry.
func (o Options) Validate() error {
	o = o.withDefaults()
	if !slices.Contains(Langs, o.Lang) {
		return fmt.Errorf("unknown lang %q (go, dart or rust)", o.Lang)
	}
	if !slices.Contains(Shapes, o.Shape) {
		return fmt.Errorf("unknown shape %q (%s)", o.Shape, strings.Join(Shapes, ", "))
	}
	if sh, ok := ShapeByName(o.Shape); ok && !sh.Has(o.Lang) {
		return sh.only()
	}
	maxN := MaxN
	if sh, ok := ShapeByName(o.Shape); ok && sh.MaxN > 0 {
		maxN = sh.MaxN
	}
	if o.N < MinN || o.N > maxN {
		return fmt.Errorf("-n %d: must be from %d to %d", o.N, MinN, maxN)
	}
	if !slices.Contains([]string{"int", "string", "both"}, o.Types) {
		return fmt.Errorf("-type %q: int, string or both", o.Types)
	}
	if o.PerFile < 1 {
		return fmt.Errorf("-per-file %d: must be at least 1", o.PerFile)
	}
	if o.Pkgs < 1 {
		return fmt.Errorf("-pkgs %d: must be at least 1", o.Pkgs)
	}
	if o.API != 0 {
		sh, _ := ShapeByName(o.Shape)
		switch {
		case sh.WithAPI == nil:
			return fmt.Errorf("-api %d: only bigdep has API functions", o.API)
		case o.API < 2 || o.API > o.N:
			return fmt.Errorf("-api %d: must be from 2 to -n %d", o.API, o.N)
		}
	}
	if o.Place != "" {
		if sh, _ := ShapeByName(o.Shape); !sh.Placed {
			return fmt.Errorf("-place %q: shape %s has no placement", o.Place, o.Shape)
		}
		if o.Place != PlaceApp && o.Place != PlaceDep {
			return fmt.Errorf("-place %q: app or dep", o.Place)
		}
	}
	if o.Throw != "" {
		if sh, _ := ShapeByName(o.Shape); sh.WithThrow == nil {
			return fmt.Errorf("-throw %q: shape %s has no -throw", o.Throw, o.Shape)
		}
		if o.Throw != ThrowYes && o.Throw != ThrowNo {
			return fmt.Errorf("-throw %q: yes or no", o.Throw)
		}
	}
	if err := o.validateKnobs(); err != nil {
		return err
	}
	if o.Pkgs > 1 {
		switch o.Shape {
		case "bigdep", "wrapdep", "adapters", "unwind", "tables", "funnel":
			return fmt.Errorf("-pkgs %d: %s is one application and one dependency, not P packages", o.Pkgs, o.Shape)
		case "scc", "ctxscc":
			return fmt.Errorf("-pkgs %d: %s is one cycle, and a cycle across Go packages is not legal; the three languages keep one rule", o.Pkgs, o.Shape)
		case "chain", "dispatch":
		default:
			return fmt.Errorf("-pkgs %d: only chain and dispatch can be split into packages", o.Pkgs)
		}
		if o.Pkgs > o.N {
			return fmt.Errorf("-pkgs %d is above -n %d", o.Pkgs, o.N)
		}
	}
	return nil
}

// Renderer makes the sources, the rows and the shape's counts (Functions, Types, Sources, Sinks) of one (lang, shape).
// It reads only its options; Generate fills the rest of the meta.
type Renderer func(o Options) (Program, error)

// Checker builds and runs a generated directory and checks its truth.
type Checker func(dir string, m Meta) error

type key struct{ lang, shape string }

var (
	langs      = map[string]Checker{}
	renderers  = map[key]Renderer{}
	pkgsShapes = map[key]bool{}
)

// RegisterLang registers a language (its checker); a language that is not registered is "not implemented yet".
func RegisterLang(lang string, c Checker) { langs[lang] = c }

// RegisterShape registers the renderer of a shape for a language.
func RegisterShape(lang, shape string, r Renderer) { renderers[key{lang, shape}] = r }

// RegisterPkgs says that the registered shape also supports -pkgs, which adds its n12-p3 program to Committed.
func RegisterPkgs(lang, shape string) { pkgsShapes[key{lang, shape}] = true }

// Registered says whether the language is registered.
func Registered(lang string) bool { _, ok := langs[lang]; return ok }

// Generate makes one program. The output is a function of the options and of truth/<lang>/_meta.json.
func Generate(o Options) (Program, error) {
	o = o.withDefaults()
	if err := o.Validate(); err != nil {
		return Program{}, err
	}
	if !Registered(o.Lang) {
		return Program{}, fmt.Errorf("lang %s: not implemented yet", o.Lang)
	}
	r, ok := renderers[key{o.Lang, o.Shape}]
	if !ok {
		return Program{}, fmt.Errorf("shape %s for lang %s: not implemented yet", o.Shape, o.Lang)
	}
	if o.Pkgs > 1 && !pkgsShapes[key{o.Lang, o.Shape}] {
		return Program{}, fmt.Errorf("-pkgs for shape %s, lang %s: not implemented yet", o.Shape, o.Lang)
	}
	p, err := r(o)
	if err != nil {
		return Program{}, err
	}
	ver, tool, err := readToolchain(o.Root, o.Lang)
	if err != nil {
		return Program{}, err
	}
	sort.Slice(p.Sources, func(i, j int) bool { return p.Sources[i].Name < p.Sources[j].Name })
	for i := range p.Flows {
		if p.Flows[i].Fixture == "" {
			p.Flows[i].Fixture = fmt.Sprintf("%s-n%d", o.Shape, o.N)
		}
	}
	sort.SliceStable(p.Flows, func(i, j int) bool {
		a, b := p.Flows[i], p.Flows[j]
		if a.Type != b.Type {
			return a.Type < b.Type
		}
		if a.SrcID != b.SrcID {
			return a.SrcID < b.SrcID
		}
		if a.SinkID != b.SinkID {
			return a.SinkID < b.SinkID
		}
		return a.Flow && !b.Flow
	})
	c := p.Meta.Counts
	c.Files, c.Rows, c.Lines = len(p.Sources), len(p.Flows), 0
	for _, s := range p.Sources {
		c.Lines += bytes.Count(s.Text, []byte("\n"))
	}
	pkgs := 0 // the shape table decides whether there is a packages form, and its counts
	if sh, ok := ShapeByName(o.Shape); ok && o.Pkgs > 1 && sh.Pkgs != nil {
		pkgs = o.Pkgs
		c.Packages, c.ImportEdges = sh.Pkgs(o.Pkgs)
	}
	api := 0
	if sh, ok := ShapeByName(o.Shape); ok && sh.WithAPI != nil {
		api, c.LibFuncs = o.APIOrDefault(), o.N
	}
	maxN := p.Meta.MaxN // a cap of this language alone, set by its renderer
	if sh, ok := ShapeByName(o.Shape); ok && sh.MaxN > 0 && (maxN == 0 || sh.MaxN < maxN) {
		maxN = sh.MaxN // the lower cap holds
	}
	meta := Meta{API: api, Complete: true, Pkgs: pkgs, FlowSources: truth.FlowSources, Lang: o.Lang, LangVersion: ver, MaxN: maxN, N: o.N, PerFile: o.PerFile,
		Schema: Schema, Shape: o.Shape, Toolchain: tool, Types: o.Lanes()}
	if sh, ok := ShapeByName(o.Shape); ok {
		meta.RunMaxN = sh.RunMaxN
		if sh.Placed {
			meta.Place = o.Place
		}
		if sh.WithThrow != nil {
			meta.Throw = o.Throw
		}
	}
	for _, k := range KnobsOf(o.form()) { // the knobs the shape takes, so the table drives the meta keys too
		v := o.knob(k.Flag)
		switch k.Flag {
		case "siblings":
			meta.Siblings = v
		case "hooks":
			meta.Hooks = v
		case "preds":
			meta.Preds = v
		case "fields":
			meta.Fields = v
		case "rewrap":
			meta.Rewrap = &v
		case "nest":
			meta.Depth = &v
		case "hops":
			meta.Hops = v
		case "rebuild":
			meta.Rebuild = v
		case "filled":
			if v > 1 { // left out at the default, as rebuild at 0
				meta.Filled = v
			}
		case "levels":
			meta.Levels = v
		case "depth":
			meta.Depth, meta.Window = &v, RecvWindow
		case "closures":
			meta.Closures = &v
		case "captures":
			meta.Captures = v
		case "calls":
			if v > 1 { // left out at the default, as filled
				meta.Calls = v
			}
		case "places":
			meta.Places = v
		case "per-func":
			if v != k.Def { // left out at the default
				meta.PerFunc = v
			}
		case "kinds":
			meta.Kinds = v
		case "switch":
			meta.Switch = v
		case "mixed":
			meta.Mixed = v
		case "impls":
			meta.Impls = v
		case "chain":
			meta.Chain = v
		case "reads":
			meta.Reads = v
		}
	}
	if o.wrapWide() {
		meta.WrapArg = o.WrapArg
	}
	meta.Counts = c
	meta.Dependency = p.Meta.Dependency // set by the renderer: it is a matter of the language
	p.Meta = meta
	return p, nil
}

// GenerateChecked is Generate run twice; the two programs must be the same.
func GenerateChecked(o Options) (Program, error) {
	p, err := Generate(o)
	if err != nil {
		return p, err
	}
	q, err := Generate(o)
	if err != nil {
		return p, err
	}
	if !Same(p, q) {
		return p, fmt.Errorf("%s %s n=%d: two runs of the generator differ", o.Lang, o.Shape, o.N)
	}
	return p, nil
}

// Same compares two programs by their files.
func Same(a, b Program) bool {
	fa, fb := a.Files(), b.Files()
	if len(fa) != len(fb) {
		return false
	}
	for i := range fa {
		if fa[i].Name != fb[i].Name || !bytes.Equal(fa[i].Text, fb[i].Text) {
			return false
		}
	}
	return true
}

// Files are the sources and the two truth files, sorted by name: what is written to a directory.
func (p Program) Files() []Source {
	fs := append([]Source{}, p.Sources...)
	fs = append(fs, Source{FlowFile, FlowJSONL(p.Flows)}, Source{MetaFile, MetaJSON(p.Meta)})
	sort.Slice(fs, func(i, j int) bool { return fs[i].Name < fs[j].Name })
	return fs
}

// Names of the truth files.
const (
	FlowFile = "flow.jsonl"
	MetaFile = "meta.json"
)

func compact(v any) []byte {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	if err := e.Encode(v); err != nil {
		panic(err) // plain structs of strings, numbers and bools
	}
	return b.Bytes()
}

// FlowJSONL is the flow.jsonl text: one compact row per line, keys sorted, rows in the order they are given (Generate sorts them
// by type, source id, sink id, flow).
func FlowJSONL(rows []Flow) []byte {
	var b []byte
	for _, r := range rows {
		b = append(b, compact(r)...)
	}
	return b
}

// MetaJSON is the meta.json text.
func MetaJSON(m Meta) []byte { return compact(m) }

func readToolchain(root, lang string) (version, toolchain string, err error) {
	b, err := os.ReadFile(filepath.Join(root, "truth", lang, "_meta.json"))
	if err != nil {
		return "", "", err
	}
	var m struct {
		LangVersion string `json:"lang_version"`
		Toolchain   string `json:"toolchain"`
	}
	if err := json.Unmarshal(b, &m); err != nil {
		return "", "", fmt.Errorf("truth/%s/_meta.json: %v", lang, err)
	}
	if m.LangVersion == "" || m.Toolchain == "" {
		return "", "", fmt.Errorf("truth/%s/_meta.json: lang_version or toolchain is missing", lang)
	}
	return m.LangVersion, m.Toolchain, nil
}

// WriteDir writes the program into dir. dir must not exist, or be empty, or hold a program that gen-scale wrote earlier (it has a
// meta.json of this schema), which is then replaced; anything else is refused. A program of gen-scale holds exactly the files its
// meta counts (the sources, flow.jsonl and meta.json): a directory with an added or removed file has been edited, and is refused
// rather than emptied. Only the number of files is compared: an edit inside a file is not seen.
func WriteDir(dir string, p Program) error {
	ents, err := os.ReadDir(dir)
	switch {
	case os.IsNotExist(err):
	case err != nil:
		return err
	case len(ents) > 0:
		m, err := ReadMeta(dir)
		if err != nil {
			return fmt.Errorf("-out %s is not empty and holds no program of gen-scale (%v): refusing to write into it", dir, err)
		}
		have, err := countFiles(dir)
		if err != nil {
			return err
		}
		if want := m.Counts.Files + 2; have != want {
			return fmt.Errorf("-out %s holds %d files, but its meta.json counts %d (the sources, %s and %s): it was edited, refusing to delete it", dir, have, want, FlowFile, MetaFile)
		}
		for _, e := range ents {
			if err := os.RemoveAll(filepath.Join(dir, e.Name())); err != nil {
				return err
			}
		}
	}
	for _, f := range p.Files() {
		path := filepath.Join(dir, filepath.FromSlash(f.Name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, f.Text, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// countFiles counts the files below dir (not the directories).
func countFiles(dir string) (n int, err error) {
	err = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			n++
		}
		return err
	})
	return n, err
}

// ReadMeta reads the meta.json of a generated directory.
func ReadMeta(dir string) (Meta, error) {
	var m Meta
	b, err := os.ReadFile(filepath.Join(dir, MetaFile))
	if err != nil {
		return m, err
	}
	if err := json.Unmarshal(b, &m); err != nil {
		return m, fmt.Errorf("%s: %v", MetaFile, err)
	}
	if m.Schema != Schema || m.Shape == "" || m.Lang == "" {
		return m, fmt.Errorf("%s is not a scale meta.json of schema %d", MetaFile, Schema)
	}
	return m, nil
}

// Target is one committed program: where it lives and the options that make it.
type Target struct {
	Dir  string // relative to the root: perf/<lang>/<shape>/<size>
	Opts Options
}

// Committed is every registered (lang, shape) at n3 and n12, n3-min for a shape with size knobs, n12-rk for one that takes -rebuild,
// n12-dep (-place dep) for a placed shape, n12-nothrow and n12-nothrow-dep (-throw no) of a shape with -throw, n12-c0 (-closures 0)
// and n12-k2 (-calls 2) of ctxscc, n12-s1 (-switch 1) of visitor, n12-i9 (-impls 9) of cursors, n6, n3-r2 (-reads 2) and n3-c8
// (-chain 8) of observed, the packages programs of the shapes that registered -pkgs, the n12-wide program of wrap (-wrap-arg wide)
// and n25 of treewalk, sorted by Dir. A shape whose every size knob has its default equal to its minimum has no n3-min: it would be
// the same program as n3 (a size that follows N is not one of these knobs, as n3-min leaves it at its default).
func Committed(root string) []Target {
	var ts []Target
	for k := range renderers {
		if !Registered(k.lang) {
			continue
		}
		add := func(size string, n, perFile, pkgs int, knobs KnobSet) {
			ts = append(ts, Target{filepath.ToSlash(filepath.Join("perf", k.lang, k.shape, size)),
				Options{Lang: k.lang, Shape: k.shape, N: n, PerFile: perFile, Pkgs: pkgs, Knobs: knobs, Root: root}})
		}
		add("n3", 3, 250, 1, nil)
		add("n12", 12, 5, 1, nil)
		if pkgsShapes[k] {
			add("n12-p3", 12, 5, 3, nil)
		}
		if slices.ContainsFunc(KnobsOf(k.shape), func(e Knob) bool { return e.Flag == "rebuild" }) {
			add("n12-rk", 12, 5, 1, KnobSet{"rebuild": 2, "filled": 3})
		}
		if sh, ok := ShapeByName(k.shape); ok && sh.Placed {
			add("n12-dep", 12, 5, 1, nil)
			ts[len(ts)-1].Opts.Place = PlaceDep
		}
		if sh, ok := ShapeByName(k.shape); ok && sh.WithThrow != nil {
			add("n12-nothrow", 12, 5, 1, nil)
			ts[len(ts)-1].Opts.Throw = ThrowNo
			if sh.Placed {
				add("n12-nothrow-dep", 12, 5, 1, nil)
				ts[len(ts)-1].Opts.Throw, ts[len(ts)-1].Opts.Place = ThrowNo, PlaceDep
			}
		}
		if k.shape == "ctxscc" {
			add("n12-c0", 12, 5, 1, KnobSet{"closures": 0}) // direct calls only
			add("n12-k2", 12, 5, 1, KnobSet{"calls": 2})    // a hub
		}
		if k.shape == "visitor" {
			add("n12-s1", 12, 5, 1, KnobSet{"switch": 1}) // the visitor changes at every node
		}
		if k.shape == "cursors" {
			add("n12-i9", 12, 5, 1, KnobSet{"impls": 9}) // all nine implementations
		}
		if k.shape == "observed" {
			add("n6", 6, 5, 1, nil)                      // between n3 and n12: 6 computed classes per lane
			add("n3-r2", 3, 250, 1, KnobSet{"reads": 2}) // every computed value reads two values
			add("n3-c8", 3, 250, 1, KnobSet{"chain": 8}) // a chain of computed values
		}
		if k.shape == "wrap" {
			add("n12-wide", 12, 5, 1, nil)
			ts[len(ts)-1].Opts.WrapArg = "wide"
		}
		if k.shape == "treewalk" { // its tree is shallow below this size
			add("n25", 25, 25, 1, nil)
		}
		if m := MinKnobs(k.shape); m != nil && !minIsDefault(k.shape) { // every knob at its minimum, to exercise the knob table
			add("n3-min", 3, 250, 1, m)
		}
	}
	sort.Slice(ts, func(i, j int) bool { return ts[i].Dir < ts[j].Dir })
	return ts
}

// PruneCommitted removes the programs of perf/<lang>/<shape>/<size> that Committed no longer lists (a size or a shape that was
// dropped), so the CI diff of perf/ shows them as deleted. Only a directory with a meta.json of gen-scale and of this language is
// removed; anything else is left alone. It returns the directories it removed.
func PruneCommitted(root, lang string) ([]string, error) {
	keep := map[string]bool{}
	for _, t := range Committed(root) {
		keep[t.Dir] = true
	}
	var gone []string
	shapes, err := os.ReadDir(filepath.Join(root, "perf", lang))
	if os.IsNotExist(err) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	for _, sh := range shapes {
		if !sh.IsDir() {
			continue // a file, not a shape directory
		}
		sizes, err := os.ReadDir(filepath.Join(root, "perf", lang, sh.Name()))
		if err != nil {
			return gone, err
		}
		for _, sz := range sizes {
			rel := filepath.ToSlash(filepath.Join("perf", lang, sh.Name(), sz.Name()))
			dir := filepath.Join(root, rel)
			if m, err := ReadMeta(dir); keep[rel] || err != nil || m.Lang != lang {
				continue
			}
			if err := os.RemoveAll(dir); err != nil {
				return gone, err
			}
			gone = append(gone, rel)
		}
		shapeDir := filepath.Join(root, "perf", lang, sh.Name())
		rest, err := os.ReadDir(shapeDir)
		if err != nil {
			return gone, err
		}
		if len(rest) == 0 {
			if err := os.Remove(shapeDir); err != nil {
				return gone, err
			}
		}
	}
	return gone, nil
}

// CheckDir runs the language's checker on a generated directory. A program above its run_max_n is refused: it is not to be run.
func CheckDir(dir string) error {
	m, err := ReadMeta(dir)
	if err != nil {
		return err
	}
	if m.RunMaxN > 0 && m.N > m.RunMaxN {
		sh, _ := ShapeByName(m.Shape)
		return fmt.Errorf("%s: -n %d is above run_max_n %d of shape %s: %s, so it is for static analysis only and is not run; its rows "+
			"are checked at the sizes up to run_max_n", dir, m.N, m.RunMaxN, m.Shape, sh.RunMaxWhy)
	}
	c, ok := langs[m.Lang]
	if !ok {
		return fmt.Errorf("lang %s: not implemented yet", m.Lang)
	}
	if err := checkDependency(m); err != nil {
		return fmt.Errorf("%s: %w", dir, err)
	}
	return c(dir, m)
}
