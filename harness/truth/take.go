package truth

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/yagihash/rivus-bench/harness/gen"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"github.com/yagihash/rivus-bench/harness/table"
	"github.com/yagihash/rivus-bench/harness/wrap"
)

// driverOut is what a fixture's driver prints (harness/gen/driver.tmpl).
type driverOut struct {
	Mode string `json:"mode"`
	Runs []struct {
		Acts []struct {
			Callee string `json:"callee"`
			Entry  int    `json:"entry"`
			End    string `json:"end"`
			Nested bool   `json:"nested"`
		} `json:"acts"`
		Answered []bool `json:"answered"`
		Calls    []struct {
			Callee   string `json:"callee"`
			File     string `json:"file"`
			Line     int    `json:"line"`
			Col      int    `json:"col"`
			Via      string `json:"via"`
			ViaEntry string `json:"via_entry"`
			Stmt     int    `json:"stmt"`
			Ctor     string `json:"ctor"`
			Init     bool   `json:"init"`
		} `json:"calls"`
		Chose            []int  `json:"chose"`
		End              string `json:"end"`
		Lines            []int  `json:"lines"`
		Marks            []int  `json:"marks"`
		Nondeterministic bool   `json:"nondeterministic"`
	} `json:"runs"`
}

// driveTimeout bounds one driver process, so a hanging fixture fails fast instead of waiting for the job limit.
const driveTimeout = 60 * time.Second

func drive(bin string, args ...string) ([]rt.Run, error) {
	var stdout, stderr bytes.Buffer
	ctx, cancel := context.WithTimeout(context.Background(), driveTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			err = fmt.Errorf("timed out after %s: %w", driveTimeout, err)
		}
		return nil, fmt.Errorf("driver %v: %w: %s", args, err, strings.TrimSpace(stderr.String()))
	}
	var o driverOut
	// The driver's document is its last line; a fixture that prints (`println!` of a Rust trap) writes lines before it.
	out := bytes.TrimRight(stdout.Bytes(), "\n")
	out = out[bytes.LastIndexByte(out, '\n')+1:]
	if err := json.Unmarshal(out, &o); err != nil {
		return nil, fmt.Errorf("driver output: %w", err)
	}
	var runs []rt.Run
	for _, r := range o.Runs {
		run := rt.Run{Marks: r.Marks, Lines: r.Lines, End: r.End, Answered: r.Answered, Chose: r.Chose, Nondeterministic: r.Nondeterministic}
		for _, a := range r.Acts {
			run.Acts = append(run.Acts, rt.Act{Callee: a.Callee, Entry: a.Entry, End: a.End, Nested: a.Nested})
		}
		for _, c := range r.Calls {
			run.Calls = append(run.Calls, rt.Call{File: c.File, Line: c.Line, Col: c.Col, Callee: c.Callee, Via: c.Via, ViaEntry: c.ViaEntry, Stmt: c.Stmt, Ctor: c.Ctor, Init: c.Init})
		}
		runs = append(runs, run)
	}
	return runs, nil
}

// MapBack turns the call-site columns of runs of the wrapped copy into columns of the
// committed fixture (lines do not move). A nil map changes nothing.
func MapBack(runs []rt.Run, m *wrap.Map) error {
	if m == nil {
		return nil
	}
	for _, r := range runs {
		for i, c := range r.Calls {
			if c.File == "" || c.Line < 1 || c.Col < 1 {
				continue // the driver's call, or a Go call whose column the harness restores from the source
			}
			col, err := m.Back(c.Line, c.Col)
			if err != nil {
				return fmt.Errorf("call of %s: %w", c.Callee, err)
			}
			r.Calls[i].Col = col
		}
	}
	return nil
}

// Walk walks the decision tree like rt.Explore, one run per call of run (the
// fresh_process path: one process per sequence).
func Walk(run func(prefix []bool) (rt.Run, error)) ([]rt.Run, error) {
	var runs []rt.Run
	var walk func(prefix []bool) error
	walk = func(prefix []bool) error {
		r, err := run(prefix)
		if err != nil {
			return err
		}
		runs = append(runs, r)
		for i := len(prefix); i < len(r.Answered); i++ {
			if err := walk(append(append([]bool{}, r.Answered[:i]...), true)); err != nil {
				return err
			}
		}
		return nil
	}
	return runs, walk([]bool{})
}

