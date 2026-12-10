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

func ctxRfE(ctxSrc int) {rt.P("fixture.go:19:6 ctxRfE")
	in := &flow_pointer_keep__reflect_call_in{v: ctxSrc}
	o := flow_pointer_keep__reflect_call_out{flow_pointer_keep__reflect_call_in: in}
	c := 20
	u := 30
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sink(r)
}

func flow_pointer_keep__reflect_call() {rt.P("fixture.go:32:6 flow_pointer_keep__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flow_pointer_keep__reflect_method_in struct{ v int }

type flow_pointer_keep__reflect_method_out struct{ *flow_pointer_keep__reflect_method_in }

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:45:15 ctxRmE.M")
	in := &flow_pointer_keep__reflect_method_in{v: ctxSrc}
	o := flow_pointer_keep__reflect_method_out{flow_pointer_keep__reflect_method_in: in}
	c := 20
	u := 30
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sink(r)
}

func flow_pointer_keep__reflect_method() {rt.P("fixture.go:58:6 flow_pointer_keep__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flow_pointer_keep__reflect_index_in struct{ v int }

type flow_pointer_keep__reflect_index_out struct{ *flow_pointer_keep__reflect_index_in }

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:72:15 ctxRxE.M")
	in := &flow_pointer_keep__reflect_index_in{v: ctxSrc}
	o := flow_pointer_keep__reflect_index_out{flow_pointer_keep__reflect_index_in: in}
	c := 20
	u := 30
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sink(r)
}

func flow_pointer_keep__reflect_index() {rt.P("fixture.go:85:6 flow_pointer_keep__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_1__reflect_call_in struct{ v int }

type ctrl_1__reflect_call_out struct{ *ctrl_1__reflect_call_in }

func ctxRfC(ctxSrc int) {rt.P("fixture.go:97:6 ctxRfC")
	in := &ctrl_1__reflect_call_in{v: 10}
	o := ctrl_1__reflect_call_out{ctrl_1__reflect_call_in: in}
	c := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:110:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctrl_1__reflect_method_in struct{ v int }

type ctrl_1__reflect_method_out struct{ *ctrl_1__reflect_method_in }

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:123:15 ctxRmC.M")
	in := &ctrl_1__reflect_method_in{v: 10}
	o := ctrl_1__reflect_method_out{ctrl_1__reflect_method_in: in}
	c := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:136:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_1__reflect_index_in struct{ v int }

type ctrl_1__reflect_index_out struct{ *ctrl_1__reflect_index_in }

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:150:15 ctxRxC.M")
	in := &ctrl_1__reflect_index_in{v: 10}
	o := ctrl_1__reflect_index_out{ctrl_1__reflect_index_in: in}
	c := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:163:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flow_pointer_keep_string__reflect_call_in struct{ v string }

type flow_pointer_keep_string__reflect_call_out struct{ *flow_pointer_keep_string__reflect_call_in }

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:175:6 ctxRfSE")
	in := &flow_pointer_keep_string__reflect_call_in{v: ctxSrc}
	o := flow_pointer_keep_string__reflect_call_out{flow_pointer_keep_string__reflect_call_in: in}
	c := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sinkString(r)
}

func flow_pointer_keep_string__reflect_call() {rt.P("fixture.go:188:6 flow_pointer_keep_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flow_pointer_keep_string__reflect_method_in struct{ v string }

type flow_pointer_keep_string__reflect_method_out struct{ *flow_pointer_keep_string__reflect_method_in }

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:201:16 ctxRmSE.M")
	in := &flow_pointer_keep_string__reflect_method_in{v: ctxSrc}
	o := flow_pointer_keep_string__reflect_method_out{flow_pointer_keep_string__reflect_method_in: in}
	c := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sinkString(r)
}

func flow_pointer_keep_string__reflect_method() {rt.P("fixture.go:214:6 flow_pointer_keep_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flow_pointer_keep_string__reflect_index_in struct{ v string }

type flow_pointer_keep_string__reflect_index_out struct{ *flow_pointer_keep_string__reflect_index_in }

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:228:16 ctxRxSE.M")
	in := &flow_pointer_keep_string__reflect_index_in{v: ctxSrc}
	o := flow_pointer_keep_string__reflect_index_out{flow_pointer_keep_string__reflect_index_in: in}
	c := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sinkString(r)
}

func flow_pointer_keep_string__reflect_index() {rt.P("fixture.go:241:6 flow_pointer_keep_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_2__reflect_call_in struct{ v string }

type ctrl_2__reflect_call_out struct{ *ctrl_2__reflect_call_in }

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:253:6 ctxRfSC")
	in := &ctrl_2__reflect_call_in{v: "c10"}
	o := ctrl_2__reflect_call_out{ctrl_2__reflect_call_in: in}
	c := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:266:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctrl_2__reflect_method_in struct{ v string }

type ctrl_2__reflect_method_out struct{ *ctrl_2__reflect_method_in }

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:279:16 ctxRmSC.M")
	in := &ctrl_2__reflect_method_in{v: "c10"}
	o := ctrl_2__reflect_method_out{ctrl_2__reflect_method_in: in}
	c := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:292:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_2__reflect_index_in struct{ v string }

type ctrl_2__reflect_index_out struct{ *ctrl_2__reflect_index_in }

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:306:16 ctxRxSC.M")
	in := &ctrl_2__reflect_index_in{v: "c10"}
	o := ctrl_2__reflect_index_out{ctrl_2__reflect_index_in: in}
	c := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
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
	"flow_pointer_keep__reflect_call": flow_pointer_keep__reflect_call,
	"flow_pointer_keep__reflect_method": flow_pointer_keep__reflect_method,
	"flow_pointer_keep__reflect_index": flow_pointer_keep__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_pointer_keep_string__reflect_call": flow_pointer_keep_string__reflect_call,
	"flow_pointer_keep_string__reflect_method": flow_pointer_keep_string__reflect_method,
	"flow_pointer_keep_string__reflect_index": flow_pointer_keep_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
