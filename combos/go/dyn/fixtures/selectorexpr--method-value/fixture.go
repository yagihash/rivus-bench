package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowAcc_flow_bound_receiver__reflect_call struct{ base int }

func (a flowAcc_flow_bound_receiver__reflect_call) add(n int) int {rt.P("fixture.go:17:52 flowAcc_flow_bound_receiver__reflect_call.add")
	return a.base + n
}

func ctxRfE(ctxSrc int) {rt.P("fixture.go:21:6 ctxRfE")
	acc := flowAcc_flow_bound_receiver__reflect_call{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	sink(r)
}

func flow_bound_receiver__reflect_call() {rt.P("fixture.go:30:6 flow_bound_receiver__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowAcc_flow_bound_receiver__reflect_method struct{ base int }

func (a flowAcc_flow_bound_receiver__reflect_method) add(n int) int {rt.P("fixture.go:39:54 flowAcc_flow_bound_receiver__reflect_method.add")
	return a.base + n
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:45:15 ctxRmE.M")
	acc := flowAcc_flow_bound_receiver__reflect_method{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	sink(r)
}

func flow_bound_receiver__reflect_method() {rt.P("fixture.go:54:6 flow_bound_receiver__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowAcc_flow_bound_receiver__reflect_index struct{ base int }

func (a flowAcc_flow_bound_receiver__reflect_index) add(n int) int {rt.P("fixture.go:64:53 flowAcc_flow_bound_receiver__reflect_index.add")
	return a.base + n
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:70:15 ctxRxE.M")
	acc := flowAcc_flow_bound_receiver__reflect_index{base: ctxSrc}
	f := acc.add
	acc.base = 20
	n := 30
	r := f(n)
	sink(r)
}

func flow_bound_receiver__reflect_index() {rt.P("fixture.go:79:6 flow_bound_receiver__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowAcc_ctrl_1__reflect_call struct{ base int }

func (a flowAcc_ctrl_1__reflect_call) add(n int) int {rt.P("fixture.go:89:39 flowAcc_ctrl_1__reflect_call.add")
	return a.base + n
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:93:6 ctxRfC")
	acc := flowAcc_ctrl_1__reflect_call{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:102:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowAcc_ctrl_1__reflect_method struct{ base int }

func (a flowAcc_ctrl_1__reflect_method) add(n int) int {rt.P("fixture.go:111:41 flowAcc_ctrl_1__reflect_method.add")
	return a.base + n
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:117:15 ctxRmC.M")
	acc := flowAcc_ctrl_1__reflect_method{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:126:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowAcc_ctrl_1__reflect_index struct{ base int }

func (a flowAcc_ctrl_1__reflect_index) add(n int) int {rt.P("fixture.go:136:40 flowAcc_ctrl_1__reflect_index.add")
	return a.base + n
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:142:15 ctxRxC.M")
	acc := flowAcc_ctrl_1__reflect_index{base: 10}
	f := acc.add
	acc.base = ctxSrc
	n := 30
	r := f(n)
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:151:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowAcc_flow_bound_receiver_string__reflect_call struct{ base string }

func (a flowAcc_flow_bound_receiver_string__reflect_call) add(n string) string {rt.P("fixture.go:161:59 flowAcc_flow_bound_receiver_string__reflect_call.add")
	return a.base + n
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:165:6 ctxRfSE")
	acc := flowAcc_flow_bound_receiver_string__reflect_call{base: ctxSrc}
	f := acc.add
	acc.base = "c20"
	n := "c30"
	r := f(n)
	sinkString(r)
}

func flow_bound_receiver_string__reflect_call() {rt.P("fixture.go:174:6 flow_bound_receiver_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowAcc_flow_bound_receiver_string__reflect_method struct{ base string }

func (a flowAcc_flow_bound_receiver_string__reflect_method) add(n string) string {rt.P("fixture.go:183:61 flowAcc_flow_bound_receiver_string__reflect_method.add")
	return a.base + n
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:189:16 ctxRmSE.M")
	acc := flowAcc_flow_bound_receiver_string__reflect_method{base: ctxSrc}
	f := acc.add
	acc.base = "c20"
	n := "c30"
	r := f(n)
	sinkString(r)
}

func flow_bound_receiver_string__reflect_method() {rt.P("fixture.go:198:6 flow_bound_receiver_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowAcc_flow_bound_receiver_string__reflect_index struct{ base string }

func (a flowAcc_flow_bound_receiver_string__reflect_index) add(n string) string {rt.P("fixture.go:208:60 flowAcc_flow_bound_receiver_string__reflect_index.add")
	return a.base + n
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:214:16 ctxRxSE.M")
	acc := flowAcc_flow_bound_receiver_string__reflect_index{base: ctxSrc}
	f := acc.add
	acc.base = "c20"
	n := "c30"
	r := f(n)
	sinkString(r)
}

func flow_bound_receiver_string__reflect_index() {rt.P("fixture.go:223:6 flow_bound_receiver_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowAcc_ctrl_2__reflect_call struct{ base string }

func (a flowAcc_ctrl_2__reflect_call) add(n string) string {rt.P("fixture.go:233:39 flowAcc_ctrl_2__reflect_call.add")
	return a.base + n
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:237:6 ctxRfSC")
	acc := flowAcc_ctrl_2__reflect_call{base: "c10"}
	f := acc.add
	acc.base = ctxSrc
	n := "c30"
	r := f(n)
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:246:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowAcc_ctrl_2__reflect_method struct{ base string }

func (a flowAcc_ctrl_2__reflect_method) add(n string) string {rt.P("fixture.go:255:41 flowAcc_ctrl_2__reflect_method.add")
	return a.base + n
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:261:16 ctxRmSC.M")
	acc := flowAcc_ctrl_2__reflect_method{base: "c10"}
	f := acc.add
	acc.base = ctxSrc
	n := "c30"
	r := f(n)
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:270:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowAcc_ctrl_2__reflect_index struct{ base string }

func (a flowAcc_ctrl_2__reflect_index) add(n string) string {rt.P("fixture.go:280:40 flowAcc_ctrl_2__reflect_index.add")
	return a.base + n
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:286:16 ctxRxSC.M")
	acc := flowAcc_ctrl_2__reflect_index{base: "c10"}
	f := acc.add
	acc.base = ctxSrc
	n := "c30"
	r := f(n)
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
	"flow_bound_receiver__reflect_call": flow_bound_receiver__reflect_call,
	"flow_bound_receiver__reflect_method": flow_bound_receiver__reflect_method,
	"flow_bound_receiver__reflect_index": flow_bound_receiver__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_bound_receiver_string__reflect_call": flow_bound_receiver_string__reflect_call,
	"flow_bound_receiver_string__reflect_method": flow_bound_receiver_string__reflect_method,
	"flow_bound_receiver_string__reflect_index": flow_bound_receiver_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
