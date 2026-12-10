package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowGetter_flow_assert_interface__reflect_call interface{ get() int }

type flowG_flow_assert_interface__reflect_call struct{ n int }

func (g flowG_flow_assert_interface__reflect_call) get() int {rt.P("fixture.go:19:52 flowG_flow_assert_interface__reflect_call.get")
	return g.n
}

func ctxRfE(ctxSrc int) {rt.P("fixture.go:23:6 ctxRfE")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__reflect_call{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__reflect_call)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

func flow_assert_interface__reflect_call() {rt.P("fixture.go:36:6 flow_assert_interface__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowGetter_flow_assert_interface__reflect_method interface{ get() int }

type flowG_flow_assert_interface__reflect_method struct{ n int }

func (g flowG_flow_assert_interface__reflect_method) get() int {rt.P("fixture.go:47:54 flowG_flow_assert_interface__reflect_method.get")
	return g.n
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:53:15 ctxRmE.M")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__reflect_method{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__reflect_method)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

func flow_assert_interface__reflect_method() {rt.P("fixture.go:66:6 flow_assert_interface__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowGetter_flow_assert_interface__reflect_index interface{ get() int }

type flowG_flow_assert_interface__reflect_index struct{ n int }

func (g flowG_flow_assert_interface__reflect_index) get() int {rt.P("fixture.go:78:53 flowG_flow_assert_interface__reflect_index.get")
	return g.n
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:84:15 ctxRxE.M")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__reflect_index{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__reflect_index)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

func flow_assert_interface__reflect_index() {rt.P("fixture.go:97:6 flow_assert_interface__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowGetter_ctrl_1__reflect_call interface{ get() int }

type flowG_ctrl_1__reflect_call struct{ n int }

func (g flowG_ctrl_1__reflect_call) get() int {rt.P("fixture.go:109:37 flowG_ctrl_1__reflect_call.get")
	return g.n
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:113:6 ctxRfC")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__reflect_call{n: x}
	s, ok := i.(flowGetter_ctrl_1__reflect_call)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:126:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowGetter_ctrl_1__reflect_method interface{ get() int }

type flowG_ctrl_1__reflect_method struct{ n int }

func (g flowG_ctrl_1__reflect_method) get() int {rt.P("fixture.go:137:39 flowG_ctrl_1__reflect_method.get")
	return g.n
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:143:15 ctxRmC.M")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__reflect_method{n: x}
	s, ok := i.(flowGetter_ctrl_1__reflect_method)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:156:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowGetter_ctrl_1__reflect_index interface{ get() int }

type flowG_ctrl_1__reflect_index struct{ n int }

func (g flowG_ctrl_1__reflect_index) get() int {rt.P("fixture.go:168:38 flowG_ctrl_1__reflect_index.get")
	return g.n
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:174:15 ctxRxC.M")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__reflect_index{n: x}
	s, ok := i.(flowGetter_ctrl_1__reflect_index)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:187:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowGetter_flow_assert_interface_string__reflect_call interface{ get() string }

type flowG_flow_assert_interface_string__reflect_call struct{ n string }

func (g flowG_flow_assert_interface_string__reflect_call) get() string {rt.P("fixture.go:199:59 flowG_flow_assert_interface_string__reflect_call.get")
	return g.n
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:203:6 ctxRfSE")
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = flowG_flow_assert_interface_string__reflect_call{n: x}
	s, ok := i.(flowGetter_flow_assert_interface_string__reflect_call)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

func flow_assert_interface_string__reflect_call() {rt.P("fixture.go:216:6 flow_assert_interface_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowGetter_flow_assert_interface_string__reflect_method interface{ get() string }

type flowG_flow_assert_interface_string__reflect_method struct{ n string }

func (g flowG_flow_assert_interface_string__reflect_method) get() string {rt.P("fixture.go:227:61 flowG_flow_assert_interface_string__reflect_method.get")
	return g.n
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:233:16 ctxRmSE.M")
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = flowG_flow_assert_interface_string__reflect_method{n: x}
	s, ok := i.(flowGetter_flow_assert_interface_string__reflect_method)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

func flow_assert_interface_string__reflect_method() {rt.P("fixture.go:246:6 flow_assert_interface_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowGetter_flow_assert_interface_string__reflect_index interface{ get() string }

type flowG_flow_assert_interface_string__reflect_index struct{ n string }

func (g flowG_flow_assert_interface_string__reflect_index) get() string {rt.P("fixture.go:258:60 flowG_flow_assert_interface_string__reflect_index.get")
	return g.n
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:264:16 ctxRxSE.M")
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = flowG_flow_assert_interface_string__reflect_index{n: x}
	s, ok := i.(flowGetter_flow_assert_interface_string__reflect_index)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

func flow_assert_interface_string__reflect_index() {rt.P("fixture.go:277:6 flow_assert_interface_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowGetter_ctrl_2__reflect_call interface{ get() string }

type flowG_ctrl_2__reflect_call struct{ n string }

func (g flowG_ctrl_2__reflect_call) get() string {rt.P("fixture.go:289:37 flowG_ctrl_2__reflect_call.get")
	return g.n
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:293:6 ctxRfSC")
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_2__reflect_call{n: x}
	s, ok := i.(flowGetter_ctrl_2__reflect_call)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:306:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowGetter_ctrl_2__reflect_method interface{ get() string }

type flowG_ctrl_2__reflect_method struct{ n string }

func (g flowG_ctrl_2__reflect_method) get() string {rt.P("fixture.go:317:39 flowG_ctrl_2__reflect_method.get")
	return g.n
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:323:16 ctxRmSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_2__reflect_method{n: x}
	s, ok := i.(flowGetter_ctrl_2__reflect_method)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:336:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowGetter_ctrl_2__reflect_index interface{ get() string }

type flowG_ctrl_2__reflect_index struct{ n string }

func (g flowG_ctrl_2__reflect_index) get() string {rt.P("fixture.go:348:38 flowG_ctrl_2__reflect_index.get")
	return g.n
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:354:16 ctxRxSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_2__reflect_index{n: x}
	s, ok := i.(flowGetter_ctrl_2__reflect_index)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:367:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_assert_interface__reflect_call": flow_assert_interface__reflect_call,
	"flow_assert_interface__reflect_method": flow_assert_interface__reflect_method,
	"flow_assert_interface__reflect_index": flow_assert_interface__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_assert_interface_string__reflect_call": flow_assert_interface_string__reflect_call,
	"flow_assert_interface_string__reflect_method": flow_assert_interface_string__reflect_method,
	"flow_assert_interface_string__reflect_index": flow_assert_interface_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
