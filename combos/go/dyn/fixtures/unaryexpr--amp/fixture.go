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
	x := 10
	p := &x
	x = ctxSrc
	r := *p
	sink(r)
}

func flow_amp_alias__reflect_call() {rt.P("fixture.go:23:6 flow_amp_alias__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:32:15 ctxRmE.M")
	x := 10
	p := &x
	x = ctxSrc
	r := *p
	sink(r)
}

func flow_amp_alias__reflect_method() {rt.P("fixture.go:40:6 flow_amp_alias__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:50:15 ctxRxE.M")
	x := 10
	p := &x
	x = ctxSrc
	r := *p
	sink(r)
}

func flow_amp_alias__reflect_index() {rt.P("fixture.go:58:6 flow_amp_alias__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:66:6 ctxRfC")
	x := ctxSrc
	p := &x
	x = 20
	r := *p
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:74:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:83:15 ctxRmC.M")
	x := ctxSrc
	p := &x
	x = 20
	r := *p
	sink(r)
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
	x := ctxSrc
	p := &x
	x = 20
	r := *p
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:109:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:117:6 ctxRfSE")
	x := "c10"
	p := &x
	x = ctxSrc
	r := *p
	sinkString(r)
}

func flow_amp_alias_string__reflect_call() {rt.P("fixture.go:125:6 flow_amp_alias_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:134:16 ctxRmSE.M")
	x := "c10"
	p := &x
	x = ctxSrc
	r := *p
	sinkString(r)
}

func flow_amp_alias_string__reflect_method() {rt.P("fixture.go:142:6 flow_amp_alias_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:152:16 ctxRxSE.M")
	x := "c10"
	p := &x
	x = ctxSrc
	r := *p
	sinkString(r)
}

func flow_amp_alias_string__reflect_index() {rt.P("fixture.go:160:6 flow_amp_alias_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:168:6 ctxRfSC")
	x := ctxSrc
	p := &x
	x = "c20"
	r := *p
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:176:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:185:16 ctxRmSC.M")
	x := ctxSrc
	p := &x
	x = "c20"
	r := *p
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:193:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:203:16 ctxRxSC.M")
	x := ctxSrc
	p := &x
	x = "c20"
	r := *p
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:211:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_amp_alias__reflect_call": flow_amp_alias__reflect_call,
	"flow_amp_alias__reflect_method": flow_amp_alias__reflect_method,
	"flow_amp_alias__reflect_index": flow_amp_alias__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_amp_alias_string__reflect_call": flow_amp_alias_string__reflect_call,
	"flow_amp_alias_string__reflect_method": flow_amp_alias_string__reflect_method,
	"flow_amp_alias_string__reflect_index": flow_amp_alias_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
