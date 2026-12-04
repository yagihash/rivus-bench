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

// As is called by errors.As for every error of the chain before Unwrap is.
func (o Outer) As(target any) bool {rt.P("fixture.go:22:16 Outer.As")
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
	var b Base
	ok := errors.As(err, &b)
	rt.T(2)
	_ = ok
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowN struct{ n int }

func (e flowN) Error() string {rt.P("fixture.go:50:16 flowN.Error")
	return "n"
}

type flowW struct{ inner error }

func (w flowW) Error() string {rt.P("fixture.go:56:16 flowW.Error")
	return "w"
}

func (w flowW) Unwrap() error {rt.P("fixture.go:60:16 flowW.Unwrap")
	return w.inner
}

func flow_as_chain() {rt.P("fixture.go:64:6 flow_as_chain")
	x := source()
	u := 20
	_ = u
	var inner error = flowN{n: x}
	w := flowW{inner: inner}
	var target flowN
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:77:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	var inner error = flowN{n: x}
	w := flowW{inner: inner}
	var target flowN
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_as_chain": flow_as_chain,
	"ctrl_1": ctrl_1,
}
