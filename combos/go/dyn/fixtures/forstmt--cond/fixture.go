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
	n := 30 & 3
	r := 20
	a := ctxSrc
	u := 40
	_ = u
	k := 0
	for k < n && rt.D() {
		r = a
		k++
	}
	sink(r)
}

func flow_body__reflect_call() {rt.P("fixture.go:29:6 flow_body__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:38:15 ctxRmE.M")
	n := 30 & 3
	r := 20
	a := ctxSrc
	u := 40
	_ = u
	k := 0
	for k < n && rt.D() {
		r = a
		k++
	}
	sink(r)
}

func flow_body__reflect_method() {rt.P("fixture.go:52:6 flow_body__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:62:15 ctxRxE.M")
	n := 30 & 3
	r := 20
	a := ctxSrc
	u := 40
	_ = u
	k := 0
	for k < n && rt.D() {
		r = a
		k++
	}
	sink(r)
}

func flow_body__reflect_index() {rt.P("fixture.go:76:6 flow_body__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfI(ctxSrc int) {rt.P("fixture.go:84:6 ctxRfI")
	n := ctxSrc & 3
	r := 20
	a := 10
	u := 40
	_ = u
	k := 0
	for k < n && rt.D() {
		r = a
		k++
	}
	sink(r)
}

func flow_count__reflect_call() {rt.P("fixture.go:98:6 flow_count__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfI)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmI struct{}

func (ctxRmI) M(ctxSrc int) {rt.P("fixture.go:107:15 ctxRmI.M")
	n := ctxSrc & 3
	r := 20
	a := 10
	u := 40
	_ = u
	k := 0
	for k < n && rt.D() {
		r = a
		k++
	}
	sink(r)
}

func flow_count__reflect_method() {rt.P("fixture.go:121:6 flow_count__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmI{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxI struct{}

func (ctxRxI) M(ctxSrc int) {rt.P("fixture.go:131:15 ctxRxI.M")
	n := ctxSrc & 3
	r := 20
	a := 10
	u := 40
	_ = u
	k := 0
	for k < n && rt.D() {
		r = a
		k++
	}
	sink(r)
}

func flow_count__reflect_index() {rt.P("fixture.go:145:6 flow_count__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxI{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:153:6 ctxRfC")
	n := 30 & 3
	r := 20
	a := 10
	u := ctxSrc
	_ = u
	k := 0
	for k < n && rt.D() {
		r = a
		k++
	}
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:167:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:176:15 ctxRmC.M")
	n := 30 & 3
	r := 20
	a := 10
	u := ctxSrc
	_ = u
	k := 0
	for k < n && rt.D() {
		r = a
		k++
	}
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:190:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:200:15 ctxRxC.M")
	n := 30 & 3
	r := 20
	a := 10
	u := ctxSrc
	_ = u
	k := 0
	for k < n && rt.D() {
		r = a
		k++
	}
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:214:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:222:6 ctxRfSE")
	n := 30 & 3
	r := "c20"
	a := ctxSrc
	u := "c40"
	_ = u
	k := 0
	for k < n && rt.D() {
		r = a
		k++
	}
	sinkString(r)
}

func flow_body_string__reflect_call() {rt.P("fixture.go:236:6 flow_body_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:245:16 ctxRmSE.M")
	n := 30 & 3
	r := "c20"
	a := ctxSrc
	u := "c40"
	_ = u
	k := 0
	for k < n && rt.D() {
		r = a
		k++
	}
	sinkString(r)
}

func flow_body_string__reflect_method() {rt.P("fixture.go:259:6 flow_body_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:269:16 ctxRxSE.M")
	n := 30 & 3
	r := "c20"
	a := ctxSrc
	u := "c40"
	_ = u
	k := 0
	for k < n && rt.D() {
		r = a
		k++
	}
	sinkString(r)
}

func flow_body_string__reflect_index() {rt.P("fixture.go:283:6 flow_body_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:291:6 ctxRfSC")
	n := 30 & 3
	r := "c20"
	a := "c10"
	u := ctxSrc
	_ = u
	k := 0
	for k < n && rt.D() {
		r = a
		k++
	}
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:305:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:314:16 ctxRmSC.M")
	n := 30 & 3
	r := "c20"
	a := "c10"
	u := ctxSrc
	_ = u
	k := 0
	for k < n && rt.D() {
		r = a
		k++
	}
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:328:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:338:16 ctxRxSC.M")
	n := 30 & 3
	r := "c20"
	a := "c10"
	u := ctxSrc
	_ = u
	k := 0
	for k < n && rt.D() {
		r = a
		k++
	}
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:352:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_body__reflect_call": flow_body__reflect_call,
	"flow_body__reflect_method": flow_body__reflect_method,
	"flow_body__reflect_index": flow_body__reflect_index,
	"flow_count__reflect_call": flow_count__reflect_call,
	"flow_count__reflect_method": flow_count__reflect_method,
	"flow_count__reflect_index": flow_count__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_body_string__reflect_call": flow_body_string__reflect_call,
	"flow_body_string__reflect_method": flow_body_string__reflect_method,
	"flow_body_string__reflect_index": flow_body_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
