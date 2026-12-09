package rt_test

import (
	"fmt"
	"io"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strings"
	"testing"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

// This file plays the fixture file. Run with -gcflags=all=-l (see package rt).
func init() { rt.SetFixtureFile("calls_test.go") }

// here returns the line of its caller.
func here() int { _, _, l, _ := runtime.Caller(1); return l }

func run(t *testing.T, f func()) rt.Run {
	t.Helper()
	r, err := rt.RunSeq(nil, f)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func callee(name string) string { return "calls_test.go:1:1 " + name }

func direct() { defer rt.P(callee("direct"))() }

func TestDirect(t *testing.T) {
	var ln int
	r := run(t, func() {
		ln = here() + 1
		direct()
		direct() // same site again is a new line; the same line twice is deduplicated below
		for i := 0; i < 2; i++ {
			direct()
		}
	})
	if len(r.Calls) != 3 {
		t.Fatalf("%+v", r.Calls)
	}
	want := rt.Call{File: "calls_test.go", Line: ln, Callee: callee("direct")}
	if r.Calls[0] != want || r.Calls[0].Site() != fmt.Sprintf("calls_test.go:%d", ln) {
		t.Fatalf("%+v", r.Calls[0])
	}
	// The loop body is one site, run twice: one record.
	if r.Calls[2].Line != ln+3 || r.Calls[2].Via != "" {
		t.Fatalf("%+v", r.Calls[2])
	}
}

func deferred() { defer rt.P(callee("deferred"))() }

var deferAt, braceAt int

func withDefer() {
	deferAt = here() + 1
	defer deferred()
	_ = 1
	braceAt = here() + 1
} // the runtime reports this line for a deferred call run on return

func TestDeferred(t *testing.T) {
	r := run(t, withDefer)
	if len(r.Calls) != 1 {
		t.Fatalf("%+v", r.Calls)
	}
	c := r.Calls[0]
	if c.Callee != callee("deferred") || c.Via != "" || c.File != "calls_test.go" {
		t.Fatalf("%+v", c)
	}
	// Recorded as the runtime reports it: the line of the closing brace.
	if c.Line != braceAt {
		t.Fatalf("line %d, closing brace %d, defer %d", c.Line, braceAt, deferAt)
	}
}

func direct2() int { defer rt.P(callee("direct"))(); return 1 }

var stmtAt int

// The deferred call and the explicit one run at the same line (the return): only the
// deferred one takes the line of its defer statement.
func deferAndReturnCall() int {
	fn := direct2
	stmtAt = here() + 1
	defer direct2()
	defer rt.S(stmtAt)
	return fn()
}

func TestDeferredSameLineAsExplicit(t *testing.T) {
	if raceOn {
		t.Skip("the race instrumentation moves the line the runtime reports for the return; the line is checked without -race")
	}
	r := run(t, func() { deferAndReturnCall() })
	if len(r.Calls) != 2 {
		t.Fatalf("want an explicit and a deferred edge: %+v", r.Calls)
	}
	var stmts []int
	for _, c := range r.Calls {
		stmts = append(stmts, c.Stmt)
	}
	sort.Ints(stmts)
	if stmts[0] != 0 || stmts[1] != stmtAt || r.Calls[0].Line != r.Calls[1].Line {
		t.Errorf("stmt line %d: %+v", stmtAt, r.Calls)
	}
}

type S struct{}

func (S) String() string { defer rt.P(callee("S.String"))(); return "s" }

func TestStringer(t *testing.T) {
	var ln int
	r := run(t, func() {
		ln = here() + 1
		fmt.Fprintln(io.Discard, S{})
	})
	want := []rt.Call{{File: "calls_test.go", Line: ln, Callee: callee("S.String"), Via: "std"}}
	if !reflect.DeepEqual(r.Calls, want) {
		t.Fatalf("%+v", r.Calls)
	}
}

func TestPrintln(t *testing.T) {
	var ln int
	r := run(t, func() {
		ln = here() + 1
		fmt.Println(S{})
	})
	if len(r.Calls) != 1 || r.Calls[0].Line != ln || r.Calls[0].Via != "std" {
		t.Fatalf("%+v", r.Calls)
	}
}

func TestSortSlice(t *testing.T) {
	var ln int
	r := run(t, func() {
		xs := []int{2, 1}
		ln = here() + 1
		sort.Slice(xs, func(i, j int) bool { defer rt.P(callee("less"))(); return xs[i] < xs[j] })
	})
	want := []rt.Call{{File: "calls_test.go", Line: ln, Callee: callee("less"), Via: "std"}}
	if !reflect.DeepEqual(r.Calls, want) {
		t.Fatalf("%+v", r.Calls)
	}
}

func TestSlicesSortFunc(t *testing.T) {
	r := run(t, func() {
		xs := []string{"b", "a"}
		slices.SortFunc(xs, func(a, b string) int { defer rt.P(callee("cmp"))(); return strings.Compare(a, b) })
	})
	if len(r.Calls) != 1 || r.Calls[0].Via != "std" {
		t.Fatalf("%+v", r.Calls)
	}
}

func TestNoFixtureFrame(t *testing.T) {
	r := run(t, func() {
		done := make(chan struct{})
		go func() { defer close(done); defer rt.P(callee("g"))() }()
		<-done
	})
	want := []rt.Call{{Callee: callee("g")}}
	if !reflect.DeepEqual(r.Calls, want) || r.Calls[0].Site() != "" {
		t.Fatalf("%+v", r.Calls)
	}
}

func TestCallsClearedBetweenRuns(t *testing.T) {
	run(t, direct)
	r := run(t, func() {})
	if len(r.Calls) != 0 || r.Calls == nil {
		t.Fatalf("%#v", r.Calls)
	}
}

func TestIsolationLeakCalls(t *testing.T) {
	n := 0
	_, err := rt.Explore(func() {
		n++
		if n == 1 {
			direct()
		}
	})
	if err == nil || !strings.Contains(err.Error(), "isolation") {
		t.Fatalf("err=%v", err)
	}
}

func TestExploreCalls(t *testing.T) {
	runs, err := rt.Explore(func() {
		if rt.D() {
			direct()
		}
	})
	if err != nil || len(runs) != 2 || len(runs[0].Calls) != 0 || len(runs[1].Calls) != 1 {
		t.Fatalf("%+v %v", runs, err)
	}
}

func recovers() { defer rt.P(callee("recovers"))(); recover() }

// A deferred call run because a std function panicked is made by the runtime:
// no via, the site is the line that called the std function.
func TestDeferAfterStdPanic(t *testing.T) {
	var ln int
	r := run(t, func() {
		defer recovers()
		ln = here() + 1
		regexp.MustCompile("(")
	})
	want := []rt.Call{{File: "calls_test.go", Line: ln, Callee: callee("recovers")}}
	if !reflect.DeepEqual(r.Calls, want) {
		t.Fatalf("%+v", r.Calls)
	}
}

func TestDeferStdFunction(t *testing.T) {
	line := 0
	_, err := rt.RunSeq(nil, func() {
		line = here() + 1
		defer fmt.Sprint()
		defer rt.S(line)
	})
	if err == nil || !strings.Contains(err.Error(), "deferred callee must be a fixture function") {
		t.Fatalf("err=%v", err)
	}
}

func TestDeferOverwritten(t *testing.T) {
	_, err := rt.RunSeq(nil, func() {
		defer rt.S(1)
		defer rt.S(2)
		defer direct()
	})
	if err == nil || !strings.Contains(err.Error(), "deferred callee") {
		t.Fatalf("err=%v", err)
	}
}

func recurse(n int) {
	if n > 0 {
		recurse(n - 1)
		return
	}
	defer rt.P(callee("recurse"))()
}

func TestDeepStack(t *testing.T) {
	_, err := rt.RunSeq(nil, func() { recurse(1000) })
	if err == nil || !strings.Contains(err.Error(), "256") {
		t.Fatalf("err=%v", err)
	}
}

// A callee called through reflect is a std call: a runtime.call* trampoline above
// the callee must not be taken for the runtime driving a defer or panic.
func TestReflectCall(t *testing.T) {
	var ln int
	r := run(t, func() {
		fn := reflect.ValueOf(direct)
		ln = here() + 1
		fn.Call(nil)
	})
	want := []rt.Call{{File: "calls_test.go", Line: ln, Callee: callee("direct"), Via: "std"}}
	if !reflect.DeepEqual(r.Calls, want) {
		t.Fatalf("%+v", r.Calls)
	}
}

func deferredArg(x int) { defer rt.P(callee("deferredArg"))() }

var argStmtAt, argBraceAt int

func withDeferArg() {
	x := 1
	argStmtAt = here() + 1
	defer deferredArg(x)
	defer rt.S(argStmtAt)
	argBraceAt = here() + 1
} // closing brace

// Go may wrap `defer f(x)` in a .deferwrapN closure; the call is still the
// runtime's, recorded at the closing brace with the line of the defer statement.
func TestDeferWithArgument(t *testing.T) {
	r := run(t, withDeferArg)
	want := []rt.Call{{File: "calls_test.go", Line: argBraceAt, Callee: callee("deferredArg"), Stmt: argStmtAt}}
	if !reflect.DeepEqual(r.Calls, want) {
		t.Fatalf("%+v want %+v", r.Calls, want)
	}
}

func boom() { defer rt.P(callee("boom"))(); panic("boom") }

func recurses(n int) {
	defer rt.P(callee("recurses"))()
	if n > 0 {
		recurses(n - 1)
	}
}

// Each activation has its own end, and the end of a callee does not decide its caller's:
// the caller recovers, so it returns. The panic reaches the run only when nobody recovers it.
func TestActivations(t *testing.T) {
	r := run(t, func() {
		defer rt.P(callee("entry"))()
		rt.T(1)
		func() {
			defer rt.P(callee("catcher"))()
			defer func() { recover() }()
			boom()
		}()
		recurses(1)
	})
	want := []rt.Act{
		{Callee: callee("entry"), Entry: 0, End: "return"},
		{Callee: callee("catcher"), Entry: 1, End: "return"},
		{Callee: callee("boom"), Entry: 1, End: "panic"},
		{Callee: callee("recurses"), Entry: 1, End: "return"},
		{Callee: callee("recurses"), Entry: 1, End: "return", Nested: true},
	}
	if !reflect.DeepEqual(r.Acts, want) || r.End != rt.EndReturn {
		t.Fatalf("%+v end %s", r.Acts, r.End)
	}
	r = run(t, func() { boom() }) // nobody recovers: the run ends by the panic that boom raised
	if len(r.Acts) != 1 || r.Acts[0].End != "panic" || r.End != rt.EndPanic {
		t.Fatalf("%+v end %s", r.Acts, r.End)
	}
}

// bodyLoop calls body once per element of the iterator, which marks after each yield.
func bodyLoop(n int, body func(i int) bool) {
	defer rt.P(callee("iter"))()
	for i := 0; i < n; i++ {
		if !body(i) {
			rt.T(9)
			return
		}
		rt.T(8)
	}
}

// A range body has no defer of its own: an activation ends as return at the next entry, at
// the next mark of the iterator, or when the function that started it exits; as panic when
// a panic leaves the iterator with the body on the stack.
func TestRangeBodyEnds(t *testing.T) {
	body := func(i int, f func()) bool {
		rt.PB(callee("body"))
		rt.T(10 + i)
		if f != nil {
			f()
		}
		return i < 1
	}
	r := run(t, func() {
		defer rt.P(callee("entry"))()
		bodyLoop(3, func(i int) bool { return body(i, nil) })
	})
	if len(r.Acts) != 4 { // entry, iterator, two bodies (the second one stops the loop)
		t.Errorf("acts %+v", r.Acts)
	}
	for _, a := range r.Acts {
		if a.End != "return" {
			t.Errorf("acts %+v", r.Acts)
		}
	}
	r = run(t, func() {
		defer rt.P(callee("entry"))()
		defer func() { recover() }()
		bodyLoop(3, func(i int) bool { return body(i, func() { panic("x") }) })
	})
	if a := r.Acts[len(r.Acts)-1]; a.Callee != callee("body") || a.End != "panic" || r.Acts[1].End != "panic" {
		t.Errorf("a panic in the body: %+v", r.Acts)
	}
	// the body returned, then the iterator panics with no mark in between: not decidable
	_, err := rt.RunSeq(nil, func() {
		defer rt.P(callee("entry"))()
		func() {
			defer rt.P(callee("iter"))()
			body(0, nil)
			panic("iterator")
		}()
	})
	if err == nil || !strings.Contains(err.Error(), "cannot be told") {
		t.Errorf("want the ambiguity error, got %v", err)
	}
}

func exits() { defer rt.P(callee("exits"))(); rt.T(2); runtime.Goexit() }

// runtime.Goexit runs the deferred calls and stops the goroutine: every call it unwinds
// ends as goexit, a call that returns inside a deferred call of the exiting goroutine
// still returns, and so does the run end as goexit (not return, not panic).
func TestGoexit(t *testing.T) {
	r := run(t, func() {
		defer rt.P(callee("entry"))()
		defer direct() // a deferred call that returns normally while Goexit unwinds
		rt.T(1)
		exits()
		rt.T(3) // not reached
	})
	want := []rt.Act{
		{Callee: callee("entry"), Entry: 0, End: "goexit"},
		{Callee: callee("exits"), Entry: 1, End: "goexit"},
		{Callee: callee("direct"), Entry: 2, End: "return"},
	}
	if !reflect.DeepEqual(r.Acts, want) || r.End != rt.EndGoexit || !reflect.DeepEqual(r.Marks, []int{1, 2}) {
		t.Fatalf("%+v end %s marks %v", r.Acts, r.End, r.Marks)
	}
}

// bareLoop ranges over a std iterator: nothing of the fixture lies between the body and
// the function with the loop.
func bareLoop(f func(), mark bool) {
	defer rt.P(callee("bare"))()
	defer func() { recover() }()
	for range slices.Values([]int{0}) {
		rt.PB(callee("body"))
		f()
	}
	if mark {
		rt.T(5)
	}
}

// The body of a std iterator ends at the mark after the loop. Without one, a body that
// returned and a body that panicked and was recovered by the enclosing function look the
// same, so the run fails.
func TestRangeBodyOfStdIterator(t *testing.T) {
	r := run(t, func() { bareLoop(func() {}, true) })
	if a := r.Acts[len(r.Acts)-1]; a.Callee != callee("body") || a.End != "return" {
		t.Errorf("%+v", r.Acts)
	}
	for _, f := range []func(){func() {}, func() { panic("x") }} {
		_, err := rt.RunSeq(nil, func() { bareLoop(f, false) })
		if err == nil || !strings.Contains(err.Error(), "not a probed function") {
			t.Errorf("want the error about the iterator, got %v", err)
		}
	}
}

func goroutineBody(done chan struct{}) {
	defer rt.P(callee("goroutineBody"))()
	close(done)
}

func TestGoroutineSite(t *testing.T) {
	var ln int
	r := run(t, func() {
		done := make(chan struct{})
		ln = here() + 1
		rt.G(ln)
		go goroutineBody(done)
		<-done
	})
	want := []rt.Call{{File: "calls_test.go", Line: ln, Callee: callee("goroutineBody")}}
	if !reflect.DeepEqual(r.Calls, want) || len(r.Acts) != 1 || r.Acts[0].End != "return" {
		t.Fatalf("%+v %+v", r.Calls, r.Acts)
	}
}

var received int

func chanReceiver(ch chan int, done chan struct{}) {
	defer rt.P(callee("chanReceiver"))()
	received = <-ch
	close(done)
}

// G18, the `chan` context: the goroutine's first frame is the function that receives from the channel, with no fixture frame under it,
// so its call is the one of the go statement, recorded at that statement's line, and the sender's send is no call.
func TestGoroutineReceivesFromChan(t *testing.T) {
	var ln int
	r := run(t, func() {
		ch, done := make(chan int), make(chan struct{})
		ln = here() + 1
		rt.G(ln)
		go chanReceiver(ch, done)
		ch <- 7
		<-done
	})
	if received != 7 {
		t.Fatalf("received %d", received)
	}
	want := []rt.Call{{File: "calls_test.go", Line: ln, Callee: callee("chanReceiver")}}
	if !reflect.DeepEqual(r.Calls, want) || len(r.Acts) != 1 || r.Acts[0].End != "return" {
		t.Fatalf("%+v %+v", r.Calls, r.Acts)
	}
}

func TestGoroutineMarkerUnused(t *testing.T) {
	if _, err := rt.RunSeq(nil, func() { rt.G(here()) }); err == nil {
		t.Error("want an error: the go statement started no goroutine")
	}
}

// A goroutine releases its spawner before its exit hook runs; the next goroutine of the same
// function is not nested in it.
func TestGoroutinesOneAfterAnotherAreNotNested(t *testing.T) {
	r := run(t, func() {
		done := make(chan struct{})
		for i := 0; i < 200; i++ {
			rt.G(here())
			go goroutineBody(done)
			<-done
			done = make(chan struct{})
		}
	})
	for _, a := range r.Acts {
		if a.Nested {
			t.Fatalf("nested: %+v", a)
		}
	}
}

func blockedBody(reached chan struct{}) {
	defer rt.P(callee("blockedBody"))()
	close(reached)
	rt.B()
	select {}
}

// A goroutine blocked in `select {}` ends as blocked and the run does not wait for it.
func TestBlockedGoroutine(t *testing.T) {
	r := run(t, func() {
		reached := make(chan struct{})
		rt.G(here())
		go blockedBody(reached)
		<-reached
	})
	if len(r.Acts) != 1 || r.Acts[0].End != rt.EndBlocked || r.End != rt.EndReturn {
		t.Fatalf("%+v end=%s", r.Acts, r.End)
	}
}

// A select {} in the run's own goroutine would block the run: it is an error, not a hang.
func TestBlockedOutsideGoroutine(t *testing.T) {
	_, err := rt.RunSeq(nil, func() {
		defer rt.P(callee("TestBlockedOutsideGoroutine.func1"))()
		rt.B()
	})
	if err == nil || !strings.Contains(err.Error(), "blocks the run itself") {
		t.Errorf("got %v", err)
	}
}
