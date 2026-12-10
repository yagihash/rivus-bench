package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowPickflow_return_named__reflect_call(a, b int) (r int) {rt.P("fixture.go:15:6 flowPickflow_return_named__reflect_call")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:23:6 ctxRfE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_return_named__reflect_call(x, y)
	return r
}

func flow_return_named__reflect_call() {rt.P("fixture.go:32:6 flow_return_named__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flowPickflow_return_named__reflect_method(a, b int) (r int) {rt.P("fixture.go:41:6 flowPickflow_return_named__reflect_method")
	r = a
	if rt.D() {
		return b
	}
	return
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:51:15 ctxRmE.M")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_return_named__reflect_method(x, y)
	return r
}

func flow_return_named__reflect_method() {rt.P("fixture.go:60:6 flow_return_named__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flowPickflow_return_named__reflect_index(a, b int) (r int) {rt.P("fixture.go:70:6 flowPickflow_return_named__reflect_index")
	r = a
	if rt.D() {
		return b
	}
	return
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:80:15 ctxRxE.M")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_return_named__reflect_index(x, y)
	return r
}

func flow_return_named__reflect_index() {rt.P("fixture.go:89:6 flow_return_named__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flowPickctrl_1__reflect_call(a, b int) (r int) {rt.P("fixture.go:99:6 flowPickctrl_1__reflect_call")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:107:6 ctxRfC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__reflect_call(x, y)
	return r
}

func ctrl_1__reflect_call() {rt.P("fixture.go:116:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flowPickctrl_1__reflect_method(a, b int) (r int) {rt.P("fixture.go:125:6 flowPickctrl_1__reflect_method")
	r = a
	if rt.D() {
		return b
	}
	return
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:135:15 ctxRmC.M")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__reflect_method(x, y)
	return r
}

func ctrl_1__reflect_method() {rt.P("fixture.go:144:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flowPickctrl_1__reflect_index(a, b int) (r int) {rt.P("fixture.go:154:6 flowPickctrl_1__reflect_index")
	r = a
	if rt.D() {
		return b
	}
	return
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:164:15 ctxRxC.M")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__reflect_index(x, y)
	return r
}

func ctrl_1__reflect_index() {rt.P("fixture.go:173:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_return_named__reflect_call": flow_return_named__reflect_call,
	"flow_return_named__reflect_method": flow_return_named__reflect_method,
	"flow_return_named__reflect_index": flow_return_named__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
