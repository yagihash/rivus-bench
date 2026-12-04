package main

import (
	"errors"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

type Outer struct{ inner error }

func (Outer) Error() string {rt.P("fixture.go:11:14 Outer.Error")
	return "outer"
}

func (o Outer) Unwrap() error {rt.P("fixture.go:15:16 Outer.Unwrap")
	rt.T(10)
	if rt.D() {
		rt.T(11)
		return nil
	}
	rt.T(12)
	return o.inner
}

func fixture() {rt.P("fixture.go:25:6 fixture")
	rt.T(1)
	err := Outer{Outer{nil}}
	u := errors.Unwrap(err)
	rt.T(2)
	_ = u
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowN struct{ n int }

func (e flowN) Error() string {rt.P("fixture.go:37:16 flowN.Error")
	return "n"
}

type flowW struct{ inner error }

func (w flowW) Error() string {rt.P("fixture.go:43:16 flowW.Error")
	return "w"
}

func (w flowW) Unwrap() error {rt.P("fixture.go:47:16 flowW.Unwrap")
	return w.inner
}

func flow_unwrap_method() {rt.P("fixture.go:51:6 flow_unwrap_method")
	x := source()
	u := 20
	_ = u
	var inner error = flowN{n: x}
	w := flowW{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flowN).n
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:62:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	var inner error = flowN{n: x}
	w := flowW{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flowN).n
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_unwrap_method": flow_unwrap_method,
	"ctrl_1": ctrl_1,
}