// Lang is the part of the truth flow that differs between languages; Take and Fixture
// are the rest.
type Lang struct {
	Name, File string // truth/<Name>, fixtures/<Name>/<id>/<File>
	// Modes name the ways one fixture is run (Dart: with and without asserts). The first
	// is the primary truth; the others show only where they differ from it.
	Modes []string
	// Wrap, if not nil, adds the end-recording wrapper (§2.4) to a copy of the committed
	// fixture source. Take gives the wrapped copy to Build, which builds it from the
	// temporary directory tmp, and maps the positions the runs report back to the
	// committed source with the returned map.
	Wrap func(src []byte) ([]byte, *wrap.Map, error)
	// Build builds fixtures/<Name>/<id> under root; if Wrap is set, the wrapped source replaces the fixture's File.
	Build   func(root, id, tmp string, wrapped []byte) (artifact string, err error)
	Run     func(artifact, mode string, fresh bool) ([]rt.Run, error)
	Resolve func(src []byte, kinds []string, edges []Edge) ([]Resolved, error)
	// Spans, if not nil, adds the whole-run and per-function lines to the cfg (§2.4).
	Spans func(src []byte, runs []rt.Run) (map[string][]rt.CFGRun, error)
	Meta  func(root string) ([]byte, error)
	// Select, if not nil, finds the select statement of a fixture: the id of the function
	// holding it and its position (file:line:col of the keyword), for the choices of a row with a ready set.
	Select func(src []byte) (fid, site string, err error)
	// Flows, if not nil, runs the value-flow variants of an artifact with the given source values (§4).
	// only, if not empty, names the one variant to run: the fresh-process mode of a row with FreshProcess (FreshFlows) runs it with one source value.
	Flows func(artifact string, sources []int, only string) (FlowObs, FlowStrObs, error)
	// FlowCalls, if not nil, is Flows for all variants that also returns the calls the probes saw in each variant's runs (the combos set).
	FlowCalls func(artifact string, sources []int) (FlowObs, FlowStrObs, map[string][]rt.Call, error)
	// AllowFromLoop, if not nil, is for a language whose runtime fails a call that std makes from an event loop: it returns the
	// Lang whose Flows and FlowCalls let the named functions be called so (the combos set, whose take reads their site).
	AllowFromLoop func(l Lang, callees []string) Lang
	// ResolveFiles is Resolve for a combo fixture of several files: srcs are the sources by path, main is l.File. Without it a fixture
	// has one file.
	ResolveFiles func(srcs map[string][]byte, main string, kinds []string, edges []Edge) ([]Resolved, error)
	// Extras lists the files of a combo fixture's directory that are wrapped and built with l.File (besides the driver), and BuildExtra
	// is Build for such a fixture (extra: the wrapped files by path). Both nil: a fixture has the one file (Go builds its package).
	Extras     func(dir string) ([]string, error)
	BuildExtra func(root, id, tmp string, wrapped []byte, extra map[string][]byte) (string, error)
	// Inputs, if not nil, returns the function that hashes what decides the truth of a fixture (inputs.go); meaning is the row's meaning table, if any.
	Inputs func(root string) (string, func(id string, row table.Row, meaning *table.Meaning) (string, error), error)
}

// Langs are the languages whose truth can be taken, by name.
var Langs = map[string]Lang{"go": GoLang, "dart": DartLang, "rust": RustLang}

// edgesOf merges the calls of runs into edges, in first-seen order, and returns the
// fixture's entry function.
func edgesOf(runs []rt.Run) (edges []Edge, entry string) {
	seen := map[Edge]bool{}
	for _, r := range runs {
		for _, c := range r.Calls {
			if c.File == "" && !c.Init { // called by the driver: the fixture's entry function
				entry = c.Callee
				continue
			}
			e := Edge{Line: c.Line, Col: c.Col, Callee: c.Callee, Via: c.Via, Stmt: c.Stmt, Ctor: c.Ctor, Init: c.Init}
			if !seen[e] { // an explicit call and a deferred one of the same line stay two edges (Stmt)
				seen[e] = true
				edges = append(edges, e)
			}
		}
	}
	return
}

