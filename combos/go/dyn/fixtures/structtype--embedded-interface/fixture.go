package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_embedded_receiver__reflect_call_get interface{ get() int }

type flow_embedded_receiver__reflect_call_impl struct{ n int }

func (x flow_embedded_receiver__reflect_call_impl) get() int {rt.P("fixture.go:19:52 flow_embedded_receiver__reflect_call_impl.get")
	return x.n
}

type flow_embedded_receiver__reflect_call_holder struct{ flow_embedded_receiver__reflect_call_get }

func ctxRfE(ctxSrc int) {rt.P("fixture.go:25:6 ctxRfE")
	x := ctxSrc
	u := 20
	_ = u
	h := flow_embedded_receiver__reflect_call_holder{flow_embedded_receiver__reflect_call_get: flow_embedded_receiver__reflect_call_impl{n: x}}
	r := h.get()
	sink(r)
}

func flow_embedded_receiver__reflect_call() {rt.P("fixture.go:34:6 flow_embedded_receiver__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flow_embedded_receiver__reflect_method_get interface{ get() int }

type flow_embedded_receiver__reflect_method_impl struct{ n int }

func (x flow_embedded_receiver__reflect_method_impl) get() int {rt.P("fixture.go:45:54 flow_embedded_receiver__reflect_method_impl.get")
	return x.n
}

type flow_embedded_receiver__reflect_method_holder struct{ flow_embedded_receiver__reflect_method_get }

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:53:15 ctxRmE.M")
	x := ctxSrc
	u := 20
	_ = u
	h := flow_embedded_receiver__reflect_method_holder{flow_embedded_receiver__reflect_method_get: flow_embedded_receiver__reflect_method_impl{n: x}}
	r := h.get()
	sink(r)
}

func flow_embedded_receiver__reflect_method() {rt.P("fixture.go:62:6 flow_embedded_receiver__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flow_embedded_receiver__reflect_index_get interface{ get() int }

type flow_embedded_receiver__reflect_index_impl struct{ n int }

func (x flow_embedded_receiver__reflect_index_impl) get() int {rt.P("fixture.go:74:53 flow_embedded_receiver__reflect_index_impl.get")
	return x.n
}

type flow_embedded_receiver__reflect_index_holder struct{ flow_embedded_receiver__reflect_index_get }

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:82:15 ctxRxE.M")
	x := ctxSrc
	u := 20
	_ = u
	h := flow_embedded_receiver__reflect_index_holder{flow_embedded_receiver__reflect_index_get: flow_embedded_receiver__reflect_index_impl{n: x}}
	r := h.get()
	sink(r)
}

func flow_embedded_receiver__reflect_index() {rt.P("fixture.go:91:6 flow_embedded_receiver__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_1__reflect_call_get interface{ get() int }

type ctrl_1__reflect_call_impl struct{ n int }

func (x ctrl_1__reflect_call_impl) get() int {rt.P("fixture.go:103:36 ctrl_1__reflect_call_impl.get")
	return x.n
}

type ctrl_1__reflect_call_holder struct{ ctrl_1__reflect_call_get }

func ctxRfC(ctxSrc int) {rt.P("fixture.go:109:6 ctxRfC")
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__reflect_call_holder{ctrl_1__reflect_call_get: ctrl_1__reflect_call_impl{n: x}}
	r := h.get()
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:118:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctrl_1__reflect_method_get interface{ get() int }

type ctrl_1__reflect_method_impl struct{ n int }

func (x ctrl_1__reflect_method_impl) get() int {rt.P("fixture.go:129:38 ctrl_1__reflect_method_impl.get")
	return x.n
}

type ctrl_1__reflect_method_holder struct{ ctrl_1__reflect_method_get }

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:137:15 ctxRmC.M")
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__reflect_method_holder{ctrl_1__reflect_method_get: ctrl_1__reflect_method_impl{n: x}}
	r := h.get()
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:146:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_1__reflect_index_get interface{ get() int }

type ctrl_1__reflect_index_impl struct{ n int }

func (x ctrl_1__reflect_index_impl) get() int {rt.P("fixture.go:158:37 ctrl_1__reflect_index_impl.get")
	return x.n
}

type ctrl_1__reflect_index_holder struct{ ctrl_1__reflect_index_get }

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:166:15 ctxRxC.M")
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__reflect_index_holder{ctrl_1__reflect_index_get: ctrl_1__reflect_index_impl{n: x}}
	r := h.get()
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:175:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flow_embedded_receiver_string__reflect_call_get interface{ get() string }

type flow_embedded_receiver_string__reflect_call_impl struct{ n string }

func (x flow_embedded_receiver_string__reflect_call_impl) get() string {rt.P("fixture.go:187:59 flow_embedded_receiver_string__reflect_call_impl.get")
	return x.n
}

type flow_embedded_receiver_string__reflect_call_holder struct{ flow_embedded_receiver_string__reflect_call_get }

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:193:6 ctxRfSE")
	x := ctxSrc
	u := "c20"
	_ = u
	h := flow_embedded_receiver_string__reflect_call_holder{flow_embedded_receiver_string__reflect_call_get: flow_embedded_receiver_string__reflect_call_impl{n: x}}
	r := h.get()
	sinkString(r)
}

func flow_embedded_receiver_string__reflect_call() {rt.P("fixture.go:202:6 flow_embedded_receiver_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flow_embedded_receiver_string__reflect_method_get interface{ get() string }

type flow_embedded_receiver_string__reflect_method_impl struct{ n string }

func (x flow_embedded_receiver_string__reflect_method_impl) get() string {rt.P("fixture.go:213:61 flow_embedded_receiver_string__reflect_method_impl.get")
	return x.n
}

type flow_embedded_receiver_string__reflect_method_holder struct{ flow_embedded_receiver_string__reflect_method_get }

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:221:16 ctxRmSE.M")
	x := ctxSrc
	u := "c20"
	_ = u
	h := flow_embedded_receiver_string__reflect_method_holder{flow_embedded_receiver_string__reflect_method_get: flow_embedded_receiver_string__reflect_method_impl{n: x}}
	r := h.get()
	sinkString(r)
}

func flow_embedded_receiver_string__reflect_method() {rt.P("fixture.go:230:6 flow_embedded_receiver_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flow_embedded_receiver_string__reflect_index_get interface{ get() string }

type flow_embedded_receiver_string__reflect_index_impl struct{ n string }

func (x flow_embedded_receiver_string__reflect_index_impl) get() string {rt.P("fixture.go:242:60 flow_embedded_receiver_string__reflect_index_impl.get")
	return x.n
}

type flow_embedded_receiver_string__reflect_index_holder struct{ flow_embedded_receiver_string__reflect_index_get }

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:250:16 ctxRxSE.M")
	x := ctxSrc
	u := "c20"
	_ = u
	h := flow_embedded_receiver_string__reflect_index_holder{flow_embedded_receiver_string__reflect_index_get: flow_embedded_receiver_string__reflect_index_impl{n: x}}
	r := h.get()
	sinkString(r)
}

func flow_embedded_receiver_string__reflect_index() {rt.P("fixture.go:259:6 flow_embedded_receiver_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_2__reflect_call_get interface{ get() string }

type ctrl_2__reflect_call_impl struct{ n string }

func (x ctrl_2__reflect_call_impl) get() string {rt.P("fixture.go:271:36 ctrl_2__reflect_call_impl.get")
	return x.n
}

type ctrl_2__reflect_call_holder struct{ ctrl_2__reflect_call_get }

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:277:6 ctxRfSC")
	x := "c10"
	u := ctxSrc
	_ = u
	h := ctrl_2__reflect_call_holder{ctrl_2__reflect_call_get: ctrl_2__reflect_call_impl{n: x}}
	r := h.get()
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:286:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctrl_2__reflect_method_get interface{ get() string }

type ctrl_2__reflect_method_impl struct{ n string }

func (x ctrl_2__reflect_method_impl) get() string {rt.P("fixture.go:297:38 ctrl_2__reflect_method_impl.get")
	return x.n
}

type ctrl_2__reflect_method_holder struct{ ctrl_2__reflect_method_get }

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:305:16 ctxRmSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	h := ctrl_2__reflect_method_holder{ctrl_2__reflect_method_get: ctrl_2__reflect_method_impl{n: x}}
	r := h.get()
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:314:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_2__reflect_index_get interface{ get() string }

type ctrl_2__reflect_index_impl struct{ n string }

func (x ctrl_2__reflect_index_impl) get() string {rt.P("fixture.go:326:37 ctrl_2__reflect_index_impl.get")
	return x.n
}

type ctrl_2__reflect_index_holder struct{ ctrl_2__reflect_index_get }

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:334:16 ctxRxSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	h := ctrl_2__reflect_index_holder{ctrl_2__reflect_index_get: ctrl_2__reflect_index_impl{n: x}}
	r := h.get()
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:343:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_embedded_receiver__reflect_call": flow_embedded_receiver__reflect_call,
	"flow_embedded_receiver__reflect_method": flow_embedded_receiver__reflect_method,
	"flow_embedded_receiver__reflect_index": flow_embedded_receiver__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_embedded_receiver_string__reflect_call": flow_embedded_receiver_string__reflect_call,
	"flow_embedded_receiver_string__reflect_method": flow_embedded_receiver_string__reflect_method,
	"flow_embedded_receiver_string__reflect_index": flow_embedded_receiver_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
