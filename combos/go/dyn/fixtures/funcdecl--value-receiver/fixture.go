package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowVal_flow_receiver_copy__reflect_call struct{ n int }

func (c flowVal_flow_receiver_copy__reflect_call) get() int {rt.P("fixture.go:17:51 flowVal_flow_receiver_copy__reflect_call.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__reflect_call) bump(d int) int {rt.P("fixture.go:21:51 flowVal_flow_receiver_copy__reflect_call.bump")
	c.n += d
	return c.n
}

func ctxRfE(ctxSrc int) {rt.P("fixture.go:26:6 ctxRfE")
	c := flowVal_flow_receiver_copy__reflect_call{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

func flow_receiver_copy__reflect_call() {rt.P("fixture.go:37:6 flow_receiver_copy__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowVal_flow_receiver_copy__reflect_method struct{ n int }

func (c flowVal_flow_receiver_copy__reflect_method) get() int {rt.P("fixture.go:46:53 flowVal_flow_receiver_copy__reflect_method.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__reflect_method) bump(d int) int {rt.P("fixture.go:50:53 flowVal_flow_receiver_copy__reflect_method.bump")
	c.n += d
	return c.n
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:57:15 ctxRmE.M")
	c := flowVal_flow_receiver_copy__reflect_method{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

func flow_receiver_copy__reflect_method() {rt.P("fixture.go:68:6 flow_receiver_copy__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowVal_flow_receiver_copy__reflect_index struct{ n int }

func (c flowVal_flow_receiver_copy__reflect_index) get() int {rt.P("fixture.go:78:52 flowVal_flow_receiver_copy__reflect_index.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__reflect_index) bump(d int) int {rt.P("fixture.go:82:52 flowVal_flow_receiver_copy__reflect_index.bump")
	c.n += d
	return c.n
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:89:15 ctxRxE.M")
	c := flowVal_flow_receiver_copy__reflect_index{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

func flow_receiver_copy__reflect_index() {rt.P("fixture.go:100:6 flow_receiver_copy__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowVal_ctrl_1__reflect_call struct{ n int }

func (c flowVal_ctrl_1__reflect_call) get() int {rt.P("fixture.go:110:39 flowVal_ctrl_1__reflect_call.get")
	return c.n
}

func (c flowVal_ctrl_1__reflect_call) bump(d int) int {rt.P("fixture.go:114:39 flowVal_ctrl_1__reflect_call.bump")
	c.n += d
	return c.n
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:119:6 ctxRfC")
	c := flowVal_ctrl_1__reflect_call{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:130:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowVal_ctrl_1__reflect_method struct{ n int }

func (c flowVal_ctrl_1__reflect_method) get() int {rt.P("fixture.go:139:41 flowVal_ctrl_1__reflect_method.get")
	return c.n
}

func (c flowVal_ctrl_1__reflect_method) bump(d int) int {rt.P("fixture.go:143:41 flowVal_ctrl_1__reflect_method.bump")
	c.n += d
	return c.n
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:150:15 ctxRmC.M")
	c := flowVal_ctrl_1__reflect_method{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:161:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowVal_ctrl_1__reflect_index struct{ n int }

func (c flowVal_ctrl_1__reflect_index) get() int {rt.P("fixture.go:171:40 flowVal_ctrl_1__reflect_index.get")
	return c.n
}

func (c flowVal_ctrl_1__reflect_index) bump(d int) int {rt.P("fixture.go:175:40 flowVal_ctrl_1__reflect_index.bump")
	c.n += d
	return c.n
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:182:15 ctxRxC.M")
	c := flowVal_ctrl_1__reflect_index{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:193:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowVal_flow_receiver_copy_string__reflect_call struct{ n string }

func (c flowVal_flow_receiver_copy_string__reflect_call) get() string {rt.P("fixture.go:203:58 flowVal_flow_receiver_copy_string__reflect_call.get")
	return c.n
}

func (c flowVal_flow_receiver_copy_string__reflect_call) bump(d string) string {rt.P("fixture.go:207:58 flowVal_flow_receiver_copy_string__reflect_call.bump")
	c.n += d
	return c.n
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:212:6 ctxRfSE")
	c := flowVal_flow_receiver_copy_string__reflect_call{n: ctxSrc}
	d := "c20"
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sinkString(r)
}

func flow_receiver_copy_string__reflect_call() {rt.P("fixture.go:223:6 flow_receiver_copy_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowVal_flow_receiver_copy_string__reflect_method struct{ n string }

func (c flowVal_flow_receiver_copy_string__reflect_method) get() string {rt.P("fixture.go:232:60 flowVal_flow_receiver_copy_string__reflect_method.get")
	return c.n
}

func (c flowVal_flow_receiver_copy_string__reflect_method) bump(d string) string {rt.P("fixture.go:236:60 flowVal_flow_receiver_copy_string__reflect_method.bump")
	c.n += d
	return c.n
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:243:16 ctxRmSE.M")
	c := flowVal_flow_receiver_copy_string__reflect_method{n: ctxSrc}
	d := "c20"
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sinkString(r)
}

func flow_receiver_copy_string__reflect_method() {rt.P("fixture.go:254:6 flow_receiver_copy_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowVal_flow_receiver_copy_string__reflect_index struct{ n string }

func (c flowVal_flow_receiver_copy_string__reflect_index) get() string {rt.P("fixture.go:264:59 flowVal_flow_receiver_copy_string__reflect_index.get")
	return c.n
}

func (c flowVal_flow_receiver_copy_string__reflect_index) bump(d string) string {rt.P("fixture.go:268:59 flowVal_flow_receiver_copy_string__reflect_index.bump")
	c.n += d
	return c.n
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:275:16 ctxRxSE.M")
	c := flowVal_flow_receiver_copy_string__reflect_index{n: ctxSrc}
	d := "c20"
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sinkString(r)
}

func flow_receiver_copy_string__reflect_index() {rt.P("fixture.go:286:6 flow_receiver_copy_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowVal_ctrl_2__reflect_call struct{ n string }

func (c flowVal_ctrl_2__reflect_call) get() string {rt.P("fixture.go:296:39 flowVal_ctrl_2__reflect_call.get")
	return c.n
}

func (c flowVal_ctrl_2__reflect_call) bump(d string) string {rt.P("fixture.go:300:39 flowVal_ctrl_2__reflect_call.bump")
	c.n += d
	return c.n
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:305:6 ctxRfSC")
	c := flowVal_ctrl_2__reflect_call{n: "c10"}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:316:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowVal_ctrl_2__reflect_method struct{ n string }

func (c flowVal_ctrl_2__reflect_method) get() string {rt.P("fixture.go:325:41 flowVal_ctrl_2__reflect_method.get")
	return c.n
}

func (c flowVal_ctrl_2__reflect_method) bump(d string) string {rt.P("fixture.go:329:41 flowVal_ctrl_2__reflect_method.bump")
	c.n += d
	return c.n
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:336:16 ctxRmSC.M")
	c := flowVal_ctrl_2__reflect_method{n: "c10"}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:347:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowVal_ctrl_2__reflect_index struct{ n string }

func (c flowVal_ctrl_2__reflect_index) get() string {rt.P("fixture.go:357:40 flowVal_ctrl_2__reflect_index.get")
	return c.n
}

func (c flowVal_ctrl_2__reflect_index) bump(d string) string {rt.P("fixture.go:361:40 flowVal_ctrl_2__reflect_index.bump")
	c.n += d
	return c.n
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:368:16 ctxRxSC.M")
	c := flowVal_ctrl_2__reflect_index{n: "c10"}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:379:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_receiver_copy__reflect_call": flow_receiver_copy__reflect_call,
	"flow_receiver_copy__reflect_method": flow_receiver_copy__reflect_method,
	"flow_receiver_copy__reflect_index": flow_receiver_copy__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_receiver_copy_string__reflect_call": flow_receiver_copy_string__reflect_call,
	"flow_receiver_copy_string__reflect_method": flow_receiver_copy_string__reflect_method,
	"flow_receiver_copy_string__reflect_index": flow_receiver_copy_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
