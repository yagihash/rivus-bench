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

// d.Name() and d.Inc() are calls of Base's methods through the embedded field (d.Base.Name,
// (&d.Base).Inc); Derived has no method of its own.
func fixture() {rt.P("fixture.go:23:6 fixture")
	rt.T(1)
	d := Derived{}
	if rt.D() {
		rt.T(2)
		s := d.Name()
		_ = s
	}
	d.Inc()
	rt.T(9)
}
