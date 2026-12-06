package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

type Base struct{ n int }

func (b Base) Name() string {rt.P("fixture.go:7:15 Base.Name")
	rt.T(10)
	return "base"
}

func (b *Base) Inc() {rt.P("fixture.go:12:16 Base.Inc")
	rt.T(11)
	b.n++
}

type Derived struct {
	*Base
}

// The embedded pointer makes the whole method set of *Base part of Derived's, and its
// value is shared: d and e reach the same Base. A nil embedded pointer is not called.
func fixture() {rt.P("fixture.go:23:6 fixture")
	rt.T(1)
	d := Derived{&Base{}}
	e := d
	if rt.D() {
		rt.T(2)
		e.Inc()
	}
	s := d.Name()
	_ = s
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_pointer_keep_in struct{ v int }

type flow_pointer_keep_out struct{ *flow_pointer_keep_in }

func flow_pointer_keep() {rt.P("fixture.go:42:6 flow_pointer_keep")
	in := &flow_pointer_keep_in{v: source()}
	o := flow_pointer_keep_out{flow_pointer_keep_in: in}
	c := 20
	u := 30
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sink(r)
}

type flow_pointer_shared_in struct{ v int }

type flow_pointer_shared_out struct{ *flow_pointer_shared_in }

func flow_pointer_shared() {rt.P("fixture.go:59:6 flow_pointer_shared")
	in := &flow_pointer_shared_in{v: 10}
	o := flow_pointer_shared_out{flow_pointer_shared_in: in}
	c := source()
	u := 30
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sink(r)
}

type flow_pointer_keep_string_in struct{ v string }

type flow_pointer_keep_string_out struct{ *flow_pointer_keep_string_in }

func flow_pointer_keep_string() {rt.P("fixture.go:76:6 flow_pointer_keep_string")
	in := &flow_pointer_keep_string_in{v: sourceString()}
	o := flow_pointer_keep_string_out{flow_pointer_keep_string_in: in}
	c := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sinkString(r)
}

type flow_pointer_shared_string_in struct{ v string }

type flow_pointer_shared_string_out struct{ *flow_pointer_shared_string_in }

func flow_pointer_shared_string() {rt.P("fixture.go:93:6 flow_pointer_shared_string")
	in := &flow_pointer_shared_string_in{v: "c10"}
	o := flow_pointer_shared_string_out{flow_pointer_shared_string_in: in}
	c := sourceString()
	u := "c30"
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sinkString(r)
}

type ctrl_1_in struct{ v int }

type ctrl_1_out struct{ *ctrl_1_in }

func ctrl_1() {rt.P("fixture.go:110:6 ctrl_1")
	in := &ctrl_1_in{v: 10}
	o := ctrl_1_out{ctrl_1_in: in}
	c := 20
	u := source()
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sink(r)
}

type ctrl_2_in struct{ v string }

type ctrl_2_out struct{ *ctrl_2_in }

func ctrl_2() {rt.P("fixture.go:127:6 ctrl_2")
	in := &ctrl_2_in{v: "c10"}
	o := ctrl_2_out{ctrl_2_in: in}
	c := "c20"
	u := sourceString()
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_pointer_keep": flow_pointer_keep,
	"flow_pointer_shared": flow_pointer_shared,
	"flow_pointer_keep_string": flow_pointer_keep_string,
	"flow_pointer_shared_string": flow_pointer_shared_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
