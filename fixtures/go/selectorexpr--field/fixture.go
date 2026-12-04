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
	t := T{1}
	p := &t
	if rt.D() {
		// p.n is (*p).n: the selector goes through the pointer.
		p.n = 2
	}
	rt.T(10 + t.n)
	rt.T(10 + p.n)
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowPt struct{ x, y int }

func flow_field_keep() {rt.P("fixture.go:66:6 flow_field_keep")
	s := flowPt{x: source(), y: 20}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sink(r)
}

func flow_field_shared_pointer() {rt.P("fixture.go:78:6 flow_field_shared_pointer")
	s := flowPt{x: 10, y: 20}
	c := source()
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:90:6 ctrl_1")
	s := flowPt{x: 10, y: source()}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_field_keep": flow_field_keep,
	"flow_field_shared_pointer": flow_field_shared_pointer,
	"ctrl_1": ctrl_1,
}
