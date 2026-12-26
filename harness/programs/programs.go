// Package programs is the layout of the G15 programs: the template of a program
// (templates/<lang>/programs/<name>/: its text with markers, and reach.json), the fakes shared by the programs of a language
// (templates/<lang>/programs/_fakes/), the expansion of the markers and the checks of reach.json. The generator writes
// programs/<lang>/<name>/: the expanded files, the fakes in fakes/, and program.json with the position of every marker.
package programs

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/yagihash/rivus-bench/harness/combos"
)

// Reasons is the closed set of §3.2 for an unreached control.
var Reasons = []string{"sanitised", "overwritten", "other-field", "wrong-instance", "before-write", "dead-branch", "other-request", "other-call", "other-element", "other-receiver", "other-closure"}

// Edges is the closed set of the edges a {{layer}} marker may have in reach.json layers: the edges of the combos (combos.HopEdges, docs/SPEC.md §8)
// that a program may use, all but the static dispatch.
var Edges = slices.DeleteFunc(slices.Clone(combos.HopEdges), func(e string) bool { return e == "static-dispatch" }) // a compiler-resolved call is no layer of a program

var (
	idRE     = regexp.MustCompile(`^[a-z0-9-]+$`)
	markerRE = regexp.MustCompile(`\{\{(source|sink|layer) "([^"]*)"\}\}|\{\{(probe|fakes)\}\}`)
)

// Marker is a marker of a template; Line and Col (1-based, in bytes) are its position in the expanded file.
type Marker struct {
	Kind string `json:"kind"` // source, sink, layer, probe or fakes
	ID   string `json:"id,omitempty"`
	File string `json:"file"`
	Line int    `json:"line"`
	Col  int    `json:"col"`
}

// Entry is one claim of reach.json.
type Entry struct {
	Scenario string   `json:"scenario"`
	From     string   `json:"from"`
	To       string   `json:"to"`
	Reached  bool     `json:"reached"`
	Implicit bool     `json:"implicit"`
	Via      []string `json:"via,omitempty"`
	Reason   string   `json:"reason,omitempty"`
	// DataDependent marks a control whose branch is decided by the data the program holds at run time (docs/SPEC.md §8), and DataReason
	// is the one-line claim why. The mark is designed, not observed: the take copies it into the flow truth as data_dependent.
	DataDependent bool   `json:"data_dependent,omitempty"`
	DataReason    string `json:"data_reason,omitempty"`
	// AlsoAxes lists the axes a control needs besides its own axis (docs/SPEC.md §8); "lookup", "depth", "combo" or "alias". Designed, not observed.
	AlsoAxes []string `json:"also_axes,omitempty"`
	// AlsoReason is the one-line claim why a control carries depth, combo or alias, with its path; required for them, and only for them.
	AlsoReason string `json:"also_reason,omitempty"`
}

// alsoAxisValues are the values also_axes may hold.
var alsoAxisValues = []string{"lookup", "depth", "combo", "alias"}

// alsoReasonAxes are the also_axes values that need an also_reason ("lookup" keeps its one-value form).
var alsoReasonAxes = []string{"depth", "combo", "alias"}

// SplitVia splits a via entry "layer" or "layer=Callee": the callee's name, for a layer whose call site has several callees.
func SplitVia(v string) (layer, callee string) {
	layer, callee, _ = strings.Cut(v, "=")
	return
}

// InLayer is the layer that a callee written "in:<layer>" names (see SplitVia).
func InLayer(callee string) (layer string, ok bool) {
	return strings.CutPrefix(callee, "in:")
}

