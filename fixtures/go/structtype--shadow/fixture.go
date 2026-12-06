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

type flowIn struct{ v int }

type flowOut struct {
	flowIn
	v int
}

func flow_shadow_inner() {rt.P("fixture.go:50:6 flow_shadow_inner")
	o := flowOut{flowIn: flowIn{v: source()}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flowIn.v
	}
	sink(r)
}

func flow_shadow_outer() {rt.P("fixture.go:61:6 flow_shadow_outer")
	o := flowOut{flowIn: flowIn{v: 10}, v: source()}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flowIn.v
	}
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:72:6 ctrl_1")
	o := flowOut{flowIn: flowIn{v: 10}, v: 20}
	u := source()
	_ = u
	r := o.v
	if rt.D() {
		r = o.flowIn.v
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_shadow_inner": flow_shadow_inner,
	"flow_shadow_outer": flow_shadow_outer,
	"ctrl_1": ctrl_1,
}
