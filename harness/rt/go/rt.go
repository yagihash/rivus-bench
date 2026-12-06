// Package rt is the runtime of the generated Go fixtures and their driver
// (docs/DESIGN.md §2.1, §2.2, §2.3, §2.4). Stdlib only.
//
// The call probe P reads the stack, so fixtures and tests that use it must be
// built with inlining off, including the standard library:
//
//	go test -gcflags=all=-l ./...
//
// Otherwise frames of inlined functions (the callee, or std functions such as
// fmt.Println) may be missing and the sites change.
package rt

import (
	"errors"
	"fmt"
	"reflect"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

// MaxD is the number of D() calls above which a run is aborted with an error.
const MaxD = 8

// End values of a run.
const (
	EndReturn = "return"
	EndPanic  = "panic"
	// EndGoexit is the end of a call (or a run) that runtime.Goexit unwinds: its deferred
	// calls run, then the goroutine stops, with no panic value to recover and no return.
	// It is its own end, not `return` (the function did not reach its return) and not
	// `panic` (recover() gives nil), so the truth says what happened (§2.4).
	EndGoexit = "goexit"
	// EndBlocked is the end of a call in a goroutine that blocks for ever in `select {}`: it
	// never returns, panics or exits, and the run goes on without it (DESIGN.md §2.4).
	EndBlocked = "blocked"
)

var (
	marks []int
	lines []int // lines[i] is the fixture line of the T call that made marks[i]
	seq   []bool
	cur   int
	count int
	chose []int // what Chose recorded in the run (the run check of a nondeterministic row)
)

// Chose records which case of a choice the language made (select among several ready cases):
// not a mark, so that the truth stays what the language decides. The run check compares it
// with the row's ready set (DESIGN.md §2.1).
func Chose(n int) {
	mu.Lock()
	defer mu.Unlock()
	chose = append(chose, n)
}

// T appends a mark to the current run, with the line of the call (the generated
// fixture's own line; the harness maps it to the enclosing function, §2.4).
func T(n int) {
	_, _, line, _ := runtime.Caller(1)
	mu.Lock()
	defer mu.Unlock()
	if len(bodies) > 0 {
		bodiesOff()
	}
	marks, lines = append(marks, n), append(lines, line)
}

// started is set by the first run. What the fixture did before it, in the initialization of
// its package (`var x = f()`, `func init()`), was recorded like any run and is kept as the
// prelude of every run: the initialization happens once per process, before the driver's
// main, so every run, in the same process or not, starts after it (§2.1, fresh_process).
var (
	started bool
	prelude struct {
		marks, lines []int
		calls        []Call
		acts         []Act
		err          error // the first error the probes found during the initialization: every run returns it
	}
)

func start() {
	if !started {
		started = true
		prelude.marks, prelude.lines, prelude.calls, prelude.acts = marks, lines, calls, acts
		prelude.err = runErr
		if prelude.err == nil && pending.line != 0 {
			prelude.err = errUnusedDefer(pending.line)
		}
		if prelude.err == nil && pendingGo != 0 {
			prelude.err = errNoGoroutine(pendingGo)
		}
	}
}

// tooManyD is the panic value D() aborts a run with.
type tooManyD struct{}

// D returns the next decision: seq[cur] if cur < len(seq), else false.
func D() bool {
	mu.Lock()
	if !started {
		mu.Unlock()
		panic("rt: D() during package initialization, which runs once and cannot be explored")
	}
	r := false
	if cur < len(seq) {
		r = seq[cur]
	}
	cur++
	count++
	over := count > MaxD
	mu.Unlock()
	if over {
		panic(tooManyD{}) // an unbounded loop on D() must fail, not hang; RunSeq recovers it
	}
	return r
}

// Run is one execution of a fixture.
type Run struct {
	Marks    []int
	Lines    []int  // Lines[i]: the line of the T call that made Marks[i]
	Calls    []Call // deduplicated, in the order first observed
	End      string
	Answered []bool // the decision sequence the run really answered
	Sinks    []int  // what Sink received in the run (the value-flow check, flow.go)
	// StringSinks: what SinkString received in the run (nil if nothing; RunFlows collects it, StringFlows).
	StringSinks []string
	Acts        []Act // every activation of a probed function, in the order of entry
	Chose       []int // what Chose recorded
	// Nondeterministic: Rust, two spawned threads were alive at once, so the order of Marks is the scheduler's.
	Nondeterministic bool
}

// Act is one activation (one call) of a function of the fixture (§2.4): the probe at the
// start of its body opens it and the function's own exit closes it.
type Act struct {
	Callee string
	Entry  int    // len(Marks) when it started: the marks of its function from here on are its own
	End    string // how this call ended: return, panic, goexit or blocked (not how the run ended)
	Nested bool   // another activation of the same function was still open when it started

	goroutine bool // started by a go statement
}

// RunSeq runs f once with prefix as the decision sequence (the fresh_process path).
func RunSeq(prefix []bool, f func()) (Run, error) {
	start()
	marks, lines = append([]int(nil), prelude.marks...), append([]int(nil), prelude.lines...)
	seq, cur, count, sinks, stringSinks, chose = prefix, 0, 0, nil, nil, nil
	calls, callSet = append([]Call(nil), prelude.calls...), map[Call]bool{}
	for _, c := range calls {
		callSet[c] = true
	}
	pending, pendingGo, runErr = deferStmt{}, 0, prelude.err
	acts, open, bodies = append([]Act(nil), prelude.acts...), map[string]int{}, nil
	live, actFn = 0, nil
	end := EndReturn
	// f runs in a goroutine of its own, so that a runtime.Goexit in it ends the run (as
	// EndGoexit) instead of stopping the driver's goroutine and the process with it.
	done := make(chan struct{})
	go func() {
		finished := false
		defer close(done)
		defer func() {
			if v := recover(); v != nil {
				if _, ok := v.(tooManyD); !ok {
					end = EndPanic
				}
			} else if !finished {
				end = EndGoexit
			}
		}()
		f()
		finished = true
	}()
	<-done
	if err := WaitGoroutines(); err != nil {
		return Run{}, err
	}
	if count > MaxD {
		return Run{}, fmt.Errorf("rt: %d D() calls in one run (limit %d)", count, MaxD)
	}
	if runErr != nil {
		return Run{}, runErr
	}
	if pending.line != 0 {
		return Run{}, errUnusedDefer(pending.line)
	}
	if pendingGo != 0 {
		return Run{}, errNoGoroutine(pendingGo)
	}
	for _, a := range acts {
		if a.End == "" {
			return Run{}, fmt.Errorf("rt: the activation of %s did not end before the run did", a.Callee)
		}
	}
	answered := make([]bool, count)
	copy(answered, prefix)
	m, l := marks, lines
	if m == nil {
		m, l = []int{}, []int{}
	}
	cs := calls
	if cs == nil {
		cs = []Call{}
	}
	as := acts
	if as == nil {
		as = []Act{}
	}
	sk := sinks
	if sk == nil {
		sk = []int{}
	}
	return Run{Marks: m, Lines: l, Calls: cs, End: end, Answered: answered, Sinks: sk, StringSinks: stringSinks, Acts: as, Chose: append([]int{}, chose...)}, nil
}

// ParseSeq parses "--seq" values such as "1,0,1". The empty string is the empty sequence.
func ParseSeq(s string) ([]bool, error) {
	out := []bool{}
	if s == "" {
		return out, nil
	}
	for _, p := range strings.Split(s, ",") {
		switch strings.TrimSpace(p) {
		case "1":
			out = append(out, true)
		case "0":
			out = append(out, false)
		default:
			return nil, fmt.Errorf("rt: bad decision %q in sequence %q", p, s)
		}
	}
	return out, nil
}

// Explore walks the decision tree depth first (§2.1) and returns every run.
// The all-false run comes first and is run again last; the results must be equal.
func Explore(f func()) ([]Run, error) {
	var runs []Run
	var walk func(prefix []bool) error
	walk = func(prefix []bool) error {
		r, err := RunSeq(prefix, f)
		if err != nil {
			return err
		}
		runs = append(runs, r)
		for i := len(prefix); i < len(r.Answered); i++ {
			child := append(append([]bool{}, r.Answered[:i]...), true)
			if err := walk(child); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk([]bool{}); err != nil {
		return nil, err
	}
	again, err := RunSeq([]bool{}, f)
	if err != nil {
		return nil, err
	}
	if !reflect.DeepEqual(runs[0], again) {
		return nil, errors.New("rt: isolation check failed: the all-false run differs between first and last (state leaks between runs, in marks or calls; mark the fixture fresh_process)")
	}
	return runs, nil
}

// Repeats is how many times ExploreND runs each decision sequence: small, so that CI time
// stays low, yet enough runs for the scheduler to interleave differently.
const Repeats = 8

// ExploreND is Explore for a fixture with goroutines that nothing orders (a nondeterministic
// row): each decision sequence is run Repeats times. Only the spawner may call D(), so every
// repetition answers the same decisions. The first and last all-false runs are compared
// without the order of marks, calls and activations, which the scheduler decides.
func ExploreND(f func()) ([]Run, error) {
	var runs []Run
	once := func(prefix []bool) ([]Run, error) {
		var rs []Run
		for i := 0; i < Repeats; i++ {
			r, err := RunSeq(prefix, f)
			if err != nil {
				return nil, err
			}
			if i > 0 && !reflect.DeepEqual(r.Answered, rs[0].Answered) {
				return nil, errors.New("rt: repetitions of one decision sequence answered different decisions (D() only in the spawner)")
			}
			rs = append(rs, r)
		}
		return rs, nil
	}
	var walk func(prefix []bool) error
	walk = func(prefix []bool) error {
		rs, err := once(prefix)
		if err != nil {
			return err
		}
		runs = append(runs, rs...)
		for i := len(prefix); i < len(rs[0].Answered); i++ {
			if err := walk(append(append([]bool{}, rs[0].Answered[:i]...), true)); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk([]bool{}); err != nil {
		return nil, err
	}
	again, err := RunSeq([]bool{}, f)
	if err != nil {
		return nil, err
	}
	if shape(runs[0]) != shape(again) {
		return nil, errors.New("rt: isolation check failed: the all-false run differs between first and last (state leaks between runs; mark the fixture fresh_process)")
	}
	return runs, nil
}

// shape is a run without what the scheduler orders: marks, lines, calls and activations as
// sorted lists, no entry positions, no Chose.
func shape(r Run) string {
	var cs, as []string
	for _, c := range r.Calls {
		cs = append(cs, fmt.Sprint(c))
	}
	for _, a := range r.Acts {
		as = append(as, fmt.Sprint(a.Callee, a.End, a.Nested))
	}
	m, l := append([]int(nil), r.Marks...), append([]int(nil), r.Lines...)
	sort.Ints(m)
	sort.Ints(l)
	sort.Strings(cs)
	sort.Strings(as)
	return fmt.Sprint(m, l, cs, as, r.End, r.Answered)
}

// CFGRun is one merged execution in the cfg truth (key: marks + end).
type CFGRun struct {
	D     [][]bool // sorted decision sequences
	End   string
	Marks []int
}

// Merge merges runs with the same marks and end; runs are sorted by (marks, end).
func Merge(runs []Run) []CFGRun {
	idx := map[string]int{}
	var out []CFGRun
	for _, r := range runs {
		k := fmt.Sprint(r.Marks, r.End)
		i, ok := idx[k]
		if !ok {
			i = len(out)
			idx[k] = i
			out = append(out, CFGRun{End: r.End, Marks: r.Marks})
		}
		out[i].D = append(out[i].D, r.Answered)
	}
	for i, c := range out {
		sort.Slice(c.D, func(a, b int) bool { return lessSeq(c.D[a], c.D[b]) })
		// a decision sequence run more than once (ExploreND) is listed once
		d := c.D[:0]
		for _, s := range c.D {
			if len(d) == 0 || !reflect.DeepEqual(d[len(d)-1], s) {
				d = append(d, s)
			}
		}
		out[i].D = d
	}
	sort.Slice(out, func(a, b int) bool {
		if c := cmpInts(out[a].Marks, out[b].Marks); c != 0 {
			return c < 0
		}
		return out[a].End < out[b].End
	})
	return out
}

func cmpInts(a, b []int) int {
	for i := 0; i < len(a) && i < len(b); i++ {
		if a[i] != b[i] {
			return a[i] - b[i]
		}
	}
	return len(a) - len(b)
}

// lessSeq orders false before true, shorter before longer on a common prefix.
func lessSeq(a, b []bool) bool {
	for i := 0; i < len(a) && i < len(b); i++ {
		if a[i] != b[i] {
			return !a[i]
		}
	}
	return len(a) < len(b)
}

// FormatSeq renders a sequence as "1,0,1" (the --seq form).
func FormatSeq(s []bool) string {
	p := make([]string, len(s))
	for i, b := range s {
		x := 0
		if b {
			x = 1
		}
		p[i] = strconv.Itoa(x)
	}
	return strings.Join(p, ",")
}
