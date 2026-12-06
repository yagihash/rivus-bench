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

type Base struct {
	n int
}

func (b Base) Name() int {rt.P("fixture.go:23:15 Base.Name")
	rt.T(7)
	return 1
}

func (b *Base) Bump() {rt.P("fixture.go:28:16 Base.Bump")
	rt.T(8)
	b.n++
}

// Wrapper reaches Base's field and methods without naming Base: they are promoted.
type Wrapper struct {
	Base
	extra int
}

// Over declares its own Name, which hides the promoted one; Base.Name is still reachable.
type Over struct {
	Base
}

func (o Over) Name() int {rt.P("fixture.go:44:15 Over.Name")
	rt.T(9)
	return 2
}

func fixture() {rt.P("fixture.go:49:6 fixture")
	rt.T(1)
	t := T{1}
	// T.Get is a function whose first parameter is the receiver.
	f := T.Get
	if rt.D() {
		t.n = 2
	}
	n := f(t)
	rt.T(10 + n)
	(*T).Inc(&t)
	rt.T(10 + t.n)
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowAcc_flow_expr_receiver struct{ base int }

func (a flowAcc_flow_expr_receiver) add(n int) int {rt.P("fixture.go:68:37 flowAcc_flow_expr_receiver.add")
	return a.base + n
}

func flow_expr_receiver() {rt.P("fixture.go:72:6 flow_expr_receiver")
	acc := flowAcc_flow_expr_receiver{base: source()}
	f := flowAcc_flow_expr_receiver.add
	n := 20
	u := 30
	_ = u
	r := f(acc, n)
	sink(r)
}

type flowAcc_flow_expr_arg struct{ base int }

func (a flowAcc_flow_expr_arg) add(n int) int {rt.P("fixture.go:84:32 flowAcc_flow_expr_arg.add")
	return a.base + n
}

func flow_expr_arg() {rt.P("fixture.go:88:6 flow_expr_arg")
	acc := flowAcc_flow_expr_arg{base: 10}
	f := flowAcc_flow_expr_arg.add
	n := source()
	u := 30
	_ = u
	r := f(acc, n)
	sink(r)
}

type flowAcc_flow_expr_receiver_string struct{ base string }

func (a flowAcc_flow_expr_receiver_string) add(n string) string {rt.P("fixture.go:100:44 flowAcc_flow_expr_receiver_string.add")
	return a.base + n
}

func flow_expr_receiver_string() {rt.P("fixture.go:104:6 flow_expr_receiver_string")
	acc := flowAcc_flow_expr_receiver_string{base: sourceString()}
	f := flowAcc_flow_expr_receiver_string.add
	n := "c20"
	u := "c30"
	_ = u
	r := f(acc, n)
	sinkString(r)
}

type flowAcc_flow_expr_arg_string struct{ base string }

func (a flowAcc_flow_expr_arg_string) add(n string) string {rt.P("fixture.go:116:39 flowAcc_flow_expr_arg_string.add")
	return a.base + n
}

func flow_expr_arg_string() {rt.P("fixture.go:120:6 flow_expr_arg_string")
	acc := flowAcc_flow_expr_arg_string{base: "c10"}
	f := flowAcc_flow_expr_arg_string.add
	n := sourceString()
	u := "c30"
	_ = u
	r := f(acc, n)
	sinkString(r)
}

type flowAcc_ctrl_1 struct{ base int }

func (a flowAcc_ctrl_1) add(n int) int {rt.P("fixture.go:132:25 flowAcc_ctrl_1.add")
	return a.base + n
}

func ctrl_1() {rt.P("fixture.go:136:6 ctrl_1")
	acc := flowAcc_ctrl_1{base: 10}
	f := flowAcc_ctrl_1.add
	n := 20
	u := source()
	_ = u
	r := f(acc, n)
	sink(r)
}

type flowAcc_ctrl_2 struct{ base string }

func (a flowAcc_ctrl_2) add(n string) string {rt.P("fixture.go:148:25 flowAcc_ctrl_2.add")
	return a.base + n
}

func ctrl_2() {rt.P("fixture.go:152:6 ctrl_2")
	acc := flowAcc_ctrl_2{base: "c10"}
	f := flowAcc_ctrl_2.add
	n := "c20"
	u := sourceString()
	_ = u
	r := f(acc, n)
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_expr_receiver": flow_expr_receiver,
	"flow_expr_arg": flow_expr_arg,
	"flow_expr_receiver_string": flow_expr_receiver_string,
	"flow_expr_arg_string": flow_expr_arg_string,
	"ctrl_1": ctrl_1,
	"ctrl_2": ctrl_2,
}