// Fixture builds the cfg and calls lines of one fixture from its runs, one set per
// mode of l. A calls line seen in some modes only carries "modes": those modes, and
// when the cfg runs differ between modes the cfg line carries "modes": {mode: runs}
// (§2.4, §3).
func Fixture(l Lang, id, src string, row table.Row, runs [][]rt.Run) (cfg, calls []byte, err error) {
	var union []Edge
	in := make([]map[Edge]bool, len(runs))
	entry := ""
	for i, rs := range runs {
		es, e := edgesOf(rs)
		if e == "" || (entry != "" && e != entry) {
			return nil, nil, fmt.Errorf("%s: the driver called no fixture function (or a different one in mode %s)", id, l.Modes[i])
		}
		entry, in[i] = e, map[Edge]bool{}
		for _, e := range es {
			if !in[i][e] && !contains(union, e) {
				union = append(union, e)
			}
			in[i][e] = true
		}
	}
	if err := checkThreads(l, id, row, runs); err != nil {
		return nil, nil, err
	}
	// resolve the union once, so that a kind seen in one mode only still counts
	res, err := l.Resolve([]byte(src), row.ImplicitCalls, union)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", id, err)
	}
	if err := checkViaEntry(id, union, res, runs); err != nil {
		return nil, nil, err
	}
	calls, err = callLines(id, l.File, res, func(i int) map[string]any {
		var ms []string
		for j, m := range l.Modes {
			if in[j][union[i]] {
				ms = append(ms, m)
			}
		}
		extra := map[string]any{}
		if row.Order != "" {
			extra["order"] = row.Order
		}
		if len(ms) < len(l.Modes) {
			extra["modes"] = ms
		}
		return extra
	})
	if err != nil {
		return nil, nil, err
	}
	m := map[string]any{"fixture": id, "func": entry, "runs": cfgRuns(runs[0])}
	if row.Order != "" {
		m["order"] = row.Order // the template forced one order of its goroutines (§2.1)
	}
	if l.Spans != nil {
		m["scope"] = "run" // the whole run, then one line per function (§2.4)
	}
	diff := false
	byMode := map[string]any{}
	for i, mode := range l.Modes {
		byMode[mode] = cfgRuns(runs[i])
		diff = diff || !reflect.DeepEqual(cfgRuns(runs[i]), cfgRuns(runs[0]))
	}
	if diff {
		m["modes"] = byMode
	}
	if row.State == "nondeterministic" {
		// The interleaving of the goroutines is up to the scheduler: the whole-run sequences are
		// left out on purpose and the line says so; the func lines and the calls are kept.
		m = map[string]any{"fixture": id, "func": entry, "scope": "run", "omitted": "nondeterministic"}
	}
	if cfg, err = Canon(m); err != nil || l.Spans == nil {
		return cfg, calls, err
	}
	proj, err := l.Spans([]byte(src), runs[0])
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", id, err)
	}
	type projRun struct {
		D     [][]bool `json:"d"`
		End   string   `json:"end,omitempty"`
		Marks []int    `json:"marks"`
	}
	joined := Joined(runs[0])
	choiceFn, choices, err := Choices(l, src, row)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", id, err)
	}
	if err := CheckReady(id, choices, runs[0]); err != nil {
		return nil, nil, err
	}
	for _, fid := range sortedIDs(proj) {
		var pr []projRun
		for _, m := range proj[fid] {
			pr = append(pr, projRun{m.D, m.End, m.Marks})
		}
		line := map[string]any{"fixture": id, "func": fid, "runs": pr, "scope": "func"}
		if row.Order != "" {
			line["order"] = row.Order
		}
		if joined[fid] {
			line["activations"] = "joined"
		}
		if fid == choiceFn && choices != nil {
			line["choices"] = choices
		}
		b, err := Canon(line)
		if err != nil {
			return nil, nil, err
		}
		cfg = append(cfg, b...)
	}
	return cfg, calls, nil
}

// Choice is the ready set of one select statement, from the table: the cases select may take.
type Choice struct {
	Site     string `json:"site"` // file:line:col of the select keyword
	Possible []int  `json:"possible"`
}

// Choices is the choices of the function holding the select statement of a fixture whose row
// has a ready set (nil for any other row), with the id of that function.
func Choices(l Lang, src string, row table.Row) (fid string, cs []Choice, err error) {
	if len(row.Ready) == 0 {
		return "", nil, nil
	}
	if l.Select == nil {
		return "", nil, fmt.Errorf("the row has a ready set, which %s has no select statement for", l.Name)
	}
	fid, site, err := l.Select([]byte(src))
	if err != nil {
		return "", nil, err
	}
	p := append([]int{}, row.Ready...)
	sort.Ints(p)
	return fid, []Choice{{Site: site, Possible: p}}, nil
}