// unused are the errors for the layers entries and the {{layer}} markers that no via of the program names, either as a step or in "in:<layer>".
// Such a one is left over, or a row's via forgot a step.
func (r *Reach) unused(ms []Marker) []string {
	used := map[string]bool{}
	for _, e := range r.Reach {
		for _, v := range e.Via {
			layer, callee := SplitVia(v)
			used[layer] = true
			if l, ok := InLayer(callee); ok {
				used[l] = true
			}
		}
	}
	var errs []string
	for _, l := range sortedStrKeys(r.Layers) {
		if !used[l] {
			errs = append(errs, fmt.Sprintf("layers: %q is used by no via", l))
		}
	}
	for _, m := range ms {
		if m.Kind == "layer" && m.ID != "" && !used[m.ID] {
			errs = append(errs, fmt.Sprintf("{{layer %q}} at %s:%d is used by no via", m.ID, m.File, m.Line))
		}
	}
	return errs
}

// Uses is what a program says it contains: syntax kinds. The contexts of its rows are derived from their hops (docs/SPEC.md §8).
type Uses struct {
	Kinds []string `json:"kinds"`
}

// Reach is reach.json.
type Reach struct {
	Scenarios []string `json:"scenarios"`
	Uses      Uses     `json:"uses"`
	Reach     []Entry  `json:"reach"`
	// Notes are free text for the reader of the table, such as why a pair that has no entry (an `unrelated` pair: it is not listed, and the
	// take counts it) depends on a source anyway. The take does not read them.
	Notes []string `json:"notes,omitempty"`
	// Layers gives the edge (docs/SPEC.md §8: arg-param, closure-call, dispatch, field-store, ...) of each {{layer}} marker that a reached
	// entry lists in via, and ImplicitCalls the implicit-call kinds of the program (the row's implicit_calls): the take's call check.
	Layers        map[string]string `json:"layers,omitempty"`
	ImplicitCalls []string          `json:"implicit_calls,omitempty"`
	// DistinctPairs makes the take fail when a control of the program has shared_pair (docs/SPEC.md §8).
	DistinctPairs bool `json:"distinct_pairs,omitempty"`
	// Role marks the program in _meta.json: "" (a program to tune on) or RoleHoldout.
	Role string `json:"role,omitempty"`
}

// RoleHoldout is the Role of a program that is only for checking a tool's fixes on a program they were not tuned on.
const RoleHoldout = "holdout"

// Meta is program.json.
type Meta struct {
	Program   string   `json:"program"`
	Lang      string   `json:"lang"`
	Files     []string `json:"files"`
	Fakes     []string `json:"fakes"`
	Markers   []Marker `json:"markers"`
	Uses      Uses     `json:"uses"`
	KindsFrom string   `json:"uses_kinds"` // "source" (checked against the program text) or "declared" (Rust: no parser of the source in the harness)
}

// Expand replaces the markers of a template file by nothing (they carry no program logic) and returns the text and the markers.
func Expand(file string, src []byte) ([]byte, []Marker) {
	var out []byte
	var ms []Marker
	last, line, lineStart := 0, 1, 0 // line and lineStart are those of the expanded text so far
	for _, m := range markerRE.FindAllSubmatchIndex(src, -1) {
		out = append(out, src[last:m[0]]...)
		last = m[1]
		line += bytes.Count(out[lineStart:], []byte("\n"))
		if i := bytes.LastIndexByte(out, '\n'); i >= 0 {
			lineStart = i + 1
		}
		mk := Marker{File: file, Line: line, Col: len(out) - lineStart + 1}
		if m[2] >= 0 {
			mk.Kind, mk.ID = string(src[m[2]:m[3]]), string(src[m[4]:m[5]])
		} else {
			mk.Kind = string(src[m[6]:m[7]])
		}
		ms = append(ms, mk)
	}
	return append(out, src[last:]...), ms
}

// LoadReach reads reach.json (unknown fields are an error).
func LoadReach(path string) (*Reach, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var r Reach
	if err := dec.Decode(&r); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &r, nil
}

