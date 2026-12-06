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

type Derived struct {
	Base
}

type Other struct{}

func (Other) Name() string {rt.P("fixture.go:27:14 Other.Name")
	rt.T(20)
	return "other"
}

// A promoted method belongs to the method set of the outer type, so Derived satisfies
// Namer: the call n.Name() reaches Base.Name (through the promotion) or Other.Name.
func fixture() {rt.P("fixture.go:34:6 fixture")
	rt.T(1)
	var n Namer
	if rt.D() {
		n = Derived{}
	} else {
		n = Other{}
	}
	rt.T(2)
	s := n.Name()
	_ = s
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowGet interface{ get() int }

type flowImpl struct{ n int }

func (x flowImpl) get() int {rt.P("fixture.go:54:19 flowImpl.get")
	return x.n
}

type flowHolder struct{ g flowGet }

func flow_holder_receiver() {rt.P("fixture.go:60:6 flow_holder_receiver")
	x := source()
	u := 20
	_ = u
	h := flowHolder{g: flowImpl{n: x}}
	r := h.g.get()
	sink(r)
}

func ctrl_1() {rt.P("fixture.go:69:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	h := flowHolder{g: flowImpl{n: x}}
	r := h.g.get()
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_holder_receiver": flow_holder_receiver,
	"ctrl_1": ctrl_1,
}
