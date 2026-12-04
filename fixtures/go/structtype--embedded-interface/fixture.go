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

type Namer interface {
	Name() string
}

type Other struct{}

func (Other) Name() string {rt.P("fixture.go:23:14 Other.Name")
	rt.T(20)
	return "other"
}

type Wrapper struct {
	Namer
}

// Wrapper embeds an interface value: Wrapper.Name is promoted from the field and calls
// whatever dynamic type the field holds (Base or Other).
func fixture() {rt.P("fixture.go:34:6 fixture")
	rt.T(1)
	w := Wrapper{}
	if rt.D() {
		w.Namer = Base{}
	} else {
		w.Namer = Other{}
	}
	rt.T(2)
	s := w.Name()
	_ = s
	rt.T(9)
}
