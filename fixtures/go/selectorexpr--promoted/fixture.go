package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

type T struct {
	n int
}

func (t T) Get() int {rt.P("fixture.go:9:12 T.Get")
	rt.T(5)
	return t.n
}

func (t *T) Inc() {rt.P("fixture.go:14:13 T.Inc")
	rt.T(6)
	t.n++
}

type Base struct {
	n int
}

func (b Base) Name() int {rt.P("fixture.go:23:15 Base.Name")
	rt.T(7)
	return 1
}

func (b *Base) Bump() {rt.P("fixture.go:28:16 Base.Bump")
	rt.T(8)
	b.n++
}

// Wrapper reaches Base's field and methods without naming Base: they are promoted.
type Wrapper struct {
	Base
	extra int
}

// Over declares its own Name, which hides the promoted one; Base.Name is still reachable.
type Over struct {
	Base
}

func (o Over) Name() int {rt.P("fixture.go:44:15 Over.Name")
	rt.T(9)
	return 2
}

func fixture() {rt.P("fixture.go:49:6 fixture")
	rt.T(1)
	var w Wrapper
	var o Over
	// w.n is w.Base.n and w.Name is w.Base.Name; o.Name is Over's own, o.Base.Name the promoted one.
	w.n = 1
	if rt.D() {
		w.Bump()
	}
	a := w.Name()
	rt.T(10 + a)
	b := o.Name()
	rt.T(10 + b)
	c := o.Base.Name()
	rt.T(10 + c)
	rt.T(10 + w.n)
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowInner struct{ v int }

func (i *flowInner) put(n int) {rt.P("fixture.go:72:21 flowInner.put")
	i.v = n
}

type flowOuter struct {
	flowInner
	w int
}

func flow_promoted_keep() {rt.P("fixture.go:81:6 flow_promoted_keep")
	o := flowOuter{flowInner: flowInner{v: source()}, w: 20}
	c := 30
	dv := 40
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sink(r)
}

func flow_promoted_pointer() {rt.P("fixture.go:96:6 flow_promoted_pointer")
	o := flowOuter{flowInner: flowInner{v: 10}, w: 20}
	c := source()
	dv := 40
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sink(r)
}

func flow_promoted_method() {rt.P("fixture.go:111:6 flow_promoted_method")
	o := flowOuter{flowInner: flowInner{v: 10}, w: 20}
	c := 30
	dv := source()
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:126:6 ctrl_1")
	o := flowOuter{flowInner: flowInner{v: 10}, w: source()}
	c := 30
	dv := 40
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_promoted_keep": flow_promoted_keep,
	"flow_promoted_pointer": flow_promoted_pointer,
	"flow_promoted_method": flow_promoted_method,
	"ctrl_1": ctrl_1,
}
