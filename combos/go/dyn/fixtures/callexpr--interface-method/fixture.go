package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowAdderflow_iface_receiver__reflect_call interface{ add(n int) int }

type flowImplflow_iface_receiver__reflect_call struct{ base int }

func (a flowImplflow_iface_receiver__reflect_call) add(n int) int {rt.P("fixture.go:19:52 flowImplflow_iface_receiver__reflect_call.add")
	return a.base + n
}

func ctxRfE(ctxSrc int) {rt.P("fixture.go:23:6 ctxRfE")
	var s flowAdderflow_iface_receiver__reflect_call = flowImplflow_iface_receiver__reflect_call{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

func flow_iface_receiver__reflect_call() {rt.P("fixture.go:32:6 flow_iface_receiver__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowAdderflow_iface_receiver__reflect_method interface{ add(n int) int }

type flowImplflow_iface_receiver__reflect_method struct{ base int }

func (a flowImplflow_iface_receiver__reflect_method) add(n int) int {rt.P("fixture.go:43:54 flowImplflow_iface_receiver__reflect_method.add")
	return a.base + n
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:49:15 ctxRmE.M")
	var s flowAdderflow_iface_receiver__reflect_method = flowImplflow_iface_receiver__reflect_method{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

func flow_iface_receiver__reflect_method() {rt.P("fixture.go:58:6 flow_iface_receiver__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowAdderflow_iface_receiver__reflect_index interface{ add(n int) int }

type flowImplflow_iface_receiver__reflect_index struct{ base int }

func (a flowImplflow_iface_receiver__reflect_index) add(n int) int {rt.P("fixture.go:70:53 flowImplflow_iface_receiver__reflect_index.add")
	return a.base + n
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:76:15 ctxRxE.M")
	var s flowAdderflow_iface_receiver__reflect_index = flowImplflow_iface_receiver__reflect_index{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

func flow_iface_receiver__reflect_index() {rt.P("fixture.go:85:6 flow_iface_receiver__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowAdderctrl_1__reflect_call interface{ add(n int) int }

type flowImplctrl_1__reflect_call struct{ base int }

func (a flowImplctrl_1__reflect_call) add(n int) int {rt.P("fixture.go:97:39 flowImplctrl_1__reflect_call.add")
	return a.base + n
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:101:6 ctxRfC")
	var s flowAdderctrl_1__reflect_call = flowImplctrl_1__reflect_call{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:110:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowAdderctrl_1__reflect_method interface{ add(n int) int }

type flowImplctrl_1__reflect_method struct{ base int }

func (a flowImplctrl_1__reflect_method) add(n int) int {rt.P("fixture.go:121:41 flowImplctrl_1__reflect_method.add")
	return a.base + n
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:127:15 ctxRmC.M")
	var s flowAdderctrl_1__reflect_method = flowImplctrl_1__reflect_method{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:136:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowAdderctrl_1__reflect_index interface{ add(n int) int }

type flowImplctrl_1__reflect_index struct{ base int }

func (a flowImplctrl_1__reflect_index) add(n int) int {rt.P("fixture.go:148:40 flowImplctrl_1__reflect_index.add")
	return a.base + n
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:154:15 ctxRxC.M")
	var s flowAdderctrl_1__reflect_index = flowImplctrl_1__reflect_index{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:163:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowAdderflow_iface_receiver_string__reflect_call interface{ add(n string) string }

type flowImplflow_iface_receiver_string__reflect_call struct{ base string }

func (a flowImplflow_iface_receiver_string__reflect_call) add(n string) string {rt.P("fixture.go:175:59 flowImplflow_iface_receiver_string__reflect_call.add")
	return a.base + n
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:179:6 ctxRfSE")
	var s flowAdderflow_iface_receiver_string__reflect_call = flowImplflow_iface_receiver_string__reflect_call{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
}

func flow_iface_receiver_string__reflect_call() {rt.P("fixture.go:188:6 flow_iface_receiver_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowAdderflow_iface_receiver_string__reflect_method interface{ add(n string) string }

type flowImplflow_iface_receiver_string__reflect_method struct{ base string }

func (a flowImplflow_iface_receiver_string__reflect_method) add(n string) string {rt.P("fixture.go:199:61 flowImplflow_iface_receiver_string__reflect_method.add")
	return a.base + n
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:205:16 ctxRmSE.M")
	var s flowAdderflow_iface_receiver_string__reflect_method = flowImplflow_iface_receiver_string__reflect_method{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
}

func flow_iface_receiver_string__reflect_method() {rt.P("fixture.go:214:6 flow_iface_receiver_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowAdderflow_iface_receiver_string__reflect_index interface{ add(n string) string }

type flowImplflow_iface_receiver_string__reflect_index struct{ base string }

func (a flowImplflow_iface_receiver_string__reflect_index) add(n string) string {rt.P("fixture.go:226:60 flowImplflow_iface_receiver_string__reflect_index.add")
	return a.base + n
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:232:16 ctxRxSE.M")
	var s flowAdderflow_iface_receiver_string__reflect_index = flowImplflow_iface_receiver_string__reflect_index{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
}

func flow_iface_receiver_string__reflect_index() {rt.P("fixture.go:241:6 flow_iface_receiver_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowAdderctrl_2__reflect_call interface{ add(n string) string }

type flowImplctrl_2__reflect_call struct{ base string }

func (a flowImplctrl_2__reflect_call) add(n string) string {rt.P("fixture.go:253:39 flowImplctrl_2__reflect_call.add")
	return a.base + n
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:257:6 ctxRfSC")
	var s flowAdderctrl_2__reflect_call = flowImplctrl_2__reflect_call{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := s.add(n)
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:266:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowAdderctrl_2__reflect_method interface{ add(n string) string }

type flowImplctrl_2__reflect_method struct{ base string }

func (a flowImplctrl_2__reflect_method) add(n string) string {rt.P("fixture.go:277:41 flowImplctrl_2__reflect_method.add")
	return a.base + n
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:283:16 ctxRmSC.M")
	var s flowAdderctrl_2__reflect_method = flowImplctrl_2__reflect_method{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := s.add(n)
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:292:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowAdderctrl_2__reflect_index interface{ add(n string) string }

type flowImplctrl_2__reflect_index struct{ base string }

func (a flowImplctrl_2__reflect_index) add(n string) string {rt.P("fixture.go:304:40 flowImplctrl_2__reflect_index.add")
	return a.base + n
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:310:16 ctxRxSC.M")
	var s flowAdderctrl_2__reflect_index = flowImplctrl_2__reflect_index{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := s.add(n)
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:319:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_iface_receiver__reflect_call": flow_iface_receiver__reflect_call,
	"flow_iface_receiver__reflect_method": flow_iface_receiver__reflect_method,
	"flow_iface_receiver__reflect_index": flow_iface_receiver__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_iface_receiver_string__reflect_call": flow_iface_receiver_string__reflect_call,
	"flow_iface_receiver_string__reflect_method": flow_iface_receiver_string__reflect_method,
	"flow_iface_receiver_string__reflect_index": flow_iface_receiver_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
