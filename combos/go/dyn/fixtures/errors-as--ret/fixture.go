package main

import (
	"errors"
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:10:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_as_chain__reflect_call_n struct{ n int }

func (e flow_as_chain__reflect_call_n) Error() string {rt.P("fixture.go:18:40 flow_as_chain__reflect_call_n.Error")
	return "n"
}

type flow_as_chain__reflect_call_w struct{ inner error }

func (w flow_as_chain__reflect_call_w) Error() string {rt.P("fixture.go:24:40 flow_as_chain__reflect_call_w.Error")
	return "w"
}

func (w flow_as_chain__reflect_call_w) Unwrap() error {rt.P("fixture.go:28:40 flow_as_chain__reflect_call_w.Unwrap")
	return w.inner
}

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:32:6 ctxRfE")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_as_chain__reflect_call_n{n: x}
	w := flow_as_chain__reflect_call_w{inner: inner}
	var target flow_as_chain__reflect_call_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	return r
}

func flow_as_chain__reflect_call() {rt.P("fixture.go:45:6 flow_as_chain__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flow_as_chain__reflect_method_n struct{ n int }

func (e flow_as_chain__reflect_method_n) Error() string {rt.P("fixture.go:56:42 flow_as_chain__reflect_method_n.Error")
	return "n"
}

type flow_as_chain__reflect_method_w struct{ inner error }

func (w flow_as_chain__reflect_method_w) Error() string {rt.P("fixture.go:62:42 flow_as_chain__reflect_method_w.Error")
	return "w"
}

func (w flow_as_chain__reflect_method_w) Unwrap() error {rt.P("fixture.go:66:42 flow_as_chain__reflect_method_w.Unwrap")
	return w.inner
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:72:15 ctxRmE.M")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_as_chain__reflect_method_n{n: x}
	w := flow_as_chain__reflect_method_w{inner: inner}
	var target flow_as_chain__reflect_method_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	return r
}

func flow_as_chain__reflect_method() {rt.P("fixture.go:85:6 flow_as_chain__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flow_as_chain__reflect_index_n struct{ n int }

func (e flow_as_chain__reflect_index_n) Error() string {rt.P("fixture.go:97:41 flow_as_chain__reflect_index_n.Error")
	return "n"
}

type flow_as_chain__reflect_index_w struct{ inner error }

func (w flow_as_chain__reflect_index_w) Error() string {rt.P("fixture.go:103:41 flow_as_chain__reflect_index_w.Error")
	return "w"
}

func (w flow_as_chain__reflect_index_w) Unwrap() error {rt.P("fixture.go:107:41 flow_as_chain__reflect_index_w.Unwrap")
	return w.inner
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:113:15 ctxRxE.M")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_as_chain__reflect_index_n{n: x}
	w := flow_as_chain__reflect_index_w{inner: inner}
	var target flow_as_chain__reflect_index_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	return r
}

func flow_as_chain__reflect_index() {rt.P("fixture.go:126:6 flow_as_chain__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctrl_1__reflect_call_n struct{ n int }

func (e ctrl_1__reflect_call_n) Error() string {rt.P("fixture.go:138:33 ctrl_1__reflect_call_n.Error")
	return "n"
}

type ctrl_1__reflect_call_w struct{ inner error }

func (w ctrl_1__reflect_call_w) Error() string {rt.P("fixture.go:144:33 ctrl_1__reflect_call_w.Error")
	return "w"
}

func (w ctrl_1__reflect_call_w) Unwrap() error {rt.P("fixture.go:148:33 ctrl_1__reflect_call_w.Unwrap")
	return w.inner
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:152:6 ctxRfC")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__reflect_call_n{n: x}
	w := ctrl_1__reflect_call_w{inner: inner}
	var target ctrl_1__reflect_call_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	return r
}

func ctrl_1__reflect_call() {rt.P("fixture.go:165:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctrl_1__reflect_method_n struct{ n int }

func (e ctrl_1__reflect_method_n) Error() string {rt.P("fixture.go:176:35 ctrl_1__reflect_method_n.Error")
	return "n"
}

type ctrl_1__reflect_method_w struct{ inner error }

func (w ctrl_1__reflect_method_w) Error() string {rt.P("fixture.go:182:35 ctrl_1__reflect_method_w.Error")
	return "w"
}

func (w ctrl_1__reflect_method_w) Unwrap() error {rt.P("fixture.go:186:35 ctrl_1__reflect_method_w.Unwrap")
	return w.inner
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:192:15 ctxRmC.M")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__reflect_method_n{n: x}
	w := ctrl_1__reflect_method_w{inner: inner}
	var target ctrl_1__reflect_method_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	return r
}

func ctrl_1__reflect_method() {rt.P("fixture.go:205:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctrl_1__reflect_index_n struct{ n int }

func (e ctrl_1__reflect_index_n) Error() string {rt.P("fixture.go:217:34 ctrl_1__reflect_index_n.Error")
	return "n"
}

type ctrl_1__reflect_index_w struct{ inner error }

func (w ctrl_1__reflect_index_w) Error() string {rt.P("fixture.go:223:34 ctrl_1__reflect_index_w.Error")
	return "w"
}

func (w ctrl_1__reflect_index_w) Unwrap() error {rt.P("fixture.go:227:34 ctrl_1__reflect_index_w.Unwrap")
	return w.inner
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:233:15 ctxRxC.M")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__reflect_index_n{n: x}
	w := ctrl_1__reflect_index_w{inner: inner}
	var target ctrl_1__reflect_index_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	return r
}

func ctrl_1__reflect_index() {rt.P("fixture.go:246:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_as_chain__reflect_call": flow_as_chain__reflect_call,
	"flow_as_chain__reflect_method": flow_as_chain__reflect_method,
	"flow_as_chain__reflect_index": flow_as_chain__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
