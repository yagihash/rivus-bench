package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxRfI(ctxSrc int) {rt.P("fixture.go:15:6 ctxRfI")
	var x int = ctxSrc
	n := x & 3
	u := 20
	_ = u
	r := 0
	for i := range n {
		r += i + 1
	}
	sink(r)
}

func flow_int_count__reflect_call() {rt.P("fixture.go:27:6 flow_int_count__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfI)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmI struct{}

func (ctxRmI) M(ctxSrc int) {rt.P("fixture.go:36:15 ctxRmI.M")
	var x int = ctxSrc
	n := x & 3
	u := 20
	_ = u
	r := 0
	for i := range n {
		r += i + 1
	}
	sink(r)
}

func flow_int_count__reflect_method() {rt.P("fixture.go:48:6 flow_int_count__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmI{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxI struct{}

func (ctxRxI) M(ctxSrc int) {rt.P("fixture.go:58:15 ctxRxI.M")
	var x int = ctxSrc
	n := x & 3
	u := 20
	_ = u
	r := 0
	for i := range n {
		r += i + 1
	}
	sink(r)
}

func flow_int_count__reflect_index() {rt.P("fixture.go:70:6 flow_int_count__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxI{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:78:6 ctxRfC")
	var x int = 10
	n := x & 3
	u := ctxSrc
	_ = u
	r := 0
	for i := range n {
		r += i + 1
	}
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:90:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:99:15 ctxRmC.M")
	var x int = 10
	n := x & 3
	u := ctxSrc
	_ = u
	r := 0
	for i := range n {
		r += i + 1
	}
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:111:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:121:15 ctxRxC.M")
	var x int = 10
	n := x & 3
	u := ctxSrc
	_ = u
	r := 0
	for i := range n {
		r += i + 1
	}
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:133:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_int_count__reflect_call": flow_int_count__reflect_call,
	"flow_int_count__reflect_method": flow_int_count__reflect_method,
	"flow_int_count__reflect_index": flow_int_count__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
