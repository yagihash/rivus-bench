package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowKeyint(v int) int {rt.P("fixture.go:15:6 flowKeyint")
	return v & 1
}

func flowKeystring(v string) string {rt.P("fixture.go:19:6 flowKeystring")
	n := len(v) - 1
	return v[n:]
}

func ctxRfI(ctxSrc int) {rt.P("fixture.go:24:6 ctxRfI")
	x0 := ctxSrc
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := 30
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func flow_left__reflect_call() {rt.P("fixture.go:38:6 flow_left__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfI)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmI struct{}

func (ctxRmI) M(ctxSrc int) {rt.P("fixture.go:47:15 ctxRmI.M")
	x0 := ctxSrc
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := 30
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func flow_left__reflect_method() {rt.P("fixture.go:61:6 flow_left__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmI{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxI struct{}

func (ctxRxI) M(ctxSrc int) {rt.P("fixture.go:71:15 ctxRxI.M")
	x0 := ctxSrc
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := 30
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func flow_left__reflect_index() {rt.P("fixture.go:85:6 flow_left__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxI{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:93:6 ctxRfC")
	x0 := 10
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x != y {
		r = 1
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
	x0 := 10
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:130:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:140:15 ctxRxC.M")
	x0 := 10
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:154:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfSI(ctxSrc string) {rt.P("fixture.go:162:6 ctxRfSI")
	x0 := ctxSrc
	y0 := "c20"
	x := flowKeystring(x0)
	y := flowKeystring(y0)
	u := "c30"
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func flow_left_string__reflect_call() {rt.P("fixture.go:176:6 flow_left_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSI)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmSI struct{}

func (ctxRmSI) M(ctxSrc string) {rt.P("fixture.go:185:16 ctxRmSI.M")
	x0 := ctxSrc
	y0 := "c20"
	x := flowKeystring(x0)
	y := flowKeystring(y0)
	u := "c30"
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func flow_left_string__reflect_method() {rt.P("fixture.go:199:6 flow_left_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSI{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxSI struct{}

func (ctxRxSI) M(ctxSrc string) {rt.P("fixture.go:209:16 ctxRxSI.M")
	x0 := ctxSrc
	y0 := "c20"
	x := flowKeystring(x0)
	y := flowKeystring(y0)
	u := "c30"
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func flow_left_string__reflect_index() {rt.P("fixture.go:223:6 flow_left_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSI{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:231:6 ctxRfSC")
	x0 := "c10"
	y0 := "c20"
	x := flowKeystring(x0)
	y := flowKeystring(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:245:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:254:16 ctxRmSC.M")
	x0 := "c10"
	y0 := "c20"
	x := flowKeystring(x0)
	y := flowKeystring(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:268:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:278:16 ctxRxSC.M")
	x0 := "c10"
	y0 := "c20"
	x := flowKeystring(x0)
	y := flowKeystring(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:292:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_left__reflect_call": flow_left__reflect_call,
	"flow_left__reflect_method": flow_left__reflect_method,
	"flow_left__reflect_index": flow_left__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_left_string__reflect_call": flow_left_string__reflect_call,
	"flow_left_string__reflect_method": flow_left_string__reflect_method,
	"flow_left_string__reflect_index": flow_left_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
