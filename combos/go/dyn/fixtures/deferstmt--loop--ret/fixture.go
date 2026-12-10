package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_defer_lifo__reflect_call_store(p *int, v int) {rt.P("fixture.go:15:6 flow_defer_lifo__reflect_call_store")
	*p = v
}

func flow_defer_lifo__reflect_call_loop(p *int, xs [2]int) {rt.P("fixture.go:19:6 flow_defer_lifo__reflect_call_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__reflect_call_store(p, xs[i])
	}
}

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:25:6 ctxRfE")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__reflect_call_loop(&x, [2]int{a, b})
	return x
}

func flow_defer_lifo__reflect_call() {rt.P("fixture.go:33:6 flow_defer_lifo__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flow_defer_lifo__reflect_method_store(p *int, v int) {rt.P("fixture.go:42:6 flow_defer_lifo__reflect_method_store")
	*p = v
}

func flow_defer_lifo__reflect_method_loop(p *int, xs [2]int) {rt.P("fixture.go:46:6 flow_defer_lifo__reflect_method_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__reflect_method_store(p, xs[i])
	}
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:54:15 ctxRmE.M")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__reflect_method_loop(&x, [2]int{a, b})
	return x
}

func flow_defer_lifo__reflect_method() {rt.P("fixture.go:62:6 flow_defer_lifo__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flow_defer_lifo__reflect_index_store(p *int, v int) {rt.P("fixture.go:72:6 flow_defer_lifo__reflect_index_store")
	*p = v
}

func flow_defer_lifo__reflect_index_loop(p *int, xs [2]int) {rt.P("fixture.go:76:6 flow_defer_lifo__reflect_index_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__reflect_index_store(p, xs[i])
	}
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:84:15 ctxRxE.M")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__reflect_index_loop(&x, [2]int{a, b})
	return x
}

func flow_defer_lifo__reflect_index() {rt.P("fixture.go:92:6 flow_defer_lifo__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctrl_1__reflect_call_store(p *int, v int) {rt.P("fixture.go:102:6 ctrl_1__reflect_call_store")
	*p = v
}

func ctrl_1__reflect_call_loop(p *int, xs [2]int) {rt.P("fixture.go:106:6 ctrl_1__reflect_call_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__reflect_call_store(p, xs[i])
	}
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:112:6 ctxRfC")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__reflect_call_loop(&x, [2]int{a, b})
	return x
}

func ctrl_1__reflect_call() {rt.P("fixture.go:120:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctrl_1__reflect_method_store(p *int, v int) {rt.P("fixture.go:129:6 ctrl_1__reflect_method_store")
	*p = v
}

func ctrl_1__reflect_method_loop(p *int, xs [2]int) {rt.P("fixture.go:133:6 ctrl_1__reflect_method_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__reflect_method_store(p, xs[i])
	}
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:141:15 ctxRmC.M")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__reflect_method_loop(&x, [2]int{a, b})
	return x
}

func ctrl_1__reflect_method() {rt.P("fixture.go:149:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctrl_1__reflect_index_store(p *int, v int) {rt.P("fixture.go:159:6 ctrl_1__reflect_index_store")
	*p = v
}

func ctrl_1__reflect_index_loop(p *int, xs [2]int) {rt.P("fixture.go:163:6 ctrl_1__reflect_index_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__reflect_index_store(p, xs[i])
	}
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:171:15 ctxRxC.M")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__reflect_index_loop(&x, [2]int{a, b})
	return x
}

func ctrl_1__reflect_index() {rt.P("fixture.go:179:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_defer_lifo__reflect_call": flow_defer_lifo__reflect_call,
	"flow_defer_lifo__reflect_method": flow_defer_lifo__reflect_method,
	"flow_defer_lifo__reflect_index": flow_defer_lifo__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
