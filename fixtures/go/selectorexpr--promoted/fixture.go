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
