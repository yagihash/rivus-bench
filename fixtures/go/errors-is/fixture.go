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

type flow_is_method_is struct{ n int }

func (e flow_is_method_is) Error() string {rt.P("fixture.go:49:28 flow_is_method_is.Error")
	return "is"
}

func (e flow_is_method_is) Is(t error) bool {rt.P("fixture.go:53:28 flow_is_method_is.Is")
	return flow_is_method_odd(e.n)
}

func flow_is_method_odd(v any) bool {rt.P("fixture.go:57:6 flow_is_method_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func flow_is_method() {rt.P("fixture.go:67:6 flow_is_method")
	x := source()
	u := 20
	_ = u
	e := flow_is_method_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	sink(r)
}

type flow_is_method_string_is struct{ n string }

func (e flow_is_method_string_is) Error() string {rt.P("fixture.go:83:35 flow_is_method_string_is.Error")
	return "is"
}

func (e flow_is_method_string_is) Is(t error) bool {rt.P("fixture.go:87:35 flow_is_method_string_is.Is")
	return flow_is_method_string_odd(e.n)
}

func flow_is_method_string_odd(v any) bool {rt.P("fixture.go:91:6 flow_is_method_string_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func flow_is_method_string() {rt.P("fixture.go:101:6 flow_is_method_string")
	x := sourceString()
	u := "c20"
	_ = u
	e := flow_is_method_string_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	sink(r)
}

type ctrl_1_is struct{ n int }

func (e ctrl_1_is) Error() string {rt.P("fixture.go:117:20 ctrl_1_is.Error")
	return "is"
}

func (e ctrl_1_is) Is(t error) bool {rt.P("fixture.go:121:20 ctrl_1_is.Is")
	return ctrl_1_odd(e.n)
}

func ctrl_1_odd(v any) bool {rt.P("fixture.go:125:6 ctrl_1_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctrl_1() {rt.P("fixture.go:135:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	e := ctrl_1_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	sink(r)
}

type ctrl_2_is struct{ n string }

func (e ctrl_2_is) Error() string {rt.P("fixture.go:151:20 ctrl_2_is.Error")
	return "is"
}

func (e ctrl_2_is) Is(t error) bool {rt.P("fixture.go:155:20 ctrl_2_is.Is")
	return ctrl_2_odd(e.n)
}

func ctrl_2_odd(v any) bool {rt.P("fixture.go:159:6 ctrl_2_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctrl_2() {rt.P("fixture.go:169:6 ctrl_2")
	x := "c10"
	u := sourceString()
	_ = u
	e := ctrl_2_is{n: x}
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
	"flow_is_method_string": flow_is_method_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
