package main

import (
	"errors"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type Base struct{}

func (Base) Error() string {rt.P("fixture.go:11:13 Base.Error")
	return "base"
}

type Outer struct{ inner error }

func (Outer) Error() string {rt.P("fixture.go:17:14 Outer.Error")
	return "outer"
}

// Is is called by errors.Is for every error of the chain before Unwrap is.
func (o Outer) Is(target error) bool {rt.P("fixture.go:22:16 Outer.Is")
	rt.T(10)
	if rt.D() {
		rt.T(11)
		return true
	}
	rt.T(12)
	return false
}

func (o Outer) Unwrap() error {rt.P("fixture.go:32:16 Outer.Unwrap")
	rt.T(13)
	return o.inner
}

func fixture() {rt.P("fixture.go:37:6 fixture")
	rt.T(1)
	err := Outer{Base{}}
	ok := errors.Is(err, Base{})
	rt.T(2)
	_ = ok
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowIs struct{ n int }

func (e flowIs) Error() string {rt.P("fixture.go:49:17 flowIs.Error")
	return "is"
}

func (e flowIs) Is(t error) bool {rt.P("fixture.go:53:17 flowIs.Is")
	return e.n&1 == 1
}

func flow_is_method() {rt.P("fixture.go:57:6 flow_is_method")
	x := source()
	u := 20
	_ = u
	e := flowIs{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:71:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	e := flowIs{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_is_method": flow_is_method,
	"ctrl_1": ctrl_1,
}
