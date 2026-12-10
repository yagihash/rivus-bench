package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_holder_receiver__reflect_call_get interface{ get() int }

type flow_holder_receiver__reflect_call_impl struct{ n int }

func (x flow_holder_receiver__reflect_call_impl) get() int {rt.P("fixture.go:19:50 flow_holder_receiver__reflect_call_impl.get")
	return x.n
}

type flow_holder_receiver__reflect_call_holder struct{ g flow_holder_receiver__reflect_call_get }

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:25:6 ctxRfE")
	x := ctxSrc
	u := 20
	_ = u
	h := flow_holder_receiver__reflect_call_holder{g: flow_holder_receiver__reflect_call_impl{n: x}}
	r := h.g.get()
	return r
}

func flow_holder_receiver__reflect_call() {rt.P("fixture.go:34:6 flow_holder_receiver__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flow_holder_receiver__reflect_method_get interface{ get() int }

type flow_holder_receiver__reflect_method_impl struct{ n int }

func (x flow_holder_receiver__reflect_method_impl) get() int {rt.P("fixture.go:47:52 flow_holder_receiver__reflect_method_impl.get")
	return x.n
}

type flow_holder_receiver__reflect_method_holder struct{ g flow_holder_receiver__reflect_method_get }

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:55:15 ctxRmE.M")
	x := ctxSrc
	u := 20
	_ = u
	h := flow_holder_receiver__reflect_method_holder{g: flow_holder_receiver__reflect_method_impl{n: x}}
	r := h.g.get()
	return r
}

func flow_holder_receiver__reflect_method() {rt.P("fixture.go:64:6 flow_holder_receiver__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flow_holder_receiver__reflect_index_get interface{ get() int }

type flow_holder_receiver__reflect_index_impl struct{ n int }

func (x flow_holder_receiver__reflect_index_impl) get() int {rt.P("fixture.go:78:51 flow_holder_receiver__reflect_index_impl.get")
	return x.n
}

type flow_holder_receiver__reflect_index_holder struct{ g flow_holder_receiver__reflect_index_get }

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:86:15 ctxRxE.M")
	x := ctxSrc
	u := 20
	_ = u
	h := flow_holder_receiver__reflect_index_holder{g: flow_holder_receiver__reflect_index_impl{n: x}}
	r := h.g.get()
	return r
}

func flow_holder_receiver__reflect_index() {rt.P("fixture.go:95:6 flow_holder_receiver__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctrl_1__reflect_call_get interface{ get() int }

type ctrl_1__reflect_call_impl struct{ n int }

func (x ctrl_1__reflect_call_impl) get() int {rt.P("fixture.go:109:36 ctrl_1__reflect_call_impl.get")
	return x.n
}

type ctrl_1__reflect_call_holder struct{ g ctrl_1__reflect_call_get }

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:115:6 ctxRfC")
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__reflect_call_holder{g: ctrl_1__reflect_call_impl{n: x}}
	r := h.g.get()
	return r
}

func ctrl_1__reflect_call() {rt.P("fixture.go:124:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctrl_1__reflect_method_get interface{ get() int }

type ctrl_1__reflect_method_impl struct{ n int }

func (x ctrl_1__reflect_method_impl) get() int {rt.P("fixture.go:137:38 ctrl_1__reflect_method_impl.get")
	return x.n
}

type ctrl_1__reflect_method_holder struct{ g ctrl_1__reflect_method_get }

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:145:15 ctxRmC.M")
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__reflect_method_holder{g: ctrl_1__reflect_method_impl{n: x}}
	r := h.g.get()
	return r
}

func ctrl_1__reflect_method() {rt.P("fixture.go:154:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctrl_1__reflect_index_get interface{ get() int }

type ctrl_1__reflect_index_impl struct{ n int }

func (x ctrl_1__reflect_index_impl) get() int {rt.P("fixture.go:168:37 ctrl_1__reflect_index_impl.get")
	return x.n
}

type ctrl_1__reflect_index_holder struct{ g ctrl_1__reflect_index_get }

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:176:15 ctxRxC.M")
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__reflect_index_holder{g: ctrl_1__reflect_index_impl{n: x}}
	r := h.g.get()
	return r
}

func ctrl_1__reflect_index() {rt.P("fixture.go:185:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_holder_receiver__reflect_call": flow_holder_receiver__reflect_call,
	"flow_holder_receiver__reflect_method": flow_holder_receiver__reflect_method,
	"flow_holder_receiver__reflect_index": flow_holder_receiver__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
