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
	Base
}

func (d Derived) Name() string {rt.P("fixture.go:21:18 Derived.Name")
	rt.T(20)
	return "derived"
}

// Derived.Name hides the promoted Base.Name at the shallower depth; the promoted method
// stays reachable through the field name.
func fixture() {rt.P("fixture.go:28:6 fixture")
	rt.T(1)
	d := Derived{}
	a := d.Name()
	if rt.D() {
		rt.T(2)
		b := d.Base.Name()
		_ = b
	}
	_ = a
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_shadow_inner_in struct{ v int }

type flow_shadow_inner_out struct {
	flow_shadow_inner_in
	v int
}

func flow_shadow_inner() {rt.P("fixture.go:50:6 flow_shadow_inner")
	o := flow_shadow_inner_out{flow_shadow_inner_in: flow_shadow_inner_in{v: source()}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner_in.v
	}
	sink(r)
}

type flow_shadow_outer_in struct{ v int }

type flow_shadow_outer_out struct {
	flow_shadow_outer_in
	v int
}

func flow_shadow_outer() {rt.P("fixture.go:68:6 flow_shadow_outer")
	o := flow_shadow_outer_out{flow_shadow_outer_in: flow_shadow_outer_in{v: 10}, v: source()}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_outer_in.v
	}
	sink(r)
}

type flow_shadow_inner_string_in struct{ v string }

type flow_shadow_inner_string_out struct {
	flow_shadow_inner_string_in
	v string
}

func flow_shadow_inner_string() {rt.P("fixture.go:86:6 flow_shadow_inner_string")
	o := flow_shadow_inner_string_out{flow_shadow_inner_string_in: flow_shadow_inner_string_in{v: sourceString()}, v: "c20"}
	u := "c30"
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner_string_in.v
	}
	sinkString(r)
}

type flow_shadow_outer_string_in struct{ v string }

type flow_shadow_outer_string_out struct {
	flow_shadow_outer_string_in
	v string
}

func flow_shadow_outer_string() {rt.P("fixture.go:104:6 flow_shadow_outer_string")
	o := flow_shadow_outer_string_out{flow_shadow_outer_string_in: flow_shadow_outer_string_in{v: "c10"}, v: sourceString()}
	u := "c30"
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_outer_string_in.v
	}
	sinkString(r)
}

type ctrl_1_in struct{ v int }

type ctrl_1_out struct {
	ctrl_1_in
	v int
}

func ctrl_1() {rt.P("fixture.go:122:6 ctrl_1")
	o := ctrl_1_out{ctrl_1_in: ctrl_1_in{v: 10}, v: 20}
	u := source()
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_1_in.v
	}
	sink(r)
}

type ctrl_2_in struct{ v string }

type ctrl_2_out struct {
	ctrl_2_in
	v string
}

func ctrl_2() {rt.P("fixture.go:140:6 ctrl_2")
	o := ctrl_2_out{ctrl_2_in: ctrl_2_in{v: "c10"}, v: "c20"}
	u := sourceString()
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_2_in.v
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_shadow_inner": flow_shadow_inner,
	"flow_shadow_outer": flow_shadow_outer,
	"flow_shadow_inner_string": flow_shadow_inner_string,
	"flow_shadow_outer_string": flow_shadow_outer_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
