// Package ptake is the part of the take of the G15 programs that no language changes: the program and its
// reach.json, the decision of which source reaches which sink from the traces of the pass loop, the check of the run against reach.json both
// ways, the flow and calls rows, and _meta.json. A language gives a Lang: how to build and run a program, and how to resolve the calls the
// runs saw. The JSON of the pass loop is the same in every language (harness/rt/go/prog, harness/rt/dart/lib/prog.dart).
package ptake

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/yagihash/rivus-bench/harness/pairs"
	"github.com/yagihash/rivus-bench/harness/programs"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"github.com/yagihash/rivus-bench/harness/rt/go/prog"
	"github.com/yagihash/rivus-bench/harness/truth"
)

// Lang is what a language gives the take.
type Lang struct {
	Name string // go, dart
	Ext  string // the extension of a program's source files, with the dot
	// Obs builds the program and runs the pass loop with the values of truth.FlowSources.
	Obs func(p *Program, root, tmp string) (prog.Obs, error)
	// Resolve resolves the calls that the runs of one scenario saw (a NotObservedError is allowed).
	Resolve func(p *Program, scenario string, calls []rt.Call) ([]truth.Resolved, error)
	Meta    func(root string) ([]byte, error) // _meta.json of the language, to which the programs' counts are added
	// Func is the entry function of a scenario id in the programs of the language; nil is FuncName (Rust: req_ok).
	Func func(scenario string) string
}

// Dir is where the programs of a language and their truth are, below the root.
func (l Lang) Dir() string { return "programs/" + l.Name }

// hopsWithCall are the edges that are a call: their (site, callee) must be a line of the calls truth (as in the combos set).
var hopsWithCall = map[string]bool{"arg-param": true, "dispatch": true, "closure-call": true, "return-result": true}

// FuncName is the entry function of a scenario id: req-ok is reqOk.
func FuncName(id string) string {
	ps := strings.Split(id, "-")
	for i := 1; i < len(ps); i++ {
		ps[i] = strings.ToUpper(ps[i][:1]) + ps[i][1:]
	}
	return strings.Join(ps, "")
}

// Quote is the list of the strings as quoted, separated by commas.
func Quote(ss []string) string {
	var q []string
	for _, s := range ss {
		q = append(q, fmt.Sprintf("%q", s))
	}
	return strings.Join(q, ", ")
}

// Program is a generated program, loaded.
type Program struct {
	Name   string
	Meta   programs.Meta
	Reach  *programs.Reach
	Srcs   map[string][]byte // by path below the program: its files and fakes/<f>
	Marker map[string]programs.Marker

	goRows map[string][]string // the ctxs of the reached rows of the program in Go, by id; nil in Go itself and where Go does not have the program
}

// Load reads programs/<lang>/<name> and the reach.json of its template and, for another language than Go, the flow truth of the Go
// program where there is a Go template.
func Load(root string, l Lang, name string) (*Program, error) {
	p := &Program{Name: name, Srcs: map[string][]byte{}, Marker: map[string]programs.Marker{}}
	dir := filepath.Join(root, l.Dir(), name)
	b, err := os.ReadFile(filepath.Join(dir, "program.json"))
	if err == nil {
		err = json.Unmarshal(b, &p.Meta)
	}
	reachFile := func(lang string) string {
		return filepath.Join(root, "templates", lang, "programs", name, "reach.json")
	}
	if err == nil {
		p.Reach, err = programs.LoadReach(reachFile(l.Name))
	}
	if err == nil && l.Name != "go" {
		if _, err = os.Stat(reachFile("go")); errors.Is(err, fs.ErrNotExist) { // a program that Go does not have
			err = nil
		} else if err == nil {
			p.goRows, err = goRows(filepath.Join(root, "programs/go/truth", name+".flow.jsonl"))
		}
	}
	if err != nil {
		return nil, fmt.Errorf("program %s: %w", name, err)
	}
	files := append([]string{}, p.Meta.Files...)
	for _, f := range p.Meta.Fakes {
		files = append(files, "fakes/"+f)
	}
	for _, f := range files {
		if strings.HasSuffix(f, l.Ext) {
			if p.Srcs[f], err = os.ReadFile(filepath.Join(dir, f)); err != nil {
				return nil, err
			}
		}
	}
	for _, m := range p.Meta.Markers {
		if m.ID != "" {
			p.Marker[m.Kind+" "+m.ID] = m
		}
	}
	return p, nil
}

