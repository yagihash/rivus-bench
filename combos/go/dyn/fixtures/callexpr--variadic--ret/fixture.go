package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowSumflow_variadic_first__reflect_call(xs ...int) int {rt.P("fixture.go:15:6 flowSumflow_variadic_first__reflect_call")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:22:6 ctxRfE")
	x := ctxSrc
	y := 20
	s := []int{30, 0}
	u := 40
	_ = u
	r := flowSumflow_variadic_first__reflect_call(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first__reflect_call(s...)
	}
	return r
}

func flow_variadic_first__reflect_call() {rt.P("fixture.go:35:6 flow_variadic_first__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flowSumflow_variadic_first__reflect_method(xs ...int) int {rt.P("fixture.go:44:6 flowSumflow_variadic_first__reflect_method")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:53:15 ctxRmE.M")
	x := ctxSrc
	y := 20
	s := []int{30, 0}
	u := 40
	_ = u
	r := flowSumflow_variadic_first__reflect_method(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first__reflect_method(s...)
	}
	return r
}

func flow_variadic_first__reflect_method() {rt.P("fixture.go:66:6 flow_variadic_first__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flowSumflow_variadic_first__reflect_index(xs ...int) int {rt.P("fixture.go:76:6 flowSumflow_variadic_first__reflect_index")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:85:15 ctxRxE.M")
	x := ctxSrc
	y := 20
	s := []int{30, 0}
	u := 40
	_ = u
	r := flowSumflow_variadic_first__reflect_index(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first__reflect_index(s...)
	}
	return r
}

func flow_variadic_first__reflect_index() {rt.P("fixture.go:98:6 flow_variadic_first__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flowSumctrl_1__reflect_call(xs ...int) int {rt.P("fixture.go:108:6 flowSumctrl_1__reflect_call")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:115:6 ctxRfC")
	x := 10
	y := 20
	s := []int{30, 0}
	u := ctxSrc
	_ = u
	r := flowSumctrl_1__reflect_call(x, y)
	if rt.D() {
		r = flowSumctrl_1__reflect_call(s...)
	}
	return r
}

func ctrl_1__reflect_call() {rt.P("fixture.go:128:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flowSumctrl_1__reflect_method(xs ...int) int {rt.P("fixture.go:137:6 flowSumctrl_1__reflect_method")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:146:15 ctxRmC.M")
	x := 10
	y := 20
	s := []int{30, 0}
	u := ctxSrc
	_ = u
	r := flowSumctrl_1__reflect_method(x, y)
	if rt.D() {
		r = flowSumctrl_1__reflect_method(s...)
	}
	return r
}

func ctrl_1__reflect_method() {rt.P("fixture.go:159:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flowSumctrl_1__reflect_index(xs ...int) int {rt.P("fixture.go:169:6 flowSumctrl_1__reflect_index")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:178:15 ctxRxC.M")
	x := 10
	y := 20
	s := []int{30, 0}
	u := ctxSrc
	_ = u
	r := flowSumctrl_1__reflect_index(x, y)
	if rt.D() {
		r = flowSumctrl_1__reflect_index(s...)
	}
	return r
}

func ctrl_1__reflect_index() {rt.P("fixture.go:191:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_variadic_first__reflect_call": flow_variadic_first__reflect_call,
	"flow_variadic_first__reflect_method": flow_variadic_first__reflect_method,
	"flow_variadic_first__reflect_index": flow_variadic_first__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
