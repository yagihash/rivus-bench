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
	// A conversion has the shape of a call but calls nothing: no call edge.
	x := 7
	if rt.D() {
		x = 300
	}
	b := byte(x)
	rt.T(int(b))
	m := MyInt(x)
	rt.T(int(m))
	f := float64(x)
	rt.T(int(f) + 1)
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_convert() {rt.P("fixture.go:76:6 flow_convert")
	x := source()
	u := 20
	_ = u
	r := int64(x)
	y := int(r)
	sink(y)
}

func ctrl_1() {rt.P("fixture.go:85:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	r := int64(x)
	y := int(r)
	sink(y)
}

var flowVariants = map[string]func(){
	"flow_convert": flow_convert,
	"ctrl_1": ctrl_1,
}
