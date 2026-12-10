package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowAcc_flow_expr_receiver__reflect_call struct{ base int }

func (a flowAcc_flow_expr_receiver__reflect_call) add(n int) int {rt.P("fixture.go:17:51 flowAcc_flow_expr_receiver__reflect_call.add")
	return a.base + n
}

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:21:6 ctxRfE")
	acc := flowAcc_flow_expr_receiver__reflect_call{base: ctxSrc}
	f := flowAcc_flow_expr_receiver__reflect_call.add
	n := 20
	u := 30
	_ = u
	r := f(acc, n)
	return r
}

func flow_expr_receiver__reflect_call() {rt.P("fixture.go:31:6 flow_expr_receiver__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowAcc_flow_expr_receiver__reflect_method struct{ base int }

func (a flowAcc_flow_expr_receiver__reflect_method) add(n int) int {rt.P("fixture.go:42:53 flowAcc_flow_expr_receiver__reflect_method.add")
	return a.base + n
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:48:15 ctxRmE.M")
	acc := flowAcc_flow_expr_receiver__reflect_method{base: ctxSrc}
	f := flowAcc_flow_expr_receiver__reflect_method.add
	n := 20
	u := 30
	_ = u
	r := f(acc, n)
	return r
}

func flow_expr_receiver__reflect_method() {rt.P("fixture.go:58:6 flow_expr_receiver__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowAcc_flow_expr_receiver__reflect_index struct{ base int }

func (a flowAcc_flow_expr_receiver__reflect_index) add(n int) int {rt.P("fixture.go:70:52 flowAcc_flow_expr_receiver__reflect_index.add")
	return a.base + n
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:76:15 ctxRxE.M")
	acc := flowAcc_flow_expr_receiver__reflect_index{base: ctxSrc}
	f := flowAcc_flow_expr_receiver__reflect_index.add
	n := 20
	u := 30
	_ = u
	r := f(acc, n)
	return r
}

func flow_expr_receiver__reflect_index() {rt.P("fixture.go:86:6 flow_expr_receiver__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowAcc_ctrl_1__reflect_call struct{ base int }

func (a flowAcc_ctrl_1__reflect_call) add(n int) int {rt.P("fixture.go:98:39 flowAcc_ctrl_1__reflect_call.add")
	return a.base + n
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:102:6 ctxRfC")
	acc := flowAcc_ctrl_1__reflect_call{base: 10}
	f := flowAcc_ctrl_1__reflect_call.add
	n := 20
	u := ctxSrc
	_ = u
	r := f(acc, n)
	return r
}

func ctrl_1__reflect_call() {rt.P("fixture.go:112:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowAcc_ctrl_1__reflect_method struct{ base int }

func (a flowAcc_ctrl_1__reflect_method) add(n int) int {rt.P("fixture.go:123:41 flowAcc_ctrl_1__reflect_method.add")
	return a.base + n
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:129:15 ctxRmC.M")
	acc := flowAcc_ctrl_1__reflect_method{base: 10}
	f := flowAcc_ctrl_1__reflect_method.add
	n := 20
	u := ctxSrc
	_ = u
	r := f(acc, n)
	return r
}

func ctrl_1__reflect_method() {rt.P("fixture.go:139:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowAcc_ctrl_1__reflect_index struct{ base int }

func (a flowAcc_ctrl_1__reflect_index) add(n int) int {rt.P("fixture.go:151:40 flowAcc_ctrl_1__reflect_index.add")
	return a.base + n
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:157:15 ctxRxC.M")
	acc := flowAcc_ctrl_1__reflect_index{base: 10}
	f := flowAcc_ctrl_1__reflect_index.add
	n := 20
	u := ctxSrc
	_ = u
	r := f(acc, n)
	return r
}

func ctrl_1__reflect_index() {rt.P("fixture.go:167:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_expr_receiver__reflect_call": flow_expr_receiver__reflect_call,
	"flow_expr_receiver__reflect_method": flow_expr_receiver__reflect_method,
	"flow_expr_receiver__reflect_index": flow_expr_receiver__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
