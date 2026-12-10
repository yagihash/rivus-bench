package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowNum_flow_defined_receiver__reflect_call int

func (n flowNum_flow_defined_receiver__reflect_call) val() int {rt.P("fixture.go:17:54 flowNum_flow_defined_receiver__reflect_call.val")
	return int(n)
}

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:21:6 ctxRfE")
	x := ctxSrc
	u := 20
	_ = u
	n := flowNum_flow_defined_receiver__reflect_call(x)
	r := n.val()
	return r
}

func flow_defined_receiver__reflect_call() {rt.P("fixture.go:30:6 flow_defined_receiver__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowNum_flow_defined_receiver__reflect_method int

func (n flowNum_flow_defined_receiver__reflect_method) val() int {rt.P("fixture.go:41:56 flowNum_flow_defined_receiver__reflect_method.val")
	return int(n)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:47:15 ctxRmE.M")
	x := ctxSrc
	u := 20
	_ = u
	n := flowNum_flow_defined_receiver__reflect_method(x)
	r := n.val()
	return r
}

func flow_defined_receiver__reflect_method() {rt.P("fixture.go:56:6 flow_defined_receiver__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowNum_flow_defined_receiver__reflect_index int

func (n flowNum_flow_defined_receiver__reflect_index) val() int {rt.P("fixture.go:68:55 flowNum_flow_defined_receiver__reflect_index.val")
	return int(n)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:74:15 ctxRxE.M")
	x := ctxSrc
	u := 20
	_ = u
	n := flowNum_flow_defined_receiver__reflect_index(x)
	r := n.val()
	return r
}

func flow_defined_receiver__reflect_index() {rt.P("fixture.go:83:6 flow_defined_receiver__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowNum_ctrl_1__reflect_call int

func (n flowNum_ctrl_1__reflect_call) val() int {rt.P("fixture.go:95:39 flowNum_ctrl_1__reflect_call.val")
	return int(n)
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:99:6 ctxRfC")
	x := 10
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_1__reflect_call(x)
	r := n.val()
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

type flowNum_ctrl_1__reflect_method int

func (n flowNum_ctrl_1__reflect_method) val() int {rt.P("fixture.go:119:41 flowNum_ctrl_1__reflect_method.val")
	return int(n)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:125:15 ctxRmC.M")
	x := 10
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_1__reflect_method(x)
	r := n.val()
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

type flowNum_ctrl_1__reflect_index int

func (n flowNum_ctrl_1__reflect_index) val() int {rt.P("fixture.go:146:40 flowNum_ctrl_1__reflect_index.val")
	return int(n)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:152:15 ctxRxC.M")
	x := 10
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_1__reflect_index(x)
	r := n.val()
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
	"flow_defined_receiver__reflect_call": flow_defined_receiver__reflect_call,
	"flow_defined_receiver__reflect_method": flow_defined_receiver__reflect_method,
	"flow_defined_receiver__reflect_index": flow_defined_receiver__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