// CheckReady is the run check of a row with choices (not part of the truth): every case a
// run took (rt.Chose) is in the choices, and the runs took one. It checks against the
// choices that the truth carries.
func CheckReady(id string, cs []Choice, runs []rt.Run) error {
	if len(cs) == 0 {
		return nil
	}
	ok := map[int]bool{}
	var possible []int
	for _, c := range cs {
		for _, n := range c.Possible {
			ok[n] = true
		}
		possible = append(possible, c.Possible...)
	}
	took := 0
	for _, r := range runs {
		for _, n := range r.Chose {
			if !ok[n] {
				return fmt.Errorf("%s: a run took case %d, which is not in the ready set %v of the row", id, n, possible)
			}
			took++
		}
	}
	if took == 0 {
		return fmt.Errorf("%s: the row has a ready set but no run recorded a choice (rt.Chose)", id)
	}
	return nil
}

func contains(es []Edge, e Edge) bool {
	for _, x := range es {
		if x == e {
			return true
		}
	}
	return false
}

type cfgRun struct {
	D     [][]bool `json:"d"`
	End   string   `json:"end"`
	Marks []int    `json:"marks"`
}

// cfgRuns merges the runs by (marks, end) (§2.4).
func cfgRuns(runs []rt.Run) []cfgRun {
	var cr []cfgRun
	for _, m := range rt.Merge(runs) {
		if m.Marks == nil {
			m.Marks = []int{}
		}
		cr = append(cr, cfgRun{m.D, m.End, m.Marks})
	}
	return cr
}

// internalRe matches names that belong to a runtime, not to an API a fixture can write (Dart `_X`, Go `runtime.`, `internal/`, `(*T)`).
var internalRe = regexp.MustCompile(`(^|\.)_|^runtime\.|/internal/|\.\(\*`)

// callLines renders the resolved edges as the sorted lines of a calls file. extra, if
// not nil, adds fields to the line of edge i (the Dart "modes" of §3).
func callLines(id, file string, res []Resolved, extra func(i int) map[string]any) ([]byte, error) {
	var lines []string
	for i, r := range res {
		file := file
		if r.File != "" {
			file = r.File
		}
		m := map[string]any{"callee": r.Callee, "fixture": id, "implicit": r.Implicit, "site": fmt.Sprintf("%s:%d:%d", file, r.Line, r.Col)}
		if r.Kind != "" {
			m["kind"] = r.Kind
		}
		if r.Stmt != 0 {
			m["stmt"] = fmt.Sprintf("%s:%d:%d", file, r.Stmt, r.StmtCol)
		}
		if r.Via != "" {
			m["via"] = r.Via
			if r.ViaEntry != "" {
				if internalRe.MatchString(r.ViaEntry) {
					return nil, fmt.Errorf("%s: via_entry %q is a runtime-internal name", r.Callee, r.ViaEntry)
				}
				m["via_entry"] = r.ViaEntry
			}
			if r.ViaSyntax != "" {
				m["via_syntax"] = r.ViaSyntax
			}
		}
		if extra != nil {
			for k, v := range extra(i) {
				m[k] = v
			}
		}
		b, err := Canon(m)
		if err != nil {
			return nil, err
		}
		lines = append(lines, string(b))
	}
	sort.Strings(lines)
	return []byte(strings.Join(lines, "")), nil
}

// Take builds and runs every fixture under fixtures/<lang> and returns the truth files
// (name relative to truth/<lang> -> content).
func Take(root string, l Lang) (map[string][]byte, error) { return TakeWith(root, l, TakeOptions{}) }

// TakeTimed is Take that, when tm is not nil, records the time of the build and of the run of each fixture in it.
func TakeTimed(root string, l Lang, tm *Timings) (map[string][]byte, error) {
	return TakeWith(root, l, TakeOptions{Timings: tm})
}

