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
	// The extra arguments are packed into a slice, none gives nil; xs... passes the slice itself.
	a := sum()
	b := sum(1, 2)
	xs := []int{3, 4}
	if rt.D() {
		xs = nil
	}
	c := sum(xs...)
	rt.T(100 + a)
	rt.T(100 + b)
	rt.T(100 + c)
	rt.T(9)
}
