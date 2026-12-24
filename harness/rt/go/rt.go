// Package rt is the runtime of the generated Go fixtures and their driver. Stdlib only. The flow of the
// take as a whole (marks, d(), exploring, probes, activations, the cfg truth) is the doc of package
// harness/truth; this is what is Go's own.
//
// The call probe P reads the stack, so fixtures and tests that use it must be built with inlining off,
// including the standard library:
//
//	go test -gcflags=all=-l ./...
//
// Otherwise frames of inlined functions (the callee, or std functions such as fmt.Println) may be missing
// and the sites change. Fixtures are built with -gcflags=all=-l for that reason.
//
// # d(), marks and panics
//
// Package rt keeps `var seq []bool; var cur int`; marks are rt.T(n). Panics from the fixture are recovered
// by the driver and recorded as the end of the run (end: "panic"), so a sequence that panics is still a
// sequence.
//
// # Call sites and their columns
//
// Probes. The probe is a call statement rt.P("<id>") as the first statement of every function declaration,
// function literal and the body of every range-over-func loop (rt.PB, below). The generator finds the
// range-over-func loops by type-checking the fixture, with the standard library resolved from GOROOT so
// that `for v := range slices.Values(s)` counts too (any other import stays unresolved); a range
// expression whose type is unknown is a generator error, and gen.Unprobed plus a test over the committed
// fixtures fail on any function left without a probe.
//
// Go does not report columns: runtime.Caller(2) inside P gives the caller file and line. (For a call made
// from inside std, runtime.Callers and runtime.CallersFrames are used, not runtime.Caller(2); see the doc of
// package truth.) The generator puts at most one call (or implicit-call construct) per source line in the
// fixtures, so the line identifies the site, and the harness restores the real column from the go/ast
// position of that one construct (harness/truth/columns.go; the template row says which node it is). The
// truth therefore holds a real column, like the other languages.
//
// Implicit calls the runtime makes:
//
//   - A deferred call, and a method value called by the runtime, report the line of the function exit or
//     closing brace (Go sets that for deferred calls on return). The call of a range-over-func iterator
//     reports the loop line (kind range-func); the loop body, a synthesized function the iterator calls
//     through yield, is an ordinary callee at the yield(...) call.
//   - Deferred calls also record `stmt`, the position of the `defer` statement that registered them.
//     take-truth adds `; defer rt.S(<line>)` after every defer statement of the temporary copy
//     (harness/wrap; the committed fixture has none, so its defers are the template's); the marker runs
//     just before the deferred call (deferred calls are last in first out), and the next probe called by
//     the same frame takes that line. This is how a deferred call is told from an explicit call of the same
//     function at the same line (open-coded defers run in the function's own frame, so the stack alone
//     cannot): the classification comes from the observed run, not from the line's syntax. The harness
//     restores the column of `stmt` from the one defer statement on that line. A deferred callee must be a
//     function defined in the fixture (a function literal is probed too), except for two std callees
//     that call no fixture function and get no marker: iter.Pull's stop and the Close of a file of os
//     (harness/wrap).
//   - A `go` statement is an implicit call too (kind go): the first frame of a goroutine has no caller, so
//     take-truth writes `rt.G(<line>); ` in front of every go statement of the copy and the goroutine's
//     first probe takes that line as its `site` (no `stmt`: the cause is the site itself; the harness
//     restores the column of the `go` keyword, and the call written after it is not an explicit call). The
//     template keeps the order forced: the spawner blocks right after the statement, the goroutine's last
//     statement is the release, and the run waits for the exit hooks of the goroutines it started before it
//     reads the activations.
//
// # Package initialization
//
// The initialization of the fixture's package runs before the driver's main, so P records it before the
// first run. The runtime keeps what it recorded (marks, calls, activations) as the prelude and starts
// every run with it; D() in the initialization is an error, since it runs once and cannot be explored.
// These rows are fresh_process. Three implicit kinds come from it, all implicit: true and all marked `init`
// by the runtime (the immediate caller is main.init, the compiler's initializer of the package variables,
// or the runtime itself): var-init, a call in the initializer of a package-level var outside any function
// literal (the dependency order of the variables, not the source order, says when it runs): `site` is that
// call, `stmt` the value spec it initializes; init-func, a `func init()` the runtime runs, which has no
// call in the source: `site` is the declaration of the init function (its callee id gives the position), no
// `stmt`; and import-init, the `func init()` of a package the template adds to the fixture directory: the
// lines after a `//file: dep/dep.go` line of the template are that file ({{.Pkg}} is the import path of the
// directory), whose ids carry the path (`dep/dep.go:9:6 init`); `site` is the import in fixture.go, no
// `stmt`. Such a package makes no mark (a mark's line is taken to be a line of fixture.go), and take-truth
// wraps its files too.
//
// # Ends of activations
//
// The committed fixture has only the entry probe, a plain call statement rt.P("<id>") (a range-over-func
// body gets rt.PB("<id>")); `go test ./harness/gen` fails if an rt.S or rt.G is committed. take-truth makes
// the probe `defer rt.P("<id>")()` in a copy (harness/wrap, built with `go build -overlay`; the text goes
// on the probe's own line, so no position moves; the `rt.G(<line>); ` in front of a go statement moves the
// rest of its line, which the map restores). P runs at once and returns the exit hook, which the deferred
// call runs when the function exits: it calls recover(), records `panic` and raises the same panic again if
// there was one, else records `return`. The probe's defer is the function's first, so it runs after the
// function's own deferred calls, one of which may have recovered the panic (then the call returned).
//
// Range-over-func bodies. The body of a range-over-func loop is a function (an activation of `range-body`),
// but a defer written in it belongs to the enclosing function, so its probe is rt.PB, which records only
// the entry. An open body activation ends as `return` at the first of: the next entry of the same body; the
// next mark made while the body is not on the stack (a mark of the iterator or of the enclosing function:
// the body cannot run while those run); the exit of a function that started it, when that function is not
// unwinding by a panic. It ends as `panic` when a function that started it exits by panic while the body is
// on the stack (Go does not let an iterator swallow a body's panic). The one case these events cannot tell
// apart, the body returned and then the iterator panicked with no mark in between, fails the run: every
// iterator in the Go templates has a mark right after each yield call. The end is never inferred from the
// mark sequence. A body entered while another activation of the same body is on the stack fails the run as
// well. A body whose iterator is not a probed function (a standard-library iterator such as slices.Values:
// no fixture frame lies between the body and the function with the loop) has no exit hook of its own that
// sees a panic of the body, so a body that returned and one that panicked and was recovered by the
// enclosing function would both be open when that function returns; the run fails if such a body is still
// open then. A mark after the loop (any rt.T) closes it as `return`, so a template that ranges over a std
// iterator puts a mark after the loop.
//
// `select {}`. A select with no cases blocks its goroutine for ever, so a run could never end if the
// fixture waited for it. The template puts it in a goroutine (the goroutine makes its last mark and tells
// the spawner before the select, so the order is forced), and the run ends without it. The goroutine's
// activations that are open on its stack end as `blocked` (not `return`: the function never returned; not
// `goexit`: nothing unwinds it), and WaitGoroutines counts the goroutine as done instead of waiting for an
// exit hook that never comes. take-truth writes `rt.B(); ` in front of each case-less select of the copy
// (like rt.G; the committed fixture has none); B ends the activations whose function is on the goroutine's
// stack, so a function that blocks in it runs in one goroutine at a time. A `select {}` in the run's own
// goroutine is an error (it would block the run itself). The run's end stays `return`; `blocked` is only
// the end of an activation.
//
// runtime.Goexit. Goexit runs the deferred calls and stops the goroutine; recover() gives nil, so it looks
// like a return to the exit hook. It is recorded as its own end, `goexit` (not `return`: the function never
// reached its return; not `panic`: nothing unwinds with a value that a deferred call could recover), for
// every activation it unwinds and for the run. The hook tells it by its caller on the stack,
// runtime.Goexit. A deferred call that returns normally while Goexit unwinds still ends as `return`. The
// driver runs the fixture in a goroutine of its own, so the exit ends the run, not the process.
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
	// never returns, panics or exits, and the run goes on without it.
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
// with the row's ready set.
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
