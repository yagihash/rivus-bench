package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_tuple_second__reflect_call_pair(p, q int) (int, int) {rt.P("fixture.go:15:6 flow_tuple_second__reflect_call_pair")
	return q, p
}

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:19:6 ctxRfE")
	p := 10
	q := ctxSrc
	u := 30
	_ = u
	a, b := flow_tuple_second__reflect_call_pair(p, q)
	_ = b
	return a
}

func flow_tuple_second__reflect_call() {rt.P("fixture.go:29:6 flow_tuple_second__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flow_tuple_second__reflect_method_pair(p, q int) (int, int) {rt.P("fixture.go:38:6 flow_tuple_second__reflect_method_pair")
	return q, p
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:44:15 ctxRmE.M")
	p := 10
	q := ctxSrc
	u := 30
	_ = u
	a, b := flow_tuple_second__reflect_method_pair(p, q)
	_ = b
	return a
}

func flow_tuple_second__reflect_method() {rt.P("fixture.go:54:6 flow_tuple_second__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flow_tuple_second__reflect_index_pair(p, q int) (int, int) {rt.P("fixture.go:64:6 flow_tuple_second__reflect_index_pair")
	return q, p
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:70:15 ctxRxE.M")
	p := 10
	q := ctxSrc
	u := 30
	_ = u
	a, b := flow_tuple_second__reflect_index_pair(p, q)
	_ = b
	return a
}

func flow_tuple_second__reflect_index() {rt.P("fixture.go:80:6 flow_tuple_second__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctrl_1__reflect_call_pair(p, q int) (int, int) {rt.P("fixture.go:90:6 ctrl_1__reflect_call_pair")
	return q, p
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:94:6 ctxRfC")
	p := ctxSrc
	q := 20
	u := 30
	_ = u
	a, b := ctrl_1__reflect_call_pair(p, q)
	_ = b
	return a
}

func ctrl_1__reflect_call() {rt.P("fixture.go:104:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctrl_1__reflect_method_pair(p, q int) (int, int) {rt.P("fixture.go:113:6 ctrl_1__reflect_method_pair")
	return q, p
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:119:15 ctxRmC.M")
	p := ctxSrc
	q := 20
	u := 30
	_ = u
	a, b := ctrl_1__reflect_method_pair(p, q)
	_ = b
	return a
}

func ctrl_1__reflect_method() {rt.P("fixture.go:129:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctrl_1__reflect_index_pair(p, q int) (int, int) {rt.P("fixture.go:139:6 ctrl_1__reflect_index_pair")
	return q, p
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:145:15 ctxRxC.M")
	p := ctxSrc
	q := 20
	u := 30
	_ = u
	a, b := ctrl_1__reflect_index_pair(p, q)
	_ = b
	return a
}

func ctrl_1__reflect_index() {rt.P("fixture.go:155:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_tuple_second__reflect_call": flow_tuple_second__reflect_call,
	"flow_tuple_second__reflect_method": flow_tuple_second__reflect_method,
	"flow_tuple_second__reflect_index": flow_tuple_second__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