// IDs are the sorted ids of the markers of a kind (source, sink or layer).
func (p *Program) IDs(kind string) (out []string) {
	for _, m := range p.Meta.Markers {
		if m.Kind == kind {
			out = append(out, m.ID)
		}
	}
	sort.Strings(out)
	return
}

var callRE = regexp.MustCompile(`^(source|sink)(String|_string)?(?:_at)?\((?:"([^"]*)"|'([^']*)')`)

// callAt checks that the text at a source or sink marker is its call, with the marker's id: the runtime takes the id from the call, so the
// two cannot differ. It returns the position and the type of the call.
func (p *Program) callAt(kind, id string) (pos, typ string, err error) {
	m := p.Marker[kind+" "+id]
	lines := strings.Split(string(p.Srcs[m.File]), "\n")
	if m.Line < 1 || m.Line > len(lines) || m.Col < 1 || m.Col > len(lines[m.Line-1]) {
		return "", "", fmt.Errorf("%s %q: its position %s:%d:%d is not in the file", kind, id, m.File, m.Line, m.Col)
	}
	g := callRE.FindStringSubmatch(lines[m.Line-1][m.Col-1:])
	if g != nil && g[3] == "" {
		g[3] = g[4] // a single-quoted id
	}
	if g == nil || g[1] != kind || g[3] != id {
		return "", "", fmt.Errorf("%s:%d:%d: {{%s %q}} must be followed by the call %s(%q ...)", m.File, m.Line, m.Col, kind, id, kind, id)
	}
	typ = "int"
	if g[2] != "" {
		typ = "string"
	}
	return fmt.Sprintf("%s:%d:%d", m.File, m.Line, m.Col), typ, nil
}

// reaches says whether the sink's traces change with the source's value, and, if so, whether the value itself reaches it: in some
// decision sequence that every value answers, at least three values (all of them, if there are fewer) give traces of the same length
// that differ from each other. A count that the value sets (a loop that runs as often as the value says, a sink called that many times)
// tells the values apart by its length alone and says nothing of the value arriving: that is only a branch deciding (implicit),
// unless the elements themselves differ among the values at the same position. A value that arrives can still change the length for
// some values (a cap that it passes), so the length is compared among the values only.
//
// A guarded explicit flow (`if v > 0 { sink(v) }`) counts as implicit, on purpose (the operator's decision, #552): of the four values of
// truth.FlowSources, -1 and -37 give an empty trace and only 6 and 1000 reach the sink, so fewer than three values give traces of the
// same length that differ, and the take says that a branch decides. A flow whose sink every value reaches (no guard, or a guard that
// every value passes) is explicit. A committed reach.json that shows a guarded flow labelled wrongly would be a reason to revisit this.
func reaches(perVal [][]prog.PassRun, sink string) (changed, explicit bool) {
	var traces [][][]string
	bySeq := map[string][][]string{}
	for _, runs := range perVal {
		var ts [][]string
		for _, r := range runs {
			t := []string{}
			for _, s := range r.Sinks {
				if s.ID == sink {
					t = append(t, s.Val)
				}
			}
			ts = append(ts, t)
			k := rt.FormatSeq(r.Seq)
			bySeq[k] = append(bySeq[k], t)
		}
		traces = append(traces, ts)
	}
	need := min(3, len(perVal))
	for _, ts := range bySeq {
		if len(ts) != len(perVal) {
			continue
		}
		byLen := map[int][]string{}
		for _, t := range ts {
			byLen[len(t)] = append(byLen[len(t)], strings.Join(t, "\x00"))
		}
		for _, vs := range byLen {
			set := map[string]bool{}
			for _, v := range vs {
				set[v] = true
			}
			explicit = explicit || (len(vs) >= need && len(set) == len(vs))
		}
		// a count that the value sets whose sink also gets the value ([v]*n(v)) has traces of different lengths: compare the elements at
		// the same position across the lengths. A pure count ([c], [0,1,..]) has the same element at each position for every value.
		for i := 0; !explicit; i++ {
			set, n := map[string]bool{}, 0
			for _, t := range ts {
				if i < len(t) {
					set[t[i]] = true
					n++
				}
			}
			if n == 0 {
				break
			}
			explicit = n >= need && len(set) == n
		}
	}
	return truth.ChangesString(traces), explicit
}

