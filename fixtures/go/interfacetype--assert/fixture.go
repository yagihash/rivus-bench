package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

type Namer interface {
	Name() string
}

type Cat struct{}

type Rock struct{}

func (Cat) Name() string {rt.P("fixture.go:13:12 Cat.Name")
	rt.T(10)
	return "cat"
}

// A value gets the method call only if its dynamic type implements the interface, which
// the assertion checks at run time.
func fixture() {rt.P("fixture.go:20:6 fixture")
	rt.T(1)
	var v any
	if rt.D() {
		v = Cat{}
	} else {
		v = Rock{}
	}
	n, ok := v.(Namer)
	if ok {
		rt.T(2)
		s := n.Name()
		_ = s
	} else {
		rt.T(3)
	}
	rt.T(9)
}
