package rt

import (
	"errors"
	"fmt"
	"path"
	"regexp"
	"runtime"
	"strconv"
	"strings"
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
//   - No fixture frame at all (the driver calls the fixture's entry function,
//     or a goroutine starts): the call is recorded with File "" and Line 0.
func P(callee string) func() {
	var pcs [256]uintptr
	n := runtime.Callers(2, pcs[:]) // skip runtime.Callers and P: the first frame is the callee
	if n == len(pcs) {
		fail(errDeepStack)
	}
	frames := runtime.CallersFrames(pcs[:n])
	frames.Next() // the callee's own frame
	c := Call{Callee: callee}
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
	if callSet == nil {
		callSet = map[Call]bool{}
	}
	if !callSet[c] {
		callSet[c] = true
		calls = append(calls, c)
	}
	i := len(acts)
	acts = append(acts, Act{Callee: callee, Entry: len(marks), Nested: open[callee] > 0})
	open[callee]++
	return func() {
		end := EndReturn
		v := recover()
		if v != nil {
			end = EndPanic
		}
		acts[i].End = end
		open[callee]--
		if v != nil {
			panic(v)
		}
	}
}

var (
	acts []Act
	open map[string]int // callee -> activations not ended yet
)

// deferStmt is the defer statement whose deferred call is about to run.
type deferStmt struct{ line, depth int }

var pending deferStmt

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