// Check returns the problems of a reach table against the markers of the program, sorted.
func (r *Reach) Check(lang string, ms []Marker) []string {
	var errs []string
	add := func(f string, a ...any) { errs = append(errs, fmt.Sprintf(f, a...)) }
	ids := map[string]map[string]bool{"source": {}, "sink": {}, "layer": {}}
	for _, m := range ms {
		if m.ID == "" {
			if m.Kind == "source" || m.Kind == "sink" || m.Kind == "layer" { // probe and fakes markers have no id
				add("%s marker at %s:%d has an empty id", m.Kind, m.File, m.Line)
			}
			continue
		}
		if !idRE.MatchString(m.ID) {
			add("%s marker id %q is not [a-z0-9-]", m.Kind, m.ID)
		}
		if ids[m.Kind][m.ID] {
			add("%s marker id %q is used twice", m.Kind, m.ID)
		}
		ids[m.Kind][m.ID] = true
	}
	for _, l := range sortedStrKeys(r.Layers) {
		if !slices.Contains(Edges, r.Layers[l]) {
			add("layers: %q has the edge %q, which is not one of %v", l, r.Layers[l], Edges)
		}
	}
	errs = append(errs, r.unused(ms)...)
	if r.Role != "" && r.Role != RoleHoldout {
		add("role %q is not %q", r.Role, RoleHoldout)
	}
	scen := map[string]bool{}
	for _, s := range r.Scenarios {
		if !idRE.MatchString(s) || scen[s] {
			add("scenario %q is not [a-z0-9-] or is listed twice", s)
		}
		scen[s] = true
	}
	seen := map[string]bool{}
	for _, e := range r.Reach {
		key := e.Scenario + "--" + e.From + "--" + e.To
		if seen[key] {
			add("reach %s is listed twice", key)
		}
		seen[key] = true
		if !scen[e.Scenario] {
			add("reach %s: scenario %q is not in scenarios", key, e.Scenario)
		}
		if !ids["source"][e.From] {
			add("reach %s: no {{source %q}} marker", key, e.From)
		}
		if !ids["sink"][e.To] {
			add("reach %s: no {{sink %q}} marker", key, e.To)
		}
		for _, v := range e.Via {
			v, _ = SplitVia(v)
			if !ids["layer"][v] {
				add("reach %s: via %q is not a {{layer}} marker", key, v)
			}
		}
		switch {
		case e.Reached && e.Reason != "":
			add("reach %s: reached, so no reason", key)
		case !e.Reached && !slices.Contains(Reasons, e.Reason):
			add("reach %s: reason %q is not one of %v", key, e.Reason, Reasons)
		case !e.Reached && len(e.Via) > 0:
			add("reach %s: unreached, so no via", key)
		}
		// Not cases of the switch above: an earlier match must not hide them.
		if len(e.AlsoAxes) > 0 && e.Reached {
			add("reach %s: also_axes is for a control, and this row is reached", key)
		}
		if !validAlsoAxes(e.AlsoAxes) {
			add("reach %s: also_axes %v is not a set of %v", key, e.AlsoAxes, alsoAxisValues)
		}
		needsReason := false
		for _, a := range e.AlsoAxes {
			needsReason = needsReason || slices.Contains(alsoReasonAxes, a)
		}
		if needsReason && e.AlsoReason == "" {
			add("reach %s: also_axes %v needs an also_reason", key, e.AlsoAxes)
		}
		if !needsReason && e.AlsoReason != "" {
			add("reach %s: also_reason without depth, combo or alias in also_axes", key)
		}
		if e.DataDependent && e.Reached {
			add("reach %s: data_dependent is for a control, and this row is reached", key)
		}
		if e.DataDependent && e.DataReason == "" {
			add("reach %s: data_dependent needs a data_reason", key)
		}
		if !e.DataDependent && e.DataReason != "" {
			add("reach %s: data_reason without data_dependent", key)
		}
	}
	sort.Strings(errs)
	return errs
}

