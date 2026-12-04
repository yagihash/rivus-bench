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
	// t.Get is evaluated now: the receiver is copied into the method value.
	f := t.Get
	t.n = 2
	g := t.Inc
	if rt.D() {
		g()
	}
	n := f()
	rt.T(10 + n)
	rt.T(10 + t.n)
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowAcc struct{ base int }

func (a flowAcc) add(n int) int {rt.P("fixture.go:69:18 flowAcc.add")
	return a.base + n
}

func flow_bound_receiver() {rt.P("fixture.go:73:6 flow_bound_receiver")
	acc := flowAcc{base: source()}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	sink(r)
}

func flow_bound_arg() {rt.P("fixture.go:82:6 flow_bound_arg")
	acc := flowAcc{base: 10}
	f := acc.add
	acc.base = 20
	n := source()
	r := f(n)
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:91:6 ctrl_1")
	acc := flowAcc{base: 10}
	f := acc.add
	acc.base = source()
	n := 30
	r := f(n)
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_bound_receiver": flow_bound_receiver,
	"flow_bound_arg": flow_bound_arg,
	"ctrl_1": ctrl_1,
}
