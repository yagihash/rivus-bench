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

type flow_holder_receiver_get interface{ get() int }

type flow_holder_receiver_impl struct{ n int }

func (x flow_holder_receiver_impl) get() int {rt.P("fixture.go:54:36 flow_holder_receiver_impl.get")
	return x.n
}

type flow_holder_receiver_holder struct{ g flow_holder_receiver_get }

func flow_holder_receiver() {rt.P("fixture.go:60:6 flow_holder_receiver")
	x := source()
	u := 20
	_ = u
	h := flow_holder_receiver_holder{g: flow_holder_receiver_impl{n: x}}
	r := h.g.get()
	sink(r)
}

type flow_holder_receiver_string_get interface{ get() string }

type flow_holder_receiver_string_impl struct{ n string }

func (x flow_holder_receiver_string_impl) get() string {rt.P("fixture.go:73:43 flow_holder_receiver_string_impl.get")
	return x.n
}

type flow_holder_receiver_string_holder struct{ g flow_holder_receiver_string_get }

func flow_holder_receiver_string() {rt.P("fixture.go:79:6 flow_holder_receiver_string")
	x := sourceString()
	u := "c20"
	_ = u
	h := flow_holder_receiver_string_holder{g: flow_holder_receiver_string_impl{n: x}}
	r := h.g.get()
	sinkString(r)
}

type ctrl_1_get interface{ get() int }

type ctrl_1_impl struct{ n int }

func (x ctrl_1_impl) get() int {rt.P("fixture.go:92:22 ctrl_1_impl.get")
	return x.n
}

type ctrl_1_holder struct{ g ctrl_1_get }

func ctrl_1() {rt.P("fixture.go:98:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	h := ctrl_1_holder{g: ctrl_1_impl{n: x}}
	r := h.g.get()
	sink(r)
}

type ctrl_2_get interface{ get() string }

type ctrl_2_impl struct{ n string }

func (x ctrl_2_impl) get() string {rt.P("fixture.go:111:22 ctrl_2_impl.get")
	return x.n
}

type ctrl_2_holder struct{ g ctrl_2_get }

func ctrl_2() {rt.P("fixture.go:117:6 ctrl_2")
	x := "c10"
	u := sourceString()
	_ = u
	h := ctrl_2_holder{g: ctrl_2_impl{n: x}}
	r := h.g.get()
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_holder_receiver": flow_holder_receiver,
	"flow_holder_receiver_string": flow_holder_receiver_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
