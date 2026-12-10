package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowIdent[T any](v T) T {rt.P("fixture.go:15:6 flowIdent")
	return v
}

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:19:6 ctxRfE")
	x := ctxSrc
	u := 20
	_ = u
	r := flowIdent[int](x)
	return r
}

func flow_generic_call__reflect_call() {rt.P("fixture.go:27:6 flow_generic_call__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:38:15 ctxRmE.M")
	x := ctxSrc
	u := 20
	_ = u
	r := flowIdent[int](x)
	return r
}

func flow_generic_call__reflect_method() {rt.P("fixture.go:46:6 flow_generic_call__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:58:15 ctxRxE.M")
	x := ctxSrc
	u := 20
	_ = u
	r := flowIdent[int](x)
	return r
}

func flow_generic_call__reflect_index() {rt.P("fixture.go:66:6 flow_generic_call__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:76:6 ctxRfC")
	x := 10
	u := ctxSrc
	_ = u
	r := flowIdent[int](x)
	return r
}

func ctrl_1__reflect_call() {rt.P("fixture.go:84:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:95:15 ctxRmC.M")
	x := 10
	u := ctxSrc
	_ = u
	r := flowIdent[int](x)
	return r
}

func ctrl_1__reflect_method() {rt.P("fixture.go:103:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:115:15 ctxRxC.M")
	x := 10
	u := ctxSrc
	_ = u
	r := flowIdent[int](x)
	return r
}

func ctrl_1__reflect_index() {rt.P("fixture.go:123:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_generic_call__reflect_call": flow_generic_call__reflect_call,
	"flow_generic_call__reflect_method": flow_generic_call__reflect_method,
	"flow_generic_call__reflect_index": flow_generic_call__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