// TakeOptions are what a take can be asked besides taking everything.
type TakeOptions struct {
	// Timings, when not nil, records the time of the build and of the run of each fixture taken.
	Timings *Timings
	// Only, when not empty, takes only the fixtures whose directory name matches one of these globs (path.Match). The truth files of
	// the other fixtures are copied into the result as committed, so the result is still the whole directory.
	Only []string
	// ArchOnly takes only the rows with an `arch` (the truth of one machine: on that machine it is taken, elsewhere it is left as committed).
	ArchOnly bool
	// Index records the input hash of every fixture in truth/<lang>: the shared hash in _inputs.json, each fixture's in <id>.inputs; needs Lang.Inputs.
	Index bool
	// Skip (with Index) does not take a fixture whose hash equals the recorded one and whose truth files exist: its files stay as committed.
	Skip bool
	// Audit (with Skip) takes Audit fixtures that Skip would have left as committed, the ones with the smallest sha256(AuditSeed + id), and fails,
	// naming the fixture, when a truth file of one differs from the committed one: an input that the hash misses (inputs.go).
	Audit     int
	AuditSeed string
	// Builds, when not nil, keeps the built fixtures of this take for the next take with the same Builds (-twice: the second take runs
	// the binaries of the first, since only the runs can differ between two takes of the same sources).
	Builds *Builds
	// Stats, when not nil, gets the number of fixtures taken and skipped (not asked for with Only, another machine's, unchanged).
	Stats *TakeStats
}

// Builds is the directory and the artifacts of the builds of one or more takes of the same sources.
type Builds struct {
	dir  string
	mu   sync.Mutex
	arts map[string]string
}

// NewBuilds makes the temporary directory of the builds; Close removes it.
func NewBuilds() (*Builds, error) {
	d, err := os.MkdirTemp("", "take-truth-")
	return &Builds{dir: d, arts: map[string]string{}}, err
}

// Close removes the builds.
func (b *Builds) Close() error { return os.RemoveAll(b.dir) }

// build returns the artifact of id kept by an earlier take, else makes it with mk (and keeps it). A nil *Builds always makes it.
func (b *Builds) build(id string, mk func() (string, error)) (string, error) {
	if b == nil {
		return mk()
	}
	b.mu.Lock()
	art, ok := b.arts[id]
	b.mu.Unlock()
	if ok {
		return art, nil
	}
	art, err := mk()
	if err == nil {
		b.mu.Lock()
		b.arts[id] = art
		b.mu.Unlock()
	}
	return art, err
}

// TakeStats says how many fixtures a take built and ran, and how many it left as committed.
type TakeStats struct{ Taken, Left int }

// SplitOnly splits the value of `-only` (a comma-separated list of globs) into its patterns.
func SplitOnly(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// selectIDs says, for each id, whether one of the globs matches it. It is an error when a glob is malformed or when nothing matches.
func selectIDs(ids, globs []string) ([]bool, error) {
	sel := make([]bool, len(ids))
	n := 0
	for _, g := range globs {
		if _, err := path.Match(g, ""); err != nil {
			return nil, fmt.Errorf("-only %q: %w", g, err)
		}
	}
	for i, id := range ids {
		for _, g := range globs {
			if ok, _ := path.Match(g, id); ok {
				sel[i] = true
				n++
				break
			}
		}
	}
	if n == 0 {
		return nil, fmt.Errorf("-only %s: no fixture matches", strings.Join(globs, ","))
	}
	return sel, nil
}

// loadFixtures reads what a take (and the check of the input index) needs to know about the fixtures of a language: the template row
// and the meaning table of each, by fixture id, and the ids of the fixture directories, sorted.
func loadFixtures(root string, l Lang) (byID map[string]table.Row, meaning map[string]table.Meaning, ids []string, err error) {
	rows, err := table.LoadDir(filepath.Join(root, "templates", l.Name, "rows"))
	if err != nil {
		return nil, nil, nil, err
	}
	byID = map[string]table.Row{}
	for _, r := range rows {
		if r.Generated() && !r.Pointer() {
			byID[gen.ID(r)] = r
		}
	}
	meanings, err := table.LoadMeaningDir(filepath.Join(root, "templates", l.Name, "meaning"))
	if err != nil {
		return nil, nil, nil, err
	}
	meaning = map[string]table.Meaning{} // by fixture id
	for _, m := range meanings {
		found := false
		for _, r := range rows {
			if r.ID() == m.Row && r.Generated() {
				meaning[gen.ID(r)], found = m, true
			}
		}
		if !found {
			return nil, nil, nil, fmt.Errorf("meaning table: row %s is not a template row of the table", m.Row)
		}
	}
	ents, err := os.ReadDir(filepath.Join(root, "fixtures", l.Name))
	if err != nil {
		return nil, nil, nil, err
	}
	for _, e := range ents {
		// A dot directory is tool state (fixtures/dart/.dart_tool after dart pub get), not a fixture.
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			ids = append(ids, e.Name())
		}
	}
	return byID, meaning, ids, nil
}

