package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowPickflow_call_first__reflect_call(a, b int) int {rt.P("fixture.go:15:6 flowPickflow_call_first__reflect_call")
	if rt.D() {
		return b
	}
	return a
}

func ctxRfE(ctxSrc int) {rt.P("fixture.go:22:6 ctxRfE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__reflect_call(x, y)
	sink(r)
}

func flow_call_first__reflect_call() {rt.P("fixture.go:31:6 flow_call_first__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flowPickflow_call_first__reflect_method(a, b int) int {rt.P("fixture.go:38:6 flowPickflow_call_first__reflect_method")
	if rt.D() {
		return b
	}
	return a
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:47:15 ctxRmE.M")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__reflect_method(x, y)
	sink(r)
}

func flow_call_first__reflect_method() {rt.P("fixture.go:56:6 flow_call_first__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowPickflow_call_first__reflect_index(a, b int) int {rt.P("fixture.go:64:6 flowPickflow_call_first__reflect_index")
	if rt.D() {
		return b
	}
	return a
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:73:15 ctxRxE.M")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__reflect_index(x, y)
	sink(r)
}

func flow_call_first__reflect_index() {rt.P("fixture.go:82:6 flow_call_first__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowPickctrl_1__reflect_call(a, b int) int {rt.P("fixture.go:90:6 flowPickctrl_1__reflect_call")
	if rt.D() {
		return b
	}
	return a
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:97:6 ctxRfC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__reflect_call(x, y)
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:106:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flowPickctrl_1__reflect_method(a, b int) int {rt.P("fixture.go:113:6 flowPickctrl_1__reflect_method")
	if rt.D() {
		return b
	}
	return a
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:122:15 ctxRmC.M")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__reflect_method(x, y)
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:131:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowPickctrl_1__reflect_index(a, b int) int {rt.P("fixture.go:139:6 flowPickctrl_1__reflect_index")
	if rt.D() {
		return b
	}
	return a
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:148:15 ctxRxC.M")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__reflect_index(x, y)
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:157:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowPickflow_call_first_string__reflect_call(a, b string) string {rt.P("fixture.go:165:6 flowPickflow_call_first_string__reflect_call")
	if rt.D() {
		return b
	}
	return a
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:172:6 ctxRfSE")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := flowPickflow_call_first_string__reflect_call(x, y)
	sinkString(r)
}

func flow_call_first_string__reflect_call() {rt.P("fixture.go:181:6 flow_call_first_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flowPickflow_call_first_string__reflect_method(a, b string) string {rt.P("fixture.go:188:6 flowPickflow_call_first_string__reflect_method")
	if rt.D() {
		return b
	}
	return a
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:197:16 ctxRmSE.M")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := flowPickflow_call_first_string__reflect_method(x, y)
	sinkString(r)
}

func flow_call_first_string__reflect_method() {rt.P("fixture.go:206:6 flow_call_first_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowPickflow_call_first_string__reflect_index(a, b string) string {rt.P("fixture.go:214:6 flowPickflow_call_first_string__reflect_index")
	if rt.D() {
		return b
	}
	return a
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:223:16 ctxRxSE.M")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := flowPickflow_call_first_string__reflect_index(x, y)
	sinkString(r)
}

func flow_call_first_string__reflect_index() {rt.P("fixture.go:232:6 flow_call_first_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowPickctrl_2__reflect_call(a, b string) string {rt.P("fixture.go:240:6 flowPickctrl_2__reflect_call")
	if rt.D() {
		return b
	}
	return a
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:247:6 ctxRfSC")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := flowPickctrl_2__reflect_call(x, y)
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:256:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flowPickctrl_2__reflect_method(a, b string) string {rt.P("fixture.go:263:6 flowPickctrl_2__reflect_method")
	if rt.D() {
		return b
	}
	return a
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:272:16 ctxRmSC.M")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := flowPickctrl_2__reflect_method(x, y)
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:281:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowPickctrl_2__reflect_index(a, b string) string {rt.P("fixture.go:289:6 flowPickctrl_2__reflect_index")
	if rt.D() {
		return b
	}
	return a
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:298:16 ctxRxSC.M")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := flowPickctrl_2__reflect_index(x, y)
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:307:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_call_first__reflect_call": flow_call_first__reflect_call,
	"flow_call_first__reflect_method": flow_call_first__reflect_method,
	"flow_call_first__reflect_index": flow_call_first__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_call_first_string__reflect_call": flow_call_first_string__reflect_call,
	"flow_call_first_string__reflect_method": flow_call_first_string__reflect_method,
	"flow_call_first_string__reflect_index": flow_call_first_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
