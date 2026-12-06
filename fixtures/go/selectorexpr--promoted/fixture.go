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

type flowInner_flow_promoted_keep struct{ v int }

func (i *flowInner_flow_promoted_keep) put(n int) {rt.P("fixture.go:72:40 flowInner_flow_promoted_keep.put")
	i.v = n
}

type flowOuter_flow_promoted_keep struct {
	flowInner_flow_promoted_keep
	w int
}

func flow_promoted_keep() {rt.P("fixture.go:81:6 flow_promoted_keep")
	o := flowOuter_flow_promoted_keep{flowInner_flow_promoted_keep: flowInner_flow_promoted_keep{v: source()}, w: 20}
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

type flowInner_flow_promoted_pointer struct{ v int }

func (i *flowInner_flow_promoted_pointer) put(n int) {rt.P("fixture.go:98:43 flowInner_flow_promoted_pointer.put")
	i.v = n
}

type flowOuter_flow_promoted_pointer struct {
	flowInner_flow_promoted_pointer
	w int
}

func flow_promoted_pointer() {rt.P("fixture.go:107:6 flow_promoted_pointer")
	o := flowOuter_flow_promoted_pointer{flowInner_flow_promoted_pointer: flowInner_flow_promoted_pointer{v: 10}, w: 20}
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

type flowInner_flow_promoted_method struct{ v int }

func (i *flowInner_flow_promoted_method) put(n int) {rt.P("fixture.go:124:42 flowInner_flow_promoted_method.put")
	i.v = n
}

type flowOuter_flow_promoted_method struct {
	flowInner_flow_promoted_method
	w int
}

func flow_promoted_method() {rt.P("fixture.go:133:6 flow_promoted_method")
	o := flowOuter_flow_promoted_method{flowInner_flow_promoted_method: flowInner_flow_promoted_method{v: 10}, w: 20}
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

type flowInner_flow_promoted_keep_string struct{ v string }

func (i *flowInner_flow_promoted_keep_string) put(n string) {rt.P("fixture.go:150:47 flowInner_flow_promoted_keep_string.put")
	i.v = n
}

type flowOuter_flow_promoted_keep_string struct {
	flowInner_flow_promoted_keep_string
	w string
}

func flow_promoted_keep_string() {rt.P("fixture.go:159:6 flow_promoted_keep_string")
	o := flowOuter_flow_promoted_keep_string{flowInner_flow_promoted_keep_string: flowInner_flow_promoted_keep_string{v: sourceString()}, w: "c20"}
	c := "c30"
	dv := "c40"
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sinkString(r)
}

type flowInner_flow_promoted_pointer_string struct{ v string }

func (i *flowInner_flow_promoted_pointer_string) put(n string) {rt.P("fixture.go:176:50 flowInner_flow_promoted_pointer_string.put")
	i.v = n
}

type flowOuter_flow_promoted_pointer_string struct {
	flowInner_flow_promoted_pointer_string
	w string
}

func flow_promoted_pointer_string() {rt.P("fixture.go:185:6 flow_promoted_pointer_string")
	o := flowOuter_flow_promoted_pointer_string{flowInner_flow_promoted_pointer_string: flowInner_flow_promoted_pointer_string{v: "c10"}, w: "c20"}
	c := sourceString()
	dv := "c40"
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sinkString(r)
}

type flowInner_flow_promoted_method_string struct{ v string }

func (i *flowInner_flow_promoted_method_string) put(n string) {rt.P("fixture.go:202:49 flowInner_flow_promoted_method_string.put")
	i.v = n
}

type flowOuter_flow_promoted_method_string struct {
	flowInner_flow_promoted_method_string
	w string
}

func flow_promoted_method_string() {rt.P("fixture.go:211:6 flow_promoted_method_string")
	o := flowOuter_flow_promoted_method_string{flowInner_flow_promoted_method_string: flowInner_flow_promoted_method_string{v: "c10"}, w: "c20"}
	c := "c30"
	dv := sourceString()
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sinkString(r)
}

type flowInner_ctrl_1 struct{ v int }

func (i *flowInner_ctrl_1) put(n int) {rt.P("fixture.go:228:28 flowInner_ctrl_1.put")
	i.v = n
}

type flowOuter_ctrl_1 struct {
	flowInner_ctrl_1
	w int
}

func ctrl_1() {rt.P("fixture.go:237:6 ctrl_1")
	o := flowOuter_ctrl_1{flowInner_ctrl_1: flowInner_ctrl_1{v: 10}, w: source()}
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

type flowInner_ctrl_2 struct{ v string }

func (i *flowInner_ctrl_2) put(n string) {rt.P("fixture.go:254:28 flowInner_ctrl_2.put")
	i.v = n
}

type flowOuter_ctrl_2 struct {
	flowInner_ctrl_2
	w string
}

func ctrl_2() {rt.P("fixture.go:263:6 ctrl_2")
	o := flowOuter_ctrl_2{flowInner_ctrl_2: flowInner_ctrl_2{v: "c10"}, w: sourceString()}
	c := "c30"
	dv := "c40"
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_promoted_keep": flow_promoted_keep,
	"flow_promoted_pointer": flow_promoted_pointer,
	"flow_promoted_method": flow_promoted_method,
	"flow_promoted_keep_string": flow_promoted_keep_string,
	"flow_promoted_pointer_string": flow_promoted_pointer_string,
	"flow_promoted_method_string": flow_promoted_method_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