// TakeWith is Take with options.
func TakeWith(root string, l Lang, opt TakeOptions) (map[string][]byte, error) {
	tm := opt.Timings
	byID, meaning, ids, err := loadFixtures(root, l)
	if err != nil {
		return nil, err
	}
	var hasher func(id string, row table.Row, m *table.Meaning) (string, error)
	var old map[string]string
	var shared string
	sharedChanged := false // the shared hash moved: every fixture is changed, except that a row of another machine keeps its recorded hash
	if opt.Index {
		if l.Inputs == nil {
			return nil, fmt.Errorf("the input hash is for -lang rust only")
		}
		if shared, hasher, err = l.Inputs(root); err != nil {
			return nil, err
		}
		var oldShared string
		if oldShared, old, err = ReadInputs(root, l.Name); err != nil {
			return nil, err
		}
		sharedChanged = oldShared != shared
	}
	hashes := make([]string, len(ids))
	audited := map[int]bool{} // indexes of the fixtures taken for the audit
	if opt.Skip && opt.Audit > 0 && hasher != nil && !sharedChanged {
		type cand struct {
			i   int
			key string
		}
		var cs []cand
		for i, id := range ids {
			row, ok := byID[id]
			if !ok || !row.OnHost() || (len(opt.Only) > 0 && !slices.Contains(opt.Only, id)) {
				continue
			}
			m, has := meaning[id]
			var mp *table.Meaning
			if has {
				mp = &m
			}
			if h, err := hasher(id, row, mp); err == nil && old[id] == h && truthExists(root, l.Name, id, has) {
				sum := sha256.Sum256([]byte(opt.AuditSeed + id))
				cs = append(cs, cand{i, hex.EncodeToString(sum[:])})
			}
		}
		sort.Slice(cs, func(a, b int) bool { return cs[a].key < cs[b].key })
		for _, c := range cs[:min(opt.Audit, len(cs))] {
			audited[c.i] = true
		}
	}
	why := make([]byte, len(ids)) // why a fixture is kept: 'u' not asked for, 'a' another machine's, 's' unchanged
	sel := make([]bool, len(ids))
	for i := range sel {
		sel[i] = true
	}
	if len(opt.Only) > 0 {
		if sel, err = selectIDs(ids, opt.Only); err != nil {
			return nil, err
		}
	}
	if opt.ArchOnly {
		for i, id := range ids {
			if byID[id].Arch == "" {
				sel[i] = false
			}
		}
	}
	tmp := ""
	if opt.Builds != nil {
		tmp = opt.Builds.dir
	} else {
		var err error
		if tmp, err = os.MkdirTemp("", "take-truth-"); err != nil {
			return nil, err
		}
		defer os.RemoveAll(tmp)
	}
	type out struct{ cfg, calls, flow []byte }
	outs := make([]out, len(ids))
	errs := make([]error, len(ids))
	kept := make([]bool, len(ids))
	var wg sync.WaitGroup
	sem := make(chan struct{}, Workers()) // bounded workers (-j, RIVUS_BENCH_JOBS, else NumCPU)
	for i, id := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			if !sel[i] {
				kept[i], why[i] = true, 'u' // not asked for (-only): its truth files stay as committed
				return
			}
			row, ok := byID[id]
			if !ok {
				errs[i] = fmt.Errorf("%s: fixture has no template row in the table", id)
				return
			}
			if hasher != nil {
				m, has := meaning[id]
				var mp *table.Meaning
				if has {
					mp = &m
				}
				if hashes[i], errs[i] = hasher(id, row, mp); errs[i] != nil {
					errs[i] = fmt.Errorf("%s: input hash: %w", id, errs[i])
					return
				}
				if opt.Skip && !sharedChanged && !audited[i] && old[id] == hashes[i] && row.OnHost() && truthExists(root, l.Name, id, has) {
					kept[i], why[i] = true, 's'
					return
				}
			}
			if !row.OnHost() {
				why[i] = 'a'
				kept[i] = true // the truth of this machine only: CI takes it, the files stay as committed
				return
			}
			src, err := os.ReadFile(filepath.Join(root, "fixtures", l.Name, id, l.File))
			if err != nil {
				errs[i] = err
				return
			}
			var wrapped []byte
			var back *wrap.Map
			if l.Wrap != nil {
				if wrapped, back, err = l.Wrap(src); err != nil {
					errs[i] = fmt.Errorf("%s: wrap: %w", id, err)
					return
				}
			}
			t0 := time.Now()
			art, err := opt.Builds.build(id, func() (string, error) { return l.Build(root, id, tmp, wrapped) })
			buildT := time.Since(t0)
			if err != nil {
				errs[i] = fmt.Errorf("%s: %w", id, err)
				return
			}
			var runT time.Duration
			if tm != nil {
				defer func() { tm.add(id, buildT, runT, timingVariants(l, wrapped), hasDSYM(art)) }()
			}
			var runs [][]rt.Run
			for _, mode := range l.Modes {
				t1 := time.Now()
				rs, err := l.Run(art, mode, row.FreshProcess)
				runT += time.Since(t1)
				if err != nil {
					errs[i] = fmt.Errorf("%s (%s): %w", id, mode, err)
					return
				}
				if err := MapBack(rs, back); err != nil {
					errs[i] = fmt.Errorf("%s (%s): %w", id, mode, err)
					return
				}
				runs = append(runs, rs)
			}
			if outs[i].cfg, outs[i].calls, errs[i] = Fixture(l, id, string(src), row, runs); errs[i] == nil {
				if m, ok := meaning[id]; ok {
					if l.Flows != nil {
						var obs FlowObs
						var strs FlowStrObs
						t2 := time.Now()
						obs, strs, errs[i] = FreshFlows(l, art, m)
						runT += time.Since(t2)
						if errs[i] == nil {
							errs[i] = CheckFlowsTyped(id, m, obs, strs)
						}
					}
					if errs[i] == nil {
						outs[i].flow, errs[i] = FlowLines(id, l.File, string(src), m)
					}
				}
			}
		}()
	}
	wg.Wait()
	files := map[string][]byte{}
	var msgs []string
	for i, id := range ids {
		if errs[i] != nil {
			msgs = append(msgs, errs[i].Error())
			continue
		}
		if kept[i] {
			if err := keepCommitted(root, l.Name, id, files); err != nil {
				msgs = append(msgs, err.Error())
			}
			continue
		}
		files[id+".cfg.jsonl"], files[id+".calls.jsonl"] = outs[i].cfg, outs[i].calls
		if audited[i] {
			was := map[string][]byte{}
			if err := keepCommitted(root, l.Name, id, was); err != nil {
				return nil, err
			}
			now := map[string][]byte{id + ".cfg.jsonl": outs[i].cfg, id + ".calls.jsonl": outs[i].calls}
			if outs[i].flow != nil {
				now[id+".flow.jsonl"] = outs[i].flow
			}
			if err := Same(was, now); err != nil {
				return nil, fmt.Errorf("%s: audit of the input hash: -skip-unchanged would have kept its truth, but taking it again gives another (%v): an input is missing from the hash (harness/truth/inputs.go)", id, err)
			}
		}
		if outs[i].flow != nil {
			if err := CheckFlowRows(id+".flow.jsonl", outs[i].flow); err != nil {
				return nil, err
			}
			files[id+".flow.jsonl"] = outs[i].flow
		}
	}
	if len(msgs) > 0 {
		return nil, fmt.Errorf("%s", strings.Join(msgs, "\n"))
	}
	if files["_meta.json"], err = l.Meta(root); err != nil {
		return nil, err
	}
	if opt.Stats != nil {
		for i := range ids {
			if kept[i] {
				opt.Stats.Left++
			} else {
				opt.Stats.Taken++
			}
		}
	}
	if opt.Index {
		// A fixture taken or unchanged has its current hash. One not asked for keeps its recorded one (none: no entry). One of another
		// machine (`arch`) keeps its recorded one too, since this machine did not take it; one without an entry gets the current hash.
		idx := map[string]string{}
		for i, id := range ids {
			switch {
			case !kept[i] || why[i] == 's':
				idx[id] = hashes[i]
			case old[id] != "" && (!sharedChanged || why[i] == 'a'):
				idx[id] = old[id] // (not when the shared hash moved: its truth is stale, so it has no entry)
			case why[i] == 'a':
				idx[id] = hashes[i]
			}
		}
		if files[InputsFile], err = inputsJSON(shared); err != nil {
			return nil, err
		}
		for id, h := range idx {
			files[id+InputsExt] = []byte(h + "\n")
		}
	}
	return files, nil
}