// ProbeMarks is the probe pass of the controls (docs/SPEC.md §8, §10): run drives the built program with the given source values. The pairs
// whose sink traces change over the probe strings are true in the result (the take marks a control with it; a flow row never has the mark).
// The pass runs twice and fails when the two results differ.
func (p *Program) ProbeMarks(run func(vals []int) (prog.Obs, error)) (map[string]bool, error) {
	return truth.StableMarks(func() (map[string]bool, error) {
		o, err := run(truth.ProbeSources())
		if err != nil {
			return nil, fmt.Errorf("probe pass: %w", err)
		}
		marks := map[string]bool{}
		for _, s := range p.Reach.Scenarios {
			for _, src := range p.IDs("source") {
				for _, snk := range p.IDs("sink") {
					changed, _ := reaches(o.Flows[s][src], snk)
					marks[s+"--"+src+"--"+snk] = changed
				}
			}
		}
		return marks, nil
	})
}

type unit struct {
	flow, calls []byte
	unrelated   int
	pairs       int
	role        string
}

// asyncKinds are the implicit-call kinds, and asyncEdges the edges of the layers, of which a program has one when something runs
// inside it in an order to be checked: a goroutine, a thread, a channel, a stream or a callback of a Future.
var (
	asyncKinds = []string{"go", "thread-spawn", "thread-scope", "await-std"}
	asyncEdges = []string{"chan-send", "chan-recv", "stream-add", "stream-event", "then-callback"}
)

// runs is how many times a program is taken: 3 when its reach.json declares something of asyncKinds or asyncEdges (G18), else 1. The
// runs must give the same flow and calls lines byte for byte; a difference fails the take, with the program named, because the shape
// is then not deterministic (an order that the language does not decide leaked into it).
func (p *Program) runs() int {
	if slices.ContainsFunc(p.Reach.ImplicitCalls, func(k string) bool { return slices.Contains(asyncKinds, k) }) {
		return 3
	}
	for _, e := range p.Reach.Layers {
		if slices.Contains(asyncEdges, e) {
			return 3
		}
	}
	return 1
}

func (p *Program) take(l Lang, root, tmp string) (*unit, error) {
	first, err := p.takeOnce(l, root, tmp)
	for i := 1; err == nil && i < p.runs(); i++ {
		var again *unit
		if again, err = p.takeOnce(l, root, tmp); err == nil && (!bytes.Equal(first.flow, again.flow) || !bytes.Equal(first.calls, again.calls)) {
			err = fmt.Errorf("program %s: run %d of %d differs from run 1 (it has async implicit calls or layers: the take is repeated and must not change)", p.Name, i+1, p.runs())
		}
	}
	return first, err
}

