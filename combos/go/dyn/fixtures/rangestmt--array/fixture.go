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
	c := 30
	r := 0
	for i, v := range a {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sink(r)
}

func flow_array_first__reflect_call() {rt.P("fixture.go:28:6 flow_array_first__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:37:15 ctxRmE.M")
	a := [2]int{ctxSrc, 20}
	c := 30
	r := 0
	for i, v := range a {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sink(r)
}

func flow_array_first__reflect_method() {rt.P("fixture.go:50:6 flow_array_first__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:60:15 ctxRxE.M")
	a := [2]int{ctxSrc, 20}
	c := 30
	r := 0
	for i, v := range a {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sink(r)
}

func flow_array_first__reflect_index() {rt.P("fixture.go:73:6 flow_array_first__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:81:6 ctxRfC")
	a := [2]int{10, 20}
	c := ctxSrc
	r := 0
	for i, v := range a {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:94:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:103:15 ctxRmC.M")
	a := [2]int{10, 20}
	c := ctxSrc
	r := 0
	for i, v := range a {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:116:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:126:15 ctxRxC.M")
	a := [2]int{10, 20}
	c := ctxSrc
	r := 0
	for i, v := range a {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:139:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:147:6 ctxRfSE")
	a := [2]string{ctxSrc, "c20"}
	c := "c30"
	r := ""
	for i, v := range a {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sinkString(r)
}

func flow_array_first_string__reflect_call() {rt.P("fixture.go:160:6 flow_array_first_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:169:16 ctxRmSE.M")
	a := [2]string{ctxSrc, "c20"}
	c := "c30"
	r := ""
	for i, v := range a {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sinkString(r)
}

func flow_array_first_string__reflect_method() {rt.P("fixture.go:182:6 flow_array_first_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:192:16 ctxRxSE.M")
	a := [2]string{ctxSrc, "c20"}
	c := "c30"
	r := ""
	for i, v := range a {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sinkString(r)
}

func flow_array_first_string__reflect_index() {rt.P("fixture.go:205:6 flow_array_first_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:213:6 ctxRfSC")
	a := [2]string{"c10", "c20"}
	c := ctxSrc
	r := ""
	for i, v := range a {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:226:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:235:16 ctxRmSC.M")
	a := [2]string{"c10", "c20"}
	c := ctxSrc
	r := ""
	for i, v := range a {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:248:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:258:16 ctxRxSC.M")
	a := [2]string{"c10", "c20"}
	c := ctxSrc
	r := ""
	for i, v := range a {
		if i == 0 {
			a[1] = c
		}
		r += v
	}
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:271:6 ctrl_2__reflect_index")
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
