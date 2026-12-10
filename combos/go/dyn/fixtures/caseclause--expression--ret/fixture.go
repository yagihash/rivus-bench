package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:15:6 ctxRfE")
	t := 0
	k := 30 & 1
	u := 40
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = ctxSrc
	default:
		r = 20
	}
	return r
}

func flow_case_match__reflect_call() {rt.P("fixture.go:33:6 flow_case_match__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:44:15 ctxRmE.M")
	t := 0
	k := 30 & 1
	u := 40
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = ctxSrc
	default:
		r = 20
	}
	return r
}

func flow_case_match__reflect_method() {rt.P("fixture.go:62:6 flow_case_match__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:74:15 ctxRxE.M")
	t := 0
	k := 30 & 1
	u := 40
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = ctxSrc
	default:
		r = 20
	}
	return r
}

func flow_case_match__reflect_index() {rt.P("fixture.go:92:6 flow_case_match__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctxRfI(ctxSrc int) int {rt.P("fixture.go:102:6 ctxRfI")
	t := 0
	k := ctxSrc & 1
	u := 40
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = 10
	default:
		r = 20
	}
	return r
}

func flow_case_expr__reflect_call() {rt.P("fixture.go:120:6 flow_case_expr__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfI)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRmI struct{}

func (ctxRmI) M(ctxSrc int) int {rt.P("fixture.go:131:15 ctxRmI.M")
	t := 0
	k := ctxSrc & 1
	u := 40
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = 10
	default:
		r = 20
	}
	return r
}

func flow_case_expr__reflect_method() {rt.P("fixture.go:149:6 flow_case_expr__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmI{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRxI struct{}

func (ctxRxI) M(ctxSrc int) int {rt.P("fixture.go:161:15 ctxRxI.M")
	t := 0
	k := ctxSrc & 1
	u := 40
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = 10
	default:
		r = 20
	}
	return r
}

func flow_case_expr__reflect_index() {rt.P("fixture.go:179:6 flow_case_expr__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxI{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:189:6 ctxRfC")
	t := 0
	k := 30 & 1
	u := ctxSrc
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = 10
	default:
		r = 20
	}
	return r
}

func ctrl_1__reflect_call() {rt.P("fixture.go:207:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:218:15 ctxRmC.M")
	t := 0
	k := 30 & 1
	u := ctxSrc
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = 10
	default:
		r = 20
	}
	return r
}

func ctrl_1__reflect_method() {rt.P("fixture.go:236:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:248:15 ctxRxC.M")
	t := 0
	k := 30 & 1
	u := ctxSrc
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = 10
	default:
		r = 20
	}
	return r
}

func ctrl_1__reflect_index() {rt.P("fixture.go:266:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_case_match__reflect_call": flow_case_match__reflect_call,
	"flow_case_match__reflect_method": flow_case_match__reflect_method,
	"flow_case_match__reflect_index": flow_case_match__reflect_index,
	"flow_case_expr__reflect_call": flow_case_expr__reflect_call,
	"flow_case_expr__reflect_method": flow_case_expr__reflect_method,
	"flow_case_expr__reflect_index": flow_case_expr__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