func (p *Program) takeOnce(l Lang, root, tmp string) (*unit, error) {
	obs, err := l.Obs(p, root, tmp)
	if err != nil {
		return nil, fmt.Errorf("program %s: %w", p.Name, err)
	}
	var errs []string
	fail := func(f string, a ...any) {
		errs = append(errs, fmt.Sprintf("program %s: ", p.Name)+fmt.Sprintf(f, a...))
	}
	listed := map[string]programs.Entry{}
	for _, e := range p.Reach.Reach {
		listed[e.Scenario+"--"+e.From+"--"+e.To] = e
	}
	u := &unit{}
	for _, s := range p.Reach.Scenarios {
		for _, src := range p.IDs("source") {
			for _, runs := range obs.Flows[s][src] {
				for _, r := range runs {
					for _, k := range r.Sinks {
						if _, ok := p.Marker["sink "+k.ID]; !ok {
							fail("%s: the run recorded sink %q, which is not a {{sink}} marker of the program", s, k.ID)
						}
					}
				}
			}
		}
		for _, src := range p.IDs("source") {
			for _, snk := range p.IDs("sink") {
				id := s + "--" + src + "--" + snk
				changed, explicit := reaches(obs.Flows[s][src], snk)
				e, ok := listed[id]
				u.pairs++
				// other-request both ways (docs/SPEC.md §8): a control has it exactly when its scenario does not call its source. Not a case
				// of the switch below: an earlier match must not hide it.
				if called := slices.Contains(obs.Called[s], src); ok && !e.Reached && called == (e.Reason == "other-request") {
					if called {
						fail("%s is listed as unreached (other-request), but the runs of %s call source %q", id, s, src)
					} else {
						fail("%s is listed as unreached (%s), but the runs of %s do not call source %q: its reason is other-request", id, e.Reason, s, src)
					}
				}
				switch {
				case ok && e.Reached && !changed:
					fail("%s is listed as reached, but the sink's traces do not change with the source's value", id)
				case ok && !e.Reached && changed:
					fail("%s is listed as unreached (%s), but the sink's traces change with the source's value", id, e.Reason)
				case ok && e.Reached && e.Implicit == explicit:
					fail("%s is listed with implicit=%v, but the run sees the %s dependence", id, e.Implicit, map[bool]string{true: "explicit (the value reaches the sink)", false: "implicit (only a branch decides)"}[explicit])
				case !ok && changed:
					fail("%s: the run sees the source reach the sink, and reach.json does not list it as reached", id)
				case !ok:
					u.unrelated++
				}
			}
		}
	}
	if len(errs) > 0 {
		return nil, fmt.Errorf("%s", strings.Join(errs, "\n"))
	}
	calls, hops, implicit, err := p.calls(l, obs)
	if err != nil {
		return nil, fmt.Errorf("program %s: %w", p.Name, err)
	}
	u.calls = calls
	var maps []map[string]any
	var prs []pairs.Row
	for _, e := range p.Reach.Reach {
		row, err := p.row(l, e, hops[e.Scenario], implicit[e.Scenario], obs.Marks[e.Scenario+"--"+e.From+"--"+e.To])
		if err != nil {
			fail("%v", err)
			continue
		}
		maps = append(maps, row)
		prs = append(prs, pairs.Row{ID: fmt.Sprint(len(prs)), Pair: pairs.Pair{Source: row["source"].(string), Sink: row["sink"].(string)}, Flow: e.Reached})
	}
	if len(errs) > 0 {
		return nil, fmt.Errorf("%s", strings.Join(errs, "\n"))
	}
	// shared_pair is derived: a control with the positions of a flow row of the program (docs/SPEC.md §8).
	var shared []string
	for _, i := range pairs.Shared(prs) {
		n, _ := strconv.Atoi(i)
		maps[n]["shared_pair"] = true
		for m, r := range prs { // the first flow row with the control's positions
			if r.Flow && r.Pair == prs[n].Pair {
				shared = append(shared, fmt.Sprintf("control %v has the positions of flow row %v", maps[n]["id"], maps[m]["id"]))
				break
			}
		}
	}
	if err := checkDistinct(p.Reach.DistinctPairs, shared); err != nil {
		return nil, fmt.Errorf("program %s: %w", p.Name, err)
	}
	u.role = p.Reach.Role
	var rows []string
	for _, m := range maps {
		r, err := line(m)
		if err != nil {
			return nil, fmt.Errorf("program %s: %w", p.Name, err)
		}
		rows = append(rows, r)
	}
	sort.Strings(rows)
	u.flow = []byte(strings.Join(rows, ""))
	return u, nil
}

