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
