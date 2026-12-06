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

type flowIn struct{ v int }

type flowOut struct{ *flowIn }

func flow_pointer_keep() {rt.P("fixture.go:42:6 flow_pointer_keep")
	in := &flowIn{v: source()}
	o := flowOut{flowIn: in}
	c := 20
	u := 30
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sink(r)
}

func flow_pointer_shared() {rt.P("fixture.go:55:6 flow_pointer_shared")
	in := &flowIn{v: 10}
	o := flowOut{flowIn: in}
	c := source()
	u := 30
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:68:6 ctrl_1")
	in := &flowIn{v: 10}
	o := flowOut{flowIn: in}
	c := 20
	u := source()
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_pointer_keep": flow_pointer_keep,
	"flow_pointer_shared": flow_pointer_shared,
	"ctrl_1": ctrl_1,
}
