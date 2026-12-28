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
	"time"
)

// Call is one observed (site, callee) edge of a run.
//
// File and Line are the call site in the fixture; Go gives no column (the
// harness restores it from the AST later). A call with no fixture frame on the
// stack has File "" and Line 0 (see P).
type Call struct {
	File     string
	Line     int
	Col      int    // only the Dart driver reports a column; 0 here
	Callee   string // "<file>:<line>:<col> Name", as given to P
	Via      string // "std" when the immediate caller is not the fixture ("dep" when it is a function of a dependency), else ""
	Ctor     string // Dart: the constructor ("Sub", "Sub.named") that calls an implicit super(); it has no position in the stack
	Init     bool   // made by the package initialization, before the first run: a `func init()` (File "") or a call in a package-level var initializer
	ViaEntry string // Rust: the std function a thread wrapper stands for (std::thread::spawn); the take checks it against the source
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

// extraFiles are the other files of a combos fixture (`carrier.go`, `carrier/carrier.go`), by path below the
// fixture's directory. A frame in one of them is a fixture frame like one in fixture.go, and its site is that file.
var extraFiles []string

// SetExtraFiles registers the other files of the fixture; the driver of a combos fixture calls it (as a package variable initializer).
func SetExtraFiles(names ...string) bool { extraFiles = names; return true }

// fixtureName is the name of the fixture file the frame's file is ("fixture.go" or one of the extra files, the longest match), or "".
func fixtureName(file string) string {
	if path.Base(file) == fixtureFile {
		return fixtureFile
	}
	best := ""
	for _, n := range extraFiles {
		if len(n) > len(best) && strings.HasSuffix(file, "/"+n) {
			best = n
		}
	}
	return best
}

// P is the call probe: the generated fixture calls it as the first statement
// of every function it defines, with the callee id "<file>:<line>:<col> Name".
//
// The fixture writes "defer rt.P(id)()": P runs at once, and the function it returns runs
// when the callee exits, so the activation gets its own end (§2.4): panic if the callee is
// unwinding because of a panic, goexit if runtime.Goexit runs the hook, else return. A
// panic is recovered there and raised again with the same value; the probe's defer is the
// first one of the callee, so it runs after the callee's own deferred calls, which may
// recover the panic.
//
// P walks the stack, skipping P and the callee's frame.
//   - The immediate caller is in the fixture file: the site is that frame's line.
//   - Otherwise it walks up to the first fixture frame, which is the site, and
//     records Via "std" (the std function the fixture called, via_entry, is taken
//     from the source by the harness, never from the frames). If the frame right above the callee is a
//     function of a dependency (a module of the module cache), it called the callee itself: Via is "dep".
//     Frames of package runtime between the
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
	i, fn := enter(callee)
	if actFn == nil {
		actFn = map[int]string{}
	}
	actFn[i] = fn
	// The previous goroutine of this function released its spawner from inside its body, and
	// its exit hook may not have run yet: it is not an activation this one is nested in.
	if acts[i].goroutine && open[callee] > 0 {
		timedOut := false
		timer := time.AfterFunc(goroutineTimeout, func() {
			mu.Lock()
			timedOut = true
			mu.Unlock()
			exited.Broadcast()
		})
		for open[callee] > 0 && !timedOut {
			exited.Wait()
		}
		timer.Stop()
		if timedOut && open[callee] > 0 {
			fail(fmt.Errorf("rt: the previous goroutine of %s did not run its exit hook within %v", callee, goroutineTimeout))
		}
	}
	open[callee]++
	acts[i].Nested = open[callee] > 1
	mu.Unlock()
	return func() {
		end := EndReturn
		v := recover()
		if v != nil {
			end = EndPanic
		} else if goexiting() {
			end = EndGoexit
		}
		mu.Lock()
		defer mu.Unlock()
		acts[i].End = end
		open[callee]--
		if acts[i].goroutine {
			live--
			exited.Broadcast()
		}
		closeBodies(i, end)
		if v != nil {
			panic(v)
		}
	}
}

// goexiting reports whether the exit hook that calls it was run by runtime.Goexit: the
// frame that called the hook is runtime.Goexit (recover() gives nil there, as on a normal
// return, so the stack is the only way to tell). A hook run by the function's own return,
// even inside a deferred call of a goroutine that is exiting, has another caller.
//
// This relies on a runtime detail: runtime.Goexit calls the deferred functions directly, so
// the hook's caller is runtime.Goexit itself. It is load-bearing, and TestGoexit
// (calls_test.go) is the guard: run it on every toolchain bump.
func goexiting() bool {
	var pcs [3]uintptr
	n := runtime.Callers(3, pcs[:]) // skip runtime.Callers, goexiting and the hook: the caller of the hook
	if n == 0 {
		return false
	}
	f, _ := runtime.CallersFrames(pcs[:n]).Next()
	return f.Function == "runtime.Goexit"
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
	bodies = append(keep, body{i, fn, bareIterator(fn)})
	if onStack(fn) > 1 {
		fail(fmt.Errorf("rt: the range body %s is entered while another activation of it is running (recursion through a loop body is not supported)", callee))
	}
}

