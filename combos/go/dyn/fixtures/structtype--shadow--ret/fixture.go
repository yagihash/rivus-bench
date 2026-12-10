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

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:22:6 ctxRfE")
	o := flow_shadow_inner__reflect_call_out{flow_shadow_inner__reflect_call_in: flow_shadow_inner__reflect_call_in{v: ctxSrc}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner__reflect_call_in.v
	}
	return r
}

func flow_shadow_inner__reflect_call() {rt.P("fixture.go:33:6 flow_shadow_inner__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flow_shadow_inner__reflect_method_in struct{ v int }

type flow_shadow_inner__reflect_method_out struct {
	flow_shadow_inner__reflect_method_in
	v int
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:51:15 ctxRmE.M")
	o := flow_shadow_inner__reflect_method_out{flow_shadow_inner__reflect_method_in: flow_shadow_inner__reflect_method_in{v: ctxSrc}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner__reflect_method_in.v
	}
	return r
}

func flow_shadow_inner__reflect_method() {rt.P("fixture.go:62:6 flow_shadow_inner__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flow_shadow_inner__reflect_index_in struct{ v int }

type flow_shadow_inner__reflect_index_out struct {
	flow_shadow_inner__reflect_index_in
	v int
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:81:15 ctxRxE.M")
	o := flow_shadow_inner__reflect_index_out{flow_shadow_inner__reflect_index_in: flow_shadow_inner__reflect_index_in{v: ctxSrc}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner__reflect_index_in.v
	}
	return r
}

func flow_shadow_inner__reflect_index() {rt.P("fixture.go:92:6 flow_shadow_inner__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctrl_1__reflect_call_in struct{ v int }

type ctrl_1__reflect_call_out struct {
	ctrl_1__reflect_call_in
	v int
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:109:6 ctxRfC")
	o := ctrl_1__reflect_call_out{ctrl_1__reflect_call_in: ctrl_1__reflect_call_in{v: 10}, v: 20}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_1__reflect_call_in.v
	}
	return r
}

func ctrl_1__reflect_call() {rt.P("fixture.go:120:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctrl_1__reflect_method_in struct{ v int }

type ctrl_1__reflect_method_out struct {
	ctrl_1__reflect_method_in
	v int
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:138:15 ctxRmC.M")
	o := ctrl_1__reflect_method_out{ctrl_1__reflect_method_in: ctrl_1__reflect_method_in{v: 10}, v: 20}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_1__reflect_method_in.v
	}
	return r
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

type ctrl_1__reflect_index_in struct{ v int }

type ctrl_1__reflect_index_out struct {
	ctrl_1__reflect_index_in
	v int
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:168:15 ctxRxC.M")
	o := ctrl_1__reflect_index_out{ctrl_1__reflect_index_in: ctrl_1__reflect_index_in{v: 10}, v: 20}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_1__reflect_index_in.v
	}
	return r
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
	"flow_shadow_inner__reflect_call": flow_shadow_inner__reflect_call,
	"flow_shadow_inner__reflect_method": flow_shadow_inner__reflect_method,
	"flow_shadow_inner__reflect_index": flow_shadow_inner__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
