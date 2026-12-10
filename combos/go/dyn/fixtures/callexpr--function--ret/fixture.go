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

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:22:6 ctxRfE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__reflect_call(x, y)
	return r
}

func flow_call_first__reflect_call() {rt.P("fixture.go:31:6 flow_call_first__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flowPickflow_call_first__reflect_method(a, b int) int {rt.P("fixture.go:40:6 flowPickflow_call_first__reflect_method")
	if rt.D() {
		return b
	}
	return a
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:49:15 ctxRmE.M")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__reflect_method(x, y)
	return r
}

func flow_call_first__reflect_method() {rt.P("fixture.go:58:6 flow_call_first__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flowPickflow_call_first__reflect_index(a, b int) int {rt.P("fixture.go:68:6 flowPickflow_call_first__reflect_index")
	if rt.D() {
		return b
	}
	return a
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:77:15 ctxRxE.M")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__reflect_index(x, y)
	return r
}

func flow_call_first__reflect_index() {rt.P("fixture.go:86:6 flow_call_first__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flowPickctrl_1__reflect_call(a, b int) int {rt.P("fixture.go:96:6 flowPickctrl_1__reflect_call")
	if rt.D() {
		return b
	}
	return a
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:103:6 ctxRfC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__reflect_call(x, y)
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

func flowPickctrl_1__reflect_method(a, b int) int {rt.P("fixture.go:121:6 flowPickctrl_1__reflect_method")
	if rt.D() {
		return b
	}
	return a
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:130:15 ctxRmC.M")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__reflect_method(x, y)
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

func flowPickctrl_1__reflect_index(a, b int) int {rt.P("fixture.go:149:6 flowPickctrl_1__reflect_index")
	if rt.D() {
		return b
	}
	return a
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:158:15 ctxRxC.M")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__reflect_index(x, y)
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
	"flow_call_first__reflect_call": flow_call_first__reflect_call,
	"flow_call_first__reflect_method": flow_call_first__reflect_method,
	"flow_call_first__reflect_index": flow_call_first__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
