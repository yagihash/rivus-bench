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
	n := 30 & 3
	r := 20
	a := ctxSrc
	u := 40
	_ = u
	k := 0
	for k < n && rt.D() {
		r = a
		k++
	}
	return r
}

func flow_body__reflect_call() {rt.P("fixture.go:29:6 flow_body__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:40:15 ctxRmE.M")
	n := 30 & 3
	r := 20
	a := ctxSrc
	u := 40
	_ = u
	k := 0
	for k < n && rt.D() {
		r = a
		k++
	}
	return r
}

func flow_body__reflect_method() {rt.P("fixture.go:54:6 flow_body__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:66:15 ctxRxE.M")
	n := 30 & 3
	r := 20
	a := ctxSrc
	u := 40
	_ = u
	k := 0
	for k < n && rt.D() {
		r = a
		k++
	}
	return r
}

func flow_body__reflect_index() {rt.P("fixture.go:80:6 flow_body__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctxRfI(ctxSrc int) int {rt.P("fixture.go:90:6 ctxRfI")
	n := ctxSrc & 3
	r := 20
	a := 10
	u := 40
	_ = u
	k := 0
	for k < n && rt.D() {
		r = a
		k++
	}
	return r
}

func flow_count__reflect_call() {rt.P("fixture.go:104:6 flow_count__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfI)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRmI struct{}

func (ctxRmI) M(ctxSrc int) int {rt.P("fixture.go:115:15 ctxRmI.M")
	n := ctxSrc & 3
	r := 20
	a := 10
	u := 40
	_ = u
	k := 0
	for k < n && rt.D() {
		r = a
		k++
	}
	return r
}

func flow_count__reflect_method() {rt.P("fixture.go:129:6 flow_count__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmI{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRxI struct{}

func (ctxRxI) M(ctxSrc int) int {rt.P("fixture.go:141:15 ctxRxI.M")
	n := ctxSrc & 3
	r := 20
	a := 10
	u := 40
	_ = u
	k := 0
	for k < n && rt.D() {
		r = a
		k++
	}
	return r
}

func flow_count__reflect_index() {rt.P("fixture.go:155:6 flow_count__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxI{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:165:6 ctxRfC")
	n := 30 & 3
	r := 20
	a := 10
	u := ctxSrc
	_ = u
	k := 0
	for k < n && rt.D() {
		r = a
		k++
	}
	return r
}

func ctrl_1__reflect_call() {rt.P("fixture.go:179:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:190:15 ctxRmC.M")
	n := 30 & 3
	r := 20
	a := 10
	u := ctxSrc
	_ = u
	k := 0
	for k < n && rt.D() {
		r = a
		k++
	}
	return r
}

func ctrl_1__reflect_method() {rt.P("fixture.go:204:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:216:15 ctxRxC.M")
	n := 30 & 3
	r := 20
	a := 10
	u := ctxSrc
	_ = u
	k := 0
	for k < n && rt.D() {
		r = a
		k++
	}
	return r
}

func ctrl_1__reflect_index() {rt.P("fixture.go:230:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_body__reflect_call": flow_body__reflect_call,
	"flow_body__reflect_method": flow_body__reflect_method,
	"flow_body__reflect_index": flow_body__reflect_index,
	"flow_count__reflect_call": flow_count__reflect_call,
	"flow_count__reflect_method": flow_count__reflect_method,
	"flow_count__reflect_index": flow_count__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
