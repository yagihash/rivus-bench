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
	t := T{1}
	// t.Inc() takes &t: a call with a pointer receiver on an addressable value.
	if rt.D() {
		t.Inc()
	}
	n := t.Get()
	rt.T(100 + n)
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowAccflow_method_receiver struct{ base int }

func (a flowAccflow_method_receiver) add(n int) int {rt.P("fixture.go:74:38 flowAccflow_method_receiver.add")
	return a.base + n
}

func flow_method_receiver() {rt.P("fixture.go:78:6 flow_method_receiver")
	acc := flowAccflow_method_receiver{base: source()}
	n := 20
	u := 30
	_ = u
	r := acc.add(n)
	sink(r)
}

type flowAccflow_method_arg struct{ base int }

func (a flowAccflow_method_arg) add(n int) int {rt.P("fixture.go:89:33 flowAccflow_method_arg.add")
	return a.base + n
}

func flow_method_arg() {rt.P("fixture.go:93:6 flow_method_arg")
	acc := flowAccflow_method_arg{base: 10}
	n := source()
	u := 30
	_ = u
	r := acc.add(n)
	sink(r)
}

type flowAccflow_method_receiver_string struct{ base string }

func (a flowAccflow_method_receiver_string) add(n string) string {rt.P("fixture.go:104:45 flowAccflow_method_receiver_string.add")
	return a.base + n
}

func flow_method_receiver_string() {rt.P("fixture.go:108:6 flow_method_receiver_string")
	acc := flowAccflow_method_receiver_string{base: sourceString()}
	n := "c20"
	u := "c30"
	_ = u
	r := acc.add(n)
	sinkString(r)
}

type flowAccflow_method_arg_string struct{ base string }

func (a flowAccflow_method_arg_string) add(n string) string {rt.P("fixture.go:119:40 flowAccflow_method_arg_string.add")
	return a.base + n
}

func flow_method_arg_string() {rt.P("fixture.go:123:6 flow_method_arg_string")
	acc := flowAccflow_method_arg_string{base: "c10"}
	n := sourceString()
	u := "c30"
	_ = u
	r := acc.add(n)
	sinkString(r)
}

type flowAccctrl_1 struct{ base int }

func (a flowAccctrl_1) add(n int) int {rt.P("fixture.go:134:24 flowAccctrl_1.add")
	return a.base + n
}

func ctrl_1() {rt.P("fixture.go:138:6 ctrl_1")
	acc := flowAccctrl_1{base: 10}
	n := 20
	u := source()
	_ = u
	r := acc.add(n)
	sink(r)
}

type flowAccctrl_2 struct{ base string }

func (a flowAccctrl_2) add(n string) string {rt.P("fixture.go:149:24 flowAccctrl_2.add")
	return a.base + n
}

func ctrl_2() {rt.P("fixture.go:153:6 ctrl_2")
	acc := flowAccctrl_2{base: "c10"}
	n := "c20"
	u := sourceString()
	_ = u
	r := acc.add(n)
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_method_receiver": flow_method_receiver,
	"flow_method_arg": flow_method_arg,
	"flow_method_receiver_string": flow_method_receiver_string,
	"flow_method_arg_string": flow_method_arg_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
