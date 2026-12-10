package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_param_call__reflect_call_apply(f func(int) int, n int) int {rt.P("fixture.go:15:6 flow_param_call__reflect_call_apply")
	return f(n)
}

func ctxRfE(ctxSrc int) {rt.P("fixture.go:19:6 ctxRfE")
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:23:7 func-lit")
		return n
	}
	r := flow_param_call__reflect_call_apply(f, x)
	sink(r)
}

func flow_param_call__reflect_call() {rt.P("fixture.go:30:6 flow_param_call__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flow_param_call__reflect_method_apply(f func(int) int, n int) int {rt.P("fixture.go:37:6 flow_param_call__reflect_method_apply")
	return f(n)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:43:15 ctxRmE.M")
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:47:7 func-lit")
		return n
	}
	r := flow_param_call__reflect_method_apply(f, x)
	sink(r)
}

func flow_param_call__reflect_method() {rt.P("fixture.go:54:6 flow_param_call__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_param_call__reflect_index_apply(f func(int) int, n int) int {rt.P("fixture.go:62:6 flow_param_call__reflect_index_apply")
	return f(n)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:68:15 ctxRxE.M")
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:72:7 func-lit")
		return n
	}
	r := flow_param_call__reflect_index_apply(f, x)
	sink(r)
}

func flow_param_call__reflect_index() {rt.P("fixture.go:79:6 flow_param_call__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_1__reflect_call_apply(f func(int) int, n int) int {rt.P("fixture.go:87:6 ctrl_1__reflect_call_apply")
	return f(n)
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:91:6 ctxRfC")
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("fixture.go:95:7 func-lit")
		return n
	}
	r := ctrl_1__reflect_call_apply(f, x)
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:102:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func ctrl_1__reflect_method_apply(f func(int) int, n int) int {rt.P("fixture.go:109:6 ctrl_1__reflect_method_apply")
	return f(n)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:115:15 ctxRmC.M")
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("fixture.go:119:7 func-lit")
		return n
	}
	r := ctrl_1__reflect_method_apply(f, x)
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:126:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_1__reflect_index_apply(f func(int) int, n int) int {rt.P("fixture.go:134:6 ctrl_1__reflect_index_apply")
	return f(n)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:140:15 ctxRxC.M")
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("fixture.go:144:7 func-lit")
		return n
	}
	r := ctrl_1__reflect_index_apply(f, x)
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:151:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_param_call_string__reflect_call_apply(f func(string) string, n string) string {rt.P("fixture.go:159:6 flow_param_call_string__reflect_call_apply")
	return f(n)
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:163:6 ctxRfSE")
	x := ctxSrc
	u := "c20"
	_ = u
	f := func(n string) string {rt.P("fixture.go:167:7 func-lit")
		return n
	}
	r := flow_param_call_string__reflect_call_apply(f, x)
	sinkString(r)
}

func flow_param_call_string__reflect_call() {rt.P("fixture.go:174:6 flow_param_call_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flow_param_call_string__reflect_method_apply(f func(string) string, n string) string {rt.P("fixture.go:181:6 flow_param_call_string__reflect_method_apply")
	return f(n)
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:187:16 ctxRmSE.M")
	x := ctxSrc
	u := "c20"
	_ = u
	f := func(n string) string {rt.P("fixture.go:191:7 func-lit")
		return n
	}
	r := flow_param_call_string__reflect_method_apply(f, x)
	sinkString(r)
}

func flow_param_call_string__reflect_method() {rt.P("fixture.go:198:6 flow_param_call_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_param_call_string__reflect_index_apply(f func(string) string, n string) string {rt.P("fixture.go:206:6 flow_param_call_string__reflect_index_apply")
	return f(n)
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:212:16 ctxRxSE.M")
	x := ctxSrc
	u := "c20"
	_ = u
	f := func(n string) string {rt.P("fixture.go:216:7 func-lit")
		return n
	}
	r := flow_param_call_string__reflect_index_apply(f, x)
	sinkString(r)
}

func flow_param_call_string__reflect_index() {rt.P("fixture.go:223:6 flow_param_call_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_2__reflect_call_apply(f func(string) string, n string) string {rt.P("fixture.go:231:6 ctrl_2__reflect_call_apply")
	return f(n)
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:235:6 ctxRfSC")
	x := "c10"
	u := ctxSrc
	_ = u
	f := func(n string) string {rt.P("fixture.go:239:7 func-lit")
		return n
	}
	r := ctrl_2__reflect_call_apply(f, x)
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:246:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func ctrl_2__reflect_method_apply(f func(string) string, n string) string {rt.P("fixture.go:253:6 ctrl_2__reflect_method_apply")
	return f(n)
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:259:16 ctxRmSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	f := func(n string) string {rt.P("fixture.go:263:7 func-lit")
		return n
	}
	r := ctrl_2__reflect_method_apply(f, x)
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:270:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_2__reflect_index_apply(f func(string) string, n string) string {rt.P("fixture.go:278:6 ctrl_2__reflect_index_apply")
	return f(n)
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:284:16 ctxRxSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	f := func(n string) string {rt.P("fixture.go:288:7 func-lit")
		return n
	}
	r := ctrl_2__reflect_index_apply(f, x)
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:295:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_param_call__reflect_call": flow_param_call__reflect_call,
	"flow_param_call__reflect_method": flow_param_call__reflect_method,
	"flow_param_call__reflect_index": flow_param_call__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_param_call_string__reflect_call": flow_param_call_string__reflect_call,
	"flow_param_call_string__reflect_method": flow_param_call_string__reflect_method,
	"flow_param_call_string__reflect_index": flow_param_call_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
