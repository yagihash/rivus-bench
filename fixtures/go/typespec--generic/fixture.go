package main

import rt "github.com/yagihash/rivus-bench/harness/rt/go"

// A generic type has one method set for every instantiation.
type box[T any] struct{ v T }

func (b box[T]) get() T {rt.P("fixture.go:8:17 box.get")
	rt.T(2)
	return b.v
}

func fixture() {rt.P("fixture.go:13:6 fixture")
	rt.T(1)
	n := box[int]{1}.get()
	if rt.D() {
		s := box[string]{"s"}.get()
		rt.T(10 + len(s))
	}
	rt.T(10 + n)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowBoxT[T any] struct{ v T }

func (b flowBoxT[T]) get() T {rt.P("fixture.go:27:22 flowBoxT.get")
	return b.v
}

func flow_generic_receiver() {rt.P("fixture.go:31:6 flow_generic_receiver")
	x := source()
	u := 20
	_ = u
	b := flowBoxT[int]{v: x}
	r := b.get()
	sink(r)
}

func flow_generic_receiver_string() {rt.P("fixture.go:40:6 flow_generic_receiver_string")
	x := sourceString()
	u := "c20"
	_ = u
	b := flowBoxT[string]{v: x}
	r := b.get()
	sinkString(r)
}

func ctrl_1() {rt.P("fixture.go:49:6 ctrl_1")
	x := 10
	u := source()
	_ = u
	b := flowBoxT[int]{v: x}
	r := b.get()
	sink(r)
}

func ctrl_2() {rt.P("fixture.go:58:6 ctrl_2")
	x := "c10"
	u := sourceString()
	_ = u
	b := flowBoxT[string]{v: x}
	r := b.get()
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_generic_receiver": flow_generic_receiver,
	"flow_generic_receiver_string": flow_generic_receiver_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
