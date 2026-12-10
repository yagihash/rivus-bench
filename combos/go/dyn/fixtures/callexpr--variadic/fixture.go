package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowSumflow_variadic_first__reflect_call(xs ...int) int {rt.P("fixture.go:15:6 flowSumflow_variadic_first__reflect_call")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxRfE(ctxSrc int) {rt.P("fixture.go:22:6 ctxRfE")
	x := ctxSrc
	y := 20
	s := []int{30, 0}
	u := 40
	_ = u
	r := flowSumflow_variadic_first__reflect_call(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first__reflect_call(s...)
	}
	sink(r)
}

func flow_variadic_first__reflect_call() {rt.P("fixture.go:35:6 flow_variadic_first__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flowSumflow_variadic_first__reflect_method(xs ...int) int {rt.P("fixture.go:42:6 flowSumflow_variadic_first__reflect_method")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:51:15 ctxRmE.M")
	x := ctxSrc
	y := 20
	s := []int{30, 0}
	u := 40
	_ = u
	r := flowSumflow_variadic_first__reflect_method(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first__reflect_method(s...)
	}
	sink(r)
}

func flow_variadic_first__reflect_method() {rt.P("fixture.go:64:6 flow_variadic_first__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowSumflow_variadic_first__reflect_index(xs ...int) int {rt.P("fixture.go:72:6 flowSumflow_variadic_first__reflect_index")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:81:15 ctxRxE.M")
	x := ctxSrc
	y := 20
	s := []int{30, 0}
	u := 40
	_ = u
	r := flowSumflow_variadic_first__reflect_index(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first__reflect_index(s...)
	}
	sink(r)
}

func flow_variadic_first__reflect_index() {rt.P("fixture.go:94:6 flow_variadic_first__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowSumctrl_1__reflect_call(xs ...int) int {rt.P("fixture.go:102:6 flowSumctrl_1__reflect_call")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:109:6 ctxRfC")
	x := 10
	y := 20
	s := []int{30, 0}
	u := ctxSrc
	_ = u
	r := flowSumctrl_1__reflect_call(x, y)
	if rt.D() {
		r = flowSumctrl_1__reflect_call(s...)
	}
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:122:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flowSumctrl_1__reflect_method(xs ...int) int {rt.P("fixture.go:129:6 flowSumctrl_1__reflect_method")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:138:15 ctxRmC.M")
	x := 10
	y := 20
	s := []int{30, 0}
	u := ctxSrc
	_ = u
	r := flowSumctrl_1__reflect_method(x, y)
	if rt.D() {
		r = flowSumctrl_1__reflect_method(s...)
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

func flowSumctrl_1__reflect_index(xs ...int) int {rt.P("fixture.go:159:6 flowSumctrl_1__reflect_index")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:168:15 ctxRxC.M")
	x := 10
	y := 20
	s := []int{30, 0}
	u := ctxSrc
	_ = u
	r := flowSumctrl_1__reflect_index(x, y)
	if rt.D() {
		r = flowSumctrl_1__reflect_index(s...)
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

func flowSumflow_variadic_first_string__reflect_call(xs ...string) string {rt.P("fixture.go:189:6 flowSumflow_variadic_first_string__reflect_call")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:196:6 ctxRfSE")
	x := ctxSrc
	y := "c20"
	s := []string{"c30", ""}
	u := "c40"
	_ = u
	r := flowSumflow_variadic_first_string__reflect_call(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first_string__reflect_call(s...)
	}
	sinkString(r)
}

func flow_variadic_first_string__reflect_call() {rt.P("fixture.go:209:6 flow_variadic_first_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flowSumflow_variadic_first_string__reflect_method(xs ...string) string {rt.P("fixture.go:216:6 flowSumflow_variadic_first_string__reflect_method")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:225:16 ctxRmSE.M")
	x := ctxSrc
	y := "c20"
	s := []string{"c30", ""}
	u := "c40"
	_ = u
	r := flowSumflow_variadic_first_string__reflect_method(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first_string__reflect_method(s...)
	}
	sinkString(r)
}

func flow_variadic_first_string__reflect_method() {rt.P("fixture.go:238:6 flow_variadic_first_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowSumflow_variadic_first_string__reflect_index(xs ...string) string {rt.P("fixture.go:246:6 flowSumflow_variadic_first_string__reflect_index")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:255:16 ctxRxSE.M")
	x := ctxSrc
	y := "c20"
	s := []string{"c30", ""}
	u := "c40"
	_ = u
	r := flowSumflow_variadic_first_string__reflect_index(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first_string__reflect_index(s...)
	}
	sinkString(r)
}

func flow_variadic_first_string__reflect_index() {rt.P("fixture.go:268:6 flow_variadic_first_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowSumctrl_2__reflect_call(xs ...string) string {rt.P("fixture.go:276:6 flowSumctrl_2__reflect_call")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:283:6 ctxRfSC")
	x := "c10"
	y := "c20"
	s := []string{"c30", ""}
	u := ctxSrc
	_ = u
	r := flowSumctrl_2__reflect_call(x, y)
	if rt.D() {
		r = flowSumctrl_2__reflect_call(s...)
	}
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:296:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flowSumctrl_2__reflect_method(xs ...string) string {rt.P("fixture.go:303:6 flowSumctrl_2__reflect_method")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:312:16 ctxRmSC.M")
	x := "c10"
	y := "c20"
	s := []string{"c30", ""}
	u := ctxSrc
	_ = u
	r := flowSumctrl_2__reflect_method(x, y)
	if rt.D() {
		r = flowSumctrl_2__reflect_method(s...)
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

func flowSumctrl_2__reflect_index(xs ...string) string {rt.P("fixture.go:333:6 flowSumctrl_2__reflect_index")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:342:16 ctxRxSC.M")
	x := "c10"
	y := "c20"
	s := []string{"c30", ""}
	u := ctxSrc
	_ = u
	r := flowSumctrl_2__reflect_index(x, y)
	if rt.D() {
		r = flowSumctrl_2__reflect_index(s...)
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
	"flow_variadic_first__reflect_call": flow_variadic_first__reflect_call,
	"flow_variadic_first__reflect_method": flow_variadic_first__reflect_method,
	"flow_variadic_first__reflect_index": flow_variadic_first__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_variadic_first_string__reflect_call": flow_variadic_first_string__reflect_call,
	"flow_variadic_first_string__reflect_method": flow_variadic_first_string__reflect_method,
	"flow_variadic_first_string__reflect_index": flow_variadic_first_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