// readDir reads a template directory: the files of it, and the files of its subdirectories one level down (a package of the program),
// keyed by their slash path ("req/types.go"). A name ends in .go.tmpl when its text is not valid Go until the markers are expanded: the
// toolchain (go vet ./...) then does not read it; the suffix .tmpl is dropped.
func readDir(dir string) (map[string][]byte, error) {
	es, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := map[string][]byte{}
	for _, e := range es {
		if e.IsDir() {
			sub, err := os.ReadDir(filepath.Join(dir, e.Name()))
			if err != nil {
				return nil, err
			}
			for _, f := range sub {
				if f.IsDir() {
					return nil, fmt.Errorf("%s: a package of a program is flat: no directory %s/%s", dir, e.Name(), f.Name())
				}
				if err := put(out, dir, strings.TrimSuffix(e.Name()+"/"+f.Name(), ".tmpl"), filepath.Join(dir, e.Name(), f.Name())); err != nil {
					return nil, err
				}
			}
			continue
		}
		if err := put(out, dir, strings.TrimSuffix(e.Name(), ".tmpl"), filepath.Join(dir, e.Name())); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// put reads path into out[key]; two files that map to one key (x.go and x.go.tmpl) are an error, not an overwrite.
func put(out map[string][]byte, dir, key, path string) error {
	if _, dup := out[key]; dup {
		return fmt.Errorf("%s: two files make %s (x.go and x.go.tmpl)", dir, key)
	}
	b, err := os.ReadFile(path)
	out[key] = b
	return err
}

// Generate expands every program of templates/<lang>/programs and returns the files of programs/<lang>/<name>, by path relative to
// root, with the problems of their reach tables. No program: no file.
func Generate(root, lang string) (map[string][]byte, []string, error) {
	base := filepath.Join(root, "templates", lang, "programs")
	es, err := os.ReadDir(base)
	if os.IsNotExist(err) {
		return nil, nil, nil
	} else if err != nil {
		return nil, nil, err
	}
	fakes, err := readDir(filepath.Join(base, "_fakes"))
	if err != nil && !os.IsNotExist(err) {
		return nil, nil, err
	}
	files, problems := map[string][]byte{}, []string(nil)
	var jobs []*kindsJob
	for _, e := range es {
		if name := e.Name(); e.IsDir() && !strings.HasPrefix(name, "_") {
			errs, job, err := genOne(root, lang, name, fakes, files)
			if err != nil {
				return nil, nil, err
			}
			problems = append(problems, errs...)
			if job != nil {
				jobs = append(jobs, job)
			}
		}
	}
	late, err := checkDartKinds(root, jobs)
	if err != nil {
		return nil, nil, err
	}
	for _, j := range jobs {
		for _, e := range late[j.name] {
			problems = append(problems, fmt.Sprintf("programs/%s/%s: %s", lang, j.name, e))
		}
	}
	return files, problems, nil
}

func genOne(root, lang, name string, fakes map[string][]byte, files map[string][]byte) ([]string, *kindsJob, error) {
	src, err := readDir(filepath.Join(root, "templates", lang, "programs", name))
	if err != nil {
		return nil, nil, err
	}
	if name == "truth" { // programs/<lang>/truth/ holds the truth
		return nil, nil, fmt.Errorf("templates/%s/programs/truth: a program cannot be named truth", lang)
	}
	for _, f := range sortedKeys(src) {
		if strings.HasPrefix(f, "fakes/") {
			return nil, nil, fmt.Errorf("templates/%s/programs/%s/%s: the fakes of a program are in _fakes", lang, name, f)
		}
	}
	_, ok := src["reach.json"]
	if !ok {
		return nil, nil, fmt.Errorf("templates/%s/programs/%s: no reach.json", lang, name)
	}
	delete(src, "reach.json")
	r, err := LoadReach(filepath.Join(root, "templates", lang, "programs", name, "reach.json"))
	if err != nil {
		return nil, nil, err
	}
	meta := Meta{Program: name, Lang: lang, Uses: r.Uses, KindsFrom: "source", Files: []string{}, Fakes: []string{}}
	if lang == "rust" {
		meta.KindsFrom = "declared"
	}
	dir := filepath.Join("programs", lang, name)
	for _, f := range sortedKeys(src) {
		text, ms := Expand(f, src[f])
		files[filepath.Join(dir, f)] = text
		meta.Files, meta.Markers = append(meta.Files, f), append(meta.Markers, ms...)
	}
	for _, f := range sortedKeys(fakes) {
		files[filepath.Join(dir, "fakes", f)] = fakes[f]
		meta.Fakes = append(meta.Fakes, f)
	}
	errs := r.Check(lang, meta.Markers)
	kerrs, job := checkKinds(root, lang, name, &meta, files)
	errs = append(errs, kerrs...)
	for i, e := range errs {
		errs[i] = fmt.Sprintf("programs/%s/%s: %s", lang, name, e)
	}
	data, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return nil, nil, err
	}
	files[filepath.Join(dir, "program.json")] = append(data, '\n')
	return errs, job, nil
}

func sortedStrKeys(m map[string]string) []string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

func sortedKeys(m map[string][]byte) []string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// Write writes the generated tree and removes the program directories that no template makes any more. The other entries of
// programs/<lang> (_meta.json, truth/) belong to the other tasks of G15 and are left as they are.
func Write(root, lang string, files map[string][]byte) error {
	if err := removeStale(root, lang, files); err != nil {
		return err
	}
	for _, p := range sortedKeys(files) {
		path := filepath.Join(root, p)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, files[p], 0o644); err != nil {
			return err
		}
	}
	return nil
}

