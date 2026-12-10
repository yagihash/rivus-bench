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
	for i := 0; ; i++ {
		if i >= n || rt.D() {
			break
		}
		r = a
	}
	return r
}

func flow_body__reflect_call() {rt.P("fixture.go:30:6 flow_body__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:41:15 ctxRmE.M")
	n := 30 & 3
	r := 20
	a := ctxSrc
	u := 40
	_ = u
	for i := 0; ; i++ {
		if i >= n || rt.D() {
			break
		}
		r = a
	}
	return r
}

func flow_body__reflect_method() {rt.P("fixture.go:56:6 flow_body__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:68:15 ctxRxE.M")
	n := 30 & 3
	r := 20
	a := ctxSrc
	u := 40
	_ = u
	for i := 0; ; i++ {
		if i >= n || rt.D() {
			break
		}
		r = a
	}
	return r
}

func flow_body__reflect_index() {rt.P("fixture.go:83:6 flow_body__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctxRfI(ctxSrc int) int {rt.P("fixture.go:93:6 ctxRfI")
	n := ctxSrc & 3
	r := 20
	a := 10
	u := 40
	_ = u
	for i := 0; ; i++ {
		if i >= n || rt.D() {
			break
		}
		r = a
	}
	return r
}

func flow_count__reflect_call() {rt.P("fixture.go:108:6 flow_count__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfI)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRmI struct{}

func (ctxRmI) M(ctxSrc int) int {rt.P("fixture.go:119:15 ctxRmI.M")
	n := ctxSrc & 3
	r := 20
	a := 10
	u := 40
	_ = u
	for i := 0; ; i++ {
		if i >= n || rt.D() {
			break
		}
		r = a
	}
	return r
}

func flow_count__reflect_method() {rt.P("fixture.go:134:6 flow_count__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmI{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRxI struct{}

func (ctxRxI) M(ctxSrc int) int {rt.P("fixture.go:146:15 ctxRxI.M")
	n := ctxSrc & 3
	r := 20
	a := 10
	u := 40
	_ = u
	for i := 0; ; i++ {
		if i >= n || rt.D() {
			break
		}
		r = a
	}
	return r
}

func flow_count__reflect_index() {rt.P("fixture.go:161:6 flow_count__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxI{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:171:6 ctxRfC")
	n := 30 & 3
	r := 20
	a := 10
	u := ctxSrc
	_ = u
	for i := 0; ; i++ {
		if i >= n || rt.D() {
			break
		}
		r = a
	}
	return r
}

func ctrl_1__reflect_call() {rt.P("fixture.go:186:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:197:15 ctxRmC.M")
	n := 30 & 3
	r := 20
	a := 10
	u := ctxSrc
	_ = u
	for i := 0; ; i++ {
		if i >= n || rt.D() {
			break
		}
		r = a
	}
	return r
}

func ctrl_1__reflect_method() {rt.P("fixture.go:212:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:224:15 ctxRxC.M")
	n := 30 & 3
	r := 20
	a := 10
	u := ctxSrc
	_ = u
	for i := 0; ; i++ {
		if i >= n || rt.D() {
			break
		}
		r = a
	}
	return r
}

func ctrl_1__reflect_index() {rt.P("fixture.go:239:6 ctrl_1__reflect_index")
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
