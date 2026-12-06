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

type Shape interface {
	Area() int
}

type Sq struct{}

func (Sq) Area() int {rt.P("fixture.go:25:11 Sq.Area")
	rt.T(7)
	return 4
}

type Circle struct{}

func (Circle) Area() int {rt.P("fixture.go:32:15 Circle.Area")
	rt.T(8)
	return 3
}

type MyInt int

func one(n int) int {rt.P("fixture.go:39:6 one")
	rt.T(10)
	return n
}

func two(n int) int {rt.P("fixture.go:44:6 two")
	rt.T(11)
	return n + 1
}

func sum(xs ...int) int {rt.P("fixture.go:49:6 sum")
	rt.T(12)
	n := 0
	for _, x := range xs {
		n += x
	}
	return n
}

func fixture() {rt.P("fixture.go:58:6 fixture")
	rt.T(1)
	// The callee is the method of the dynamic type, which the run decides.
	var s Shape = Sq{}
	if rt.D() {
		s = Circle{}
	}
	n := s.Area()
	rt.T(100 + n)
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowAdderflow_iface_receiver interface{ add(n int) int }

type flowImplflow_iface_receiver struct{ base int }

func (a flowImplflow_iface_receiver) add(n int) int {rt.P("fixture.go:76:38 flowImplflow_iface_receiver.add")
	return a.base + n
}

func flow_iface_receiver() {rt.P("fixture.go:80:6 flow_iface_receiver")
	var s flowAdderflow_iface_receiver = flowImplflow_iface_receiver{base: source()}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

type flowAdderflow_iface_arg interface{ add(n int) int }

type flowImplflow_iface_arg struct{ base int }

func (a flowImplflow_iface_arg) add(n int) int {rt.P("fixture.go:93:33 flowImplflow_iface_arg.add")
	return a.base + n
}

func flow_iface_arg() {rt.P("fixture.go:97:6 flow_iface_arg")
	var s flowAdderflow_iface_arg = flowImplflow_iface_arg{base: 10}
	n := source()
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

type flowAdderflow_iface_receiver_string interface{ add(n string) string }

type flowImplflow_iface_receiver_string struct{ base string }

func (a flowImplflow_iface_receiver_string) add(n string) string {rt.P("fixture.go:110:45 flowImplflow_iface_receiver_string.add")
	return a.base + n
}

func flow_iface_receiver_string() {rt.P("fixture.go:114:6 flow_iface_receiver_string")
	var s flowAdderflow_iface_receiver_string = flowImplflow_iface_receiver_string{base: sourceString()}
	n := "c20"
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
}

type flowAdderflow_iface_arg_string interface{ add(n string) string }

type flowImplflow_iface_arg_string struct{ base string }

func (a flowImplflow_iface_arg_string) add(n string) string {rt.P("fixture.go:127:40 flowImplflow_iface_arg_string.add")
	return a.base + n
}

func flow_iface_arg_string() {rt.P("fixture.go:131:6 flow_iface_arg_string")
	var s flowAdderflow_iface_arg_string = flowImplflow_iface_arg_string{base: "c10"}
	n := sourceString()
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
}

type flowAdderctrl_1 interface{ add(n int) int }

type flowImplctrl_1 struct{ base int }

func (a flowImplctrl_1) add(n int) int {rt.P("fixture.go:144:25 flowImplctrl_1.add")
	return a.base + n
}

func ctrl_1() {rt.P("fixture.go:148:6 ctrl_1")
	var s flowAdderctrl_1 = flowImplctrl_1{base: 10}
	n := 20
	u := source()
	_ = u
	r := s.add(n)
	sink(r)
}

type flowAdderctrl_2 interface{ add(n string) string }

type flowImplctrl_2 struct{ base string }

func (a flowImplctrl_2) add(n string) string {rt.P("fixture.go:161:25 flowImplctrl_2.add")
	return a.base + n
}

func ctrl_2() {rt.P("fixture.go:165:6 ctrl_2")
	var s flowAdderctrl_2 = flowImplctrl_2{base: "c10"}
	n := "c20"
	u := sourceString()
	_ = u
	r := s.add(n)
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_iface_receiver": flow_iface_receiver,
	"flow_iface_arg": flow_iface_arg,
	"flow_iface_receiver_string": flow_iface_receiver_string,
	"flow_iface_arg_string": flow_iface_arg_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
