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
