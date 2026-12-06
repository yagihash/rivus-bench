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

type flow_unwrap_method_n struct{ n int }

func (e flow_unwrap_method_n) Error() string {rt.P("fixture.go:37:31 flow_unwrap_method_n.Error")
	return "n"
}

type flow_unwrap_method_w struct{ inner error }

func (w flow_unwrap_method_w) Error() string {rt.P("fixture.go:43:31 flow_unwrap_method_w.Error")
	return "w"
}

func (w flow_unwrap_method_w) Unwrap() error {rt.P("fixture.go:47:31 flow_unwrap_method_w.Unwrap")
	return w.inner
}

func flow_unwrap_method() {rt.P("fixture.go:51:6 flow_unwrap_method")
	x := source()
	u := 20
	_ = u
	var inner error = flow_unwrap_method_n{n: x}
	w := flow_unwrap_method_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method_n).n
	sink(r)
}

type flow_unwrap_method_string_n struct{ n string }

func (e flow_unwrap_method_string_n) Error() string {rt.P("fixture.go:64:38 flow_unwrap_method_string_n.Error")
	return "n"
}

type flow_unwrap_method_string_w struct{ inner error }

func (w flow_unwrap_method_string_w) Error() string {rt.P("fixture.go:70:38 flow_unwrap_method_string_w.Error")
	return "w"
}

func (w flow_unwrap_method_string_w) Unwrap() error {rt.P("fixture.go:74:38 flow_unwrap_method_string_w.Unwrap")
	return w.inner
}

func flow_unwrap_method_string() {rt.P("fixture.go:78:6 flow_unwrap_method_string")
	x := sourceString()
	u := "c20"
	_ = u
	var inner error = flow_unwrap_method_string_n{n: x}
	w := flow_unwrap_method_string_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method_string_n).n
	sinkString(r)
}

type ctrl_1_n struct{ n int }

func (e ctrl_1_n) Error() string {rt.P("fixture.go:91:19 ctrl_1_n.Error")
	return "n"
}

type ctrl_1_w struct{ inner error }

func (w ctrl_1_w) Error() string {rt.P("fixture.go:97:19 ctrl_1_w.Error")
	return "w"
}

func (w ctrl_1_w) Unwrap() error {rt.P("fixture.go:101:19 ctrl_1_w.Unwrap")
	return w.inner
}

func ctrl_1() {rt.P("fixture.go:105:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	var inner error = ctrl_1_n{n: x}
	w := ctrl_1_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_1_n).n
	sink(r)
}

type ctrl_2_n struct{ n string }

func (e ctrl_2_n) Error() string {rt.P("fixture.go:118:19 ctrl_2_n.Error")
	return "n"
}

type ctrl_2_w struct{ inner error }

func (w ctrl_2_w) Error() string {rt.P("fixture.go:124:19 ctrl_2_w.Error")
	return "w"
}

func (w ctrl_2_w) Unwrap() error {rt.P("fixture.go:128:19 ctrl_2_w.Unwrap")
	return w.inner
}

func ctrl_2() {rt.P("fixture.go:132:6 ctrl_2")
	x := "c10"
	u := sourceString()
	_ = u
	var inner error = ctrl_2_n{n: x}
	w := ctrl_2_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_2_n).n
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_unwrap_method": flow_unwrap_method,
	"flow_unwrap_method_string": flow_unwrap_method_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
