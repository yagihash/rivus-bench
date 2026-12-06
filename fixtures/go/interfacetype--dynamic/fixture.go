package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

type Shape interface {
	Area() int
}

type Square struct{}

type Circle struct{}

func (Square) Area() int {rt.P("fixture.go:13:15 Square.Area")
	rt.T(10)
	return 1
}

func (Circle) Area() int {rt.P("fixture.go:18:15 Circle.Area")
	rt.T(20)
	return 2
}

// s.Area() is one call site; it reaches Square.Area or Circle.Area, whichever dynamic
// type the decision stored in s.
func fixture() {rt.P("fixture.go:25:6 fixture")
	rt.T(1)
	var s Shape
	if rt.D() {
		s = Square{}
	} else {
		s = Circle{}
	}
	rt.T(2)
	n := s.Area()
	_ = n
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowGet interface{ get() int }

type flowX struct{ n int }

func (x flowX) get() int {rt.P("fixture.go:45:16 flowX.get")
	return x.n
}

type flowY struct{ n int }

func (y flowY) get() int {rt.P("fixture.go:51:16 flowY.get")
	return y.n + 1
}

func flow_dynamic_first() {rt.P("fixture.go:55:6 flow_dynamic_first")
	x := source()
	y := 20
	u := 30
	_ = u
	var i flowGet = flowX{n: x}
	if rt.D() {
		i = flowY{n: y}
	}
	r := i.get()
	sink(r)
}

func flow_dynamic_second() {rt.P("fixture.go:68:6 flow_dynamic_second")
	x := 10
	y := source()
	u := 30
	_ = u
	var i flowGet = flowX{n: x}
	if rt.D() {
		i = flowY{n: y}
	}
	r := i.get()
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:81:6 ctrl_1")
	x := 10
	y := 20
	u := source()
	_ = u
	var i flowGet = flowX{n: x}
	if rt.D() {
		i = flowY{n: y}
	}
	r := i.get()
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_dynamic_first": flow_dynamic_first,
	"flow_dynamic_second": flow_dynamic_second,
	"ctrl_1": ctrl_1,
}
