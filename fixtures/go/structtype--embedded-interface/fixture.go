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

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_embedded_receiver_get interface{ get() int }

type flow_embedded_receiver_impl struct{ n int }

func (x flow_embedded_receiver_impl) get() int {rt.P("fixture.go:54:38 flow_embedded_receiver_impl.get")
	return x.n
}

type flow_embedded_receiver_holder struct{ flow_embedded_receiver_get }

func flow_embedded_receiver() {rt.P("fixture.go:60:6 flow_embedded_receiver")
	x := source()
	u := 20
	_ = u
	h := flow_embedded_receiver_holder{flow_embedded_receiver_get: flow_embedded_receiver_impl{n: x}}
	r := h.get()
	sink(r)
}

type flow_embedded_receiver_string_get interface{ get() string }

type flow_embedded_receiver_string_impl struct{ n string }

func (x flow_embedded_receiver_string_impl) get() string {rt.P("fixture.go:73:45 flow_embedded_receiver_string_impl.get")
	return x.n
}

type flow_embedded_receiver_string_holder struct{ flow_embedded_receiver_string_get }

func flow_embedded_receiver_string() {rt.P("fixture.go:79:6 flow_embedded_receiver_string")
	x := sourceString()
	u := "c20"
	_ = u
	h := flow_embedded_receiver_string_holder{flow_embedded_receiver_string_get: flow_embedded_receiver_string_impl{n: x}}
	r := h.get()
	sinkString(r)
}

type ctrl_1_get interface{ get() int }

type ctrl_1_impl struct{ n int }

func (x ctrl_1_impl) get() int {rt.P("fixture.go:92:22 ctrl_1_impl.get")
	return x.n
}

type ctrl_1_holder struct{ ctrl_1_get }

func ctrl_1() {rt.P("fixture.go:98:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	h := ctrl_1_holder{ctrl_1_get: ctrl_1_impl{n: x}}
	r := h.get()
	sink(r)
}

type ctrl_2_get interface{ get() string }

type ctrl_2_impl struct{ n string }

func (x ctrl_2_impl) get() string {rt.P("fixture.go:111:22 ctrl_2_impl.get")
	return x.n
}

type ctrl_2_holder struct{ ctrl_2_get }

func ctrl_2() {rt.P("fixture.go:117:6 ctrl_2")
	x := "c10"
	u := sourceString()
	_ = u
	h := ctrl_2_holder{ctrl_2_get: ctrl_2_impl{n: x}}
	r := h.get()
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_embedded_receiver": flow_embedded_receiver,
	"flow_embedded_receiver_string": flow_embedded_receiver_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
