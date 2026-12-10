package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_defer_args_at_statement__reflect_call_store(p *int, v int) {rt.P("fixture.go:15:6 flow_defer_args_at_statement__reflect_call_store")
	*p = v
}

func flow_defer_args_at_statement__reflect_call_args(p *int, x, y int) {rt.P("fixture.go:19:6 flow_defer_args_at_statement__reflect_call_args")
	defer flow_defer_args_at_statement__reflect_call_store(p, x)
	x = y
}

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:24:6 ctxRfE")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_args_at_statement__reflect_call_args(&x, a, b)
	return x
}

func flow_defer_args_at_statement__reflect_call() {rt.P("fixture.go:32:6 flow_defer_args_at_statement__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flow_defer_args_at_statement__reflect_method_store(p *int, v int) {rt.P("fixture.go:41:6 flow_defer_args_at_statement__reflect_method_store")
	*p = v
}

func flow_defer_args_at_statement__reflect_method_args(p *int, x, y int) {rt.P("fixture.go:45:6 flow_defer_args_at_statement__reflect_method_args")
	defer flow_defer_args_at_statement__reflect_method_store(p, x)
	x = y
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:52:15 ctxRmE.M")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_args_at_statement__reflect_method_args(&x, a, b)
	return x
}

func flow_defer_args_at_statement__reflect_method() {rt.P("fixture.go:60:6 flow_defer_args_at_statement__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flow_defer_args_at_statement__reflect_index_store(p *int, v int) {rt.P("fixture.go:70:6 flow_defer_args_at_statement__reflect_index_store")
	*p = v
}

func flow_defer_args_at_statement__reflect_index_args(p *int, x, y int) {rt.P("fixture.go:74:6 flow_defer_args_at_statement__reflect_index_args")
	defer flow_defer_args_at_statement__reflect_index_store(p, x)
	x = y
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:81:15 ctxRxE.M")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_args_at_statement__reflect_index_args(&x, a, b)
	return x
}

func flow_defer_args_at_statement__reflect_index() {rt.P("fixture.go:89:6 flow_defer_args_at_statement__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctrl_1__reflect_call_store(p *int, v int) {rt.P("fixture.go:99:6 ctrl_1__reflect_call_store")
	*p = v
}

func ctrl_1__reflect_call_args(p *int, x, y int) {rt.P("fixture.go:103:6 ctrl_1__reflect_call_args")
	defer ctrl_1__reflect_call_store(p, x)
	x = y
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:108:6 ctxRfC")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__reflect_call_args(&x, a, b)
	return x
}

func ctrl_1__reflect_call() {rt.P("fixture.go:116:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctrl_1__reflect_method_store(p *int, v int) {rt.P("fixture.go:125:6 ctrl_1__reflect_method_store")
	*p = v
}

func ctrl_1__reflect_method_args(p *int, x, y int) {rt.P("fixture.go:129:6 ctrl_1__reflect_method_args")
	defer ctrl_1__reflect_method_store(p, x)
	x = y
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:136:15 ctxRmC.M")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__reflect_method_args(&x, a, b)
	return x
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

func ctrl_1__reflect_index_store(p *int, v int) {rt.P("fixture.go:154:6 ctrl_1__reflect_index_store")
	*p = v
}

func ctrl_1__reflect_index_args(p *int, x, y int) {rt.P("fixture.go:158:6 ctrl_1__reflect_index_args")
	defer ctrl_1__reflect_index_store(p, x)
	x = y
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:165:15 ctxRxC.M")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__reflect_index_args(&x, a, b)
	return x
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
	"flow_defer_args_at_statement__reflect_call": flow_defer_args_at_statement__reflect_call,
	"flow_defer_args_at_statement__reflect_method": flow_defer_args_at_statement__reflect_method,
	"flow_defer_args_at_statement__reflect_index": flow_defer_args_at_statement__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
