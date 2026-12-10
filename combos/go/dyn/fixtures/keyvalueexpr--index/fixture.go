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
	s := []int{2: ctxSrc, 0: 20}
	r := s[2]
	sink(r)
}

func flow_index_key__reflect_call() {rt.P("fixture.go:21:6 flow_index_key__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:30:15 ctxRmE.M")
	s := []int{2: ctxSrc, 0: 20}
	r := s[2]
	sink(r)
}

func flow_index_key__reflect_method() {rt.P("fixture.go:36:6 flow_index_key__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:46:15 ctxRxE.M")
	s := []int{2: ctxSrc, 0: 20}
	r := s[2]
	sink(r)
}

func flow_index_key__reflect_index() {rt.P("fixture.go:52:6 flow_index_key__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:60:6 ctxRfC")
	s := []int{2: 10, 0: ctxSrc}
	r := s[2]
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:66:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:75:15 ctxRmC.M")
	s := []int{2: 10, 0: ctxSrc}
	r := s[2]
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:81:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:91:15 ctxRxC.M")
	s := []int{2: 10, 0: ctxSrc}
	r := s[2]
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:97:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:105:6 ctxRfSE")
	s := []string{2: ctxSrc, 0: "c20"}
	r := s[2]
	sinkString(r)
}

func flow_index_key_string__reflect_call() {rt.P("fixture.go:111:6 flow_index_key_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:120:16 ctxRmSE.M")
	s := []string{2: ctxSrc, 0: "c20"}
	r := s[2]
	sinkString(r)
}

func flow_index_key_string__reflect_method() {rt.P("fixture.go:126:6 flow_index_key_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:136:16 ctxRxSE.M")
	s := []string{2: ctxSrc, 0: "c20"}
	r := s[2]
	sinkString(r)
}

func flow_index_key_string__reflect_index() {rt.P("fixture.go:142:6 flow_index_key_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:150:6 ctxRfSC")
	s := []string{2: "c10", 0: ctxSrc}
	r := s[2]
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:156:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:165:16 ctxRmSC.M")
	s := []string{2: "c10", 0: ctxSrc}
	r := s[2]
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:171:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:181:16 ctxRxSC.M")
	s := []string{2: "c10", 0: ctxSrc}
	r := s[2]
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:187:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_index_key__reflect_call": flow_index_key__reflect_call,
	"flow_index_key__reflect_method": flow_index_key__reflect_method,
	"flow_index_key__reflect_index": flow_index_key__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_index_key_string__reflect_call": flow_index_key_string__reflect_call,
	"flow_index_key_string__reflect_method": flow_index_key_string__reflect_method,
	"flow_index_key_string__reflect_index": flow_index_key_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