// checkDistinct is the distinct_pairs rule of a program's reach.json: no control may share its (source, sink) positions with a flow row.
func checkDistinct(distinct bool, shared []string) error {
	if !distinct || len(shared) == 0 {
		return nil
	}
	return fmt.Errorf("distinct_pairs: %s", strings.Join(shared, "; "))
}

type hop struct {
	Edge   string `json:"edge"`
	Site   string `json:"site"`
	Callee string `json:"callee,omitempty"`
}

func (p *Program) row(l Lang, e programs.Entry, calls map[string][]string, implicit map[string]implicitCall, valueDependent bool) (map[string]any, error) {
	id := e.Scenario + "--" + e.From + "--" + e.To
	so, st, err := p.callAt("source", e.From)
	if err != nil {
		return nil, err
	}
	si, kt, err := p.callAt("sink", e.To)
	if err != nil {
		return nil, err
	}
	fn := FuncName
	if l.Func != nil {
		fn = l.Func
	}
	row := map[string]any{"fixture": p.Name, "prog": l.Name + "-prog-" + p.Name, "func": fn(e.Scenario), "id": id, "flow": e.Reached, "implicit": e.Implicit,
		"type": st, "source": so, "sink": si, "source_id": e.From, "sink_id": e.To}
	if kt != st {
		row["sink_type"] = kt
	}
	if !e.Reached {
		row["reason"] = e.Reason
		row["implicit"] = false
		if axis, ok := pairs.Axis(e.Reason); ok {
			row["axis"] = axis
		}
		if valueDependent {
			row["value_dependent"] = true
		}
		if e.DataDependent {
			row["data_dependent"] = true
		}
		if len(e.AlsoAxes) > 0 {
			row["also_axes"] = e.AlsoAxes
		}
		if e.AlsoReason != "" {
			row["also_reason"] = e.AlsoReason
		}
		return row, nil
	}
	hops, hopCalls := []hop{}, []implicitCall{}
	for _, v := range e.Via {
		la, want := programs.SplitVia(v)
		m := p.Marker["layer "+la]
		h := hop{Edge: p.Reach.Layers[la], Site: fmt.Sprintf("%s:%d:%d", m.File, m.Line, m.Col)}
		if h.Edge == "" {
			return nil, fmt.Errorf("%s: the layer %q has no edge in reach.json layers", id, la)
		}
		if hopsWithCall[h.Edge] {
			if len(calls[h.Site]) == 0 {
				return nil, fmt.Errorf("%s: the %s hop at %s is not a call the runs of %s saw", id, h.Edge, h.Site, e.Scenario)
			}
			if h.Callee, err = p.pickCallee(calls[h.Site], want); err != nil {
				return nil, fmt.Errorf("%s: the %s hop at %s (layer %q): %w (runs of %s)", id, h.Edge, h.Site, la, err, e.Scenario)
			}
		}
		c := implicit[h.Site+" "+h.Callee]
		if h.Edge == "capture" {
			if c, err = spawnCall(h.Site, implicit); err != nil {
				return nil, fmt.Errorf("%s: %w", id, err)
			}
		}
		hops, hopCalls = append(hops, h), append(hopCalls, c)
	}
	ctxs, err := ctxsOf(l.Name, hops, hopCalls, p.Srcs, p.goRows[id])
	if err != nil {
		return nil, fmt.Errorf("%s: %w", id, err)
	}
	row["hops"], row["ctxs"] = hops, ctxs
	return row, nil
}

