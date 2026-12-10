package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowTflow_convert__reflect_call int

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:17:6 ctxRfE")
	x := ctxSrc
	u := 20
	_ = u
	r := flowTflow_convert__reflect_call(x)
	y := int(r)
	return y
}

func flow_convert__reflect_call() {rt.P("fixture.go:26:6 flow_convert__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowTflow_convert__reflect_method int

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:39:15 ctxRmE.M")
	x := ctxSrc
	u := 20
	_ = u
	r := flowTflow_convert__reflect_method(x)
	y := int(r)
	return y
}

func flow_convert__reflect_method() {rt.P("fixture.go:48:6 flow_convert__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowTflow_convert__reflect_index int

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:62:15 ctxRxE.M")
	x := ctxSrc
	u := 20
	_ = u
	r := flowTflow_convert__reflect_index(x)
	y := int(r)
	return y
}

func flow_convert__reflect_index() {rt.P("fixture.go:71:6 flow_convert__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowTctrl_1__reflect_call int

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:83:6 ctxRfC")
	x := 10
	u := ctxSrc
	_ = u
	r := flowTctrl_1__reflect_call(x)
	y := int(r)
	return y
}

func ctrl_1__reflect_call() {rt.P("fixture.go:92:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowTctrl_1__reflect_method int

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:105:15 ctxRmC.M")
	x := 10
	u := ctxSrc
	_ = u
	r := flowTctrl_1__reflect_method(x)
	y := int(r)
	return y
}

func ctrl_1__reflect_method() {rt.P("fixture.go:114:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowTctrl_1__reflect_index int

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:128:15 ctxRxC.M")
	x := 10
	u := ctxSrc
	_ = u
	r := flowTctrl_1__reflect_index(x)
	y := int(r)
	return y
}

func ctrl_1__reflect_index() {rt.P("fixture.go:137:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_convert__reflect_call": flow_convert__reflect_call,
	"flow_convert__reflect_method": flow_convert__reflect_method,
	"flow_convert__reflect_index": flow_convert__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
