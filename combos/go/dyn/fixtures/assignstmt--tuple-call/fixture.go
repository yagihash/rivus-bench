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

func ctxRfE(ctxSrc int) {rt.P("fixture.go:19:6 ctxRfE")
	p := 10
	q := ctxSrc
	u := 30
	_ = u
	a, b := flow_tuple_second__reflect_call_pair(p, q)
	_ = b
	sink(a)
}

func flow_tuple_second__reflect_call() {rt.P("fixture.go:29:6 flow_tuple_second__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flow_tuple_second__reflect_method_pair(p, q int) (int, int) {rt.P("fixture.go:36:6 flow_tuple_second__reflect_method_pair")
	return q, p
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:42:15 ctxRmE.M")
	p := 10
	q := ctxSrc
	u := 30
	_ = u
	a, b := flow_tuple_second__reflect_method_pair(p, q)
	_ = b
	sink(a)
}

func flow_tuple_second__reflect_method() {rt.P("fixture.go:52:6 flow_tuple_second__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_tuple_second__reflect_index_pair(p, q int) (int, int) {rt.P("fixture.go:60:6 flow_tuple_second__reflect_index_pair")
	return q, p
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:66:15 ctxRxE.M")
	p := 10
	q := ctxSrc
	u := 30
	_ = u
	a, b := flow_tuple_second__reflect_index_pair(p, q)
	_ = b
	sink(a)
}

func flow_tuple_second__reflect_index() {rt.P("fixture.go:76:6 flow_tuple_second__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_1__reflect_call_pair(p, q int) (int, int) {rt.P("fixture.go:84:6 ctrl_1__reflect_call_pair")
	return q, p
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:88:6 ctxRfC")
	p := ctxSrc
	q := 20
	u := 30
	_ = u
	a, b := ctrl_1__reflect_call_pair(p, q)
	_ = b
	sink(a)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:98:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func ctrl_1__reflect_method_pair(p, q int) (int, int) {rt.P("fixture.go:105:6 ctrl_1__reflect_method_pair")
	return q, p
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:111:15 ctxRmC.M")
	p := ctxSrc
	q := 20
	u := 30
	_ = u
	a, b := ctrl_1__reflect_method_pair(p, q)
	_ = b
	sink(a)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:121:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_1__reflect_index_pair(p, q int) (int, int) {rt.P("fixture.go:129:6 ctrl_1__reflect_index_pair")
	return q, p
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:135:15 ctxRxC.M")
	p := ctxSrc
	q := 20
	u := 30
	_ = u
	a, b := ctrl_1__reflect_index_pair(p, q)
	_ = b
	sink(a)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:145:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_tuple_second_string__reflect_call_pair(p, q string) (string, string) {rt.P("fixture.go:153:6 flow_tuple_second_string__reflect_call_pair")
	return q, p
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:157:6 ctxRfSE")
	p := "c10"
	q := ctxSrc
	u := "c30"
	_ = u
	a, b := flow_tuple_second_string__reflect_call_pair(p, q)
	_ = b
	sinkString(a)
}

func flow_tuple_second_string__reflect_call() {rt.P("fixture.go:167:6 flow_tuple_second_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flow_tuple_second_string__reflect_method_pair(p, q string) (string, string) {rt.P("fixture.go:174:6 flow_tuple_second_string__reflect_method_pair")
	return q, p
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:180:16 ctxRmSE.M")
	p := "c10"
	q := ctxSrc
	u := "c30"
	_ = u
	a, b := flow_tuple_second_string__reflect_method_pair(p, q)
	_ = b
	sinkString(a)
}

func flow_tuple_second_string__reflect_method() {rt.P("fixture.go:190:6 flow_tuple_second_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_tuple_second_string__reflect_index_pair(p, q string) (string, string) {rt.P("fixture.go:198:6 flow_tuple_second_string__reflect_index_pair")
	return q, p
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:204:16 ctxRxSE.M")
	p := "c10"
	q := ctxSrc
	u := "c30"
	_ = u
	a, b := flow_tuple_second_string__reflect_index_pair(p, q)
	_ = b
	sinkString(a)
}

func flow_tuple_second_string__reflect_index() {rt.P("fixture.go:214:6 flow_tuple_second_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_2__reflect_call_pair(p, q string) (string, string) {rt.P("fixture.go:222:6 ctrl_2__reflect_call_pair")
	return q, p
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:226:6 ctxRfSC")
	p := ctxSrc
	q := "c20"
	u := "c30"
	_ = u
	a, b := ctrl_2__reflect_call_pair(p, q)
	_ = b
	sinkString(a)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:236:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func ctrl_2__reflect_method_pair(p, q string) (string, string) {rt.P("fixture.go:243:6 ctrl_2__reflect_method_pair")
	return q, p
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:249:16 ctxRmSC.M")
	p := ctxSrc
	q := "c20"
	u := "c30"
	_ = u
	a, b := ctrl_2__reflect_method_pair(p, q)
	_ = b
	sinkString(a)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:259:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_2__reflect_index_pair(p, q string) (string, string) {rt.P("fixture.go:267:6 ctrl_2__reflect_index_pair")
	return q, p
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:273:16 ctxRxSC.M")
	p := ctxSrc
	q := "c20"
	u := "c30"
	_ = u
	a, b := ctrl_2__reflect_index_pair(p, q)
	_ = b
	sinkString(a)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:283:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_tuple_second__reflect_call": flow_tuple_second__reflect_call,
	"flow_tuple_second__reflect_method": flow_tuple_second__reflect_method,
	"flow_tuple_second__reflect_index": flow_tuple_second__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_tuple_second_string__reflect_call": flow_tuple_second_string__reflect_call,
	"flow_tuple_second_string__reflect_method": flow_tuple_second_string__reflect_method,
	"flow_tuple_second_string__reflect_index": flow_tuple_second_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
