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
	k := 20 & 1
	u := 30
	_ = u
	v, ok := m[k]
	if !ok {
		v = -5
	}
	sink(v)
}

func flow_comma_ok_value__reflect_call() {rt.P("fixture.go:27:6 flow_comma_ok_value__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:36:15 ctxRmE.M")
	m := map[int]int{0: ctxSrc}
	k := 20 & 1
	u := 30
	_ = u
	v, ok := m[k]
	if !ok {
		v = -5
	}
	sink(v)
}

func flow_comma_ok_value__reflect_method() {rt.P("fixture.go:48:6 flow_comma_ok_value__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:58:15 ctxRxE.M")
	m := map[int]int{0: ctxSrc}
	k := 20 & 1
	u := 30
	_ = u
	v, ok := m[k]
	if !ok {
		v = -5
	}
	sink(v)
}

func flow_comma_ok_value__reflect_index() {rt.P("fixture.go:70:6 flow_comma_ok_value__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfI(ctxSrc int) {rt.P("fixture.go:78:6 ctxRfI")
	m := map[int]int{0: 10}
	k := ctxSrc & 1
	u := 30
	_ = u
	v, ok := m[k]
	if !ok {
		v = -5
	}
	sink(v)
}

func flow_comma_ok_key__reflect_call() {rt.P("fixture.go:90:6 flow_comma_ok_key__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfI)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmI struct{}

func (ctxRmI) M(ctxSrc int) {rt.P("fixture.go:99:15 ctxRmI.M")
	m := map[int]int{0: 10}
	k := ctxSrc & 1
	u := 30
	_ = u
	v, ok := m[k]
	if !ok {
		v = -5
	}
	sink(v)
}

func flow_comma_ok_key__reflect_method() {rt.P("fixture.go:111:6 flow_comma_ok_key__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmI{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxI struct{}

func (ctxRxI) M(ctxSrc int) {rt.P("fixture.go:121:15 ctxRxI.M")
	m := map[int]int{0: 10}
	k := ctxSrc & 1
	u := 30
	_ = u
	v, ok := m[k]
	if !ok {
		v = -5
	}
	sink(v)
}

func flow_comma_ok_key__reflect_index() {rt.P("fixture.go:133:6 flow_comma_ok_key__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxI{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:141:6 ctxRfC")
	m := map[int]int{0: 10}
	k := 20 & 1
	u := ctxSrc
	_ = u
	v, ok := m[k]
	if !ok {
		v = -5
	}
	sink(v)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:153:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:162:15 ctxRmC.M")
	m := map[int]int{0: 10}
	k := 20 & 1
	u := ctxSrc
	_ = u
	v, ok := m[k]
	if !ok {
		v = -5
	}
	sink(v)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:174:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:184:15 ctxRxC.M")
	m := map[int]int{0: 10}
	k := 20 & 1
	u := ctxSrc
	_ = u
	v, ok := m[k]
	if !ok {
		v = -5
	}
	sink(v)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:196:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:204:6 ctxRfSE")
	m := map[int]string{0: ctxSrc}
	k := 20 & 1
	u := "c30"
	_ = u
	v, ok := m[k]
	if !ok {
		v = "mark"
	}
	sinkString(v)
}

func flow_comma_ok_value_string__reflect_call() {rt.P("fixture.go:216:6 flow_comma_ok_value_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:225:16 ctxRmSE.M")
	m := map[int]string{0: ctxSrc}
	k := 20 & 1
	u := "c30"
	_ = u
	v, ok := m[k]
	if !ok {
		v = "mark"
	}
	sinkString(v)
}

func flow_comma_ok_value_string__reflect_method() {rt.P("fixture.go:237:6 flow_comma_ok_value_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:247:16 ctxRxSE.M")
	m := map[int]string{0: ctxSrc}
	k := 20 & 1
	u := "c30"
	_ = u
	v, ok := m[k]
	if !ok {
		v = "mark"
	}
	sinkString(v)
}

func flow_comma_ok_value_string__reflect_index() {rt.P("fixture.go:259:6 flow_comma_ok_value_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:267:6 ctxRfSC")
	m := map[int]string{0: "c10"}
	k := 20 & 1
	u := ctxSrc
	_ = u
	v, ok := m[k]
	if !ok {
		v = "mark"
	}
	sinkString(v)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:279:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:288:16 ctxRmSC.M")
	m := map[int]string{0: "c10"}
	k := 20 & 1
	u := ctxSrc
	_ = u
	v, ok := m[k]
	if !ok {
		v = "mark"
	}
	sinkString(v)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:300:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:310:16 ctxRxSC.M")
	m := map[int]string{0: "c10"}
	k := 20 & 1
	u := ctxSrc
	_ = u
	v, ok := m[k]
	if !ok {
		v = "mark"
	}
	sinkString(v)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:322:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_comma_ok_value__reflect_call": flow_comma_ok_value__reflect_call,
	"flow_comma_ok_value__reflect_method": flow_comma_ok_value__reflect_method,
	"flow_comma_ok_value__reflect_index": flow_comma_ok_value__reflect_index,
	"flow_comma_ok_key__reflect_call": flow_comma_ok_key__reflect_call,
	"flow_comma_ok_key__reflect_method": flow_comma_ok_key__reflect_method,
	"flow_comma_ok_key__reflect_index": flow_comma_ok_key__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_comma_ok_value_string__reflect_call": flow_comma_ok_value_string__reflect_call,
	"flow_comma_ok_value_string__reflect_method": flow_comma_ok_value_string__reflect_method,
	"flow_comma_ok_value_string__reflect_index": flow_comma_ok_value_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
