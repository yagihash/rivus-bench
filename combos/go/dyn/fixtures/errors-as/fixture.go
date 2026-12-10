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

func ctxRfE(ctxSrc int) {rt.P("fixture.go:32:6 ctxRfE")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_as_chain__reflect_call_n{n: x}
	w := flow_as_chain__reflect_call_w{inner: inner}
	var target flow_as_chain__reflect_call_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sink(r)
}

func flow_as_chain__reflect_call() {rt.P("fixture.go:45:6 flow_as_chain__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flow_as_chain__reflect_method_n struct{ n int }

func (e flow_as_chain__reflect_method_n) Error() string {rt.P("fixture.go:54:42 flow_as_chain__reflect_method_n.Error")
	return "n"
}

type flow_as_chain__reflect_method_w struct{ inner error }

func (w flow_as_chain__reflect_method_w) Error() string {rt.P("fixture.go:60:42 flow_as_chain__reflect_method_w.Error")
	return "w"
}

func (w flow_as_chain__reflect_method_w) Unwrap() error {rt.P("fixture.go:64:42 flow_as_chain__reflect_method_w.Unwrap")
	return w.inner
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:70:15 ctxRmE.M")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_as_chain__reflect_method_n{n: x}
	w := flow_as_chain__reflect_method_w{inner: inner}
	var target flow_as_chain__reflect_method_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sink(r)
}

func flow_as_chain__reflect_method() {rt.P("fixture.go:83:6 flow_as_chain__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flow_as_chain__reflect_index_n struct{ n int }

func (e flow_as_chain__reflect_index_n) Error() string {rt.P("fixture.go:93:41 flow_as_chain__reflect_index_n.Error")
	return "n"
}

type flow_as_chain__reflect_index_w struct{ inner error }

func (w flow_as_chain__reflect_index_w) Error() string {rt.P("fixture.go:99:41 flow_as_chain__reflect_index_w.Error")
	return "w"
}

func (w flow_as_chain__reflect_index_w) Unwrap() error {rt.P("fixture.go:103:41 flow_as_chain__reflect_index_w.Unwrap")
	return w.inner
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:109:15 ctxRxE.M")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_as_chain__reflect_index_n{n: x}
	w := flow_as_chain__reflect_index_w{inner: inner}
	var target flow_as_chain__reflect_index_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sink(r)
}

func flow_as_chain__reflect_index() {rt.P("fixture.go:122:6 flow_as_chain__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_1__reflect_call_n struct{ n int }

func (e ctrl_1__reflect_call_n) Error() string {rt.P("fixture.go:132:33 ctrl_1__reflect_call_n.Error")
	return "n"
}

type ctrl_1__reflect_call_w struct{ inner error }

func (w ctrl_1__reflect_call_w) Error() string {rt.P("fixture.go:138:33 ctrl_1__reflect_call_w.Error")
	return "w"
}

func (w ctrl_1__reflect_call_w) Unwrap() error {rt.P("fixture.go:142:33 ctrl_1__reflect_call_w.Unwrap")
	return w.inner
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:146:6 ctxRfC")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__reflect_call_n{n: x}
	w := ctrl_1__reflect_call_w{inner: inner}
	var target ctrl_1__reflect_call_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:159:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctrl_1__reflect_method_n struct{ n int }

func (e ctrl_1__reflect_method_n) Error() string {rt.P("fixture.go:168:35 ctrl_1__reflect_method_n.Error")
	return "n"
}

type ctrl_1__reflect_method_w struct{ inner error }

func (w ctrl_1__reflect_method_w) Error() string {rt.P("fixture.go:174:35 ctrl_1__reflect_method_w.Error")
	return "w"
}

func (w ctrl_1__reflect_method_w) Unwrap() error {rt.P("fixture.go:178:35 ctrl_1__reflect_method_w.Unwrap")
	return w.inner
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:184:15 ctxRmC.M")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__reflect_method_n{n: x}
	w := ctrl_1__reflect_method_w{inner: inner}
	var target ctrl_1__reflect_method_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:197:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_1__reflect_index_n struct{ n int }

func (e ctrl_1__reflect_index_n) Error() string {rt.P("fixture.go:207:34 ctrl_1__reflect_index_n.Error")
	return "n"
}

type ctrl_1__reflect_index_w struct{ inner error }

func (w ctrl_1__reflect_index_w) Error() string {rt.P("fixture.go:213:34 ctrl_1__reflect_index_w.Error")
	return "w"
}

func (w ctrl_1__reflect_index_w) Unwrap() error {rt.P("fixture.go:217:34 ctrl_1__reflect_index_w.Unwrap")
	return w.inner
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:223:15 ctxRxC.M")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__reflect_index_n{n: x}
	w := ctrl_1__reflect_index_w{inner: inner}
	var target ctrl_1__reflect_index_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:236:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flow_as_chain_string__reflect_call_n struct{ n string }

func (e flow_as_chain_string__reflect_call_n) Error() string {rt.P("fixture.go:246:47 flow_as_chain_string__reflect_call_n.Error")
	return "n"
}

type flow_as_chain_string__reflect_call_w struct{ inner error }

func (w flow_as_chain_string__reflect_call_w) Error() string {rt.P("fixture.go:252:47 flow_as_chain_string__reflect_call_w.Error")
	return "w"
}

func (w flow_as_chain_string__reflect_call_w) Unwrap() error {rt.P("fixture.go:256:47 flow_as_chain_string__reflect_call_w.Unwrap")
	return w.inner
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:260:6 ctxRfSE")
	x := ctxSrc
	u := "c20"
	_ = u
	var inner error = flow_as_chain_string__reflect_call_n{n: x}
	w := flow_as_chain_string__reflect_call_w{inner: inner}
	var target flow_as_chain_string__reflect_call_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sinkString(r)
}

func flow_as_chain_string__reflect_call() {rt.P("fixture.go:273:6 flow_as_chain_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flow_as_chain_string__reflect_method_n struct{ n string }

func (e flow_as_chain_string__reflect_method_n) Error() string {rt.P("fixture.go:282:49 flow_as_chain_string__reflect_method_n.Error")
	return "n"
}

type flow_as_chain_string__reflect_method_w struct{ inner error }

func (w flow_as_chain_string__reflect_method_w) Error() string {rt.P("fixture.go:288:49 flow_as_chain_string__reflect_method_w.Error")
	return "w"
}

func (w flow_as_chain_string__reflect_method_w) Unwrap() error {rt.P("fixture.go:292:49 flow_as_chain_string__reflect_method_w.Unwrap")
	return w.inner
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:298:16 ctxRmSE.M")
	x := ctxSrc
	u := "c20"
	_ = u
	var inner error = flow_as_chain_string__reflect_method_n{n: x}
	w := flow_as_chain_string__reflect_method_w{inner: inner}
	var target flow_as_chain_string__reflect_method_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sinkString(r)
}

func flow_as_chain_string__reflect_method() {rt.P("fixture.go:311:6 flow_as_chain_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flow_as_chain_string__reflect_index_n struct{ n string }

func (e flow_as_chain_string__reflect_index_n) Error() string {rt.P("fixture.go:321:48 flow_as_chain_string__reflect_index_n.Error")
	return "n"
}

type flow_as_chain_string__reflect_index_w struct{ inner error }

func (w flow_as_chain_string__reflect_index_w) Error() string {rt.P("fixture.go:327:48 flow_as_chain_string__reflect_index_w.Error")
	return "w"
}

func (w flow_as_chain_string__reflect_index_w) Unwrap() error {rt.P("fixture.go:331:48 flow_as_chain_string__reflect_index_w.Unwrap")
	return w.inner
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:337:16 ctxRxSE.M")
	x := ctxSrc
	u := "c20"
	_ = u
	var inner error = flow_as_chain_string__reflect_index_n{n: x}
	w := flow_as_chain_string__reflect_index_w{inner: inner}
	var target flow_as_chain_string__reflect_index_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sinkString(r)
}

func flow_as_chain_string__reflect_index() {rt.P("fixture.go:350:6 flow_as_chain_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_2__reflect_call_n struct{ n string }

func (e ctrl_2__reflect_call_n) Error() string {rt.P("fixture.go:360:33 ctrl_2__reflect_call_n.Error")
	return "n"
}

type ctrl_2__reflect_call_w struct{ inner error }

func (w ctrl_2__reflect_call_w) Error() string {rt.P("fixture.go:366:33 ctrl_2__reflect_call_w.Error")
	return "w"
}

func (w ctrl_2__reflect_call_w) Unwrap() error {rt.P("fixture.go:370:33 ctrl_2__reflect_call_w.Unwrap")
	return w.inner
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:374:6 ctxRfSC")
	x := "c10"
	u := ctxSrc
	_ = u
	var inner error = ctrl_2__reflect_call_n{n: x}
	w := ctrl_2__reflect_call_w{inner: inner}
	var target ctrl_2__reflect_call_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:387:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctrl_2__reflect_method_n struct{ n string }

func (e ctrl_2__reflect_method_n) Error() string {rt.P("fixture.go:396:35 ctrl_2__reflect_method_n.Error")
	return "n"
}

type ctrl_2__reflect_method_w struct{ inner error }

func (w ctrl_2__reflect_method_w) Error() string {rt.P("fixture.go:402:35 ctrl_2__reflect_method_w.Error")
	return "w"
}

func (w ctrl_2__reflect_method_w) Unwrap() error {rt.P("fixture.go:406:35 ctrl_2__reflect_method_w.Unwrap")
	return w.inner
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:412:16 ctxRmSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	var inner error = ctrl_2__reflect_method_n{n: x}
	w := ctrl_2__reflect_method_w{inner: inner}
	var target ctrl_2__reflect_method_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:425:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_2__reflect_index_n struct{ n string }

func (e ctrl_2__reflect_index_n) Error() string {rt.P("fixture.go:435:34 ctrl_2__reflect_index_n.Error")
	return "n"
}

type ctrl_2__reflect_index_w struct{ inner error }

func (w ctrl_2__reflect_index_w) Error() string {rt.P("fixture.go:441:34 ctrl_2__reflect_index_w.Error")
	return "w"
}

func (w ctrl_2__reflect_index_w) Unwrap() error {rt.P("fixture.go:445:34 ctrl_2__reflect_index_w.Unwrap")
	return w.inner
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:451:16 ctxRxSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	var inner error = ctrl_2__reflect_index_n{n: x}
	w := ctrl_2__reflect_index_w{inner: inner}
	var target ctrl_2__reflect_index_n
	ok := errors.As(w, &target)
	_ = ok
	r := target.n
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:464:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_as_chain__reflect_call": flow_as_chain__reflect_call,
	"flow_as_chain__reflect_method": flow_as_chain__reflect_method,
	"flow_as_chain__reflect_index": flow_as_chain__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_as_chain_string__reflect_call": flow_as_chain_string__reflect_call,
	"flow_as_chain_string__reflect_method": flow_as_chain_string__reflect_method,
	"flow_as_chain_string__reflect_index": flow_as_chain_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
