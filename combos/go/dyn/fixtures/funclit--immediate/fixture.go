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
	x := ctxSrc
	k := 20
	u := 30
	_ = u
	r := func(n int) int {rt.P("fixture.go:20:7 func-lit")
		return n + k
	}(x)
	sink(r)
}

func flow_immediate_arg__reflect_call() {rt.P("fixture.go:26:6 flow_immediate_arg__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:35:15 ctxRmE.M")
	x := ctxSrc
	k := 20
	u := 30
	_ = u
	r := func(n int) int {rt.P("fixture.go:40:7 func-lit")
		return n + k
	}(x)
	sink(r)
}

func flow_immediate_arg__reflect_method() {rt.P("fixture.go:46:6 flow_immediate_arg__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:56:15 ctxRxE.M")
	x := ctxSrc
	k := 20
	u := 30
	_ = u
	r := func(n int) int {rt.P("fixture.go:61:7 func-lit")
		return n + k
	}(x)
	sink(r)
}

func flow_immediate_arg__reflect_index() {rt.P("fixture.go:67:6 flow_immediate_arg__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:75:6 ctxRfC")
	x := 10
	k := 20
	u := ctxSrc
	_ = u
	r := func(n int) int {rt.P("fixture.go:80:7 func-lit")
		return n + k
	}(x)
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:86:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:95:15 ctxRmC.M")
	x := 10
	k := 20
	u := ctxSrc
	_ = u
	r := func(n int) int {rt.P("fixture.go:100:7 func-lit")
		return n + k
	}(x)
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:106:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:116:15 ctxRxC.M")
	x := 10
	k := 20
	u := ctxSrc
	_ = u
	r := func(n int) int {rt.P("fixture.go:121:7 func-lit")
		return n + k
	}(x)
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:127:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:135:6 ctxRfSE")
	x := ctxSrc
	k := "c20"
	u := "c30"
	_ = u
	r := func(n string) string {rt.P("fixture.go:140:7 func-lit")
		return n + k
	}(x)
	sinkString(r)
}

func flow_immediate_arg_string__reflect_call() {rt.P("fixture.go:146:6 flow_immediate_arg_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:155:16 ctxRmSE.M")
	x := ctxSrc
	k := "c20"
	u := "c30"
	_ = u
	r := func(n string) string {rt.P("fixture.go:160:7 func-lit")
		return n + k
	}(x)
	sinkString(r)
}

func flow_immediate_arg_string__reflect_method() {rt.P("fixture.go:166:6 flow_immediate_arg_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:176:16 ctxRxSE.M")
	x := ctxSrc
	k := "c20"
	u := "c30"
	_ = u
	r := func(n string) string {rt.P("fixture.go:181:7 func-lit")
		return n + k
	}(x)
	sinkString(r)
}

func flow_immediate_arg_string__reflect_index() {rt.P("fixture.go:187:6 flow_immediate_arg_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:195:6 ctxRfSC")
	x := "c10"
	k := "c20"
	u := ctxSrc
	_ = u
	r := func(n string) string {rt.P("fixture.go:200:7 func-lit")
		return n + k
	}(x)
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:206:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:215:16 ctxRmSC.M")
	x := "c10"
	k := "c20"
	u := ctxSrc
	_ = u
	r := func(n string) string {rt.P("fixture.go:220:7 func-lit")
		return n + k
	}(x)
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:226:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:236:16 ctxRxSC.M")
	x := "c10"
	k := "c20"
	u := ctxSrc
	_ = u
	r := func(n string) string {rt.P("fixture.go:241:7 func-lit")
		return n + k
	}(x)
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:247:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_immediate_arg__reflect_call": flow_immediate_arg__reflect_call,
	"flow_immediate_arg__reflect_method": flow_immediate_arg__reflect_method,
	"flow_immediate_arg__reflect_index": flow_immediate_arg__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_immediate_arg_string__reflect_call": flow_immediate_arg_string__reflect_call,
	"flow_immediate_arg_string__reflect_method": flow_immediate_arg_string__reflect_method,
	"flow_immediate_arg_string__reflect_index": flow_immediate_arg_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
