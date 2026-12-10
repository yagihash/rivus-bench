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

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:17:6 ctxRfE")
	s := []flowPt_flow_elided_field__reflect_call{{x: ctxSrc, y: 20}}
	r := s[0].x
	return r
}

func flow_elided_field__reflect_call() {rt.P("fixture.go:23:6 flow_elided_field__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowPt_flow_elided_field__reflect_method struct{ x, y int }

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:36:15 ctxRmE.M")
	s := []flowPt_flow_elided_field__reflect_method{{x: ctxSrc, y: 20}}
	r := s[0].x
	return r
}

func flow_elided_field__reflect_method() {rt.P("fixture.go:42:6 flow_elided_field__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowPt_flow_elided_field__reflect_index struct{ x, y int }

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:56:15 ctxRxE.M")
	s := []flowPt_flow_elided_field__reflect_index{{x: ctxSrc, y: 20}}
	r := s[0].x
	return r
}

func flow_elided_field__reflect_index() {rt.P("fixture.go:62:6 flow_elided_field__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowPt_ctrl_1__reflect_call struct{ x, y int }

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:74:6 ctxRfC")
	s := []flowPt_ctrl_1__reflect_call{{x: 10, y: ctxSrc}}
	r := s[0].x
	return r
}

func ctrl_1__reflect_call() {rt.P("fixture.go:80:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowPt_ctrl_1__reflect_method struct{ x, y int }

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:93:15 ctxRmC.M")
	s := []flowPt_ctrl_1__reflect_method{{x: 10, y: ctxSrc}}
	r := s[0].x
	return r
}

func ctrl_1__reflect_method() {rt.P("fixture.go:99:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowPt_ctrl_1__reflect_index struct{ x, y int }

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:113:15 ctxRxC.M")
	s := []flowPt_ctrl_1__reflect_index{{x: 10, y: ctxSrc}}
	r := s[0].x
	return r
}

func ctrl_1__reflect_index() {rt.P("fixture.go:119:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_elided_field__reflect_call": flow_elided_field__reflect_call,
	"flow_elided_field__reflect_method": flow_elided_field__reflect_method,
	"flow_elided_field__reflect_index": flow_elided_field__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
