package rt

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestStraightLine(t *testing.T) {
	runs, err := Explore(func() { T(1); T(2) })
	if err != nil || len(runs) != 1 {
		t.Fatalf("runs=%v err=%v", runs, err)
	}
	if !reflect.DeepEqual(runs[0].Marks, []int{1, 2}) || runs[0].End != EndReturn {
		t.Fatalf("%+v", runs[0])
	}
}

func TestIf(t *testing.T) {
	runs, err := Explore(func() {
		T(1)
		if D() {
			T(2)
		} else {
			T(3)
		}
		T(4)
	})
	if err != nil || len(runs) != 2 {
		t.Fatalf("runs=%v err=%v", runs, err)
	}
	m := Merge(runs)
	want := []CFGRun{
		{D: [][]bool{{true}}, End: "return", Marks: []int{1, 2, 4}},
		{D: [][]bool{{false}}, End: "return", Marks: []int{1, 3, 4}},
	}
	if !reflect.DeepEqual(m, want) {
		t.Fatalf("%+v", m)
	}
}

func TestBoundedLoop(t *testing.T) {
	runs, err := Explore(func() {
		for n := 0; n < 2 && D(); n++ {
			T(1)
		}
		T(9)
	})
	if err != nil || len(runs) != 3 {
		t.Fatalf("runs=%v err=%v", runs, err)
	}
	want := []CFGRun{
		{D: [][]bool{{true, true}}, End: "return", Marks: []int{1, 1, 9}},
		{D: [][]bool{{true, false}}, End: "return", Marks: []int{1, 9}},
		{D: [][]bool{{false}}, End: "return", Marks: []int{9}},
	}
	if m := Merge(runs); !reflect.DeepEqual(m, want) {
		t.Fatalf("%+v", m)
	}
}

