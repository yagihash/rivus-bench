package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxRfE(ctxSrc int) {rt.P("fixture.go:15:6 ctxRfE")
	m := map[int]int{0: ctxSrc}
	y := 20
	_ = y
	m[0]++
	sink(m[0])
}

func flow_step_elem__reflect_call() {rt.P("fixture.go:23:6 flow_step_elem__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:32:15 ctxRmE.M")
	m := map[int]int{0: ctxSrc}
	y := 20
	_ = y
	m[0]++
	sink(m[0])
}

func flow_step_elem__reflect_method() {rt.P("fixture.go:40:6 flow_step_elem__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:50:15 ctxRxE.M")
	m := map[int]int{0: ctxSrc}
	y := 20
	_ = y
	m[0]++
	sink(m[0])
}

func flow_step_elem__reflect_index() {rt.P("fixture.go:58:6 flow_step_elem__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:66:6 ctxRfC")
	m := map[int]int{0: 10}
	y := ctxSrc
	_ = y
	m[0]++
	sink(m[0])
}

func ctrl_1__reflect_call() {rt.P("fixture.go:74:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:83:15 ctxRmC.M")
	m := map[int]int{0: 10}
	y := ctxSrc
	_ = y
	m[0]++
	sink(m[0])
}

func ctrl_1__reflect_method() {rt.P("fixture.go:91:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:101:15 ctxRxC.M")
	m := map[int]int{0: 10}
	y := ctxSrc
	_ = y
	m[0]++
	sink(m[0])
}

func ctrl_1__reflect_index() {rt.P("fixture.go:109:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_step_elem__reflect_call": flow_step_elem__reflect_call,
	"flow_step_elem__reflect_method": flow_step_elem__reflect_method,
	"flow_step_elem__reflect_index": flow_step_elem__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
