package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_value_call__reflect_call_keep(n int) int {rt.P("fixture.go:15:6 flow_value_call__reflect_call_keep")
	return n
}

func ctxRfE(ctxSrc int) {rt.P("fixture.go:19:6 ctxRfE")
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__reflect_call_keep
	r := f(x)
	sink(r)
}

func flow_value_call__reflect_call() {rt.P("fixture.go:28:6 flow_value_call__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flow_value_call__reflect_method_keep(n int) int {rt.P("fixture.go:35:6 flow_value_call__reflect_method_keep")
	return n
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:41:15 ctxRmE.M")
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__reflect_method_keep
	r := f(x)
	sink(r)
}

func flow_value_call__reflect_method() {rt.P("fixture.go:50:6 flow_value_call__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_value_call__reflect_index_keep(n int) int {rt.P("fixture.go:58:6 flow_value_call__reflect_index_keep")
	return n
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:64:15 ctxRxE.M")
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__reflect_index_keep
	r := f(x)
	sink(r)
}

func flow_value_call__reflect_index() {rt.P("fixture.go:73:6 flow_value_call__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_1__reflect_call_keep(n int) int {rt.P("fixture.go:81:6 ctrl_1__reflect_call_keep")
	return n
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:85:6 ctxRfC")
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__reflect_call_keep
	r := f(x)
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:94:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func ctrl_1__reflect_method_keep(n int) int {rt.P("fixture.go:101:6 ctrl_1__reflect_method_keep")
	return n
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:107:15 ctxRmC.M")
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__reflect_method_keep
	r := f(x)
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:116:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_1__reflect_index_keep(n int) int {rt.P("fixture.go:124:6 ctrl_1__reflect_index_keep")
	return n
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:130:15 ctxRxC.M")
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__reflect_index_keep
	r := f(x)
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:139:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_value_call_string__reflect_call_keep(n string) string {rt.P("fixture.go:147:6 flow_value_call_string__reflect_call_keep")
	return n
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:151:6 ctxRfSE")
	x := ctxSrc
	u := "c20"
	_ = u
	f := flow_value_call_string__reflect_call_keep
	r := f(x)
	sinkString(r)
}

func flow_value_call_string__reflect_call() {rt.P("fixture.go:160:6 flow_value_call_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flow_value_call_string__reflect_method_keep(n string) string {rt.P("fixture.go:167:6 flow_value_call_string__reflect_method_keep")
	return n
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:173:16 ctxRmSE.M")
	x := ctxSrc
	u := "c20"
	_ = u
	f := flow_value_call_string__reflect_method_keep
	r := f(x)
	sinkString(r)
}

func flow_value_call_string__reflect_method() {rt.P("fixture.go:182:6 flow_value_call_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_value_call_string__reflect_index_keep(n string) string {rt.P("fixture.go:190:6 flow_value_call_string__reflect_index_keep")
	return n
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:196:16 ctxRxSE.M")
	x := ctxSrc
	u := "c20"
	_ = u
	f := flow_value_call_string__reflect_index_keep
	r := f(x)
	sinkString(r)
}

func flow_value_call_string__reflect_index() {rt.P("fixture.go:205:6 flow_value_call_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_2__reflect_call_keep(n string) string {rt.P("fixture.go:213:6 ctrl_2__reflect_call_keep")
	return n
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:217:6 ctxRfSC")
	x := "c10"
	u := ctxSrc
	_ = u
	f := ctrl_2__reflect_call_keep
	r := f(x)
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:226:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func ctrl_2__reflect_method_keep(n string) string {rt.P("fixture.go:233:6 ctrl_2__reflect_method_keep")
	return n
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:239:16 ctxRmSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	f := ctrl_2__reflect_method_keep
	r := f(x)
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:248:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_2__reflect_index_keep(n string) string {rt.P("fixture.go:256:6 ctrl_2__reflect_index_keep")
	return n
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:262:16 ctxRxSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	f := ctrl_2__reflect_index_keep
	r := f(x)
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:271:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_value_call__reflect_call": flow_value_call__reflect_call,
	"flow_value_call__reflect_method": flow_value_call__reflect_method,
	"flow_value_call__reflect_index": flow_value_call__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_value_call_string__reflect_call": flow_value_call_string__reflect_call,
	"flow_value_call_string__reflect_method": flow_value_call_string__reflect_method,
	"flow_value_call_string__reflect_index": flow_value_call_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
