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

type flow_as_chain_n struct{ n int }

func (e flow_as_chain_n) Error() string {rt.P("fixture.go:50:26 flow_as_chain_n.Error")
	return "n"
}

type flow_as_chain_w struct{ inner error }

func (w flow_as_chain_w) Error() string {rt.P("fixture.go:56:26 flow_as_chain_w.Error")
	return "w"
}

func (w flow_as_chain_w) Unwrap() error {rt.P("fixture.go:60:26 flow_as_chain_w.Unwrap")
	return w.inner
}

func flow_as_chain() {rt.P("fixture.go:64:6 flow_as_chain")
	x := source()
	u := 20
	_ = u
	var inner error = flow_as_chain_n{n: x}
	w := flow_as_chain_w{inner: inner}
	var target flow_as_chain_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sink(r)
}

type flow_as_chain_string_n struct{ n string }

func (e flow_as_chain_string_n) Error() string {rt.P("fixture.go:79:33 flow_as_chain_string_n.Error")
	return "n"
}

type flow_as_chain_string_w struct{ inner error }

func (w flow_as_chain_string_w) Error() string {rt.P("fixture.go:85:33 flow_as_chain_string_w.Error")
	return "w"
}

func (w flow_as_chain_string_w) Unwrap() error {rt.P("fixture.go:89:33 flow_as_chain_string_w.Unwrap")
	return w.inner
}

func flow_as_chain_string() {rt.P("fixture.go:93:6 flow_as_chain_string")
	x := sourceString()
	u := "c20"
	_ = u
	var inner error = flow_as_chain_string_n{n: x}
	w := flow_as_chain_string_w{inner: inner}
	var target flow_as_chain_string_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sinkString(r)
}

type ctrl_1_n struct{ n int }

func (e ctrl_1_n) Error() string {rt.P("fixture.go:108:19 ctrl_1_n.Error")
	return "n"
}

type ctrl_1_w struct{ inner error }

func (w ctrl_1_w) Error() string {rt.P("fixture.go:114:19 ctrl_1_w.Error")
	return "w"
}

func (w ctrl_1_w) Unwrap() error {rt.P("fixture.go:118:19 ctrl_1_w.Unwrap")
	return w.inner
}

func ctrl_1() {rt.P("fixture.go:122:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	var inner error = ctrl_1_n{n: x}
	w := ctrl_1_w{inner: inner}
	var target ctrl_1_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sink(r)
}

type ctrl_2_n struct{ n string }

func (e ctrl_2_n) Error() string {rt.P("fixture.go:137:19 ctrl_2_n.Error")
	return "n"
}

type ctrl_2_w struct{ inner error }

func (w ctrl_2_w) Error() string {rt.P("fixture.go:143:19 ctrl_2_w.Error")
	return "w"
}

func (w ctrl_2_w) Unwrap() error {rt.P("fixture.go:147:19 ctrl_2_w.Unwrap")
	return w.inner
}

func ctrl_2() {rt.P("fixture.go:151:6 ctrl_2")
	x := "c10"
	u := sourceString()
	_ = u
	var inner error = ctrl_2_n{n: x}
	w := ctrl_2_w{inner: inner}
	var target ctrl_2_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_as_chain": flow_as_chain,
	"flow_as_chain_string": flow_as_chain_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
