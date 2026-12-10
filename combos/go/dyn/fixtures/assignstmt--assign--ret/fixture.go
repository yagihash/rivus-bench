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
	x := ctxSrc
	y := 20
	z := 30
	u := 40
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	return x
}

func flow_assign_keep__reflect_call() {rt.P("fixture.go:31:6 flow_assign_keep__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:42:15 ctxRmE.M")
	x := ctxSrc
	y := 20
	z := 30
	u := 40
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	return x
}

func flow_assign_keep__reflect_method() {rt.P("fixture.go:58:6 flow_assign_keep__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:70:15 ctxRxE.M")
	x := ctxSrc
	y := 20
	z := 30
	u := 40
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	return x
}

func flow_assign_keep__reflect_index() {rt.P("fixture.go:86:6 flow_assign_keep__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:96:6 ctxRfC")
	x := 10
	y := 20
	z := 30
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	return x
}

func ctrl_1__reflect_call() {rt.P("fixture.go:112:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:123:15 ctxRmC.M")
	x := 10
	y := 20
	z := 30
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	return x
}

func ctrl_1__reflect_method() {rt.P("fixture.go:139:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:151:15 ctxRxC.M")
	x := 10
	y := 20
	z := 30
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	return x
}

func ctrl_1__reflect_index() {rt.P("fixture.go:167:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_assign_keep__reflect_call": flow_assign_keep__reflect_call,
	"flow_assign_keep__reflect_method": flow_assign_keep__reflect_method,
	"flow_assign_keep__reflect_index": flow_assign_keep__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