// pickCallee is the callee of a hop among the callees that the runs saw at its site. A site with one callee needs no label; with several,
// the via entry's label must say which one the row's path takes: the callee's name as after its position ("Store.Take"), or, for the
// callees that have no name of their own (function literals), "in:<layer>": the callee that starts last at or before that layer's marker.
func (p *Program) pickCallee(seen []string, want string) (string, error) {
	if len(seen) == 0 {
		return "", errors.New("not a call the runs saw")
	}
	if want == "" {
		if len(seen) > 1 {
			return "", fmt.Errorf("the site has %d callees (%s): name one in the via entry as layer=Name or layer=in:layer", len(seen), strings.Join(seen, "; "))
		}
		return seen[0], nil
	}
	var got []string
	if lay, ok := strings.CutPrefix(want, "in:"); ok {
		m, found := p.Marker["layer "+lay]
		if !found {
			return "", fmt.Errorf("the label %q: no {{layer %q}} marker", want, lay)
		}
		var bl, bc int
		for _, c := range seen {
			var f string
			var l, col int
			if _, err := fmt.Sscanf(strings.ReplaceAll(strings.SplitN(c, " ", 2)[0], ":", " "), "%s %d %d", &f, &l, &col); err != nil {
				return "", fmt.Errorf("the callee %q has no <file>:<line>:<col> position: %v", c, err)
			}
			if f != m.File {
				continue
			}
			if l < m.Line || l == m.Line && col <= m.Col {
				if l > bl || l == bl && col > bc {
					bl, bc, got = l, col, []string{c}
				}
			}
		}
	} else {
		for _, c := range seen {
			if _, name, _ := strings.Cut(c, " "); name == want {
				got = append(got, c)
			}
		}
	}
	if len(got) != 1 {
		return "", fmt.Errorf("the label %q names %d of the callees the runs saw there (%s)", want, len(got), strings.Join(seen, "; "))
	}
	return got[0], nil
}

func line(m map[string]any) (string, error) {
	b, err := truth.Canon(m)
	return string(b), err
}

// calls resolves the calls the runs of each scenario saw (the take of G13: from the flow runs) and returns the calls lines, and per
// scenario the callees of each site, for the hop check, and each implicit call by "<site> <callee>", for the ctxs of the rows.
func (p *Program) calls(l Lang, obs prog.Obs) ([]byte, map[string]map[string][]string, map[string]map[string]implicitCall, error) {
	var lines []string
	bySite := map[string]map[string][]string{}
	implicit := map[string]map[string]implicitCall{}
	for _, s := range p.Reach.Scenarios {
		res, err := l.Resolve(p, s, obs.Calls[s])
		if ne := (*truth.NotObservedError)(nil); errors.As(err, &ne) {
			err = nil // a listed kind that this scenario does not observe is allowed; an observed one that no kind claims is not
		}
		if err != nil {
			return nil, nil, nil, fmt.Errorf("%s: %w", s, err)
		}
		bySite[s], implicit[s] = map[string][]string{}, map[string]implicitCall{}
		for _, r := range res {
			site := fmt.Sprintf("%s:%d:%d", r.File, r.Line, r.Col)
			m := map[string]any{"callee": r.Callee, "fixture": p.Name, "prog": l.Name + "-prog-" + p.Name, "scenario": s, "implicit": r.Implicit, "site": site}
			if r.Kind != "" {
				m["kind"] = r.Kind
				implicit[s][site+" "+r.Callee] = implicitCall{r.Kind, r.ViaEntry}
			}
			if r.Stmt != 0 {
				m["stmt"] = fmt.Sprintf("%s:%d:%d", r.File, r.Stmt, r.StmtCol)
			}
			if r.Via != "" {
				m["via"] = r.Via
				if r.ViaEntry != "" {
					m["via_entry"] = r.ViaEntry
				}
			}
			ln, err := line(m)
			if err != nil {
				return nil, nil, nil, err
			}
			lines = append(lines, ln)
			if !slices.Contains(bySite[s][site], r.Callee) {
				bySite[s][site] = append(bySite[s][site], r.Callee)
			}
		}
	}
	sort.Strings(lines)
	return []byte(strings.Join(lines, "")), bySite, implicit, nil
}

