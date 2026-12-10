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
	a := [2]int{ctxSrc, 20}
	b := a
	a[0] = 30
	r := b[0]
	if rt.D() {
		r = b[1]
	}
	sink(r)
}

func flow_array_first__reflect_call() {rt.P("fixture.go:26:6 flow_array_first__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:35:15 ctxRmE.M")
	a := [2]int{ctxSrc, 20}
	b := a
	a[0] = 30
	r := b[0]
	if rt.D() {
		r = b[1]
	}
	sink(r)
}

func flow_array_first__reflect_method() {rt.P("fixture.go:46:6 flow_array_first__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:56:15 ctxRxE.M")
	a := [2]int{ctxSrc, 20}
	b := a
	a[0] = 30
	r := b[0]
	if rt.D() {
		r = b[1]
	}
	sink(r)
}

func flow_array_first__reflect_index() {rt.P("fixture.go:67:6 flow_array_first__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:75:6 ctxRfC")
	a := [2]int{10, 20}
	b := a
	a[0] = ctxSrc
	r := b[0]
	if rt.D() {
		r = b[1]
	}
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:86:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:95:15 ctxRmC.M")
	a := [2]int{10, 20}
	b := a
	a[0] = ctxSrc
	r := b[0]
	if rt.D() {
		r = b[1]
	}
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:106:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:116:15 ctxRxC.M")
	a := [2]int{10, 20}
	b := a
	a[0] = ctxSrc
	r := b[0]
	if rt.D() {
		r = b[1]
	}
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:127:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:135:6 ctxRfSE")
	a := [2]string{ctxSrc, "c20"}
	b := a
	a[0] = "c30"
	r := b[0]
	if rt.D() {
		r = b[1]
	}
	sinkString(r)
}

func flow_array_first_string__reflect_call() {rt.P("fixture.go:146:6 flow_array_first_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:155:16 ctxRmSE.M")
	a := [2]string{ctxSrc, "c20"}
	b := a
	a[0] = "c30"
	r := b[0]
	if rt.D() {
		r = b[1]
	}
	sinkString(r)
}

func flow_array_first_string__reflect_method() {rt.P("fixture.go:166:6 flow_array_first_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:176:16 ctxRxSE.M")
	a := [2]string{ctxSrc, "c20"}
	b := a
	a[0] = "c30"
	r := b[0]
	if rt.D() {
		r = b[1]
	}
	sinkString(r)
}

func flow_array_first_string__reflect_index() {rt.P("fixture.go:187:6 flow_array_first_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:195:6 ctxRfSC")
	a := [2]string{"c10", "c20"}
	b := a
	a[0] = ctxSrc
	r := b[0]
	if rt.D() {
		r = b[1]
	}
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:206:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:215:16 ctxRmSC.M")
	a := [2]string{"c10", "c20"}
	b := a
	a[0] = ctxSrc
	r := b[0]
	if rt.D() {
		r = b[1]
	}
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:226:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:236:16 ctxRxSC.M")
	a := [2]string{"c10", "c20"}
	b := a
	a[0] = ctxSrc
	r := b[0]
	if rt.D() {
		r = b[1]
	}
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:247:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_array_first__reflect_call": flow_array_first__reflect_call,
	"flow_array_first__reflect_method": flow_array_first__reflect_method,
	"flow_array_first__reflect_index": flow_array_first__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_array_first_string__reflect_call": flow_array_first_string__reflect_call,
	"flow_array_first_string__reflect_method": flow_array_first_string__reflect_method,
	"flow_array_first_string__reflect_index": flow_array_first_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
