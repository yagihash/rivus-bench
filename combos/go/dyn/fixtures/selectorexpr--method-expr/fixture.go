package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowAcc_flow_expr_receiver__reflect_call struct{ base int }

func (a flowAcc_flow_expr_receiver__reflect_call) add(n int) int {rt.P("fixture.go:17:51 flowAcc_flow_expr_receiver__reflect_call.add")
	return a.base + n
}

func ctxRfE(ctxSrc int) {rt.P("fixture.go:21:6 ctxRfE")
	acc := flowAcc_flow_expr_receiver__reflect_call{base: ctxSrc}
	f := flowAcc_flow_expr_receiver__reflect_call.add
	n := 20
	u := 30
	_ = u
	r := f(acc, n)
	sink(r)
}

func flow_expr_receiver__reflect_call() {rt.P("fixture.go:31:6 flow_expr_receiver__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowAcc_flow_expr_receiver__reflect_method struct{ base int }

func (a flowAcc_flow_expr_receiver__reflect_method) add(n int) int {rt.P("fixture.go:40:53 flowAcc_flow_expr_receiver__reflect_method.add")
	return a.base + n
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:46:15 ctxRmE.M")
	acc := flowAcc_flow_expr_receiver__reflect_method{base: ctxSrc}
	f := flowAcc_flow_expr_receiver__reflect_method.add
	n := 20
	u := 30
	_ = u
	r := f(acc, n)
	sink(r)
}

func flow_expr_receiver__reflect_method() {rt.P("fixture.go:56:6 flow_expr_receiver__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowAcc_flow_expr_receiver__reflect_index struct{ base int }

func (a flowAcc_flow_expr_receiver__reflect_index) add(n int) int {rt.P("fixture.go:66:52 flowAcc_flow_expr_receiver__reflect_index.add")
	return a.base + n
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:72:15 ctxRxE.M")
	acc := flowAcc_flow_expr_receiver__reflect_index{base: ctxSrc}
	f := flowAcc_flow_expr_receiver__reflect_index.add
	n := 20
	u := 30
	_ = u
	r := f(acc, n)
	sink(r)
}

func flow_expr_receiver__reflect_index() {rt.P("fixture.go:82:6 flow_expr_receiver__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowAcc_ctrl_1__reflect_call struct{ base int }

func (a flowAcc_ctrl_1__reflect_call) add(n int) int {rt.P("fixture.go:92:39 flowAcc_ctrl_1__reflect_call.add")
	return a.base + n
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:96:6 ctxRfC")
	acc := flowAcc_ctrl_1__reflect_call{base: 10}
	f := flowAcc_ctrl_1__reflect_call.add
	n := 20
	u := ctxSrc
	_ = u
	r := f(acc, n)
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:106:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowAcc_ctrl_1__reflect_method struct{ base int }

func (a flowAcc_ctrl_1__reflect_method) add(n int) int {rt.P("fixture.go:115:41 flowAcc_ctrl_1__reflect_method.add")
	return a.base + n
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:121:15 ctxRmC.M")
	acc := flowAcc_ctrl_1__reflect_method{base: 10}
	f := flowAcc_ctrl_1__reflect_method.add
	n := 20
	u := ctxSrc
	_ = u
	r := f(acc, n)
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:131:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowAcc_ctrl_1__reflect_index struct{ base int }

func (a flowAcc_ctrl_1__reflect_index) add(n int) int {rt.P("fixture.go:141:40 flowAcc_ctrl_1__reflect_index.add")
	return a.base + n
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:147:15 ctxRxC.M")
	acc := flowAcc_ctrl_1__reflect_index{base: 10}
	f := flowAcc_ctrl_1__reflect_index.add
	n := 20
	u := ctxSrc
	_ = u
	r := f(acc, n)
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:157:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowAcc_flow_expr_receiver_string__reflect_call struct{ base string }

func (a flowAcc_flow_expr_receiver_string__reflect_call) add(n string) string {rt.P("fixture.go:167:58 flowAcc_flow_expr_receiver_string__reflect_call.add")
	return a.base + n
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:171:6 ctxRfSE")
	acc := flowAcc_flow_expr_receiver_string__reflect_call{base: ctxSrc}
	f := flowAcc_flow_expr_receiver_string__reflect_call.add
	n := "c20"
	u := "c30"
	_ = u
	r := f(acc, n)
	sinkString(r)
}

func flow_expr_receiver_string__reflect_call() {rt.P("fixture.go:181:6 flow_expr_receiver_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowAcc_flow_expr_receiver_string__reflect_method struct{ base string }

func (a flowAcc_flow_expr_receiver_string__reflect_method) add(n string) string {rt.P("fixture.go:190:60 flowAcc_flow_expr_receiver_string__reflect_method.add")
	return a.base + n
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:196:16 ctxRmSE.M")
	acc := flowAcc_flow_expr_receiver_string__reflect_method{base: ctxSrc}
	f := flowAcc_flow_expr_receiver_string__reflect_method.add
	n := "c20"
	u := "c30"
	_ = u
	r := f(acc, n)
	sinkString(r)
}

func flow_expr_receiver_string__reflect_method() {rt.P("fixture.go:206:6 flow_expr_receiver_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowAcc_flow_expr_receiver_string__reflect_index struct{ base string }

func (a flowAcc_flow_expr_receiver_string__reflect_index) add(n string) string {rt.P("fixture.go:216:59 flowAcc_flow_expr_receiver_string__reflect_index.add")
	return a.base + n
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:222:16 ctxRxSE.M")
	acc := flowAcc_flow_expr_receiver_string__reflect_index{base: ctxSrc}
	f := flowAcc_flow_expr_receiver_string__reflect_index.add
	n := "c20"
	u := "c30"
	_ = u
	r := f(acc, n)
	sinkString(r)
}

func flow_expr_receiver_string__reflect_index() {rt.P("fixture.go:232:6 flow_expr_receiver_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowAcc_ctrl_2__reflect_call struct{ base string }

func (a flowAcc_ctrl_2__reflect_call) add(n string) string {rt.P("fixture.go:242:39 flowAcc_ctrl_2__reflect_call.add")
	return a.base + n
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:246:6 ctxRfSC")
	acc := flowAcc_ctrl_2__reflect_call{base: "c10"}
	f := flowAcc_ctrl_2__reflect_call.add
	n := "c20"
	u := ctxSrc
	_ = u
	r := f(acc, n)
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:256:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowAcc_ctrl_2__reflect_method struct{ base string }

func (a flowAcc_ctrl_2__reflect_method) add(n string) string {rt.P("fixture.go:265:41 flowAcc_ctrl_2__reflect_method.add")
	return a.base + n
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:271:16 ctxRmSC.M")
	acc := flowAcc_ctrl_2__reflect_method{base: "c10"}
	f := flowAcc_ctrl_2__reflect_method.add
	n := "c20"
	u := ctxSrc
	_ = u
	r := f(acc, n)
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:281:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowAcc_ctrl_2__reflect_index struct{ base string }

func (a flowAcc_ctrl_2__reflect_index) add(n string) string {rt.P("fixture.go:291:40 flowAcc_ctrl_2__reflect_index.add")
	return a.base + n
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:297:16 ctxRxSC.M")
	acc := flowAcc_ctrl_2__reflect_index{base: "c10"}
	f := flowAcc_ctrl_2__reflect_index.add
	n := "c20"
	u := ctxSrc
	_ = u
	r := f(acc, n)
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
	"flow_expr_receiver__reflect_call": flow_expr_receiver__reflect_call,
	"flow_expr_receiver__reflect_method": flow_expr_receiver__reflect_method,
	"flow_expr_receiver__reflect_index": flow_expr_receiver__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_expr_receiver_string__reflect_call": flow_expr_receiver_string__reflect_call,
	"flow_expr_receiver_string__reflect_method": flow_expr_receiver_string__reflect_method,
	"flow_expr_receiver_string__reflect_index": flow_expr_receiver_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
