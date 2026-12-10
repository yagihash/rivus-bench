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

func ctxRfE(ctxSrc int) {rt.P("fixture.go:26:6 ctxRfE")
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
	sink(r)
}

func flow_promoted_keep__reflect_call() {rt.P("fixture.go:41:6 flow_promoted_keep__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowInner_flow_promoted_keep__reflect_method struct{ v int }

func (i *flowInner_flow_promoted_keep__reflect_method) put(n int) {rt.P("fixture.go:50:56 flowInner_flow_promoted_keep__reflect_method.put")
	i.v = n
}

type flowOuter_flow_promoted_keep__reflect_method struct {
	flowInner_flow_promoted_keep__reflect_method
	w int
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:61:15 ctxRmE.M")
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
	sink(r)
}

func flow_promoted_keep__reflect_method() {rt.P("fixture.go:76:6 flow_promoted_keep__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowInner_flow_promoted_keep__reflect_index struct{ v int }

func (i *flowInner_flow_promoted_keep__reflect_index) put(n int) {rt.P("fixture.go:86:55 flowInner_flow_promoted_keep__reflect_index.put")
	i.v = n
}

type flowOuter_flow_promoted_keep__reflect_index struct {
	flowInner_flow_promoted_keep__reflect_index
	w int
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:97:15 ctxRxE.M")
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
	sink(r)
}

func flow_promoted_keep__reflect_index() {rt.P("fixture.go:112:6 flow_promoted_keep__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowInner_ctrl_1__reflect_call struct{ v int }

func (i *flowInner_ctrl_1__reflect_call) put(n int) {rt.P("fixture.go:122:42 flowInner_ctrl_1__reflect_call.put")
	i.v = n
}

type flowOuter_ctrl_1__reflect_call struct {
	flowInner_ctrl_1__reflect_call
	w int
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:131:6 ctxRfC")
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
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:146:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowInner_ctrl_1__reflect_method struct{ v int }

func (i *flowInner_ctrl_1__reflect_method) put(n int) {rt.P("fixture.go:155:44 flowInner_ctrl_1__reflect_method.put")
	i.v = n
}

type flowOuter_ctrl_1__reflect_method struct {
	flowInner_ctrl_1__reflect_method
	w int
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:166:15 ctxRmC.M")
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
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:181:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowInner_ctrl_1__reflect_index struct{ v int }

func (i *flowInner_ctrl_1__reflect_index) put(n int) {rt.P("fixture.go:191:43 flowInner_ctrl_1__reflect_index.put")
	i.v = n
}

type flowOuter_ctrl_1__reflect_index struct {
	flowInner_ctrl_1__reflect_index
	w int
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:202:15 ctxRxC.M")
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
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:217:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowInner_flow_promoted_keep_string__reflect_call struct{ v string }

func (i *flowInner_flow_promoted_keep_string__reflect_call) put(n string) {rt.P("fixture.go:227:61 flowInner_flow_promoted_keep_string__reflect_call.put")
	i.v = n
}

type flowOuter_flow_promoted_keep_string__reflect_call struct {
	flowInner_flow_promoted_keep_string__reflect_call
	w string
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:236:6 ctxRfSE")
	o := flowOuter_flow_promoted_keep_string__reflect_call{flowInner_flow_promoted_keep_string__reflect_call: flowInner_flow_promoted_keep_string__reflect_call{v: ctxSrc}, w: "c20"}
	c := "c30"
	dv := "c40"
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sinkString(r)
}

func flow_promoted_keep_string__reflect_call() {rt.P("fixture.go:251:6 flow_promoted_keep_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowInner_flow_promoted_keep_string__reflect_method struct{ v string }

func (i *flowInner_flow_promoted_keep_string__reflect_method) put(n string) {rt.P("fixture.go:260:63 flowInner_flow_promoted_keep_string__reflect_method.put")
	i.v = n
}

type flowOuter_flow_promoted_keep_string__reflect_method struct {
	flowInner_flow_promoted_keep_string__reflect_method
	w string
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:271:16 ctxRmSE.M")
	o := flowOuter_flow_promoted_keep_string__reflect_method{flowInner_flow_promoted_keep_string__reflect_method: flowInner_flow_promoted_keep_string__reflect_method{v: ctxSrc}, w: "c20"}
	c := "c30"
	dv := "c40"
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sinkString(r)
}

func flow_promoted_keep_string__reflect_method() {rt.P("fixture.go:286:6 flow_promoted_keep_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowInner_flow_promoted_keep_string__reflect_index struct{ v string }

func (i *flowInner_flow_promoted_keep_string__reflect_index) put(n string) {rt.P("fixture.go:296:62 flowInner_flow_promoted_keep_string__reflect_index.put")
	i.v = n
}

type flowOuter_flow_promoted_keep_string__reflect_index struct {
	flowInner_flow_promoted_keep_string__reflect_index
	w string
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:307:16 ctxRxSE.M")
	o := flowOuter_flow_promoted_keep_string__reflect_index{flowInner_flow_promoted_keep_string__reflect_index: flowInner_flow_promoted_keep_string__reflect_index{v: ctxSrc}, w: "c20"}
	c := "c30"
	dv := "c40"
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sinkString(r)
}

func flow_promoted_keep_string__reflect_index() {rt.P("fixture.go:322:6 flow_promoted_keep_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowInner_ctrl_2__reflect_call struct{ v string }

func (i *flowInner_ctrl_2__reflect_call) put(n string) {rt.P("fixture.go:332:42 flowInner_ctrl_2__reflect_call.put")
	i.v = n
}

type flowOuter_ctrl_2__reflect_call struct {
	flowInner_ctrl_2__reflect_call
	w string
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:341:6 ctxRfSC")
	o := flowOuter_ctrl_2__reflect_call{flowInner_ctrl_2__reflect_call: flowInner_ctrl_2__reflect_call{v: "c10"}, w: ctxSrc}
	c := "c30"
	dv := "c40"
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:356:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowInner_ctrl_2__reflect_method struct{ v string }

func (i *flowInner_ctrl_2__reflect_method) put(n string) {rt.P("fixture.go:365:44 flowInner_ctrl_2__reflect_method.put")
	i.v = n
}

type flowOuter_ctrl_2__reflect_method struct {
	flowInner_ctrl_2__reflect_method
	w string
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:376:16 ctxRmSC.M")
	o := flowOuter_ctrl_2__reflect_method{flowInner_ctrl_2__reflect_method: flowInner_ctrl_2__reflect_method{v: "c10"}, w: ctxSrc}
	c := "c30"
	dv := "c40"
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:391:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowInner_ctrl_2__reflect_index struct{ v string }

func (i *flowInner_ctrl_2__reflect_index) put(n string) {rt.P("fixture.go:401:43 flowInner_ctrl_2__reflect_index.put")
	i.v = n
}

type flowOuter_ctrl_2__reflect_index struct {
	flowInner_ctrl_2__reflect_index
	w string
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:412:16 ctxRxSC.M")
	o := flowOuter_ctrl_2__reflect_index{flowInner_ctrl_2__reflect_index: flowInner_ctrl_2__reflect_index{v: "c10"}, w: ctxSrc}
	c := "c30"
	dv := "c40"
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:427:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_promoted_keep__reflect_call": flow_promoted_keep__reflect_call,
	"flow_promoted_keep__reflect_method": flow_promoted_keep__reflect_method,
	"flow_promoted_keep__reflect_index": flow_promoted_keep__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_promoted_keep_string__reflect_call": flow_promoted_keep_string__reflect_call,
	"flow_promoted_keep_string__reflect_method": flow_promoted_keep_string__reflect_method,
	"flow_promoted_keep_string__reflect_index": flow_promoted_keep_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
