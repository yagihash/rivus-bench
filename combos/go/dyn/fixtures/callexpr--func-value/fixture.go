package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowPickflow_value_first__reflect_call(a, b int) int {rt.P("fixture.go:15:6 flowPickflow_value_first__reflect_call")
	if rt.D() {
		return b
	}
	return a
}

func ctxRfE(ctxSrc int) {rt.P("fixture.go:22:6 ctxRfE")
	f := flowPickflow_value_first__reflect_call
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := f(x, y)
	sink(r)
}

func flow_value_first__reflect_call() {rt.P("fixture.go:32:6 flow_value_first__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flowPickflow_value_first__reflect_method(a, b int) int {rt.P("fixture.go:39:6 flowPickflow_value_first__reflect_method")
	if rt.D() {
		return b
	}
	return a
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:48:15 ctxRmE.M")
	f := flowPickflow_value_first__reflect_method
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := f(x, y)
	sink(r)
}

func flow_value_first__reflect_method() {rt.P("fixture.go:58:6 flow_value_first__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowPickflow_value_first__reflect_index(a, b int) int {rt.P("fixture.go:66:6 flowPickflow_value_first__reflect_index")
	if rt.D() {
		return b
	}
	return a
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:75:15 ctxRxE.M")
	f := flowPickflow_value_first__reflect_index
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := f(x, y)
	sink(r)
}

func flow_value_first__reflect_index() {rt.P("fixture.go:85:6 flow_value_first__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowPickctrl_1__reflect_call(a, b int) int {rt.P("fixture.go:93:6 flowPickctrl_1__reflect_call")
	if rt.D() {
		return b
	}
	return a
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:100:6 ctxRfC")
	f := flowPickctrl_1__reflect_call
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := f(x, y)
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:110:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flowPickctrl_1__reflect_method(a, b int) int {rt.P("fixture.go:117:6 flowPickctrl_1__reflect_method")
	if rt.D() {
		return b
	}
	return a
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:126:15 ctxRmC.M")
	f := flowPickctrl_1__reflect_method
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := f(x, y)
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:136:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowPickctrl_1__reflect_index(a, b int) int {rt.P("fixture.go:144:6 flowPickctrl_1__reflect_index")
	if rt.D() {
		return b
	}
	return a
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:153:15 ctxRxC.M")
	f := flowPickctrl_1__reflect_index
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := f(x, y)
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:163:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowPickflow_value_first_string__reflect_call(a, b string) string {rt.P("fixture.go:171:6 flowPickflow_value_first_string__reflect_call")
	if rt.D() {
		return b
	}
	return a
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:178:6 ctxRfSE")
	f := flowPickflow_value_first_string__reflect_call
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := f(x, y)
	sinkString(r)
}

func flow_value_first_string__reflect_call() {rt.P("fixture.go:188:6 flow_value_first_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flowPickflow_value_first_string__reflect_method(a, b string) string {rt.P("fixture.go:195:6 flowPickflow_value_first_string__reflect_method")
	if rt.D() {
		return b
	}
	return a
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:204:16 ctxRmSE.M")
	f := flowPickflow_value_first_string__reflect_method
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := f(x, y)
	sinkString(r)
}

func flow_value_first_string__reflect_method() {rt.P("fixture.go:214:6 flow_value_first_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowPickflow_value_first_string__reflect_index(a, b string) string {rt.P("fixture.go:222:6 flowPickflow_value_first_string__reflect_index")
	if rt.D() {
		return b
	}
	return a
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:231:16 ctxRxSE.M")
	f := flowPickflow_value_first_string__reflect_index
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := f(x, y)
	sinkString(r)
}

func flow_value_first_string__reflect_index() {rt.P("fixture.go:241:6 flow_value_first_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowPickctrl_2__reflect_call(a, b string) string {rt.P("fixture.go:249:6 flowPickctrl_2__reflect_call")
	if rt.D() {
		return b
	}
	return a
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:256:6 ctxRfSC")
	f := flowPickctrl_2__reflect_call
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := f(x, y)
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:266:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flowPickctrl_2__reflect_method(a, b string) string {rt.P("fixture.go:273:6 flowPickctrl_2__reflect_method")
	if rt.D() {
		return b
	}
	return a
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:282:16 ctxRmSC.M")
	f := flowPickctrl_2__reflect_method
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := f(x, y)
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:292:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowPickctrl_2__reflect_index(a, b string) string {rt.P("fixture.go:300:6 flowPickctrl_2__reflect_index")
	if rt.D() {
		return b
	}
	return a
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:309:16 ctxRxSC.M")
	f := flowPickctrl_2__reflect_index
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := f(x, y)
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:319:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_value_first__reflect_call": flow_value_first__reflect_call,
	"flow_value_first__reflect_method": flow_value_first__reflect_method,
	"flow_value_first__reflect_index": flow_value_first__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_value_first_string__reflect_call": flow_value_first_string__reflect_call,
	"flow_value_first_string__reflect_method": flow_value_first_string__reflect_method,
	"flow_value_first_string__reflect_index": flow_value_first_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
