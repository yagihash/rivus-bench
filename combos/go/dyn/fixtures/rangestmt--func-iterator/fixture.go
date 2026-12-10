package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowSeqflow_iterator_yield__reflect_call(n int) func(func(int) bool) {rt.P("fixture.go:15:6 flowSeqflow_iterator_yield__reflect_call")
	return func(yield func(int) bool) {rt.P("fixture.go:16:9 func-lit")
		yield(n)
	}
}

func ctxRfE(ctxSrc int) {rt.P("fixture.go:21:6 ctxRfE")
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__reflect_call(x) {rt.PB("fixture.go:26:2 range-body")
		r = v
	}
	sink(r)
}

func flow_iterator_yield__reflect_call() {rt.P("fixture.go:32:6 flow_iterator_yield__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flowSeqflow_iterator_yield__reflect_method(n int) func(func(int) bool) {rt.P("fixture.go:39:6 flowSeqflow_iterator_yield__reflect_method")
	return func(yield func(int) bool) {rt.P("fixture.go:40:9 func-lit")
		yield(n)
	}
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:47:15 ctxRmE.M")
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__reflect_method(x) {rt.PB("fixture.go:52:2 range-body")
		r = v
	}
	sink(r)
}

func flow_iterator_yield__reflect_method() {rt.P("fixture.go:58:6 flow_iterator_yield__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowSeqflow_iterator_yield__reflect_index(n int) func(func(int) bool) {rt.P("fixture.go:66:6 flowSeqflow_iterator_yield__reflect_index")
	return func(yield func(int) bool) {rt.P("fixture.go:67:9 func-lit")
		yield(n)
	}
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:74:15 ctxRxE.M")
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__reflect_index(x) {rt.PB("fixture.go:79:2 range-body")
		r = v
	}
	sink(r)
}

func flow_iterator_yield__reflect_index() {rt.P("fixture.go:85:6 flow_iterator_yield__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowSeqctrl_1__reflect_call(n int) func(func(int) bool) {rt.P("fixture.go:93:6 flowSeqctrl_1__reflect_call")
	return func(yield func(int) bool) {rt.P("fixture.go:94:9 func-lit")
		yield(n)
	}
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:99:6 ctxRfC")
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__reflect_call(x) {rt.PB("fixture.go:104:2 range-body")
		r = v
	}
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:110:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flowSeqctrl_1__reflect_method(n int) func(func(int) bool) {rt.P("fixture.go:117:6 flowSeqctrl_1__reflect_method")
	return func(yield func(int) bool) {rt.P("fixture.go:118:9 func-lit")
		yield(n)
	}
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:125:15 ctxRmC.M")
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__reflect_method(x) {rt.PB("fixture.go:130:2 range-body")
		r = v
	}
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:136:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowSeqctrl_1__reflect_index(n int) func(func(int) bool) {rt.P("fixture.go:144:6 flowSeqctrl_1__reflect_index")
	return func(yield func(int) bool) {rt.P("fixture.go:145:9 func-lit")
		yield(n)
	}
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:152:15 ctxRxC.M")
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__reflect_index(x) {rt.PB("fixture.go:157:2 range-body")
		r = v
	}
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:163:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowSeqflow_iterator_yield_string__reflect_call(n string) func(func(string) bool) {rt.P("fixture.go:171:6 flowSeqflow_iterator_yield_string__reflect_call")
	return func(yield func(string) bool) {rt.P("fixture.go:172:9 func-lit")
		yield(n)
	}
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:177:6 ctxRfSE")
	x := ctxSrc
	u := "c20"
	_ = u
	r := ""
	for v := range flowSeqflow_iterator_yield_string__reflect_call(x) {rt.PB("fixture.go:182:2 range-body")
		r = v
	}
	sinkString(r)
}

func flow_iterator_yield_string__reflect_call() {rt.P("fixture.go:188:6 flow_iterator_yield_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flowSeqflow_iterator_yield_string__reflect_method(n string) func(func(string) bool) {rt.P("fixture.go:195:6 flowSeqflow_iterator_yield_string__reflect_method")
	return func(yield func(string) bool) {rt.P("fixture.go:196:9 func-lit")
		yield(n)
	}
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:203:16 ctxRmSE.M")
	x := ctxSrc
	u := "c20"
	_ = u
	r := ""
	for v := range flowSeqflow_iterator_yield_string__reflect_method(x) {rt.PB("fixture.go:208:2 range-body")
		r = v
	}
	sinkString(r)
}

func flow_iterator_yield_string__reflect_method() {rt.P("fixture.go:214:6 flow_iterator_yield_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowSeqflow_iterator_yield_string__reflect_index(n string) func(func(string) bool) {rt.P("fixture.go:222:6 flowSeqflow_iterator_yield_string__reflect_index")
	return func(yield func(string) bool) {rt.P("fixture.go:223:9 func-lit")
		yield(n)
	}
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:230:16 ctxRxSE.M")
	x := ctxSrc
	u := "c20"
	_ = u
	r := ""
	for v := range flowSeqflow_iterator_yield_string__reflect_index(x) {rt.PB("fixture.go:235:2 range-body")
		r = v
	}
	sinkString(r)
}

func flow_iterator_yield_string__reflect_index() {rt.P("fixture.go:241:6 flow_iterator_yield_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowSeqctrl_2__reflect_call(n string) func(func(string) bool) {rt.P("fixture.go:249:6 flowSeqctrl_2__reflect_call")
	return func(yield func(string) bool) {rt.P("fixture.go:250:9 func-lit")
		yield(n)
	}
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:255:6 ctxRfSC")
	x := "c10"
	u := ctxSrc
	_ = u
	r := ""
	for v := range flowSeqctrl_2__reflect_call(x) {rt.PB("fixture.go:260:2 range-body")
		r = v
	}
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:266:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flowSeqctrl_2__reflect_method(n string) func(func(string) bool) {rt.P("fixture.go:273:6 flowSeqctrl_2__reflect_method")
	return func(yield func(string) bool) {rt.P("fixture.go:274:9 func-lit")
		yield(n)
	}
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:281:16 ctxRmSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	r := ""
	for v := range flowSeqctrl_2__reflect_method(x) {rt.PB("fixture.go:286:2 range-body")
		r = v
	}
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:292:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowSeqctrl_2__reflect_index(n string) func(func(string) bool) {rt.P("fixture.go:300:6 flowSeqctrl_2__reflect_index")
	return func(yield func(string) bool) {rt.P("fixture.go:301:9 func-lit")
		yield(n)
	}
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:308:16 ctxRxSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	r := ""
	for v := range flowSeqctrl_2__reflect_index(x) {rt.PB("fixture.go:313:2 range-body")
		r = v
	}
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:319:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_iterator_yield__reflect_call": flow_iterator_yield__reflect_call,
	"flow_iterator_yield__reflect_method": flow_iterator_yield__reflect_method,
	"flow_iterator_yield__reflect_index": flow_iterator_yield__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_iterator_yield_string__reflect_call": flow_iterator_yield_string__reflect_call,
	"flow_iterator_yield_string__reflect_method": flow_iterator_yield_string__reflect_method,
	"flow_iterator_yield_string__reflect_index": flow_iterator_yield_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
