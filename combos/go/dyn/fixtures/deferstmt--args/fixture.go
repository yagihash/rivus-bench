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

func ctxRfE(ctxSrc int) {rt.P("fixture.go:24:6 ctxRfE")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_args_at_statement__reflect_call_args(&x, a, b)
	sink(x)
}

func flow_defer_args_at_statement__reflect_call() {rt.P("fixture.go:32:6 flow_defer_args_at_statement__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flow_defer_args_at_statement__reflect_method_store(p *int, v int) {rt.P("fixture.go:39:6 flow_defer_args_at_statement__reflect_method_store")
	*p = v
}

func flow_defer_args_at_statement__reflect_method_args(p *int, x, y int) {rt.P("fixture.go:43:6 flow_defer_args_at_statement__reflect_method_args")
	defer flow_defer_args_at_statement__reflect_method_store(p, x)
	x = y
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:50:15 ctxRmE.M")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_args_at_statement__reflect_method_args(&x, a, b)
	sink(x)
}

func flow_defer_args_at_statement__reflect_method() {rt.P("fixture.go:58:6 flow_defer_args_at_statement__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_defer_args_at_statement__reflect_index_store(p *int, v int) {rt.P("fixture.go:66:6 flow_defer_args_at_statement__reflect_index_store")
	*p = v
}

func flow_defer_args_at_statement__reflect_index_args(p *int, x, y int) {rt.P("fixture.go:70:6 flow_defer_args_at_statement__reflect_index_args")
	defer flow_defer_args_at_statement__reflect_index_store(p, x)
	x = y
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:77:15 ctxRxE.M")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_args_at_statement__reflect_index_args(&x, a, b)
	sink(x)
}

func flow_defer_args_at_statement__reflect_index() {rt.P("fixture.go:85:6 flow_defer_args_at_statement__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_1__reflect_call_store(p *int, v int) {rt.P("fixture.go:93:6 ctrl_1__reflect_call_store")
	*p = v
}

func ctrl_1__reflect_call_args(p *int, x, y int) {rt.P("fixture.go:97:6 ctrl_1__reflect_call_args")
	defer ctrl_1__reflect_call_store(p, x)
	x = y
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:102:6 ctxRfC")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__reflect_call_args(&x, a, b)
	sink(x)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:110:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func ctrl_1__reflect_method_store(p *int, v int) {rt.P("fixture.go:117:6 ctrl_1__reflect_method_store")
	*p = v
}

func ctrl_1__reflect_method_args(p *int, x, y int) {rt.P("fixture.go:121:6 ctrl_1__reflect_method_args")
	defer ctrl_1__reflect_method_store(p, x)
	x = y
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:128:15 ctxRmC.M")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__reflect_method_args(&x, a, b)
	sink(x)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:136:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_1__reflect_index_store(p *int, v int) {rt.P("fixture.go:144:6 ctrl_1__reflect_index_store")
	*p = v
}

func ctrl_1__reflect_index_args(p *int, x, y int) {rt.P("fixture.go:148:6 ctrl_1__reflect_index_args")
	defer ctrl_1__reflect_index_store(p, x)
	x = y
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:155:15 ctxRxC.M")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__reflect_index_args(&x, a, b)
	sink(x)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:163:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_defer_args_at_statement_string__reflect_call_store(p *string, v string) {rt.P("fixture.go:171:6 flow_defer_args_at_statement_string__reflect_call_store")
	*p = v
}

func flow_defer_args_at_statement_string__reflect_call_args(p *string, x, y string) {rt.P("fixture.go:175:6 flow_defer_args_at_statement_string__reflect_call_args")
	defer flow_defer_args_at_statement_string__reflect_call_store(p, x)
	x = y
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:180:6 ctxRfSE")
	x := ""
	a := ctxSrc
	b := "c20"
	flow_defer_args_at_statement_string__reflect_call_args(&x, a, b)
	sinkString(x)
}

func flow_defer_args_at_statement_string__reflect_call() {rt.P("fixture.go:188:6 flow_defer_args_at_statement_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flow_defer_args_at_statement_string__reflect_method_store(p *string, v string) {rt.P("fixture.go:195:6 flow_defer_args_at_statement_string__reflect_method_store")
	*p = v
}

func flow_defer_args_at_statement_string__reflect_method_args(p *string, x, y string) {rt.P("fixture.go:199:6 flow_defer_args_at_statement_string__reflect_method_args")
	defer flow_defer_args_at_statement_string__reflect_method_store(p, x)
	x = y
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:206:16 ctxRmSE.M")
	x := ""
	a := ctxSrc
	b := "c20"
	flow_defer_args_at_statement_string__reflect_method_args(&x, a, b)
	sinkString(x)
}

func flow_defer_args_at_statement_string__reflect_method() {rt.P("fixture.go:214:6 flow_defer_args_at_statement_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_defer_args_at_statement_string__reflect_index_store(p *string, v string) {rt.P("fixture.go:222:6 flow_defer_args_at_statement_string__reflect_index_store")
	*p = v
}

func flow_defer_args_at_statement_string__reflect_index_args(p *string, x, y string) {rt.P("fixture.go:226:6 flow_defer_args_at_statement_string__reflect_index_args")
	defer flow_defer_args_at_statement_string__reflect_index_store(p, x)
	x = y
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:233:16 ctxRxSE.M")
	x := ""
	a := ctxSrc
	b := "c20"
	flow_defer_args_at_statement_string__reflect_index_args(&x, a, b)
	sinkString(x)
}

func flow_defer_args_at_statement_string__reflect_index() {rt.P("fixture.go:241:6 flow_defer_args_at_statement_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_2__reflect_call_store(p *string, v string) {rt.P("fixture.go:249:6 ctrl_2__reflect_call_store")
	*p = v
}

func ctrl_2__reflect_call_args(p *string, x, y string) {rt.P("fixture.go:253:6 ctrl_2__reflect_call_args")
	defer ctrl_2__reflect_call_store(p, x)
	x = y
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:258:6 ctxRfSC")
	x := ""
	a := "c10"
	b := ctxSrc
	ctrl_2__reflect_call_args(&x, a, b)
	sinkString(x)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:266:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func ctrl_2__reflect_method_store(p *string, v string) {rt.P("fixture.go:273:6 ctrl_2__reflect_method_store")
	*p = v
}

func ctrl_2__reflect_method_args(p *string, x, y string) {rt.P("fixture.go:277:6 ctrl_2__reflect_method_args")
	defer ctrl_2__reflect_method_store(p, x)
	x = y
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:284:16 ctxRmSC.M")
	x := ""
	a := "c10"
	b := ctxSrc
	ctrl_2__reflect_method_args(&x, a, b)
	sinkString(x)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:292:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_2__reflect_index_store(p *string, v string) {rt.P("fixture.go:300:6 ctrl_2__reflect_index_store")
	*p = v
}

func ctrl_2__reflect_index_args(p *string, x, y string) {rt.P("fixture.go:304:6 ctrl_2__reflect_index_args")
	defer ctrl_2__reflect_index_store(p, x)
	x = y
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:311:16 ctxRxSC.M")
	x := ""
	a := "c10"
	b := ctxSrc
	ctrl_2__reflect_index_args(&x, a, b)
	sinkString(x)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:319:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_defer_args_at_statement__reflect_call": flow_defer_args_at_statement__reflect_call,
	"flow_defer_args_at_statement__reflect_method": flow_defer_args_at_statement__reflect_method,
	"flow_defer_args_at_statement__reflect_index": flow_defer_args_at_statement__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_defer_args_at_statement_string__reflect_call": flow_defer_args_at_statement_string__reflect_call,
	"flow_defer_args_at_statement_string__reflect_method": flow_defer_args_at_statement_string__reflect_method,
	"flow_defer_args_at_statement_string__reflect_index": flow_defer_args_at_statement_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