func removeStale(root, lang string, files map[string][]byte) error {
	es, err := os.ReadDir(filepath.Join(root, "programs", lang))
	if os.IsNotExist(err) {
		return nil
	} else if err != nil {
		return err
	}
	for _, e := range es {
		if !e.IsDir() || strings.HasPrefix(e.Name(), "_") || e.Name() == "truth" {
			continue
		}
		prefix := filepath.Join("programs", lang, e.Name()) + string(filepath.Separator)
		if !slices.ContainsFunc(sortedKeys(files), func(p string) bool { return strings.HasPrefix(p, prefix) }) {
			if err := os.RemoveAll(filepath.Join(root, "programs", lang, e.Name())); err != nil {
				return err
			}
		}
	}
	return nil
}

// CheckTree returns the problems of the templates and the differences between a fresh generation and the committed tree.
func CheckTree(root, lang string) []string {
	files, errs, err := Generate(root, lang)
	if err != nil {
		return []string{err.Error()}
	}
	have := map[string]bool{}
	for p, want := range files {
		have[p] = true
		got, err := os.ReadFile(filepath.Join(root, p))
		if err != nil || !bytes.Equal(got, want) {
			errs = append(errs, p+": differs from a fresh generation (run harness gen-programs -lang "+lang+")")
		}
	}
	es, _ := os.ReadDir(filepath.Join(root, "programs", lang))
	for _, e := range es {
		if !e.IsDir() || strings.HasPrefix(e.Name(), "_") || e.Name() == "truth" {
			continue
		}
		filepath.WalkDir(filepath.Join(root, "programs", lang, e.Name()), func(p string, d os.DirEntry, _ error) error {
			if rel, _ := filepath.Rel(root, p); d != nil && !d.IsDir() && !have[rel] {
				errs = append(errs, rel+": no template makes it")
			}
			return nil
		})
	}
	sort.Strings(errs)
	return errs
}

// validAlsoAxes reports whether every value is allowed and none is repeated.
func validAlsoAxes(a []string) bool {
	seen := map[string]bool{}
	for _, v := range a {
		if seen[v] || !slices.Contains(alsoAxisValues, v) {
			return false
		}
		seen[v] = true
	}
	return true
}
