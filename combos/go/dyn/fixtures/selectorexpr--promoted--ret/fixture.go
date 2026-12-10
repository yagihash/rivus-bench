package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowInner_flow_promoted_keep__reflect_call struct{ v int }

func (i *flowInner_flow_promoted_keep__reflect_call) put(n int) {rt.P("fixture.go:17:54 flowInner_flow_promoted_keep__reflect_call.put")
	i.v = n
}

type flowOuter_flow_promoted_keep__reflect_call struct {
	flowInner_flow_promoted_keep__reflect_call
	w int
}

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:26:6 ctxRfE")
	o := flowOuter_flow_promoted_keep__reflect_call{flowInner_flow_promoted_keep__reflect_call: flowInner_flow_promoted_keep__reflect_call{v: ctxSrc}, w: 20}
	c := 30
	dv := 40
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	return r
}

func flow_promoted_keep__reflect_call() {rt.P("fixture.go:41:6 flow_promoted_keep__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowInner_flow_promoted_keep__reflect_method struct{ v int }

func (i *flowInner_flow_promoted_keep__reflect_method) put(n int) {rt.P("fixture.go:52:56 flowInner_flow_promoted_keep__reflect_method.put")
	i.v = n
}

type flowOuter_flow_promoted_keep__reflect_method struct {
	flowInner_flow_promoted_keep__reflect_method
	w int
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:63:15 ctxRmE.M")
	o := flowOuter_flow_promoted_keep__reflect_method{flowInner_flow_promoted_keep__reflect_method: flowInner_flow_promoted_keep__reflect_method{v: ctxSrc}, w: 20}
	c := 30
	dv := 40
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	return r
}

func flow_promoted_keep__reflect_method() {rt.P("fixture.go:78:6 flow_promoted_keep__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowInner_flow_promoted_keep__reflect_index struct{ v int }

func (i *flowInner_flow_promoted_keep__reflect_index) put(n int) {rt.P("fixture.go:90:55 flowInner_flow_promoted_keep__reflect_index.put")
	i.v = n
}

type flowOuter_flow_promoted_keep__reflect_index struct {
	flowInner_flow_promoted_keep__reflect_index
	w int
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:101:15 ctxRxE.M")
	o := flowOuter_flow_promoted_keep__reflect_index{flowInner_flow_promoted_keep__reflect_index: flowInner_flow_promoted_keep__reflect_index{v: ctxSrc}, w: 20}
	c := 30
	dv := 40
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	return r
}

func flow_promoted_keep__reflect_index() {rt.P("fixture.go:116:6 flow_promoted_keep__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowInner_ctrl_1__reflect_call struct{ v int }

func (i *flowInner_ctrl_1__reflect_call) put(n int) {rt.P("fixture.go:128:42 flowInner_ctrl_1__reflect_call.put")
	i.v = n
}

type flowOuter_ctrl_1__reflect_call struct {
	flowInner_ctrl_1__reflect_call
	w int
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:137:6 ctxRfC")
	o := flowOuter_ctrl_1__reflect_call{flowInner_ctrl_1__reflect_call: flowInner_ctrl_1__reflect_call{v: 10}, w: ctxSrc}
	c := 30
	dv := 40
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	return r
}

func ctrl_1__reflect_call() {rt.P("fixture.go:152:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowInner_ctrl_1__reflect_method struct{ v int }

func (i *flowInner_ctrl_1__reflect_method) put(n int) {rt.P("fixture.go:163:44 flowInner_ctrl_1__reflect_method.put")
	i.v = n
}

type flowOuter_ctrl_1__reflect_method struct {
	flowInner_ctrl_1__reflect_method
	w int
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:174:15 ctxRmC.M")
	o := flowOuter_ctrl_1__reflect_method{flowInner_ctrl_1__reflect_method: flowInner_ctrl_1__reflect_method{v: 10}, w: ctxSrc}
	c := 30
	dv := 40
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	return r
}

func ctrl_1__reflect_method() {rt.P("fixture.go:189:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowInner_ctrl_1__reflect_index struct{ v int }

func (i *flowInner_ctrl_1__reflect_index) put(n int) {rt.P("fixture.go:201:43 flowInner_ctrl_1__reflect_index.put")
	i.v = n
}

type flowOuter_ctrl_1__reflect_index struct {
	flowInner_ctrl_1__reflect_index
	w int
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:212:15 ctxRxC.M")
	o := flowOuter_ctrl_1__reflect_index{flowInner_ctrl_1__reflect_index: flowInner_ctrl_1__reflect_index{v: 10}, w: ctxSrc}
	c := 30
	dv := 40
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	return r
}

func ctrl_1__reflect_index() {rt.P("fixture.go:227:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_promoted_keep__reflect_call": flow_promoted_keep__reflect_call,
	"flow_promoted_keep__reflect_method": flow_promoted_keep__reflect_method,
	"flow_promoted_keep__reflect_index": flow_promoted_keep__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
