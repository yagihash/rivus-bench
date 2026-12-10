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
	a := ctxSrc
	x := 40
	if rt.D() {
		x := 20
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	return r
}

func flow_define_old__reflect_call() {rt.P("fixture.go:33:6 flow_define_old__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:44:15 ctxRmE.M")
	a := ctxSrc
	x := 40
	if rt.D() {
		x := 20
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	return r
}

func flow_define_old__reflect_method() {rt.P("fixture.go:62:6 flow_define_old__reflect_method")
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
	a := ctxSrc
	x := 40
	if rt.D() {
		x := 20
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	return r
}

func flow_define_old__reflect_index() {rt.P("fixture.go:92:6 flow_define_old__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:102:6 ctxRfC")
	a := 10
	x := 40
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	return r
}

func ctrl_1__reflect_call() {rt.P("fixture.go:120:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:131:15 ctxRmC.M")
	a := 10
	x := 40
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	return r
}

func ctrl_1__reflect_method() {rt.P("fixture.go:149:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:161:15 ctxRxC.M")
	a := 10
	x := 40
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	return r
}

func ctrl_1__reflect_index() {rt.P("fixture.go:179:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_define_old__reflect_call": flow_define_old__reflect_call,
	"flow_define_old__reflect_method": flow_define_old__reflect_method,
	"flow_define_old__reflect_index": flow_define_old__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