func TestRunSeqLongPrefix(t *testing.T) {
	r, err := RunSeq([]bool{true, false, true, true}, func() { D(); T(1) })
	if err != nil || !reflect.DeepEqual(r.Answered, []bool{true}) {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestPanic(t *testing.T) {
	runs, err := Explore(func() {
		T(1)
		if D() {
			panic("x")
		}
		T(2)
	})
	if err != nil {
		t.Fatal(err)
	}
	m := Merge(runs)
	if len(m) != 2 || m[0].End != EndPanic || m[1].End != EndReturn {
		t.Fatalf("%+v", m)
	}
}

func TestMergeSameMarks(t *testing.T) {
	runs, _ := Explore(func() { D(); T(1) })
	m := Merge(runs)
	if len(m) != 1 || len(m[0].D) != 2 || m[0].D[0][0] {
		t.Fatalf("%+v", m)
	}
}

func TestIsolationLeak(t *testing.T) {
	leak := 0
	_, err := Explore(func() { leak++; T(leak) })
	if err == nil || !strings.Contains(err.Error(), "isolation") {
		t.Fatalf("err=%v", err)
	}
}

func TestTooManyDecisions(t *testing.T) {
	_, err := Explore(func() {
		for i := 0; i < MaxD+1; i++ {
			D()
		}
	})
	if err == nil || !strings.Contains(err.Error(), "D() calls") {
		t.Fatalf("err=%v", err)
	}
}

func TestSeq(t *testing.T) {
	s, err := ParseSeq("1,0,1")
	if err != nil || !reflect.DeepEqual(s, []bool{true, false, true}) || FormatSeq(s) != "1,0,1" {
		t.Fatalf("%v %v", s, err)
	}
	if _, err := ParseSeq("1,x"); err == nil {
		t.Fatal("want error")
	}
	r, err := RunSeq(s, func() {
		T(1)
		if D() && !D() && D() {
			T(2)
		}
	})
	if err != nil || !reflect.DeepEqual(r.Marks, []int{1, 2}) {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestUnboundedLoop(t *testing.T) {
	done := make(chan error, 1)
	go func() {
		_, err := RunSeq(nil, func() {
			for !D() {
			}
		})
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "D() calls") {
			t.Fatalf("err=%v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("hang")
	}
}

func TestRunFlows(t *testing.T) {
	v := map[string]func(){
		"through": func() { Sink(Source()) },
		"branch": func() {
			if D() {
				Sink(Source())
			}
			Sink(7)
		},
	}
	got, err := RunFlows(v, []int{-1, 6})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][][][]int{
		"through": {{{-1}}, {{6}}},
		"branch":  {{{7}, {-1, 7}}, {{7}, {6, 7}}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if Source() != -1 {
		t.Error("the source value stays set after the check")
	}
	if s, err := ParseSources("-1, 6"); err != nil || !reflect.DeepEqual(s, []int{-1, 6}) {
		t.Errorf("ParseSources: %v, %v", s, err)
	}
	if _, err := ParseSources("1,x"); err == nil {
		t.Error("a bad source value must fail")
	}
}

// The package initialization of a fixture runs before the first run: what it did stays at the
// start of every run, and its calls are marked Init.
func TestPreludeOfPackageInitialization(t *testing.T) {
	started = false
	defer func() {
		started = true
		prelude.marks, prelude.lines, prelude.calls, prelude.acts = nil, nil, nil, nil // later tests run with no initialization
	}()
	marks, lines, calls, callSet, acts, open = nil, nil, nil, nil, nil, map[string]int{}
	func() {
		defer P("fixture.go:3:6 init")()
		T(1)
	}()
	runs, err := Explore(func() { T(2); D() })
	if err != nil || len(runs) != 2 {
		t.Fatalf("runs=%v err=%v", runs, err)
	}
	for _, r := range runs {
		if !reflect.DeepEqual(r.Marks, []int{1, 2}) || len(r.Calls) != 1 || !r.Calls[0].Init || r.Calls[0].File != "" || len(r.Acts) != 1 || r.Acts[0].End != EndReturn {
			t.Fatalf("%+v", r)
		}
	}
	if !started {
		t.Fatal("the first run did not start the runtime")
	}
}

func TestDInPackageInitializationPanics(t *testing.T) {
	started = false
	defer func() { started = true }()
	defer func() {
		if recover() == nil {
			t.Fatal("D() before the first run did not panic")
		}
	}()
	D()
}

// An error the probes found during the package initialization is not lost by the first run:
// every run returns it.
func TestPreludeErrorIsKept(t *testing.T) {
	started = false
	defer func() {
		started = true
		prelude.marks, prelude.lines, prelude.calls, prelude.acts, prelude.err = nil, nil, nil, nil, nil
		pending, runErr = deferStmt{}, nil
	}()
	marks, lines, calls, callSet, acts, open = nil, nil, nil, nil, nil, map[string]int{}
	pending = deferStmt{line: 7, depth: 3} // a defer marker no callee consumed
	for i := 0; i < 2; i++ {
		_, err := RunSeq(nil, func() { T(1) })
		if err == nil || !strings.Contains(err.Error(), "line 7") {
			t.Fatalf("run %d: err=%v", i, err)
		}
	}
}

// A goroutine that never exits fails the wait with a message, it does not hang.
func TestWaitGoroutinesTimeout(t *testing.T) {
	old := goroutineTimeout
	goroutineTimeout = 50 * time.Millisecond
	defer func() { goroutineTimeout = old }()
	mu.Lock()
	live = 1
	mu.Unlock()
	err := WaitGoroutines()
	mu.Lock()
	live = 0
	mu.Unlock()
	if err == nil || !strings.Contains(err.Error(), "did not exit within") {
		t.Fatalf("err=%v", err)
	}
}

func TestExploreND(t *testing.T) {
	runs, err := ExploreND(func() {
		T(1)
		if D() {
			T(2)
		}
		Chose(1)
	})
	if err != nil || len(runs) != 2*Repeats {
		t.Fatalf("runs=%d err=%v", len(runs), err)
	}
	if m := Merge(runs); len(m) != 2 || len(m[0].D) != 1 {
		t.Fatalf("repeated runs are one entry each: %+v", m)
	}
	if !reflect.DeepEqual(runs[0].Chose, []int{1}) {
		t.Fatalf("chose=%v", runs[0].Chose)
	}
}

// The marks of two goroutines may come in any order: the isolation check must not mind.
func TestExploreNDOrderIsFree(t *testing.T) {
	flip := false
	_, err := ExploreND(func() {
		flip = !flip
		if flip {
			T(1)
			T(2)
		} else {
			T(2)
			T(1)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Explore(func() {
		flip = !flip
		if flip {
			T(1)
		} else {
			T(2)
		}
	}); err == nil {
		t.Fatal("Explore must still fail on a leak")
	}
}

func TestStringSourceSink(t *testing.T) {
	if SourceString() != "src-1" {
		t.Errorf("outside the check: %q", SourceString())
	}
	v := map[string]func(){"s": func() { SinkString(SourceString()); Sink(len(SourceString())) }}
	got, err := RunFlows(v, []int{-1, 6, 37})
	if err != nil {
		t.Fatal(err)
	}
	if want := [][][]int{{{5}}, {{4}}, {{5}}}; !reflect.DeepEqual(got["s"], want) {
		t.Errorf("int traces %v, want %v", got["s"], want)
	}
	if want := map[string][][][]string{"s": {{{"src-1"}}, {{"src6"}}, {{"src37"}}}}; !reflect.DeepEqual(StringFlows(), want) {
		t.Errorf("string traces %v, want %v", StringFlows(), want)
	}
	if _, err := RunFlows(map[string]func(){"i": func() { Sink(1) }}, []int{1}); err != nil || len(StringFlows()) != 0 {
		t.Errorf("a variant with no string sink has no string traces: %v, %v", StringFlows(), err)
	}
	r, err := RunSeq(nil, func() { SinkString("a"); SinkString("b") })
	if err != nil || !reflect.DeepEqual(r.StringSinks, []string{"a", "b"}) || len(r.Sinks) != 0 {
		t.Errorf("run: %+v, %v", r, err)
	}
	if r, _ = RunSeq(nil, func() {}); r.StringSinks != nil {
		t.Errorf("string sinks leak into the next run: %v", r.StringSinks)
	}
}
