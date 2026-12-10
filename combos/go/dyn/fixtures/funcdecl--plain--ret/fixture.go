package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowPick_flow_param_result__reflect_call(a, b int, rest ...int) (r int) {rt.P("fixture.go:15:6 flowPick_flow_param_result__reflect_call")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:24:6 ctxRfE")
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__reflect_call(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__reflect_call(x, y, z)
	}
	return r
}

func flow_param_result__reflect_call() {rt.P("fixture.go:35:6 flow_param_result__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flowPick_flow_param_result__reflect_method(a, b int, rest ...int) (r int) {rt.P("fixture.go:44:6 flowPick_flow_param_result__reflect_method")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:55:15 ctxRmE.M")
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__reflect_method(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__reflect_method(x, y, z)
	}
	return r
}

func flow_param_result__reflect_method() {rt.P("fixture.go:66:6 flow_param_result__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flowPick_flow_param_result__reflect_index(a, b int, rest ...int) (r int) {rt.P("fixture.go:76:6 flowPick_flow_param_result__reflect_index")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:87:15 ctxRxE.M")
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__reflect_index(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__reflect_index(x, y, z)
	}
	return r
}

func flow_param_result__reflect_index() {rt.P("fixture.go:98:6 flow_param_result__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flowPick_ctrl_1__reflect_call(a, b int, rest ...int) (r int) {rt.P("fixture.go:108:6 flowPick_ctrl_1__reflect_call")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:117:6 ctxRfC")
	x := 10
	y := ctxSrc
	z := 30
	r := flowPick_ctrl_1__reflect_call(x, y)
	if rt.D() {
		r = flowPick_ctrl_1__reflect_call(x, y, z)
	}
	return r
}

func ctrl_1__reflect_call() {rt.P("fixture.go:128:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flowPick_ctrl_1__reflect_method(a, b int, rest ...int) (r int) {rt.P("fixture.go:137:6 flowPick_ctrl_1__reflect_method")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:148:15 ctxRmC.M")
	x := 10
	y := ctxSrc
	z := 30
	r := flowPick_ctrl_1__reflect_method(x, y)
	if rt.D() {
		r = flowPick_ctrl_1__reflect_method(x, y, z)
	}
	return r
}

func ctrl_1__reflect_method() {rt.P("fixture.go:159:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flowPick_ctrl_1__reflect_index(a, b int, rest ...int) (r int) {rt.P("fixture.go:169:6 flowPick_ctrl_1__reflect_index")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:180:15 ctxRxC.M")
	x := 10
	y := ctxSrc
	z := 30
	r := flowPick_ctrl_1__reflect_index(x, y)
	if rt.D() {
		r = flowPick_ctrl_1__reflect_index(x, y, z)
	}
	return r
}

func ctrl_1__reflect_index() {rt.P("fixture.go:191:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_param_result__reflect_call": flow_param_result__reflect_call,
	"flow_param_result__reflect_method": flow_param_result__reflect_method,
	"flow_param_result__reflect_index": flow_param_result__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
