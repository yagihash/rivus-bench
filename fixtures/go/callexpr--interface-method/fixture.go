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
	// The callee is the method of the dynamic type, which the run decides.
	var s Shape = Sq{}
	if rt.D() {
		s = Circle{}
	}
	n := s.Area()
	rt.T(100 + n)
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowAdder interface{ add(n int) int }

type flowImpl struct{ base int }

func (a flowImpl) add(n int) int {rt.P("fixture.go:76:19 flowImpl.add")
	return a.base + n
}

func flow_iface_receiver() {rt.P("fixture.go:80:6 flow_iface_receiver")
	var s flowAdder = flowImpl{base: source()}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

func flow_iface_arg() {rt.P("fixture.go:89:6 flow_iface_arg")
	var s flowAdder = flowImpl{base: 10}
	n := source()
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:98:6 ctrl_1")
	var s flowAdder = flowImpl{base: 10}
	n := 20
	u := source()
	_ = u
	r := s.add(n)
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_iface_receiver": flow_iface_receiver,
	"flow_iface_arg": flow_iface_arg,
	"ctrl_1": ctrl_1,
}
