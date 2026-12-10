package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_shadow_inner__reflect_call_in struct{ v int }

type flow_shadow_inner__reflect_call_out struct {
	flow_shadow_inner__reflect_call_in
	v int
}

func ctxRfE(ctxSrc int) {rt.P("fixture.go:22:6 ctxRfE")
	o := flow_shadow_inner__reflect_call_out{flow_shadow_inner__reflect_call_in: flow_shadow_inner__reflect_call_in{v: ctxSrc}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner__reflect_call_in.v
	}
	sink(r)
}

func flow_shadow_inner__reflect_call() {rt.P("fixture.go:33:6 flow_shadow_inner__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flow_shadow_inner__reflect_method_in struct{ v int }

type flow_shadow_inner__reflect_method_out struct {
	flow_shadow_inner__reflect_method_in
	v int
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:49:15 ctxRmE.M")
	o := flow_shadow_inner__reflect_method_out{flow_shadow_inner__reflect_method_in: flow_shadow_inner__reflect_method_in{v: ctxSrc}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner__reflect_method_in.v
	}
	sink(r)
}

func flow_shadow_inner__reflect_method() {rt.P("fixture.go:60:6 flow_shadow_inner__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flow_shadow_inner__reflect_index_in struct{ v int }

type flow_shadow_inner__reflect_index_out struct {
	flow_shadow_inner__reflect_index_in
	v int
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:77:15 ctxRxE.M")
	o := flow_shadow_inner__reflect_index_out{flow_shadow_inner__reflect_index_in: flow_shadow_inner__reflect_index_in{v: ctxSrc}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner__reflect_index_in.v
	}
	sink(r)
}

func flow_shadow_inner__reflect_index() {rt.P("fixture.go:88:6 flow_shadow_inner__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_1__reflect_call_in struct{ v int }

type ctrl_1__reflect_call_out struct {
	ctrl_1__reflect_call_in
	v int
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:103:6 ctxRfC")
	o := ctrl_1__reflect_call_out{ctrl_1__reflect_call_in: ctrl_1__reflect_call_in{v: 10}, v: 20}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_1__reflect_call_in.v
	}
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:114:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctrl_1__reflect_method_in struct{ v int }

type ctrl_1__reflect_method_out struct {
	ctrl_1__reflect_method_in
	v int
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:130:15 ctxRmC.M")
	o := ctrl_1__reflect_method_out{ctrl_1__reflect_method_in: ctrl_1__reflect_method_in{v: 10}, v: 20}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_1__reflect_method_in.v
	}
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:141:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_1__reflect_index_in struct{ v int }

type ctrl_1__reflect_index_out struct {
	ctrl_1__reflect_index_in
	v int
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:158:15 ctxRxC.M")
	o := ctrl_1__reflect_index_out{ctrl_1__reflect_index_in: ctrl_1__reflect_index_in{v: 10}, v: 20}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_1__reflect_index_in.v
	}
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:169:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flow_shadow_inner_string__reflect_call_in struct{ v string }

type flow_shadow_inner_string__reflect_call_out struct {
	flow_shadow_inner_string__reflect_call_in
	v string
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:184:6 ctxRfSE")
	o := flow_shadow_inner_string__reflect_call_out{flow_shadow_inner_string__reflect_call_in: flow_shadow_inner_string__reflect_call_in{v: ctxSrc}, v: "c20"}
	u := "c30"
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner_string__reflect_call_in.v
	}
	sinkString(r)
}

func flow_shadow_inner_string__reflect_call() {rt.P("fixture.go:195:6 flow_shadow_inner_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flow_shadow_inner_string__reflect_method_in struct{ v string }

type flow_shadow_inner_string__reflect_method_out struct {
	flow_shadow_inner_string__reflect_method_in
	v string
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:211:16 ctxRmSE.M")
	o := flow_shadow_inner_string__reflect_method_out{flow_shadow_inner_string__reflect_method_in: flow_shadow_inner_string__reflect_method_in{v: ctxSrc}, v: "c20"}
	u := "c30"
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner_string__reflect_method_in.v
	}
	sinkString(r)
}

func flow_shadow_inner_string__reflect_method() {rt.P("fixture.go:222:6 flow_shadow_inner_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flow_shadow_inner_string__reflect_index_in struct{ v string }

type flow_shadow_inner_string__reflect_index_out struct {
	flow_shadow_inner_string__reflect_index_in
	v string
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:239:16 ctxRxSE.M")
	o := flow_shadow_inner_string__reflect_index_out{flow_shadow_inner_string__reflect_index_in: flow_shadow_inner_string__reflect_index_in{v: ctxSrc}, v: "c20"}
	u := "c30"
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner_string__reflect_index_in.v
	}
	sinkString(r)
}

func flow_shadow_inner_string__reflect_index() {rt.P("fixture.go:250:6 flow_shadow_inner_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_2__reflect_call_in struct{ v string }

type ctrl_2__reflect_call_out struct {
	ctrl_2__reflect_call_in
	v string
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:265:6 ctxRfSC")
	o := ctrl_2__reflect_call_out{ctrl_2__reflect_call_in: ctrl_2__reflect_call_in{v: "c10"}, v: "c20"}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_2__reflect_call_in.v
	}
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:276:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctrl_2__reflect_method_in struct{ v string }

type ctrl_2__reflect_method_out struct {
	ctrl_2__reflect_method_in
	v string
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:292:16 ctxRmSC.M")
	o := ctrl_2__reflect_method_out{ctrl_2__reflect_method_in: ctrl_2__reflect_method_in{v: "c10"}, v: "c20"}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_2__reflect_method_in.v
	}
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:303:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_2__reflect_index_in struct{ v string }

type ctrl_2__reflect_index_out struct {
	ctrl_2__reflect_index_in
	v string
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:320:16 ctxRxSC.M")
	o := ctrl_2__reflect_index_out{ctrl_2__reflect_index_in: ctrl_2__reflect_index_in{v: "c10"}, v: "c20"}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_2__reflect_index_in.v
	}
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:331:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_shadow_inner__reflect_call": flow_shadow_inner__reflect_call,
	"flow_shadow_inner__reflect_method": flow_shadow_inner__reflect_method,
	"flow_shadow_inner__reflect_index": flow_shadow_inner__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_shadow_inner_string__reflect_call": flow_shadow_inner_string__reflect_call,
	"flow_shadow_inner_string__reflect_method": flow_shadow_inner_string__reflect_method,
	"flow_shadow_inner_string__reflect_index": flow_shadow_inner_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
