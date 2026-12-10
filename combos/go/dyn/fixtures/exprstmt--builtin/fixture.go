package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxRfE(ctxSrc int) {rt.P("fixture.go:15:6 ctxRfE")
	m := map[int]int{0: 10, 1: ctxSrc}
	delete(m, 0)
	r := m[0] + m[1]
	sink(r)
}

func flow_delete_rest__reflect_call() {rt.P("fixture.go:22:6 flow_delete_rest__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:31:15 ctxRmE.M")
	m := map[int]int{0: 10, 1: ctxSrc}
	delete(m, 0)
	r := m[0] + m[1]
	sink(r)
}

func flow_delete_rest__reflect_method() {rt.P("fixture.go:38:6 flow_delete_rest__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:48:15 ctxRxE.M")
	m := map[int]int{0: 10, 1: ctxSrc}
	delete(m, 0)
	r := m[0] + m[1]
	sink(r)
}

func flow_delete_rest__reflect_index() {rt.P("fixture.go:55:6 flow_delete_rest__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:63:6 ctxRfC")
	m := map[int]int{0: ctxSrc, 1: 20}
	delete(m, 0)
	r := m[0] + m[1]
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:70:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:79:15 ctxRmC.M")
	m := map[int]int{0: ctxSrc, 1: 20}
	delete(m, 0)
	r := m[0] + m[1]
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:86:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:96:15 ctxRxC.M")
	m := map[int]int{0: ctxSrc, 1: 20}
	delete(m, 0)
	r := m[0] + m[1]
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:103:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:111:6 ctxRfSE")
	m := map[int]string{0: "c10", 1: ctxSrc}
	delete(m, 0)
	r := m[0] + m[1]
	sinkString(r)
}

func flow_delete_rest_string__reflect_call() {rt.P("fixture.go:118:6 flow_delete_rest_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:127:16 ctxRmSE.M")
	m := map[int]string{0: "c10", 1: ctxSrc}
	delete(m, 0)
	r := m[0] + m[1]
	sinkString(r)
}

func flow_delete_rest_string__reflect_method() {rt.P("fixture.go:134:6 flow_delete_rest_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:144:16 ctxRxSE.M")
	m := map[int]string{0: "c10", 1: ctxSrc}
	delete(m, 0)
	r := m[0] + m[1]
	sinkString(r)
}

func flow_delete_rest_string__reflect_index() {rt.P("fixture.go:151:6 flow_delete_rest_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:159:6 ctxRfSC")
	m := map[int]string{0: ctxSrc, 1: "c20"}
	delete(m, 0)
	r := m[0] + m[1]
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:166:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:175:16 ctxRmSC.M")
	m := map[int]string{0: ctxSrc, 1: "c20"}
	delete(m, 0)
	r := m[0] + m[1]
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:182:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:192:16 ctxRxSC.M")
	m := map[int]string{0: ctxSrc, 1: "c20"}
	delete(m, 0)
	r := m[0] + m[1]
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:199:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_delete_rest__reflect_call": flow_delete_rest__reflect_call,
	"flow_delete_rest__reflect_method": flow_delete_rest__reflect_method,
	"flow_delete_rest__reflect_index": flow_delete_rest__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_delete_rest_string__reflect_call": flow_delete_rest_string__reflect_call,
	"flow_delete_rest_string__reflect_method": flow_delete_rest_string__reflect_method,
	"flow_delete_rest_string__reflect_index": flow_delete_rest_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
