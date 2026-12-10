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

func ctxRfE(ctxSrc int) {rt.P("fixture.go:25:6 ctxRfE")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__reflect_call_loop(&x, [2]int{a, b})
	sink(x)
}

func flow_defer_lifo__reflect_call() {rt.P("fixture.go:33:6 flow_defer_lifo__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flow_defer_lifo__reflect_method_store(p *int, v int) {rt.P("fixture.go:40:6 flow_defer_lifo__reflect_method_store")
	*p = v
}

func flow_defer_lifo__reflect_method_loop(p *int, xs [2]int) {rt.P("fixture.go:44:6 flow_defer_lifo__reflect_method_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__reflect_method_store(p, xs[i])
	}
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:52:15 ctxRmE.M")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__reflect_method_loop(&x, [2]int{a, b})
	sink(x)
}

func flow_defer_lifo__reflect_method() {rt.P("fixture.go:60:6 flow_defer_lifo__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_defer_lifo__reflect_index_store(p *int, v int) {rt.P("fixture.go:68:6 flow_defer_lifo__reflect_index_store")
	*p = v
}

func flow_defer_lifo__reflect_index_loop(p *int, xs [2]int) {rt.P("fixture.go:72:6 flow_defer_lifo__reflect_index_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__reflect_index_store(p, xs[i])
	}
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:80:15 ctxRxE.M")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__reflect_index_loop(&x, [2]int{a, b})
	sink(x)
}

func flow_defer_lifo__reflect_index() {rt.P("fixture.go:88:6 flow_defer_lifo__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_1__reflect_call_store(p *int, v int) {rt.P("fixture.go:96:6 ctrl_1__reflect_call_store")
	*p = v
}

func ctrl_1__reflect_call_loop(p *int, xs [2]int) {rt.P("fixture.go:100:6 ctrl_1__reflect_call_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__reflect_call_store(p, xs[i])
	}
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:106:6 ctxRfC")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__reflect_call_loop(&x, [2]int{a, b})
	sink(x)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:114:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func ctrl_1__reflect_method_store(p *int, v int) {rt.P("fixture.go:121:6 ctrl_1__reflect_method_store")
	*p = v
}

func ctrl_1__reflect_method_loop(p *int, xs [2]int) {rt.P("fixture.go:125:6 ctrl_1__reflect_method_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__reflect_method_store(p, xs[i])
	}
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:133:15 ctxRmC.M")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__reflect_method_loop(&x, [2]int{a, b})
	sink(x)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:141:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_1__reflect_index_store(p *int, v int) {rt.P("fixture.go:149:6 ctrl_1__reflect_index_store")
	*p = v
}

func ctrl_1__reflect_index_loop(p *int, xs [2]int) {rt.P("fixture.go:153:6 ctrl_1__reflect_index_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__reflect_index_store(p, xs[i])
	}
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:161:15 ctxRxC.M")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__reflect_index_loop(&x, [2]int{a, b})
	sink(x)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:169:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_defer_lifo_string__reflect_call_store(p *string, v string) {rt.P("fixture.go:177:6 flow_defer_lifo_string__reflect_call_store")
	*p = v
}

func flow_defer_lifo_string__reflect_call_loop(p *string, xs [2]string) {rt.P("fixture.go:181:6 flow_defer_lifo_string__reflect_call_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo_string__reflect_call_store(p, xs[i])
	}
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:187:6 ctxRfSE")
	x := ""
	a := ctxSrc
	b := "c20"
	flow_defer_lifo_string__reflect_call_loop(&x, [2]string{a, b})
	sinkString(x)
}

func flow_defer_lifo_string__reflect_call() {rt.P("fixture.go:195:6 flow_defer_lifo_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flow_defer_lifo_string__reflect_method_store(p *string, v string) {rt.P("fixture.go:202:6 flow_defer_lifo_string__reflect_method_store")
	*p = v
}

func flow_defer_lifo_string__reflect_method_loop(p *string, xs [2]string) {rt.P("fixture.go:206:6 flow_defer_lifo_string__reflect_method_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo_string__reflect_method_store(p, xs[i])
	}
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:214:16 ctxRmSE.M")
	x := ""
	a := ctxSrc
	b := "c20"
	flow_defer_lifo_string__reflect_method_loop(&x, [2]string{a, b})
	sinkString(x)
}

func flow_defer_lifo_string__reflect_method() {rt.P("fixture.go:222:6 flow_defer_lifo_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_defer_lifo_string__reflect_index_store(p *string, v string) {rt.P("fixture.go:230:6 flow_defer_lifo_string__reflect_index_store")
	*p = v
}

func flow_defer_lifo_string__reflect_index_loop(p *string, xs [2]string) {rt.P("fixture.go:234:6 flow_defer_lifo_string__reflect_index_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo_string__reflect_index_store(p, xs[i])
	}
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:242:16 ctxRxSE.M")
	x := ""
	a := ctxSrc
	b := "c20"
	flow_defer_lifo_string__reflect_index_loop(&x, [2]string{a, b})
	sinkString(x)
}

func flow_defer_lifo_string__reflect_index() {rt.P("fixture.go:250:6 flow_defer_lifo_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_2__reflect_call_store(p *string, v string) {rt.P("fixture.go:258:6 ctrl_2__reflect_call_store")
	*p = v
}

func ctrl_2__reflect_call_loop(p *string, xs [2]string) {rt.P("fixture.go:262:6 ctrl_2__reflect_call_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_2__reflect_call_store(p, xs[i])
	}
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:268:6 ctxRfSC")
	x := ""
	a := "c10"
	b := ctxSrc
	ctrl_2__reflect_call_loop(&x, [2]string{a, b})
	sinkString(x)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:276:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func ctrl_2__reflect_method_store(p *string, v string) {rt.P("fixture.go:283:6 ctrl_2__reflect_method_store")
	*p = v
}

func ctrl_2__reflect_method_loop(p *string, xs [2]string) {rt.P("fixture.go:287:6 ctrl_2__reflect_method_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_2__reflect_method_store(p, xs[i])
	}
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:295:16 ctxRmSC.M")
	x := ""
	a := "c10"
	b := ctxSrc
	ctrl_2__reflect_method_loop(&x, [2]string{a, b})
	sinkString(x)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:303:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_2__reflect_index_store(p *string, v string) {rt.P("fixture.go:311:6 ctrl_2__reflect_index_store")
	*p = v
}

func ctrl_2__reflect_index_loop(p *string, xs [2]string) {rt.P("fixture.go:315:6 ctrl_2__reflect_index_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_2__reflect_index_store(p, xs[i])
	}
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:323:16 ctxRxSC.M")
	x := ""
	a := "c10"
	b := ctxSrc
	ctrl_2__reflect_index_loop(&x, [2]string{a, b})
	sinkString(x)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:331:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_defer_lifo__reflect_call": flow_defer_lifo__reflect_call,
	"flow_defer_lifo__reflect_method": flow_defer_lifo__reflect_method,
	"flow_defer_lifo__reflect_index": flow_defer_lifo__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_defer_lifo_string__reflect_call": flow_defer_lifo_string__reflect_call,
	"flow_defer_lifo_string__reflect_method": flow_defer_lifo_string__reflect_method,
	"flow_defer_lifo_string__reflect_index": flow_defer_lifo_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
