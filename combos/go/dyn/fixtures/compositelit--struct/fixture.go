package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowPt_flow_struct_first__reflect_call struct{ x, y int }

func ctxRfE(ctxSrc int) {rt.P("fixture.go:17:6 ctxRfE")
	s := flowPt_flow_struct_first__reflect_call{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func flow_struct_first__reflect_call() {rt.P("fixture.go:28:6 flow_struct_first__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowPt_flow_struct_first__reflect_method struct{ x, y int }

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:39:15 ctxRmE.M")
	s := flowPt_flow_struct_first__reflect_method{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func flow_struct_first__reflect_method() {rt.P("fixture.go:50:6 flow_struct_first__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowPt_flow_struct_first__reflect_index struct{ x, y int }

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:62:15 ctxRxE.M")
	s := flowPt_flow_struct_first__reflect_index{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func flow_struct_first__reflect_index() {rt.P("fixture.go:73:6 flow_struct_first__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowPt_ctrl_1__reflect_call struct{ x, y int }

func ctxRfC(ctxSrc int) {rt.P("fixture.go:83:6 ctxRfC")
	s := flowPt_ctrl_1__reflect_call{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:94:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowPt_ctrl_1__reflect_method struct{ x, y int }

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:105:15 ctxRmC.M")
	s := flowPt_ctrl_1__reflect_method{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:116:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowPt_ctrl_1__reflect_index struct{ x, y int }

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:128:15 ctxRxC.M")
	s := flowPt_ctrl_1__reflect_index{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:139:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowPt_flow_struct_first_string__reflect_call struct{ x, y string }

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:149:6 ctxRfSE")
	s := flowPt_flow_struct_first_string__reflect_call{x: ctxSrc, y: "c20"}
	u := "c30"
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

func flow_struct_first_string__reflect_call() {rt.P("fixture.go:160:6 flow_struct_first_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowPt_flow_struct_first_string__reflect_method struct{ x, y string }

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:171:16 ctxRmSE.M")
	s := flowPt_flow_struct_first_string__reflect_method{x: ctxSrc, y: "c20"}
	u := "c30"
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

func flow_struct_first_string__reflect_method() {rt.P("fixture.go:182:6 flow_struct_first_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowPt_flow_struct_first_string__reflect_index struct{ x, y string }

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:194:16 ctxRxSE.M")
	s := flowPt_flow_struct_first_string__reflect_index{x: ctxSrc, y: "c20"}
	u := "c30"
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

func flow_struct_first_string__reflect_index() {rt.P("fixture.go:205:6 flow_struct_first_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowPt_ctrl_2__reflect_call struct{ x, y string }

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:215:6 ctxRfSC")
	s := flowPt_ctrl_2__reflect_call{x: "c10", y: "c20"}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:226:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowPt_ctrl_2__reflect_method struct{ x, y string }

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:237:16 ctxRmSC.M")
	s := flowPt_ctrl_2__reflect_method{x: "c10", y: "c20"}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:248:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowPt_ctrl_2__reflect_index struct{ x, y string }

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:260:16 ctxRxSC.M")
	s := flowPt_ctrl_2__reflect_index{x: "c10", y: "c20"}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:271:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_struct_first__reflect_call": flow_struct_first__reflect_call,
	"flow_struct_first__reflect_method": flow_struct_first__reflect_method,
	"flow_struct_first__reflect_index": flow_struct_first__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_struct_first_string__reflect_call": flow_struct_first_string__reflect_call,
	"flow_struct_first_string__reflect_method": flow_struct_first_string__reflect_method,
	"flow_struct_first_string__reflect_index": flow_struct_first_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