// body is an open range-over-func body activation: its act and the name of its function.
type body struct {
	act  int
	fn   string
	bare bool // its iterator is not a probed function (bareIterator)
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

// closeBodies ends the bodies opened since activation i started, when i exits with end: they
// cannot be running any more. When i exits by panic or Goexit, a body on the stack was the
// origin of it (or a callee of it); one off the stack is the case the events cannot tell
// apart. A body whose iterator is not a probed function (a std iterator) that is still open
// when i returns normally is the same ambiguity: a panic of the body that i recovered
// itself leaves no event either (§2.4).
func closeBodies(i int, end string) {
	keep := bodies[:0]
	for _, b := range bodies {
		switch {
		case b.act < i:
			keep = append(keep, b)
		case end == EndReturn:
			if b.bare {
				fail(fmt.Errorf("rt: %s: its iterator is not a probed function and no mark came after the loop, so a return of the body cannot be told from a panic of it that the enclosing function recovered (put a rt.T after the loop)", acts[b.act].Callee))
			}
			acts[b.act].End = EndReturn
		case onStack(b.fn) > 0:
			acts[b.act].End = end
		default:
			fail(fmt.Errorf("rt: %s: the range body returned and then a panic or Goexit left the iterator with no mark in between; the end of the body cannot be told (put a rt.T after each yield call)", acts[b.act].Callee))
			acts[b.act].End = EndReturn
		}
	}
	bodies = keep
}

// bareIterator reports whether the range body that called it (through PB) is called by
// code outside the fixture only: no fixture frame lies between the body and the function
// that contains the loop, so no probed activation of the iterator exists. The body's
// function is named after that function ("F-range1"), which is how the two are told apart.
func bareIterator(fn string) bool {
	var pcs [256]uintptr
	n := runtime.Callers(3, pcs[:]) // skip runtime.Callers, bareIterator and PB: the first frame is the body
	frames := runtime.CallersFrames(pcs[:n])
	frames.Next()
	encl := rangeSuffixRe.ReplaceAllString(fn, "")
	for {
		f, more := frames.Next()
		if fixtureName(f.File) != "" {
			return f.Function == encl
		}
		if !more {
			return false
		}
	}
}

// inModCache reports whether the file is of a module of the module cache, whose directory is "<path>@<version>/" (with and without
// -trimpath). A toolchain that the go command downloaded is such a module too, and its std is not a dependency.
func inModCache(file string) bool {
	return modCacheRe.MatchString(file) && !strings.Contains(file, "golang.org/toolchain@")
}

var modCacheRe = regexp.MustCompile(`@v\d+\.\d+\.\d+[^/]*/`)

// LineStep splits a line that the runtime reports for a fixture: the copy that the take runs gives the calls of a
// shared line the lines k*LineStep + the committed line (wrap.CallLines).
const LineStep = 1 << 16

var rangeSuffixRe = regexp.MustCompile(`(-range\d+)+$`)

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
	inGo := false
	if pending.line != 0 {
		if n == pending.depth+1 { // called by the frame whose deferred calls are running
			c.Stmt = pending.line
			pending = deferStmt{}
		} else if n <= pending.depth { // that frame is gone: the marker was never consumed
			fail(errUnusedDefer(pending.line))
			pending = deferStmt{}
		}
	}
	atInit := false  // the frame right above the callee is the package initializer (a package-level var)
	first := true    // the frame right above the callee
	driven := false  // the runtime made the call (defer/panic handling): never via
	between := false // a non-runtime, non-fixture frame lies between callee and fixture
	byDep := false   // the frame right above the callee is a function of a dependency
	exiting := false // a panic or runtime.Goexit lies between: the fixture frame is being left
	for {
		f, more := frames.Next()
		atInit = atInit || (first && f.Function == "main.init")
		exiting = exiting || f.Function == "runtime.gopanic" || f.Function == "runtime.Goexit"
		if fn := fixtureName(f.File); fn != "" {
			c.File, c.Line = fn, f.Line
			if exiting { // the line says where the frame is left from, not which call made this one
				c.Line %= LineStep
			}
			if between && !driven {
				c.Via = "std"
				if byDep {
					c.Via = "dep"
				}
			}
			break
		}
		if first {
			driven = strings.HasPrefix(f.Function, "runtime.")
			byDep = inModCache(f.File)
			first = false
		}
		if !strings.HasPrefix(f.Function, "runtime.") {
			between = true
		}
		if !more {
			break
		}
	}
	c.Init = !started && (c.File == "" || atInit)
	if c.File == "" && pendingGo != 0 { // a goroutine's first frame: the go statement is the site
		c.File, c.Line, pendingGo, inGo = pendingGoFile, pendingGo, 0, true
		live++
	}
	if callSet == nil {
		callSet = map[Call]bool{}
	}
	if !callSet[c] {
		callSet[c] = true
		calls = append(calls, c)
	}
	i := len(acts)
	acts = append(acts, Act{Callee: callee, Entry: len(marks), goroutine: inGo})
	return i, cf.Function
}

