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
