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

func ctxRfE(ctxSrc int) {rt.P("fixture.go:24:6 ctxRfE")
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__reflect_call(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__reflect_call(x, y, z)
	}
	sink(r)
}

func flow_param_result__reflect_call() {rt.P("fixture.go:35:6 flow_param_result__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flowPick_flow_param_result__reflect_method(a, b int, rest ...int) (r int) {rt.P("fixture.go:42:6 flowPick_flow_param_result__reflect_method")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:53:15 ctxRmE.M")
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__reflect_method(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__reflect_method(x, y, z)
	}
	sink(r)
}

func flow_param_result__reflect_method() {rt.P("fixture.go:64:6 flow_param_result__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowPick_flow_param_result__reflect_index(a, b int, rest ...int) (r int) {rt.P("fixture.go:72:6 flowPick_flow_param_result__reflect_index")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:83:15 ctxRxE.M")
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__reflect_index(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__reflect_index(x, y, z)
	}
	sink(r)
}

func flow_param_result__reflect_index() {rt.P("fixture.go:94:6 flow_param_result__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowPick_ctrl_1__reflect_call(a, b int, rest ...int) (r int) {rt.P("fixture.go:102:6 flowPick_ctrl_1__reflect_call")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:111:6 ctxRfC")
	x := 10
	y := ctxSrc
	z := 30
	r := flowPick_ctrl_1__reflect_call(x, y)
	if rt.D() {
		r = flowPick_ctrl_1__reflect_call(x, y, z)
	}
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:122:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flowPick_ctrl_1__reflect_method(a, b int, rest ...int) (r int) {rt.P("fixture.go:129:6 flowPick_ctrl_1__reflect_method")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:140:15 ctxRmC.M")
	x := 10
	y := ctxSrc
	z := 30
	r := flowPick_ctrl_1__reflect_method(x, y)
	if rt.D() {
		r = flowPick_ctrl_1__reflect_method(x, y, z)
	}
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:151:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowPick_ctrl_1__reflect_index(a, b int, rest ...int) (r int) {rt.P("fixture.go:159:6 flowPick_ctrl_1__reflect_index")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:170:15 ctxRxC.M")
	x := 10
	y := ctxSrc
	z := 30
	r := flowPick_ctrl_1__reflect_index(x, y)
	if rt.D() {
		r = flowPick_ctrl_1__reflect_index(x, y, z)
	}
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:181:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowPick_flow_param_result_string__reflect_call(a, b string, rest ...string) (r string) {rt.P("fixture.go:189:6 flowPick_flow_param_result_string__reflect_call")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:198:6 ctxRfSE")
	x := ctxSrc
	y := "c20"
	z := "c30"
	r := flowPick_flow_param_result_string__reflect_call(x, y)
	if rt.D() {
		r = flowPick_flow_param_result_string__reflect_call(x, y, z)
	}
	sinkString(r)
}

func flow_param_result_string__reflect_call() {rt.P("fixture.go:209:6 flow_param_result_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flowPick_flow_param_result_string__reflect_method(a, b string, rest ...string) (r string) {rt.P("fixture.go:216:6 flowPick_flow_param_result_string__reflect_method")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:227:16 ctxRmSE.M")
	x := ctxSrc
	y := "c20"
	z := "c30"
	r := flowPick_flow_param_result_string__reflect_method(x, y)
	if rt.D() {
		r = flowPick_flow_param_result_string__reflect_method(x, y, z)
	}
	sinkString(r)
}

func flow_param_result_string__reflect_method() {rt.P("fixture.go:238:6 flow_param_result_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowPick_flow_param_result_string__reflect_index(a, b string, rest ...string) (r string) {rt.P("fixture.go:246:6 flowPick_flow_param_result_string__reflect_index")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:257:16 ctxRxSE.M")
	x := ctxSrc
	y := "c20"
	z := "c30"
	r := flowPick_flow_param_result_string__reflect_index(x, y)
	if rt.D() {
		r = flowPick_flow_param_result_string__reflect_index(x, y, z)
	}
	sinkString(r)
}

func flow_param_result_string__reflect_index() {rt.P("fixture.go:268:6 flow_param_result_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowPick_ctrl_2__reflect_call(a, b string, rest ...string) (r string) {rt.P("fixture.go:276:6 flowPick_ctrl_2__reflect_call")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:285:6 ctxRfSC")
	x := "c10"
	y := ctxSrc
	z := "c30"
	r := flowPick_ctrl_2__reflect_call(x, y)
	if rt.D() {
		r = flowPick_ctrl_2__reflect_call(x, y, z)
	}
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:296:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flowPick_ctrl_2__reflect_method(a, b string, rest ...string) (r string) {rt.P("fixture.go:303:6 flowPick_ctrl_2__reflect_method")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:314:16 ctxRmSC.M")
	x := "c10"
	y := ctxSrc
	z := "c30"
	r := flowPick_ctrl_2__reflect_method(x, y)
	if rt.D() {
		r = flowPick_ctrl_2__reflect_method(x, y, z)
	}
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:325:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowPick_ctrl_2__reflect_index(a, b string, rest ...string) (r string) {rt.P("fixture.go:333:6 flowPick_ctrl_2__reflect_index")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:344:16 ctxRxSC.M")
	x := "c10"
	y := ctxSrc
	z := "c30"
	r := flowPick_ctrl_2__reflect_index(x, y)
	if rt.D() {
		r = flowPick_ctrl_2__reflect_index(x, y, z)
	}
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:355:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_param_result__reflect_call": flow_param_result__reflect_call,
	"flow_param_result__reflect_method": flow_param_result__reflect_method,
	"flow_param_result__reflect_index": flow_param_result__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_param_result_string__reflect_call": flow_param_result_string__reflect_call,
	"flow_param_result_string__reflect_method": flow_param_result_string__reflect_method,
	"flow_param_result_string__reflect_index": flow_param_result_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
