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
	x := 20
	set := func(n int) {rt.P("fixture.go:17:9 func-lit")
		x = n
	}
	n := ctxSrc
	u := 30
	_ = u
	set(n)
	sink(x)
}

func flow_call_store__reflect_call() {rt.P("fixture.go:27:6 flow_call_store__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:36:15 ctxRmE.M")
	x := 20
	set := func(n int) {rt.P("fixture.go:38:9 func-lit")
		x = n
	}
	n := ctxSrc
	u := 30
	_ = u
	set(n)
	sink(x)
}

func flow_call_store__reflect_method() {rt.P("fixture.go:48:6 flow_call_store__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:58:15 ctxRxE.M")
	x := 20
	set := func(n int) {rt.P("fixture.go:60:9 func-lit")
		x = n
	}
	n := ctxSrc
	u := 30
	_ = u
	set(n)
	sink(x)
}

func flow_call_store__reflect_index() {rt.P("fixture.go:70:6 flow_call_store__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:78:6 ctxRfC")
	x := 20
	set := func(n int) {rt.P("fixture.go:80:9 func-lit")
		x = n
	}
	n := 10
	u := ctxSrc
	_ = u
	set(n)
	sink(x)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:90:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:99:15 ctxRmC.M")
	x := 20
	set := func(n int) {rt.P("fixture.go:101:9 func-lit")
		x = n
	}
	n := 10
	u := ctxSrc
	_ = u
	set(n)
	sink(x)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:111:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:121:15 ctxRxC.M")
	x := 20
	set := func(n int) {rt.P("fixture.go:123:9 func-lit")
		x = n
	}
	n := 10
	u := ctxSrc
	_ = u
	set(n)
	sink(x)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:133:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:141:6 ctxRfSE")
	x := "c20"
	set := func(n string) {rt.P("fixture.go:143:9 func-lit")
		x = n
	}
	n := ctxSrc
	u := "c30"
	_ = u
	set(n)
	sinkString(x)
}

func flow_call_store_string__reflect_call() {rt.P("fixture.go:153:6 flow_call_store_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:162:16 ctxRmSE.M")
	x := "c20"
	set := func(n string) {rt.P("fixture.go:164:9 func-lit")
		x = n
	}
	n := ctxSrc
	u := "c30"
	_ = u
	set(n)
	sinkString(x)
}

func flow_call_store_string__reflect_method() {rt.P("fixture.go:174:6 flow_call_store_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:184:16 ctxRxSE.M")
	x := "c20"
	set := func(n string) {rt.P("fixture.go:186:9 func-lit")
		x = n
	}
	n := ctxSrc
	u := "c30"
	_ = u
	set(n)
	sinkString(x)
}

func flow_call_store_string__reflect_index() {rt.P("fixture.go:196:6 flow_call_store_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:204:6 ctxRfSC")
	x := "c20"
	set := func(n string) {rt.P("fixture.go:206:9 func-lit")
		x = n
	}
	n := "c10"
	u := ctxSrc
	_ = u
	set(n)
	sinkString(x)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:216:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:225:16 ctxRmSC.M")
	x := "c20"
	set := func(n string) {rt.P("fixture.go:227:9 func-lit")
		x = n
	}
	n := "c10"
	u := ctxSrc
	_ = u
	set(n)
	sinkString(x)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:237:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:247:16 ctxRxSC.M")
	x := "c20"
	set := func(n string) {rt.P("fixture.go:249:9 func-lit")
		x = n
	}
	n := "c10"
	u := ctxSrc
	_ = u
	set(n)
	sinkString(x)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:259:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_call_store__reflect_call": flow_call_store__reflect_call,
	"flow_call_store__reflect_method": flow_call_store__reflect_method,
	"flow_call_store__reflect_index": flow_call_store__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_call_store_string__reflect_call": flow_call_store_string__reflect_call,
	"flow_call_store_string__reflect_method": flow_call_store_string__reflect_method,
	"flow_call_store_string__reflect_index": flow_call_store_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
