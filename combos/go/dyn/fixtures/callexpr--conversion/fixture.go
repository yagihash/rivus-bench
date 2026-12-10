package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowTflow_convert__reflect_call int

func ctxRfE(ctxSrc int) {rt.P("fixture.go:17:6 ctxRfE")
	x := ctxSrc
	u := 20
	_ = u
	r := flowTflow_convert__reflect_call(x)
	y := int(r)
	sink(y)
}

func flow_convert__reflect_call() {rt.P("fixture.go:26:6 flow_convert__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowTflow_convert__reflect_method int

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:37:15 ctxRmE.M")
	x := ctxSrc
	u := 20
	_ = u
	r := flowTflow_convert__reflect_method(x)
	y := int(r)
	sink(y)
}

func flow_convert__reflect_method() {rt.P("fixture.go:46:6 flow_convert__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowTflow_convert__reflect_index int

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:58:15 ctxRxE.M")
	x := ctxSrc
	u := 20
	_ = u
	r := flowTflow_convert__reflect_index(x)
	y := int(r)
	sink(y)
}

func flow_convert__reflect_index() {rt.P("fixture.go:67:6 flow_convert__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowTctrl_1__reflect_call int

func ctxRfC(ctxSrc int) {rt.P("fixture.go:77:6 ctxRfC")
	x := 10
	u := ctxSrc
	_ = u
	r := flowTctrl_1__reflect_call(x)
	y := int(r)
	sink(y)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:86:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowTctrl_1__reflect_method int

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:97:15 ctxRmC.M")
	x := 10
	u := ctxSrc
	_ = u
	r := flowTctrl_1__reflect_method(x)
	y := int(r)
	sink(y)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:106:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowTctrl_1__reflect_index int

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:118:15 ctxRxC.M")
	x := 10
	u := ctxSrc
	_ = u
	r := flowTctrl_1__reflect_index(x)
	y := int(r)
	sink(y)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:127:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowTflow_convert_string__reflect_call string

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:137:6 ctxRfSE")
	x := ctxSrc
	u := "c20"
	_ = u
	r := flowTflow_convert_string__reflect_call(x)
	y := string(r)
	sinkString(y)
}

func flow_convert_string__reflect_call() {rt.P("fixture.go:146:6 flow_convert_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowTflow_convert_string__reflect_method string

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:157:16 ctxRmSE.M")
	x := ctxSrc
	u := "c20"
	_ = u
	r := flowTflow_convert_string__reflect_method(x)
	y := string(r)
	sinkString(y)
}

func flow_convert_string__reflect_method() {rt.P("fixture.go:166:6 flow_convert_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowTflow_convert_string__reflect_index string

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:178:16 ctxRxSE.M")
	x := ctxSrc
	u := "c20"
	_ = u
	r := flowTflow_convert_string__reflect_index(x)
	y := string(r)
	sinkString(y)
}

func flow_convert_string__reflect_index() {rt.P("fixture.go:187:6 flow_convert_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowTctrl_2__reflect_call string

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:197:6 ctxRfSC")
	x := "c10"
	u := ctxSrc
	_ = u
	r := flowTctrl_2__reflect_call(x)
	y := string(r)
	sinkString(y)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:206:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowTctrl_2__reflect_method string

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:217:16 ctxRmSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	r := flowTctrl_2__reflect_method(x)
	y := string(r)
	sinkString(y)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:226:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowTctrl_2__reflect_index string

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:238:16 ctxRxSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	r := flowTctrl_2__reflect_index(x)
	y := string(r)
	sinkString(y)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:247:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_convert__reflect_call": flow_convert__reflect_call,
	"flow_convert__reflect_method": flow_convert__reflect_method,
	"flow_convert__reflect_index": flow_convert__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_convert_string__reflect_call": flow_convert_string__reflect_call,
	"flow_convert_string__reflect_method": flow_convert_string__reflect_method,
	"flow_convert_string__reflect_index": flow_convert_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
