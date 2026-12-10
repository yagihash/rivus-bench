package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowNum_flow_defined_receiver__reflect_call int

func (n flowNum_flow_defined_receiver__reflect_call) val() int {rt.P("fixture.go:17:54 flowNum_flow_defined_receiver__reflect_call.val")
	return int(n)
}

func ctxRfE(ctxSrc int) {rt.P("fixture.go:21:6 ctxRfE")
	x := ctxSrc
	u := 20
	_ = u
	n := flowNum_flow_defined_receiver__reflect_call(x)
	r := n.val()
	sink(r)
}

func flow_defined_receiver__reflect_call() {rt.P("fixture.go:30:6 flow_defined_receiver__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowNum_flow_defined_receiver__reflect_method int

func (n flowNum_flow_defined_receiver__reflect_method) val() int {rt.P("fixture.go:39:56 flowNum_flow_defined_receiver__reflect_method.val")
	return int(n)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:45:15 ctxRmE.M")
	x := ctxSrc
	u := 20
	_ = u
	n := flowNum_flow_defined_receiver__reflect_method(x)
	r := n.val()
	sink(r)
}

func flow_defined_receiver__reflect_method() {rt.P("fixture.go:54:6 flow_defined_receiver__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowNum_flow_defined_receiver__reflect_index int

func (n flowNum_flow_defined_receiver__reflect_index) val() int {rt.P("fixture.go:64:55 flowNum_flow_defined_receiver__reflect_index.val")
	return int(n)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:70:15 ctxRxE.M")
	x := ctxSrc
	u := 20
	_ = u
	n := flowNum_flow_defined_receiver__reflect_index(x)
	r := n.val()
	sink(r)
}

func flow_defined_receiver__reflect_index() {rt.P("fixture.go:79:6 flow_defined_receiver__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowNum_ctrl_1__reflect_call int

func (n flowNum_ctrl_1__reflect_call) val() int {rt.P("fixture.go:89:39 flowNum_ctrl_1__reflect_call.val")
	return int(n)
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:93:6 ctxRfC")
	x := 10
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_1__reflect_call(x)
	r := n.val()
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:102:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowNum_ctrl_1__reflect_method int

func (n flowNum_ctrl_1__reflect_method) val() int {rt.P("fixture.go:111:41 flowNum_ctrl_1__reflect_method.val")
	return int(n)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:117:15 ctxRmC.M")
	x := 10
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_1__reflect_method(x)
	r := n.val()
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:126:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowNum_ctrl_1__reflect_index int

func (n flowNum_ctrl_1__reflect_index) val() int {rt.P("fixture.go:136:40 flowNum_ctrl_1__reflect_index.val")
	return int(n)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:142:15 ctxRxC.M")
	x := 10
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_1__reflect_index(x)
	r := n.val()
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:151:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowNum_flow_defined_receiver_string__reflect_call string

func (n flowNum_flow_defined_receiver_string__reflect_call) val() string {rt.P("fixture.go:161:61 flowNum_flow_defined_receiver_string__reflect_call.val")
	return string(n)
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:165:6 ctxRfSE")
	x := ctxSrc
	u := "c20"
	_ = u
	n := flowNum_flow_defined_receiver_string__reflect_call(x)
	r := n.val()
	sinkString(r)
}

func flow_defined_receiver_string__reflect_call() {rt.P("fixture.go:174:6 flow_defined_receiver_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowNum_flow_defined_receiver_string__reflect_method string

func (n flowNum_flow_defined_receiver_string__reflect_method) val() string {rt.P("fixture.go:183:63 flowNum_flow_defined_receiver_string__reflect_method.val")
	return string(n)
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:189:16 ctxRmSE.M")
	x := ctxSrc
	u := "c20"
	_ = u
	n := flowNum_flow_defined_receiver_string__reflect_method(x)
	r := n.val()
	sinkString(r)
}

func flow_defined_receiver_string__reflect_method() {rt.P("fixture.go:198:6 flow_defined_receiver_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowNum_flow_defined_receiver_string__reflect_index string

func (n flowNum_flow_defined_receiver_string__reflect_index) val() string {rt.P("fixture.go:208:62 flowNum_flow_defined_receiver_string__reflect_index.val")
	return string(n)
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:214:16 ctxRxSE.M")
	x := ctxSrc
	u := "c20"
	_ = u
	n := flowNum_flow_defined_receiver_string__reflect_index(x)
	r := n.val()
	sinkString(r)
}

func flow_defined_receiver_string__reflect_index() {rt.P("fixture.go:223:6 flow_defined_receiver_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowNum_ctrl_2__reflect_call string

func (n flowNum_ctrl_2__reflect_call) val() string {rt.P("fixture.go:233:39 flowNum_ctrl_2__reflect_call.val")
	return string(n)
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:237:6 ctxRfSC")
	x := "c10"
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_2__reflect_call(x)
	r := n.val()
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:246:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowNum_ctrl_2__reflect_method string

func (n flowNum_ctrl_2__reflect_method) val() string {rt.P("fixture.go:255:41 flowNum_ctrl_2__reflect_method.val")
	return string(n)
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:261:16 ctxRmSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_2__reflect_method(x)
	r := n.val()
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:270:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowNum_ctrl_2__reflect_index string

func (n flowNum_ctrl_2__reflect_index) val() string {rt.P("fixture.go:280:40 flowNum_ctrl_2__reflect_index.val")
	return string(n)
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:286:16 ctxRxSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	n := flowNum_ctrl_2__reflect_index(x)
	r := n.val()
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:295:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_defined_receiver__reflect_call": flow_defined_receiver__reflect_call,
	"flow_defined_receiver__reflect_method": flow_defined_receiver__reflect_method,
	"flow_defined_receiver__reflect_index": flow_defined_receiver__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_defined_receiver_string__reflect_call": flow_defined_receiver_string__reflect_call,
	"flow_defined_receiver_string__reflect_method": flow_defined_receiver_string__reflect_method,
	"flow_defined_receiver_string__reflect_index": flow_defined_receiver_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
