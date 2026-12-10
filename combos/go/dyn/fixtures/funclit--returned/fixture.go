package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowCounter_flow_returned_capture__reflect_call(n int) func() int {rt.P("fixture.go:15:6 flowCounter_flow_returned_capture__reflect_call")
	return func() int {rt.P("fixture.go:16:9 func-lit")
		n += 0
		return n
	}
}

func ctxRfE(ctxSrc int) {rt.P("fixture.go:22:6 ctxRfE")
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__reflect_call(a)
	r := c()
	sink(r)
}

func flow_returned_capture__reflect_call() {rt.P("fixture.go:31:6 flow_returned_capture__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flowCounter_flow_returned_capture__reflect_method(n int) func() int {rt.P("fixture.go:38:6 flowCounter_flow_returned_capture__reflect_method")
	return func() int {rt.P("fixture.go:39:9 func-lit")
		n += 0
		return n
	}
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:47:15 ctxRmE.M")
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__reflect_method(a)
	r := c()
	sink(r)
}

func flow_returned_capture__reflect_method() {rt.P("fixture.go:56:6 flow_returned_capture__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowCounter_flow_returned_capture__reflect_index(n int) func() int {rt.P("fixture.go:64:6 flowCounter_flow_returned_capture__reflect_index")
	return func() int {rt.P("fixture.go:65:9 func-lit")
		n += 0
		return n
	}
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:73:15 ctxRxE.M")
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__reflect_index(a)
	r := c()
	sink(r)
}

func flow_returned_capture__reflect_index() {rt.P("fixture.go:82:6 flow_returned_capture__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowCounter_ctrl_1__reflect_call(n int) func() int {rt.P("fixture.go:90:6 flowCounter_ctrl_1__reflect_call")
	return func() int {rt.P("fixture.go:91:9 func-lit")
		n += 0
		return n
	}
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:97:6 ctxRfC")
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__reflect_call(a)
	r := c()
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:106:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flowCounter_ctrl_1__reflect_method(n int) func() int {rt.P("fixture.go:113:6 flowCounter_ctrl_1__reflect_method")
	return func() int {rt.P("fixture.go:114:9 func-lit")
		n += 0
		return n
	}
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:122:15 ctxRmC.M")
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__reflect_method(a)
	r := c()
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:131:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowCounter_ctrl_1__reflect_index(n int) func() int {rt.P("fixture.go:139:6 flowCounter_ctrl_1__reflect_index")
	return func() int {rt.P("fixture.go:140:9 func-lit")
		n += 0
		return n
	}
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:148:15 ctxRxC.M")
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__reflect_index(a)
	r := c()
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:157:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowCounter_flow_returned_capture_string__reflect_call(n string) func() string {rt.P("fixture.go:165:6 flowCounter_flow_returned_capture_string__reflect_call")
	return func() string {rt.P("fixture.go:166:9 func-lit")
		n += ""
		return n
	}
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:172:6 ctxRfSE")
	a := ctxSrc
	u := "c20"
	_ = u
	c := flowCounter_flow_returned_capture_string__reflect_call(a)
	r := c()
	sinkString(r)
}

func flow_returned_capture_string__reflect_call() {rt.P("fixture.go:181:6 flow_returned_capture_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flowCounter_flow_returned_capture_string__reflect_method(n string) func() string {rt.P("fixture.go:188:6 flowCounter_flow_returned_capture_string__reflect_method")
	return func() string {rt.P("fixture.go:189:9 func-lit")
		n += ""
		return n
	}
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:197:16 ctxRmSE.M")
	a := ctxSrc
	u := "c20"
	_ = u
	c := flowCounter_flow_returned_capture_string__reflect_method(a)
	r := c()
	sinkString(r)
}

func flow_returned_capture_string__reflect_method() {rt.P("fixture.go:206:6 flow_returned_capture_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowCounter_flow_returned_capture_string__reflect_index(n string) func() string {rt.P("fixture.go:214:6 flowCounter_flow_returned_capture_string__reflect_index")
	return func() string {rt.P("fixture.go:215:9 func-lit")
		n += ""
		return n
	}
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:223:16 ctxRxSE.M")
	a := ctxSrc
	u := "c20"
	_ = u
	c := flowCounter_flow_returned_capture_string__reflect_index(a)
	r := c()
	sinkString(r)
}

func flow_returned_capture_string__reflect_index() {rt.P("fixture.go:232:6 flow_returned_capture_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowCounter_ctrl_2__reflect_call(n string) func() string {rt.P("fixture.go:240:6 flowCounter_ctrl_2__reflect_call")
	return func() string {rt.P("fixture.go:241:9 func-lit")
		n += ""
		return n
	}
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:247:6 ctxRfSC")
	a := "c10"
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_2__reflect_call(a)
	r := c()
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:256:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flowCounter_ctrl_2__reflect_method(n string) func() string {rt.P("fixture.go:263:6 flowCounter_ctrl_2__reflect_method")
	return func() string {rt.P("fixture.go:264:9 func-lit")
		n += ""
		return n
	}
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:272:16 ctxRmSC.M")
	a := "c10"
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_2__reflect_method(a)
	r := c()
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:281:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowCounter_ctrl_2__reflect_index(n string) func() string {rt.P("fixture.go:289:6 flowCounter_ctrl_2__reflect_index")
	return func() string {rt.P("fixture.go:290:9 func-lit")
		n += ""
		return n
	}
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:298:16 ctxRxSC.M")
	a := "c10"
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_2__reflect_index(a)
	r := c()
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:307:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_returned_capture__reflect_call": flow_returned_capture__reflect_call,
	"flow_returned_capture__reflect_method": flow_returned_capture__reflect_method,
	"flow_returned_capture__reflect_index": flow_returned_capture__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_returned_capture_string__reflect_call": flow_returned_capture_string__reflect_call,
	"flow_returned_capture_string__reflect_method": flow_returned_capture_string__reflect_method,
	"flow_returned_capture_string__reflect_index": flow_returned_capture_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
