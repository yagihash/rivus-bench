package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowPair[K, V any] struct {
	k K
	v V
}

func ctxRfE(ctxSrc int) {rt.P("fixture.go:20:6 ctxRfE")
	x := ctxSrc
	y := 20
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	sink(r)
}

func flow_generic_field__reflect_call() {rt.P("fixture.go:28:6 flow_generic_field__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:37:15 ctxRmE.M")
	x := ctxSrc
	y := 20
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	sink(r)
}

func flow_generic_field__reflect_method() {rt.P("fixture.go:45:6 flow_generic_field__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:55:15 ctxRxE.M")
	x := ctxSrc
	y := 20
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	sink(r)
}

func flow_generic_field__reflect_index() {rt.P("fixture.go:63:6 flow_generic_field__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:71:6 ctxRfC")
	x := 10
	y := ctxSrc
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:79:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:88:15 ctxRmC.M")
	x := 10
	y := ctxSrc
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:96:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:106:15 ctxRxC.M")
	x := 10
	y := ctxSrc
	p := flowPair[int, int]{k: y, v: x}
	r := p.v
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:114:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:122:6 ctxRfSE")
	x := ctxSrc
	y := "c20"
	p := flowPair[string, string]{k: y, v: x}
	r := p.v
	sinkString(r)
}

func flow_generic_field_string__reflect_call() {rt.P("fixture.go:130:6 flow_generic_field_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:139:16 ctxRmSE.M")
	x := ctxSrc
	y := "c20"
	p := flowPair[string, string]{k: y, v: x}
	r := p.v
	sinkString(r)
}

func flow_generic_field_string__reflect_method() {rt.P("fixture.go:147:6 flow_generic_field_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:157:16 ctxRxSE.M")
	x := ctxSrc
	y := "c20"
	p := flowPair[string, string]{k: y, v: x}
	r := p.v
	sinkString(r)
}

func flow_generic_field_string__reflect_index() {rt.P("fixture.go:165:6 flow_generic_field_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:173:6 ctxRfSC")
	x := "c10"
	y := ctxSrc
	p := flowPair[string, string]{k: y, v: x}
	r := p.v
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:181:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:190:16 ctxRmSC.M")
	x := "c10"
	y := ctxSrc
	p := flowPair[string, string]{k: y, v: x}
	r := p.v
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:198:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:208:16 ctxRxSC.M")
	x := "c10"
	y := ctxSrc
	p := flowPair[string, string]{k: y, v: x}
	r := p.v
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:216:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_generic_field__reflect_call": flow_generic_field__reflect_call,
	"flow_generic_field__reflect_method": flow_generic_field__reflect_method,
	"flow_generic_field__reflect_index": flow_generic_field__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_generic_field_string__reflect_call": flow_generic_field_string__reflect_call,
	"flow_generic_field_string__reflect_method": flow_generic_field_string__reflect_method,
	"flow_generic_field_string__reflect_index": flow_generic_field_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