// SortedKeys are the keys of m, sorted.
func SortedKeys[V any](m map[string]V) []string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// Take takes the truth of every program of programs/<lang> (those that match one of the globs of only, if any; the files of the others stay
// as committed) and returns the files below it: truth/<name>.flow.jsonl, truth/<name>.calls.jsonl and _meta.json. No tree: no files.
func Take(root string, l Lang, only []string) (map[string][]byte, error) {
	es, err := os.ReadDir(filepath.Join(root, l.Dir()))
	if os.IsNotExist(err) {
		return map[string][]byte{}, nil
	} else if err != nil {
		return nil, err
	}
	var old map[string]any
	if b, err := os.ReadFile(filepath.Join(root, l.Dir(), "_meta.json")); err == nil {
		json.Unmarshal(b, &old)
	}
	oldProgs, _ := old["programs"].(map[string]any)
	progs := map[string]any{}
	files := map[string][]byte{}
	tmp, err := os.MkdirTemp("", "take-programs-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	var errs []string
	for _, e := range es {
		name := e.Name()
		if !e.IsDir() || strings.HasPrefix(name, "_") || name == "truth" {
			continue
		}
		sel := len(only) == 0
		for _, g := range only {
			ok, err := path.Match(g, name)
			if err != nil {
				return nil, err
			}
			sel = sel || ok
		}
		if !sel {
			for _, ext := range []string{".flow.jsonl", ".calls.jsonl"} {
				if b, err := os.ReadFile(filepath.Join(root, l.Dir(), "truth", name+ext)); err == nil {
					files["truth/"+name+ext] = b
				}
			}
			if old, ok := oldProgs[name]; ok { // no key for a program that the old _meta.json lacks
				progs[name] = old
			}
			continue
		}
		p, err := Load(root, l, name)
		var u *unit
		if err == nil {
			u, err = p.take(l, root, tmp)
		}
		if err != nil {
			errs = append(errs, err.Error())
			continue
		}
		files["truth/"+name+".flow.jsonl"], files["truth/"+name+".calls.jsonl"] = u.flow, u.calls
		progs[name] = map[string]any{"pairs": u.pairs, "unrelated": u.unrelated}
		if u.role != "" {
			progs[name].(map[string]any)["role"] = u.role
		}
	}
	if len(errs) > 0 {
		return nil, fmt.Errorf("%s", strings.Join(errs, "\n"))
	}
	meta, err := l.Meta(root)
	if err != nil {
		return nil, err
	}
	var m map[string]any
	if err := json.Unmarshal(meta, &m); err != nil {
		return nil, err
	}
	m["programs"] = progs
	if files["_meta.json"], err = truth.Canon(m); err != nil {
		return nil, err
	}
	return files, nil
}

// Write writes the files of Take below programs/<lang> and removes the truth files of a program that is gone.
func Write(root string, l Lang, files map[string][]byte) error {
	dir := filepath.Join(root, l.Dir())
	if err := os.MkdirAll(filepath.Join(dir, "truth"), 0o755); err != nil {
		return err
	}
	old, _ := filepath.Glob(filepath.Join(dir, "truth", "*.jsonl"))
	for _, f := range old {
		if files["truth/"+filepath.Base(f)] == nil {
			os.Remove(f)
		}
	}
	for n, b := range files {
		if err := os.WriteFile(filepath.Join(dir, n), b, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// RunDriver is one pass of a built program's driver, the same in every language: one process for each scenario, at most Workers of them at
// once, each the command that command builds for the comma-separated values and the scenario (the driver's `--flows` and `--scenarios`
// arguments), within timeout; the JSON of the pass loop of each, from its standard output, is joined into one (join). The first
// scenario that fails or times out fails the pass, with its name: the processes that run are killed and no other one starts, so that the
// timeouts of several hanging scenarios do not add up.
func RunDriver(timeout time.Duration, vals []int, scenarios []string, command func(ctx context.Context, flows, scenario string) *exec.Cmd) (prog.Obs, error) {
	vs := make([]string, len(vals))
	for i, v := range vals {
		vs[i] = fmt.Sprint(v)
	}
	flows := strings.Join(vs, ",")
	parts := make([]prog.Obs, len(scenarios))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var failed sync.Once
	var first error // the failure that cancelled the pass; those of the cancelled processes come after it
	slots := make(chan struct{}, workers())
	var wg sync.WaitGroup
	for i, s := range scenarios {
		slots <- struct{}{}
		if ctx.Err() != nil {
			break
		}
		wg.Add(1)
		go func() {
			defer func() { <-slots; wg.Done() }()
			var err error
			parts[i], err = runProcess(ctx, timeout, func(ctx context.Context) *exec.Cmd { return command(ctx, flows, s) })
			if err != nil {
				failed.Do(func() {
					first = fmt.Errorf("scenario %s: %w", s, err)
					cancel()
				})
			}
		}()
	}
	wg.Wait()
	if first != nil {
		return prog.Obs{}, first
	}
	return join(scenarios, parts)
}

// workers is the number of driver processes of a pass that run at once: truth.Workers, and, when CI is not set, no more than
// truth.LocalMaxJobs whatever -j says, as each process holds a whole VM in memory.
func workers() int {
	n := truth.Workers()
	if os.Getenv("CI") == "" {
		n = min(n, truth.LocalMaxJobs)
	}
	return n
}

func runProcess(pass context.Context, timeout time.Duration, command func(ctx context.Context) *exec.Cmd) (prog.Obs, error) {
	ctx, cancel := context.WithTimeout(pass, timeout)
	defer cancel()
	var out, errb bytes.Buffer
	cmd := command(ctx)
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		return prog.Obs{}, fmt.Errorf("driver: %w: %s", err, strings.TrimSpace(errb.String()))
	}
	var o prog.Obs
	if err := json.Unmarshal(bytes.TrimSpace(out.Bytes()), &o); err != nil {
		return o, fmt.Errorf("driver output: %w", err)
	}
	return o, nil
}

// join is the results of the processes of a pass as one: every scenario of scenarios is in exactly one of them, and nothing else is.
func join(scenarios []string, parts []prog.Obs) (prog.Obs, error) {
	o := prog.Obs{Flows: map[string]map[string][][]prog.PassRun{}, Calls: map[string][]rt.Call{}, Called: map[string][]string{}}
	for _, p := range parts {
		for _, s := range SortedKeys(p.Flows) {
			if !slices.Contains(scenarios, s) {
				return prog.Obs{}, fmt.Errorf("join: the result has the scenario %q, which the program does not have", s)
			}
			if _, ok := o.Flows[s]; ok {
				return prog.Obs{}, fmt.Errorf("join: the scenario %s is in the result twice", s)
			}
			if _, ok := p.Called[s]; !ok {
				return prog.Obs{}, fmt.Errorf("join: a result has the flows of the scenario %q without the sources it called", s)
			}
			o.Flows[s], o.Called[s] = p.Flows[s], p.Called[s]
		}
		for _, s := range SortedKeys(p.Calls) {
			if _, ok := p.Flows[s]; !ok {
				return prog.Obs{}, fmt.Errorf("join: a result has the calls of the scenario %q without its flows", s)
			}
			o.Calls[s] = p.Calls[s]
		}
	}
	for _, s := range scenarios {
		if _, ok := o.Flows[s]; !ok {
			return prog.Obs{}, fmt.Errorf("join: the scenario %s is not in the result", s)
		}
	}
	return o, nil
}
