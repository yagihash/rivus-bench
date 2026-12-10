package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowAcc_flow_bound_receiver__reflect_call struct{ base int }

func (a flowAcc_flow_bound_receiver__reflect_call) add(n int) int {rt.P("fixture.go:17:52 flowAcc_flow_bound_receiver__reflect_call.add")
	return a.base + n
}

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:21:6 ctxRfE")
	acc := flowAcc_flow_bound_receiver__reflect_call{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	return r
}

func flow_bound_receiver__reflect_call() {rt.P("fixture.go:30:6 flow_bound_receiver__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowAcc_flow_bound_receiver__reflect_method struct{ base int }

func (a flowAcc_flow_bound_receiver__reflect_method) add(n int) int {rt.P("fixture.go:41:54 flowAcc_flow_bound_receiver__reflect_method.add")
	return a.base + n
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:47:15 ctxRmE.M")
	acc := flowAcc_flow_bound_receiver__reflect_method{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	return r
}

func flow_bound_receiver__reflect_method() {rt.P("fixture.go:56:6 flow_bound_receiver__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowAcc_flow_bound_receiver__reflect_index struct{ base int }

func (a flowAcc_flow_bound_receiver__reflect_index) add(n int) int {rt.P("fixture.go:68:53 flowAcc_flow_bound_receiver__reflect_index.add")
	return a.base + n
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:74:15 ctxRxE.M")
	acc := flowAcc_flow_bound_receiver__reflect_index{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	return r
}

func flow_bound_receiver__reflect_index() {rt.P("fixture.go:83:6 flow_bound_receiver__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowAcc_ctrl_1__reflect_call struct{ base int }

func (a flowAcc_ctrl_1__reflect_call) add(n int) int {rt.P("fixture.go:95:39 flowAcc_ctrl_1__reflect_call.add")
	return a.base + n
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:99:6 ctxRfC")
	acc := flowAcc_ctrl_1__reflect_call{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	return r
}

func ctrl_1__reflect_call() {rt.P("fixture.go:108:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowAcc_ctrl_1__reflect_method struct{ base int }

func (a flowAcc_ctrl_1__reflect_method) add(n int) int {rt.P("fixture.go:119:41 flowAcc_ctrl_1__reflect_method.add")
	return a.base + n
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:125:15 ctxRmC.M")
	acc := flowAcc_ctrl_1__reflect_method{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	return r
}

func ctrl_1__reflect_method() {rt.P("fixture.go:134:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowAcc_ctrl_1__reflect_index struct{ base int }

func (a flowAcc_ctrl_1__reflect_index) add(n int) int {rt.P("fixture.go:146:40 flowAcc_ctrl_1__reflect_index.add")
	return a.base + n
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:152:15 ctxRxC.M")
	acc := flowAcc_ctrl_1__reflect_index{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	return r
}

func ctrl_1__reflect_index() {rt.P("fixture.go:161:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_bound_receiver__reflect_call": flow_bound_receiver__reflect_call,
	"flow_bound_receiver__reflect_method": flow_bound_receiver__reflect_method,
	"flow_bound_receiver__reflect_index": flow_bound_receiver__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
