package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowSeqflow_iterator_yield__reflect_call(n int) func(func(int) bool) {rt.P("fixture.go:15:6 flowSeqflow_iterator_yield__reflect_call")
	return func(yield func(int) bool) {rt.P("fixture.go:16:9 func-lit")
		yield(n)
	}
}

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:21:6 ctxRfE")
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__reflect_call(x) {rt.PB("fixture.go:26:2 range-body")
		r = v
	}
	return r
}

func flow_iterator_yield__reflect_call() {rt.P("fixture.go:32:6 flow_iterator_yield__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flowSeqflow_iterator_yield__reflect_method(n int) func(func(int) bool) {rt.P("fixture.go:41:6 flowSeqflow_iterator_yield__reflect_method")
	return func(yield func(int) bool) {rt.P("fixture.go:42:9 func-lit")
		yield(n)
	}
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:49:15 ctxRmE.M")
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__reflect_method(x) {rt.PB("fixture.go:54:2 range-body")
		r = v
	}
	return r
}

func flow_iterator_yield__reflect_method() {rt.P("fixture.go:60:6 flow_iterator_yield__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flowSeqflow_iterator_yield__reflect_index(n int) func(func(int) bool) {rt.P("fixture.go:70:6 flowSeqflow_iterator_yield__reflect_index")
	return func(yield func(int) bool) {rt.P("fixture.go:71:9 func-lit")
		yield(n)
	}
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:78:15 ctxRxE.M")
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__reflect_index(x) {rt.PB("fixture.go:83:2 range-body")
		r = v
	}
	return r
}

func flow_iterator_yield__reflect_index() {rt.P("fixture.go:89:6 flow_iterator_yield__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flowSeqctrl_1__reflect_call(n int) func(func(int) bool) {rt.P("fixture.go:99:6 flowSeqctrl_1__reflect_call")
	return func(yield func(int) bool) {rt.P("fixture.go:100:9 func-lit")
		yield(n)
	}
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:105:6 ctxRfC")
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__reflect_call(x) {rt.PB("fixture.go:110:2 range-body")
		r = v
	}
	return r
}

func ctrl_1__reflect_call() {rt.P("fixture.go:116:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flowSeqctrl_1__reflect_method(n int) func(func(int) bool) {rt.P("fixture.go:125:6 flowSeqctrl_1__reflect_method")
	return func(yield func(int) bool) {rt.P("fixture.go:126:9 func-lit")
		yield(n)
	}
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:133:15 ctxRmC.M")
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__reflect_method(x) {rt.PB("fixture.go:138:2 range-body")
		r = v
	}
	return r
}

func ctrl_1__reflect_method() {rt.P("fixture.go:144:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flowSeqctrl_1__reflect_index(n int) func(func(int) bool) {rt.P("fixture.go:154:6 flowSeqctrl_1__reflect_index")
	return func(yield func(int) bool) {rt.P("fixture.go:155:9 func-lit")
		yield(n)
	}
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:162:15 ctxRxC.M")
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__reflect_index(x) {rt.PB("fixture.go:167:2 range-body")
		r = v
	}
	return r
}

func ctrl_1__reflect_index() {rt.P("fixture.go:173:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_iterator_yield__reflect_call": flow_iterator_yield__reflect_call,
	"flow_iterator_yield__reflect_method": flow_iterator_yield__reflect_method,
	"flow_iterator_yield__reflect_index": flow_iterator_yield__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