// keepCommitted copies the committed truth files of a fixture that this machine does not run (a row with `arch`, or a fixture that `-only`
// does not select) into files, so that the take neither deletes nor changes them. A fixture whose truth is not committed yet has none: CI on its machine takes it.
func keepCommitted(root, lang, id string, files map[string][]byte) error {
	return keepCommittedIn(filepath.Join(root, "truth", lang), id, files)
}

// keepCommittedIn is keepCommitted for the truth directory dir.
func keepCommittedIn(dir, id string, files map[string][]byte) error {
	for _, ext := range []string{".cfg.jsonl", ".calls.jsonl", ".flow.jsonl"} {
		b, err := os.ReadFile(filepath.Join(dir, id+ext))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		files[id+ext] = b
	}
	return nil
}

// WriteLang writes the files to truth/<lang> and removes the cfg/calls/flow files of
// fixtures that no longer exist.
func WriteLang(root, lang string, files map[string][]byte) error {
	return writeDir(filepath.Join(root, "truth", lang), files)
}

// writeDir is WriteLang for the truth directory dir.
func writeDir(dir string, files map[string][]byte) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range ents {
		n := e.Name()
		if files[n] == nil && (strings.HasSuffix(n, ".cfg.jsonl") || strings.HasSuffix(n, ".calls.jsonl") || strings.HasSuffix(n, ".flow.jsonl") || strings.HasSuffix(n, InputsExt)) {
			if err := os.Remove(filepath.Join(dir, n)); err != nil {
				return err
			}
		}
	}
	for n, b := range files {
		if err := os.WriteFile(filepath.Join(dir, n), b, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// Same reports the first name whose content differs between two takes.
func Same(a, b map[string][]byte) error {
	var names []string
	for n := range a {
		names = append(names, n)
	}
	for n := range b {
		if _, ok := a[n]; !ok {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	for _, n := range names {
		if !bytes.Equal(a[n], b[n]) {
			return fmt.Errorf("determinism: %s differs between two takes", n)
		}
	}
	return nil
}

// checkThreads compares what a Rust run saw of its threads with the row (§2.7): the runtime sets `nondeterministic` when two
// spawned threads were alive at once, and the take decides from the row's state, so the two must agree.
func checkThreads(l Lang, id string, row table.Row, runs [][]rt.Run) error {
	seen := false
	for _, rs := range runs {
		for _, r := range rs {
			seen = seen || r.Nondeterministic
		}
	}
	want := row.State == "nondeterministic"
	if seen && !want {
		return fmt.Errorf("%s: two spawned threads were alive at once, and the row's state is %q, not nondeterministic", id, row.State)
	}
	if l.Name == "rust" && want && !seen {
		return fmt.Errorf("%s: the row is nondeterministic, and no run had two spawned threads alive at once", id)
	}
	return nil
}

// checkViaEntry compares the via_entry the Rust runtime wrote for a thread wrapper's call with the one read from the source:
// the truth takes the source's, and a difference means the wrapper and the row's kind disagree.
func checkViaEntry(id string, union []Edge, res []Resolved, runs [][]rt.Run) error {
	for _, rs := range runs {
		for _, r := range rs {
			for _, c := range r.Calls {
				if c.ViaEntry == "" {
					continue
				}
				matched := false
				for i, e := range union {
					if i >= len(res) || c.Line != e.Line || c.Col != e.Col || c.Callee != e.Callee {
						continue
					}
					matched = true
					if c.ViaEntry != res[i].ViaEntry {
						return fmt.Errorf("%s: %s: the runtime says via_entry %q and the source says %q", id, e.Callee, c.ViaEntry, res[i].ViaEntry)
					}
				}
				if !matched {
					return fmt.Errorf("%s: %s (site fixture.rs:%d:%d): the runtime says via_entry %q, and no edge of the union matches the call", id, c.Callee, c.Line, c.Col, c.ViaEntry)
				}
			}
		}
	}
	return nil
}
