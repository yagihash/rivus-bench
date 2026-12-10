package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowBoxT[T any] struct{ v T }

func (b flowBoxT[T]) get() T {rt.P("fixture.go:17:22 flowBoxT.get")
	return b.v
}

func ctxRfE(ctxSrc int) {rt.P("fixture.go:21:6 ctxRfE")
	x := ctxSrc
	u := 20
	_ = u
	b := flowBoxT[int]{v: x}
	r := b.get()
	sink(r)
}

func flow_generic_receiver__reflect_call() {rt.P("fixture.go:30:6 flow_generic_receiver__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:39:15 ctxRmE.M")
	x := ctxSrc
	u := 20
	_ = u
	b := flowBoxT[int]{v: x}
	r := b.get()
	sink(r)
}

func flow_generic_receiver__reflect_method() {rt.P("fixture.go:48:6 flow_generic_receiver__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:58:15 ctxRxE.M")
	x := ctxSrc
	u := 20
	_ = u
	b := flowBoxT[int]{v: x}
	r := b.get()
	sink(r)
}

func flow_generic_receiver__reflect_index() {rt.P("fixture.go:67:6 flow_generic_receiver__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:75:6 ctxRfC")
	x := 10
	u := ctxSrc
	_ = u
	b := flowBoxT[int]{v: x}
	r := b.get()
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:84:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:93:15 ctxRmC.M")
	x := 10
	u := ctxSrc
	_ = u
	b := flowBoxT[int]{v: x}
	r := b.get()
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:102:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:112:15 ctxRxC.M")
	x := 10
	u := ctxSrc
	_ = u
	b := flowBoxT[int]{v: x}
	r := b.get()
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:121:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:129:6 ctxRfSE")
	x := ctxSrc
	u := "c20"
	_ = u
	b := flowBoxT[string]{v: x}
	r := b.get()
	sinkString(r)
}

func flow_generic_receiver_string__reflect_call() {rt.P("fixture.go:138:6 flow_generic_receiver_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:147:16 ctxRmSE.M")
	x := ctxSrc
	u := "c20"
	_ = u
	b := flowBoxT[string]{v: x}
	r := b.get()
	sinkString(r)
}

func flow_generic_receiver_string__reflect_method() {rt.P("fixture.go:156:6 flow_generic_receiver_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:166:16 ctxRxSE.M")
	x := ctxSrc
	u := "c20"
	_ = u
	b := flowBoxT[string]{v: x}
	r := b.get()
	sinkString(r)
}

func flow_generic_receiver_string__reflect_index() {rt.P("fixture.go:175:6 flow_generic_receiver_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:183:6 ctxRfSC")
	x := "c10"
	u := ctxSrc
	_ = u
	b := flowBoxT[string]{v: x}
	r := b.get()
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:192:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:201:16 ctxRmSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	b := flowBoxT[string]{v: x}
	r := b.get()
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:210:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:220:16 ctxRxSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	b := flowBoxT[string]{v: x}
	r := b.get()
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:229:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_generic_receiver__reflect_call": flow_generic_receiver__reflect_call,
	"flow_generic_receiver__reflect_method": flow_generic_receiver__reflect_method,
	"flow_generic_receiver__reflect_index": flow_generic_receiver__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_generic_receiver_string__reflect_call": flow_generic_receiver_string__reflect_call,
	"flow_generic_receiver_string__reflect_method": flow_generic_receiver_string__reflect_method,
	"flow_generic_receiver_string__reflect_index": flow_generic_receiver_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
