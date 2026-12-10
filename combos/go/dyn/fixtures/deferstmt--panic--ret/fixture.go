package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_panic_value__reflect_call_recover(a int) (r int) {rt.P("fixture.go:15:6 flow_panic_value__reflect_call_recover")
	defer func() {rt.P("fixture.go:16:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:23:6 ctxRfE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__reflect_call_recover(a)
	return r
}

func flow_panic_value__reflect_call() {rt.P("fixture.go:31:6 flow_panic_value__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flow_panic_value__reflect_method_recover(a int) (r int) {rt.P("fixture.go:40:6 flow_panic_value__reflect_method_recover")
	defer func() {rt.P("fixture.go:41:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:50:15 ctxRmE.M")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__reflect_method_recover(a)
	return r
}

func flow_panic_value__reflect_method() {rt.P("fixture.go:58:6 flow_panic_value__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flow_panic_value__reflect_index_recover(a int) (r int) {rt.P("fixture.go:68:6 flow_panic_value__reflect_index_recover")
	defer func() {rt.P("fixture.go:69:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:78:15 ctxRxE.M")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__reflect_index_recover(a)
	return r
}

func flow_panic_value__reflect_index() {rt.P("fixture.go:86:6 flow_panic_value__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctrl_1__reflect_call_recover(a int) (r int) {rt.P("fixture.go:96:6 ctrl_1__reflect_call_recover")
	defer func() {rt.P("fixture.go:97:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:104:6 ctxRfC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__reflect_call_recover(a)
	return r
}

func ctrl_1__reflect_call() {rt.P("fixture.go:112:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctrl_1__reflect_method_recover(a int) (r int) {rt.P("fixture.go:121:6 ctrl_1__reflect_method_recover")
	defer func() {rt.P("fixture.go:122:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:131:15 ctxRmC.M")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__reflect_method_recover(a)
	return r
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

func ctrl_1__reflect_index_recover(a int) (r int) {rt.P("fixture.go:149:6 ctrl_1__reflect_index_recover")
	defer func() {rt.P("fixture.go:150:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:159:15 ctxRxC.M")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__reflect_index_recover(a)
	return r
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
	"flow_panic_value__reflect_call": flow_panic_value__reflect_call,
	"flow_panic_value__reflect_method": flow_panic_value__reflect_method,
	"flow_panic_value__reflect_index": flow_panic_value__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
