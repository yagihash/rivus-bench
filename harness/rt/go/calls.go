package rt

import (
	"errors"
	"fmt"
	"path"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Call is one observed (site, callee) edge of a run (docs/DESIGN.md §2.3).
//
// File and Line are the call site in the fixture; Go gives no column (the
// harness restores it from the AST later). A call with no fixture frame on the
// stack has File "" and Line 0 (see P).
type Call struct {
	File     string
	Line     int
	Col      int    // only the Dart driver reports a column; 0 here
	Callee   string // "<file>:<line>:<col> Name", as given to P
	Via      string // "std" when the immediate caller is not the fixture, else ""
	ViaEntry string // the std function the fixture called, normalized; "" without Via
	Ctor     string // Dart: the constructor ("Sub", "Sub.named") that calls an implicit super(); it has no position in the stack
	Stmt     int    // for a deferred call: the line of the defer statement that registered it, else 0
}

// Site is "file:line", or "" when the call had no fixture frame.
func (c Call) Site() string {
	if c.File == "" {
		return ""
	}
	return c.File + ":" + strconv.Itoa(c.Line)
}

var (
	fixtureFile = "fixture.go"
	calls       []Call
	callSet     map[Call]bool
)

// SetFixtureFile sets the base name of the fixture file (default "fixture.go").
func SetFixtureFile(name string) { fixtureFile = name }

// P is the call probe: the generated fixture calls it as the first statement
// of every function it defines, with the callee id "<file>:<line>:<col> Name".
//
// The fixture writes "defer rt.P(id)()": P runs at once, and the function it returns
// runs when the callee exits, so the activation gets its own end (§2.4): panic if the
// callee is unwinding because of a panic, else return. A panic is recovered there and
// raised again with the same value; the probe's defer is the first one of the callee,
// so it runs after the callee's own deferred calls, which may recover the panic.
//
// P walks the stack, skipping P and the callee's frame.
//   - The immediate caller is in the fixture file: the site is that frame's line.
//   - Otherwise it walks up to the first fixture frame, which is the site, and
//     records Via "std" and ViaEntry, the frame just below the fixture frame
//     (the function the fixture called). Frames of package runtime between the
//     callee and the fixture frame (runtime.deferreturn, runtime.gopanic, ...)
//     are the runtime driving the call, not a std function the fixture called:
//     if there is nothing else in between, the call is direct (no Via) and the
//     site is the line the runtime reports. If the frame right above the callee
//     is such a runtime frame, the runtime made the call, so there is no Via
//     even when std frames lie above it (a deferred call run because a std
//     function panicked: the site is the fixture line that called that function).
//   - No fixture frame at all: if the generator's marker G announced a `go` statement, a
//     goroutine started and the site is that statement; else the driver called the
//     fixture's entry function and the call is recorded with File "" and Line 0.
func P(callee string) func() {
	mu.Lock()
	i, _ := enter(callee)
	open[callee]++
	acts[i].Nested = open[callee] > 1
	mu.Unlock()
	return func() {
		end := EndReturn
		v := recover()
		if v != nil {
			end = EndPanic
		}
		mu.Lock()
		defer mu.Unlock()
		acts[i].End = end
		open[callee]--
		if acts[i].goroutine {
			live.Add(-1)
		}
		closeBodies(i, v != nil)
		if v != nil {
			panic(v)
		}
	}
}

// PB is the probe of a range-over-func loop body, written as its first statement. The
// body has no function of its own to defer in (a defer there belongs to the enclosing
// function), so PB records only the entry and the end comes from these events (§2.4): the
// next entry of the same body, the next mark made with the body off the stack (a mark of
// the iterator or of the enclosing function), the exit of a function that started the
// body, where a panic ends it as panic if the body is on the stack (the panic comes from
// the body) and fails the run if it is not (the body returned and the iterator panicked
// with no mark in between: the events cannot tell).
func PB(callee string) {
	mu.Lock()
	defer mu.Unlock()
	i, fn := enter(callee)
	for _, b := range bodies {
		if acts[b.act].Callee == callee {
			acts[b.act].End = EndReturn // the body returned before it was entered again
		}
	}
	keep := bodies[:0]
	for _, b := range bodies {
		if acts[b.act].End == "" {
			keep = append(keep, b)
		}
	}
	bodies = append(keep, body{i, fn})
	if onStack(fn) > 1 {
		fail(fmt.Errorf("rt: the range body %s is entered while another activation of it is running (recursion through a loop body is not supported)", callee))
	}
}

// body is an open range-over-func body activation: its act and the name of its function.
type body struct {
	act int
	fn  string
}

var bodies []body

// onStack counts the frames of the function fn on the stack.
func onStack(fn string) int {
	var pcs [512]uintptr
	n := runtime.Callers(2, pcs[:])
	frames := runtime.CallersFrames(pcs[:n])
	c := 0
	for {
		f, more := frames.Next()
		if f.Function == fn {
			c++
		}
		if !more {
			return c
		}
	}
}

// bodiesOff closes (as return) the open bodies that are not on the stack: a mark made now
// is not the body's, so the body has returned.
func bodiesOff() {
	keep := bodies[:0]
	for _, b := range bodies {
		if onStack(b.fn) == 0 {
			acts[b.act].End = EndReturn
		} else {
			keep = append(keep, b)
		}
	}
	bodies = keep
}

// closeBodies ends the bodies opened since activation i started, when i exits: they cannot
// be running any more. When i exits by panic, a body on the stack was the origin of the
// panic (or a callee of it); one off the stack is the case the events cannot tell apart.
func closeBodies(i int, panicking bool) {
	keep := bodies[:0]
	for _, b := range bodies {
		switch {
		case b.act < i:
			keep = append(keep, b)
		case !panicking:
			acts[b.act].End = EndReturn
		case onStack(b.fn) > 0:
			acts[b.act].End = EndPanic
		default:
			fail(fmt.Errorf("rt: %s: the range body returned and then a panic left the iterator with no mark in between; the end of the body cannot be told (put a rt.T after each yield call)", acts[b.act].Callee))
			acts[b.act].End = EndReturn
		}
	}
	bodies = keep
}

// enter records the call and opens the activation, for P and PB; it returns the act and
// the name of the callee's function.
func enter(callee string) (int, string) {
	var pcs [256]uintptr
	n := runtime.Callers(3, pcs[:]) // skip runtime.Callers, enter and P/PB: the first frame is the callee
	if n == len(pcs) {
		fail(errDeepStack)
	}
	frames := runtime.CallersFrames(pcs[:n])
	cf, _ := frames.Next() // the callee's own frame
	c := Call{Callee: callee}
	started := false
	if pending.line != 0 {
		if n == pending.depth+1 { // called by the frame whose deferred calls are running
			c.Stmt = pending.line
			pending = deferStmt{}
		} else if n <= pending.depth { // that frame is gone: the marker was never consumed
			fail(errUnusedDefer(pending.line))
			pending = deferStmt{}
		}
	}
	prev := ""       // the function of the frame just below the current one
	first := true    // the frame right above the callee
	driven := false  // the runtime made the call (defer/panic handling): never via
	between := false // a non-runtime, non-fixture frame lies between callee and fixture
	for {
		f, more := frames.Next()
		if path.Base(f.File) == fixtureFile {
			c.File, c.Line = fixtureFile, f.Line
			if between && !driven {
				c.Via, c.ViaEntry = "std", normalize(prev)
			}
			break
		}
		if first {
			driven = strings.HasPrefix(f.Function, "runtime.")
			first = false
		}
		if !strings.HasPrefix(f.Function, "runtime.") {
			between = true
		}
		prev = f.Function
		if !more {
			break
		}
	}
	if c.File == "" && pendingGo != 0 { // a goroutine's first frame: the go statement is the site
		c.File, c.Line, pendingGo, started = fixtureFile, pendingGo, 0, true
		live.Add(1)
	}
	if callSet == nil {
		callSet = map[Call]bool{}
	}
	if !callSet[c] {
		callSet[c] = true
		calls = append(calls, c)
	}
	i := len(acts)
	acts = append(acts, Act{Callee: callee, Entry: len(marks), goroutine: started})
	return i, cf.Function
}

var (
	acts []Act
	open map[string]int // callee -> activations not ended yet
)

// deferStmt is the defer statement whose deferred call is about to run.
type deferStmt struct{ line, depth int }

var pending deferStmt

// mu guards the activation log (acts, open, calls): the exit hook of a goroutine runs
// after the goroutine released its spawner, while the spawner goes on and probes.
var mu sync.Mutex

// pendingGo is the line of the go statement whose goroutine has not started yet; live counts
// the goroutines started and not yet exited, which a run waits for (see WaitGoroutines).
var (
	pendingGo int
	live      atomic.Int32
)

// G marks a go statement. The generator writes "rt.G(<line>); " in front of each `go`
// statement. The goroutine's first probe finds no fixture frame on its stack (a goroutine
// has no caller), so it takes the line as its site. A template keeps the order forced: the
// spawner blocks on the goroutine right after the statement, so the one marker is pending
// until that goroutine's probe has run.
func G(line int) {
	if pendingGo != 0 {
		fail(fmt.Errorf("rt: the go statement at line %d started no goroutine of a fixture function before the next one", pendingGo))
	}
	pendingGo = line
}

// WaitGoroutines waits until every started goroutine has run its exit hook: a goroutine
// releases the spawner from inside its body, and its own exit (which closes its activation)
// comes after that.
func WaitGoroutines() error {
	for i := 0; live.Load() > 0; i++ {
		if i > 10000 {
			return errors.New("rt: a goroutine did not exit (or the fixture is not wrapped to record the exit)")
		}
		time.Sleep(time.Millisecond)
	}
	return nil
}

// runErr is the first error the probes found in this run; RunSeq returns it.
var runErr error

func fail(err error) {
	if runErr == nil {
		runErr = err
	}
}

func errUnusedDefer(line int) error {
	return fmt.Errorf("rt: the defer statement at line %d was not followed by a call of a fixture function (a deferred callee must be a fixture function)", line)
}

var errDeepStack = errors.New("rt: call stack deeper than the 256-entry probe buffer")

// S marks a defer statement. The generator writes "defer rt.S(<line>)" right after
// each "defer f(...)" of a fixture, so it runs just before f when the function
// exits (deferred calls run last in, first out, also while a panic unwinds). The
// next probe called by the same frame is then that deferred call and takes the
// line as Stmt; an explicit call of the same function on the same line does not.
// The marker itself is a deferred call, so it must not change how f is called.
func S(line int) {
	var pcs [256]uintptr
	n := runtime.Callers(2, pcs[:])
	if n == len(pcs) {
		fail(errDeepStack)
	}
	if pending.line != 0 {
		fail(errUnusedDefer(pending.line)) // overwritten before its callee ran
	}
	pending = deferStmt{line, n}
}

var suffixRe = regexp.MustCompile(`(\.func\d+(\.\d+)*|\.gowrap\d+|\.deferwrap\d+|-fm)+$`)

// normalize drops type arguments and the closure/wrapper suffixes (§2.3):
// "slices.SortFunc[go.shape.[]int,...]" -> "slices.SortFunc", "a.F.func1" -> "a.F".
func normalize(name string) string {
	var b strings.Builder
	depth := 0
	for _, r := range name {
		switch {
		case r == '[':
			depth++
		case r == ']':
			depth--
		case depth == 0:
			b.WriteRune(r)
		}
	}
	return suffixRe.ReplaceAllString(b.String(), "")
}