var (
	acts  []Act
	actFn map[int]string     // act index -> the Go function name of its callee, to find it on a stack (B)
	open  = map[string]int{} // callee -> activations not ended yet
)

// deferStmt is the defer statement whose deferred call is about to run.
type deferStmt struct{ line, depth int }

var pending deferStmt

// mu guards the activation log (acts, open, calls): the exit hook of a goroutine runs
// after the goroutine released its spawner, while the spawner goes on and probes.
var mu sync.Mutex

// pendingGo is the line of the go statement whose goroutine has not started yet; live counts
// the goroutines started and not yet exited, which a run waits for (see WaitGoroutines).
// Both are guarded by mu; exited is signalled when live goes down.
var (
	pendingGo int
	// pendingGoFile is the fixture file of that go statement
	pendingGoFile = fixtureFile
	live          int
	exited        = sync.NewCond(&mu)
)

// goroutineTimeout is how long WaitGoroutines waits for the goroutines to exit.
var goroutineTimeout = 10 * time.Second

// G marks a go statement. take-truth writes "rt.G(<line>); " (harness/wrap, on its copy) in front of each `go`
// statement. The goroutine's first probe finds no fixture frame on its stack (a goroutine
// has no caller), so it takes the line as its site. A template keeps the order forced: the
// spawner blocks on the goroutine right after the statement, so the one marker is pending
// until that goroutine's probe has run.
func G(line int) {
	mu.Lock()
	defer mu.Unlock()
	if pendingGo != 0 {
		fail(errNoGoroutine(pendingGo))
	}
	pendingGo, pendingGoFile = line, fixtureFile
	if _, file, _, ok := runtime.Caller(1); ok && fixtureName(file) != "" {
		pendingGoFile = fixtureName(file)
	}
}

// B marks a `select {}`. take-truth writes "rt.B(); " (harness/wrap, on its copy) in front of
// each select statement with no cases, which blocks its goroutine for ever. The goroutine
// will never run its exit hooks, so B ends its open activations (the functions of the goroutine
// that are on its stack) as EndBlocked and counts the goroutine as done, so that the run does
// not wait for it (WaitGoroutines). A `select {}` has to be in a goroutine started by a go
// statement, since one in the fixture's own goroutine would block the run itself, and a function
// that blocks in it runs in one goroutine at a time.
func B() {
	var pcs [256]uintptr
	n := runtime.Callers(2, pcs[:])
	onStack := map[string]bool{}
	frames := runtime.CallersFrames(pcs[:n])
	for {
		f, more := frames.Next()
		onStack[f.Function] = true
		if !more {
			break
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if n == len(pcs) {
		fail(errDeepStack)
	}
	inGo := false
	for i := len(acts) - 1; i >= 0; i-- {
		a := &acts[i]
		if a.End != "" || !onStack[actFn[i]] {
			continue
		}
		a.End = EndBlocked
		open[a.Callee]--
		if a.goroutine {
			live--
			inGo = true
		}
	}
	if !inGo {
		fail(errBlockedRun)
	}
	exited.Broadcast()
}

var errBlockedRun = errors.New("rt: a select {} outside a goroutine started by a go statement blocks the run itself")

// WaitGoroutines waits until every started goroutine has run its exit hook: a goroutine
// releases the spawner from inside its body, and its own exit (which closes its activation)
// comes after that.
func WaitGoroutines() error {
	mu.Lock()
	defer mu.Unlock()
	timedOut := false
	timer := time.AfterFunc(goroutineTimeout, func() {
		mu.Lock()
		timedOut = true
		mu.Unlock()
		exited.Broadcast()
	})
	defer timer.Stop()
	for live > 0 {
		if timedOut {
			return fmt.Errorf("rt: %d goroutine(s) did not exit within %v (or the fixture is not wrapped to record the exit)", live, goroutineTimeout)
		}
		exited.Wait()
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

func errNoGoroutine(line int) error {
	return fmt.Errorf("rt: the go statement at line %d started no goroutine of a fixture function", line)
}

var errDeepStack = errors.New("rt: call stack deeper than the 256-entry probe buffer")

// S marks a defer statement. take-truth writes "defer rt.S(<line>)" (harness/wrap, on its copy) right after
// each "defer f(...)" of a fixture, so it runs just before f when the function
// exits (deferred calls run last in, first out, also while a panic unwinds). The
// next probe called by the same frame is then that deferred call and takes the
// line as Stmt; an explicit call of the same function on the same line does not.
// The marker itself is a deferred call, so it must not change how f is called.
func S(line int) {
	var pcs [256]uintptr
	n := runtime.Callers(2, pcs[:])
	mu.Lock()
	defer mu.Unlock()
	if n == len(pcs) {
		fail(errDeepStack)
	}
	if pending.line != 0 {
		fail(errUnusedDefer(pending.line)) // overwritten before its callee ran
	}
	pending = deferStmt{line, n}
}
