package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_dynamic_first__reflect_call_get interface{ get() int }

type flow_dynamic_first__reflect_call_x struct{ n int }

func (x flow_dynamic_first__reflect_call_x) get() int {rt.P("fixture.go:19:45 flow_dynamic_first__reflect_call_x.get")
	return x.n
}

type flow_dynamic_first__reflect_call_y struct{ n int }

func (y flow_dynamic_first__reflect_call_y) get() int {rt.P("fixture.go:25:45 flow_dynamic_first__reflect_call_y.get")
	return y.n + -5
}

func ctxRfE(ctxSrc int) {rt.P("fixture.go:29:6 ctxRfE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	var i flow_dynamic_first__reflect_call_get = flow_dynamic_first__reflect_call_x{n: x}
	if rt.D() {
		i = flow_dynamic_first__reflect_call_y{n: y}
	}
	r := i.get()
	sink(r)
}

func flow_dynamic_first__reflect_call() {rt.P("fixture.go:42:6 flow_dynamic_first__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flow_dynamic_first__reflect_method_get interface{ get() int }

type flow_dynamic_first__reflect_method_x struct{ n int }

func (x flow_dynamic_first__reflect_method_x) get() int {rt.P("fixture.go:53:47 flow_dynamic_first__reflect_method_x.get")
	return x.n
}

type flow_dynamic_first__reflect_method_y struct{ n int }

func (y flow_dynamic_first__reflect_method_y) get() int {rt.P("fixture.go:59:47 flow_dynamic_first__reflect_method_y.get")
	return y.n + -5
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:65:15 ctxRmE.M")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	var i flow_dynamic_first__reflect_method_get = flow_dynamic_first__reflect_method_x{n: x}
	if rt.D() {
		i = flow_dynamic_first__reflect_method_y{n: y}
	}
	r := i.get()
	sink(r)
}

func flow_dynamic_first__reflect_method() {rt.P("fixture.go:78:6 flow_dynamic_first__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flow_dynamic_first__reflect_index_get interface{ get() int }

type flow_dynamic_first__reflect_index_x struct{ n int }

func (x flow_dynamic_first__reflect_index_x) get() int {rt.P("fixture.go:90:46 flow_dynamic_first__reflect_index_x.get")
	return x.n
}

type flow_dynamic_first__reflect_index_y struct{ n int }

func (y flow_dynamic_first__reflect_index_y) get() int {rt.P("fixture.go:96:46 flow_dynamic_first__reflect_index_y.get")
	return y.n + -5
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:102:15 ctxRxE.M")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	var i flow_dynamic_first__reflect_index_get = flow_dynamic_first__reflect_index_x{n: x}
	if rt.D() {
		i = flow_dynamic_first__reflect_index_y{n: y}
	}
	r := i.get()
	sink(r)
}

func flow_dynamic_first__reflect_index() {rt.P("fixture.go:115:6 flow_dynamic_first__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_1__reflect_call_get interface{ get() int }

type ctrl_1__reflect_call_x struct{ n int }

func (x ctrl_1__reflect_call_x) get() int {rt.P("fixture.go:127:33 ctrl_1__reflect_call_x.get")
	return x.n
}

type ctrl_1__reflect_call_y struct{ n int }

func (y ctrl_1__reflect_call_y) get() int {rt.P("fixture.go:133:33 ctrl_1__reflect_call_y.get")
	return y.n + -5
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:137:6 ctxRfC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	var i ctrl_1__reflect_call_get = ctrl_1__reflect_call_x{n: x}
	if rt.D() {
		i = ctrl_1__reflect_call_y{n: y}
	}
	r := i.get()
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:150:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctrl_1__reflect_method_get interface{ get() int }

type ctrl_1__reflect_method_x struct{ n int }

func (x ctrl_1__reflect_method_x) get() int {rt.P("fixture.go:161:35 ctrl_1__reflect_method_x.get")
	return x.n
}

type ctrl_1__reflect_method_y struct{ n int }

func (y ctrl_1__reflect_method_y) get() int {rt.P("fixture.go:167:35 ctrl_1__reflect_method_y.get")
	return y.n + -5
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:173:15 ctxRmC.M")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	var i ctrl_1__reflect_method_get = ctrl_1__reflect_method_x{n: x}
	if rt.D() {
		i = ctrl_1__reflect_method_y{n: y}
	}
	r := i.get()
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:186:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_1__reflect_index_get interface{ get() int }

type ctrl_1__reflect_index_x struct{ n int }

func (x ctrl_1__reflect_index_x) get() int {rt.P("fixture.go:198:34 ctrl_1__reflect_index_x.get")
	return x.n
}

type ctrl_1__reflect_index_y struct{ n int }

func (y ctrl_1__reflect_index_y) get() int {rt.P("fixture.go:204:34 ctrl_1__reflect_index_y.get")
	return y.n + -5
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:210:15 ctxRxC.M")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	var i ctrl_1__reflect_index_get = ctrl_1__reflect_index_x{n: x}
	if rt.D() {
		i = ctrl_1__reflect_index_y{n: y}
	}
	r := i.get()
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:223:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flow_dynamic_first_string__reflect_call_get interface{ get() string }

type flow_dynamic_first_string__reflect_call_x struct{ n string }

func (x flow_dynamic_first_string__reflect_call_x) get() string {rt.P("fixture.go:235:52 flow_dynamic_first_string__reflect_call_x.get")
	return x.n
}

type flow_dynamic_first_string__reflect_call_y struct{ n string }

func (y flow_dynamic_first_string__reflect_call_y) get() string {rt.P("fixture.go:241:52 flow_dynamic_first_string__reflect_call_y.get")
	return y.n + "mark"
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:245:6 ctxRfSE")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	var i flow_dynamic_first_string__reflect_call_get = flow_dynamic_first_string__reflect_call_x{n: x}
	if rt.D() {
		i = flow_dynamic_first_string__reflect_call_y{n: y}
	}
	r := i.get()
	sinkString(r)
}

func flow_dynamic_first_string__reflect_call() {rt.P("fixture.go:258:6 flow_dynamic_first_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flow_dynamic_first_string__reflect_method_get interface{ get() string }

type flow_dynamic_first_string__reflect_method_x struct{ n string }

func (x flow_dynamic_first_string__reflect_method_x) get() string {rt.P("fixture.go:269:54 flow_dynamic_first_string__reflect_method_x.get")
	return x.n
}

type flow_dynamic_first_string__reflect_method_y struct{ n string }

func (y flow_dynamic_first_string__reflect_method_y) get() string {rt.P("fixture.go:275:54 flow_dynamic_first_string__reflect_method_y.get")
	return y.n + "mark"
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:281:16 ctxRmSE.M")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	var i flow_dynamic_first_string__reflect_method_get = flow_dynamic_first_string__reflect_method_x{n: x}
	if rt.D() {
		i = flow_dynamic_first_string__reflect_method_y{n: y}
	}
	r := i.get()
	sinkString(r)
}

func flow_dynamic_first_string__reflect_method() {rt.P("fixture.go:294:6 flow_dynamic_first_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flow_dynamic_first_string__reflect_index_get interface{ get() string }

type flow_dynamic_first_string__reflect_index_x struct{ n string }

func (x flow_dynamic_first_string__reflect_index_x) get() string {rt.P("fixture.go:306:53 flow_dynamic_first_string__reflect_index_x.get")
	return x.n
}

type flow_dynamic_first_string__reflect_index_y struct{ n string }

func (y flow_dynamic_first_string__reflect_index_y) get() string {rt.P("fixture.go:312:53 flow_dynamic_first_string__reflect_index_y.get")
	return y.n + "mark"
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:318:16 ctxRxSE.M")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	var i flow_dynamic_first_string__reflect_index_get = flow_dynamic_first_string__reflect_index_x{n: x}
	if rt.D() {
		i = flow_dynamic_first_string__reflect_index_y{n: y}
	}
	r := i.get()
	sinkString(r)
}

func flow_dynamic_first_string__reflect_index() {rt.P("fixture.go:331:6 flow_dynamic_first_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_2__reflect_call_get interface{ get() string }

type ctrl_2__reflect_call_x struct{ n string }

func (x ctrl_2__reflect_call_x) get() string {rt.P("fixture.go:343:33 ctrl_2__reflect_call_x.get")
	return x.n
}

type ctrl_2__reflect_call_y struct{ n string }

func (y ctrl_2__reflect_call_y) get() string {rt.P("fixture.go:349:33 ctrl_2__reflect_call_y.get")
	return y.n + "mark"
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:353:6 ctxRfSC")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	var i ctrl_2__reflect_call_get = ctrl_2__reflect_call_x{n: x}
	if rt.D() {
		i = ctrl_2__reflect_call_y{n: y}
	}
	r := i.get()
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:366:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctrl_2__reflect_method_get interface{ get() string }

type ctrl_2__reflect_method_x struct{ n string }

func (x ctrl_2__reflect_method_x) get() string {rt.P("fixture.go:377:35 ctrl_2__reflect_method_x.get")
	return x.n
}

type ctrl_2__reflect_method_y struct{ n string }

func (y ctrl_2__reflect_method_y) get() string {rt.P("fixture.go:383:35 ctrl_2__reflect_method_y.get")
	return y.n + "mark"
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:389:16 ctxRmSC.M")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	var i ctrl_2__reflect_method_get = ctrl_2__reflect_method_x{n: x}
	if rt.D() {
		i = ctrl_2__reflect_method_y{n: y}
	}
	r := i.get()
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:402:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_2__reflect_index_get interface{ get() string }

type ctrl_2__reflect_index_x struct{ n string }

func (x ctrl_2__reflect_index_x) get() string {rt.P("fixture.go:414:34 ctrl_2__reflect_index_x.get")
	return x.n
}

type ctrl_2__reflect_index_y struct{ n string }

func (y ctrl_2__reflect_index_y) get() string {rt.P("fixture.go:420:34 ctrl_2__reflect_index_y.get")
	return y.n + "mark"
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:426:16 ctxRxSC.M")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	var i ctrl_2__reflect_index_get = ctrl_2__reflect_index_x{n: x}
	if rt.D() {
		i = ctrl_2__reflect_index_y{n: y}
	}
	r := i.get()
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:439:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_dynamic_first__reflect_call": flow_dynamic_first__reflect_call,
	"flow_dynamic_first__reflect_method": flow_dynamic_first__reflect_method,
	"flow_dynamic_first__reflect_index": flow_dynamic_first__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_dynamic_first_string__reflect_call": flow_dynamic_first_string__reflect_call,
	"flow_dynamic_first_string__reflect_method": flow_dynamic_first_string__reflect_method,
	"flow_dynamic_first_string__reflect_index": flow_dynamic_first_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
