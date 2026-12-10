package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowPt_flow_elided_field__reflect_call struct{ x, y int }

func ctxRfE(ctxSrc int) {rt.P("fixture.go:17:6 ctxRfE")
	s := []flowPt_flow_elided_field__reflect_call{{x: ctxSrc, y: 20}}
	r := s[0].x
	sink(r)
}

func flow_elided_field__reflect_call() {rt.P("fixture.go:23:6 flow_elided_field__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowPt_flow_elided_field__reflect_method struct{ x, y int }

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:34:15 ctxRmE.M")
	s := []flowPt_flow_elided_field__reflect_method{{x: ctxSrc, y: 20}}
	r := s[0].x
	sink(r)
}

func flow_elided_field__reflect_method() {rt.P("fixture.go:40:6 flow_elided_field__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowPt_flow_elided_field__reflect_index struct{ x, y int }

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:52:15 ctxRxE.M")
	s := []flowPt_flow_elided_field__reflect_index{{x: ctxSrc, y: 20}}
	r := s[0].x
	sink(r)
}

func flow_elided_field__reflect_index() {rt.P("fixture.go:58:6 flow_elided_field__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowPt_ctrl_1__reflect_call struct{ x, y int }

func ctxRfC(ctxSrc int) {rt.P("fixture.go:68:6 ctxRfC")
	s := []flowPt_ctrl_1__reflect_call{{x: 10, y: ctxSrc}}
	r := s[0].x
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:74:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowPt_ctrl_1__reflect_method struct{ x, y int }

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:85:15 ctxRmC.M")
	s := []flowPt_ctrl_1__reflect_method{{x: 10, y: ctxSrc}}
	r := s[0].x
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:91:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowPt_ctrl_1__reflect_index struct{ x, y int }

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:103:15 ctxRxC.M")
	s := []flowPt_ctrl_1__reflect_index{{x: 10, y: ctxSrc}}
	r := s[0].x
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:109:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowPt_flow_elided_field_string__reflect_call struct{ x, y string }

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:119:6 ctxRfSE")
	s := []flowPt_flow_elided_field_string__reflect_call{{x: ctxSrc, y: "c20"}}
	r := s[0].x
	sinkString(r)
}

func flow_elided_field_string__reflect_call() {rt.P("fixture.go:125:6 flow_elided_field_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowPt_flow_elided_field_string__reflect_method struct{ x, y string }

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:136:16 ctxRmSE.M")
	s := []flowPt_flow_elided_field_string__reflect_method{{x: ctxSrc, y: "c20"}}
	r := s[0].x
	sinkString(r)
}

func flow_elided_field_string__reflect_method() {rt.P("fixture.go:142:6 flow_elided_field_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowPt_flow_elided_field_string__reflect_index struct{ x, y string }

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:154:16 ctxRxSE.M")
	s := []flowPt_flow_elided_field_string__reflect_index{{x: ctxSrc, y: "c20"}}
	r := s[0].x
	sinkString(r)
}

func flow_elided_field_string__reflect_index() {rt.P("fixture.go:160:6 flow_elided_field_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowPt_ctrl_2__reflect_call struct{ x, y string }

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:170:6 ctxRfSC")
	s := []flowPt_ctrl_2__reflect_call{{x: "c10", y: ctxSrc}}
	r := s[0].x
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:176:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowPt_ctrl_2__reflect_method struct{ x, y string }

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:187:16 ctxRmSC.M")
	s := []flowPt_ctrl_2__reflect_method{{x: "c10", y: ctxSrc}}
	r := s[0].x
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:193:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowPt_ctrl_2__reflect_index struct{ x, y string }

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:205:16 ctxRxSC.M")
	s := []flowPt_ctrl_2__reflect_index{{x: "c10", y: ctxSrc}}
	r := s[0].x
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:211:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_elided_field__reflect_call": flow_elided_field__reflect_call,
	"flow_elided_field__reflect_method": flow_elided_field__reflect_method,
	"flow_elided_field__reflect_index": flow_elided_field__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_elided_field_string__reflect_call": flow_elided_field_string__reflect_call,
	"flow_elided_field_string__reflect_method": flow_elided_field_string__reflect_method,
	"flow_elided_field_string__reflect_index": flow_elided_field_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
