package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

type T struct {
	n int
}

func (t T) Get() int {rt.P("fixture.go:9:12 T.Get")
	rt.T(5)
	return t.n
}

func (t *T) Inc() {rt.P("fixture.go:14:13 T.Inc")
	rt.T(6)
	t.n++
}

type Shape interface {
	Area() int
}

type Sq struct{}

func (Sq) Area() int {rt.P("fixture.go:25:11 Sq.Area")
	rt.T(7)
	return 4
}

type Circle struct{}

func (Circle) Area() int {rt.P("fixture.go:32:15 Circle.Area")
	rt.T(8)
	return 3
}

type MyInt int

func one(n int) int {rt.P("fixture.go:39:6 one")
	rt.T(10)
	return n
}

func two(n int) int {rt.P("fixture.go:44:6 two")
	rt.T(11)
	return n + 1
}

func sum(xs ...int) int {rt.P("fixture.go:49:6 sum")
	rt.T(12)
	n := 0
	for _, x := range xs {
		n += x
	}
	return n
}

func fixture() {rt.P("fixture.go:58:6 fixture")
	rt.T(1)
	x := 1
	// A function literal called where it is written, and one called later; both see x as it is when they run.
	n := func(k int) int {rt.P("fixture.go:62:7 func-lit")
		rt.T(13)
		return x + k
	}(1)
	rt.T(100 + n)
	add := func() {rt.P("fixture.go:67:9 func-lit")
		rt.T(14)
		x++
	}
	if rt.D() {
		add()
	}
	add()
	rt.T(100 + x)
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_closure_capture() {rt.P("fixture.go:81:6 flow_closure_capture")
	k := source()
	f := func(n int) int {rt.P("fixture.go:83:7 func-lit")
		return n + k
	}
	n := 20
	u := 30
	_ = u
	r := f(n)
	sink(r)
}

func flow_closure_arg() {rt.P("fixture.go:93:6 flow_closure_arg")
	k := 10
	f := func(n int) int {rt.P("fixture.go:95:7 func-lit")
		return n + k
	}
	n := source()
	u := 30
	_ = u
	r := f(n)
	sink(r)
}

func flow_closure_capture_string() {rt.P("fixture.go:105:6 flow_closure_capture_string")
	k := sourceString()
	f := func(n string) string {rt.P("fixture.go:107:7 func-lit")
		return n + k
	}
	n := "c20"
	u := "c30"
	_ = u
	r := f(n)
	sinkString(r)
}

func flow_closure_arg_string() {rt.P("fixture.go:117:6 flow_closure_arg_string")
	k := "c10"
	f := func(n string) string {rt.P("fixture.go:119:7 func-lit")
		return n + k
	}
	n := sourceString()
	u := "c30"
	_ = u
	r := f(n)
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:129:6 ctrl_1")
	k := 10
	f := func(n int) int {rt.P("fixture.go:131:7 func-lit")
		return n + k
	}
	n := 20
	u := source()
	_ = u
	r := f(n)
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:141:6 ctrl_2")
	k := "c10"
	f := func(n string) string {rt.P("fixture.go:143:7 func-lit")
		return n + k
	}
	n := "c20"
	u := sourceString()
	_ = u
	r := f(n)
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_closure_capture": flow_closure_capture,
	"flow_closure_arg": flow_closure_arg,
	"flow_closure_capture_string": flow_closure_capture_string,
	"flow_closure_arg_string": flow_closure_arg_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
