package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowAsStringint(v int) string {rt.P("fixture.go:15:6 flowAsStringint")
	b := byte(v & 127)
	return string([]byte{b})
}

func flowAsStringstring(v string) string {rt.P("fixture.go:20:6 flowAsStringstring")
	return v
}

func flowAddRuneint(r int, ch rune) int {rt.P("fixture.go:24:6 flowAddRuneint")
	return int(ch)
}

func flowAddRunestring(r string, ch rune) string {rt.P("fixture.go:28:6 flowAddRunestring")
	return r + string(ch)
}

func ctxRfE(ctxSrc int) {rt.P("fixture.go:32:6 ctxRfE")
	x := ctxSrc
	u := 20
	_ = u
	s := flowAsStringint(x)
	r := 0
	for _, ch := range s {
		r = flowAddRuneint(r, ch)
	}
	sink(r)
}

func flow_string_rune__reflect_call() {rt.P("fixture.go:44:6 flow_string_rune__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:53:15 ctxRmE.M")
	x := ctxSrc
	u := 20
	_ = u
	s := flowAsStringint(x)
	r := 0
	for _, ch := range s {
		r = flowAddRuneint(r, ch)
	}
	sink(r)
}

func flow_string_rune__reflect_method() {rt.P("fixture.go:65:6 flow_string_rune__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:75:15 ctxRxE.M")
	x := ctxSrc
	u := 20
	_ = u
	s := flowAsStringint(x)
	r := 0
	for _, ch := range s {
		r = flowAddRuneint(r, ch)
	}
	sink(r)
}

func flow_string_rune__reflect_index() {rt.P("fixture.go:87:6 flow_string_rune__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:95:6 ctxRfC")
	x := 10
	u := ctxSrc
	_ = u
	s := flowAsStringint(x)
	r := 0
	for _, ch := range s {
		r = flowAddRuneint(r, ch)
	}
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:107:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:116:15 ctxRmC.M")
	x := 10
	u := ctxSrc
	_ = u
	s := flowAsStringint(x)
	r := 0
	for _, ch := range s {
		r = flowAddRuneint(r, ch)
	}
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:128:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:138:15 ctxRxC.M")
	x := 10
	u := ctxSrc
	_ = u
	s := flowAsStringint(x)
	r := 0
	for _, ch := range s {
		r = flowAddRuneint(r, ch)
	}
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:150:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:158:6 ctxRfSE")
	x := ctxSrc
	u := "c20"
	_ = u
	s := flowAsStringstring(x)
	r := ""
	for _, ch := range s {
		r = flowAddRunestring(r, ch)
	}
	sinkString(r)
}

func flow_string_rune_string__reflect_call() {rt.P("fixture.go:170:6 flow_string_rune_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:179:16 ctxRmSE.M")
	x := ctxSrc
	u := "c20"
	_ = u
	s := flowAsStringstring(x)
	r := ""
	for _, ch := range s {
		r = flowAddRunestring(r, ch)
	}
	sinkString(r)
}

func flow_string_rune_string__reflect_method() {rt.P("fixture.go:191:6 flow_string_rune_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:201:16 ctxRxSE.M")
	x := ctxSrc
	u := "c20"
	_ = u
	s := flowAsStringstring(x)
	r := ""
	for _, ch := range s {
		r = flowAddRunestring(r, ch)
	}
	sinkString(r)
}

func flow_string_rune_string__reflect_index() {rt.P("fixture.go:213:6 flow_string_rune_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:221:6 ctxRfSC")
	x := "c10"
	u := ctxSrc
	_ = u
	s := flowAsStringstring(x)
	r := ""
	for _, ch := range s {
		r = flowAddRunestring(r, ch)
	}
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:233:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:242:16 ctxRmSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	s := flowAsStringstring(x)
	r := ""
	for _, ch := range s {
		r = flowAddRunestring(r, ch)
	}
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:254:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:264:16 ctxRxSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	s := flowAsStringstring(x)
	r := ""
	for _, ch := range s {
		r = flowAddRunestring(r, ch)
	}
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:276:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_string_rune__reflect_call": flow_string_rune__reflect_call,
	"flow_string_rune__reflect_method": flow_string_rune__reflect_method,
	"flow_string_rune__reflect_index": flow_string_rune__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_string_rune_string__reflect_call": flow_string_rune_string__reflect_call,
	"flow_string_rune_string__reflect_method": flow_string_rune_string__reflect_method,
	"flow_string_rune_string__reflect_index": flow_string_rune_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
