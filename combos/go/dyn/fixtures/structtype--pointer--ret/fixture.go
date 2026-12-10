package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_pointer_keep__reflect_call_in struct{ v int }

type flow_pointer_keep__reflect_call_out struct{ *flow_pointer_keep__reflect_call_in }

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:19:6 ctxRfE")
	in := &flow_pointer_keep__reflect_call_in{v: ctxSrc}
	o := flow_pointer_keep__reflect_call_out{flow_pointer_keep__reflect_call_in: in}
	c := 20
	u := 30
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	return r
}

func flow_pointer_keep__reflect_call() {rt.P("fixture.go:32:6 flow_pointer_keep__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flow_pointer_keep__reflect_method_in struct{ v int }

type flow_pointer_keep__reflect_method_out struct{ *flow_pointer_keep__reflect_method_in }

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:47:15 ctxRmE.M")
	in := &flow_pointer_keep__reflect_method_in{v: ctxSrc}
	o := flow_pointer_keep__reflect_method_out{flow_pointer_keep__reflect_method_in: in}
	c := 20
	u := 30
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	return r
}

func flow_pointer_keep__reflect_method() {rt.P("fixture.go:60:6 flow_pointer_keep__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flow_pointer_keep__reflect_index_in struct{ v int }

type flow_pointer_keep__reflect_index_out struct{ *flow_pointer_keep__reflect_index_in }

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:76:15 ctxRxE.M")
	in := &flow_pointer_keep__reflect_index_in{v: ctxSrc}
	o := flow_pointer_keep__reflect_index_out{flow_pointer_keep__reflect_index_in: in}
	c := 20
	u := 30
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	return r
}

func flow_pointer_keep__reflect_index() {rt.P("fixture.go:89:6 flow_pointer_keep__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctrl_1__reflect_call_in struct{ v int }

type ctrl_1__reflect_call_out struct{ *ctrl_1__reflect_call_in }

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:103:6 ctxRfC")
	in := &ctrl_1__reflect_call_in{v: 10}
	o := ctrl_1__reflect_call_out{ctrl_1__reflect_call_in: in}
	c := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	return r
}

func ctrl_1__reflect_call() {rt.P("fixture.go:116:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctrl_1__reflect_method_in struct{ v int }

type ctrl_1__reflect_method_out struct{ *ctrl_1__reflect_method_in }

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:131:15 ctxRmC.M")
	in := &ctrl_1__reflect_method_in{v: 10}
	o := ctrl_1__reflect_method_out{ctrl_1__reflect_method_in: in}
	c := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	return r
}

func ctrl_1__reflect_method() {rt.P("fixture.go:144:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctrl_1__reflect_index_in struct{ v int }

type ctrl_1__reflect_index_out struct{ *ctrl_1__reflect_index_in }

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:160:15 ctxRxC.M")
	in := &ctrl_1__reflect_index_in{v: 10}
	o := ctrl_1__reflect_index_out{ctrl_1__reflect_index_in: in}
	c := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	return r
}

func ctrl_1__reflect_index() {rt.P("fixture.go:173:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_pointer_keep__reflect_call": flow_pointer_keep__reflect_call,
	"flow_pointer_keep__reflect_method": flow_pointer_keep__reflect_method,
	"flow_pointer_keep__reflect_index": flow_pointer_keep__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
