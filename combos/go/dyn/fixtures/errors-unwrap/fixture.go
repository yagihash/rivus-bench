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

type flow_unwrap_method__reflect_call_n struct{ n int }

func (e flow_unwrap_method__reflect_call_n) Error() string {rt.P("fixture.go:18:45 flow_unwrap_method__reflect_call_n.Error")
	return "n"
}

type flow_unwrap_method__reflect_call_w struct{ inner error }

func (w flow_unwrap_method__reflect_call_w) Error() string {rt.P("fixture.go:24:45 flow_unwrap_method__reflect_call_w.Error")
	return "w"
}

func (w flow_unwrap_method__reflect_call_w) Unwrap() error {rt.P("fixture.go:28:45 flow_unwrap_method__reflect_call_w.Unwrap")
	return w.inner
}

func ctxRfE(ctxSrc int) {rt.P("fixture.go:32:6 ctxRfE")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_unwrap_method__reflect_call_n{n: x}
	w := flow_unwrap_method__reflect_call_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method__reflect_call_n).n
	sink(r)
}

func flow_unwrap_method__reflect_call() {rt.P("fixture.go:43:6 flow_unwrap_method__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flow_unwrap_method__reflect_method_n struct{ n int }

func (e flow_unwrap_method__reflect_method_n) Error() string {rt.P("fixture.go:52:47 flow_unwrap_method__reflect_method_n.Error")
	return "n"
}

type flow_unwrap_method__reflect_method_w struct{ inner error }

func (w flow_unwrap_method__reflect_method_w) Error() string {rt.P("fixture.go:58:47 flow_unwrap_method__reflect_method_w.Error")
	return "w"
}

func (w flow_unwrap_method__reflect_method_w) Unwrap() error {rt.P("fixture.go:62:47 flow_unwrap_method__reflect_method_w.Unwrap")
	return w.inner
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:68:15 ctxRmE.M")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_unwrap_method__reflect_method_n{n: x}
	w := flow_unwrap_method__reflect_method_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method__reflect_method_n).n
	sink(r)
}

func flow_unwrap_method__reflect_method() {rt.P("fixture.go:79:6 flow_unwrap_method__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flow_unwrap_method__reflect_index_n struct{ n int }

func (e flow_unwrap_method__reflect_index_n) Error() string {rt.P("fixture.go:89:46 flow_unwrap_method__reflect_index_n.Error")
	return "n"
}

type flow_unwrap_method__reflect_index_w struct{ inner error }

func (w flow_unwrap_method__reflect_index_w) Error() string {rt.P("fixture.go:95:46 flow_unwrap_method__reflect_index_w.Error")
	return "w"
}

func (w flow_unwrap_method__reflect_index_w) Unwrap() error {rt.P("fixture.go:99:46 flow_unwrap_method__reflect_index_w.Unwrap")
	return w.inner
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:105:15 ctxRxE.M")
	x := ctxSrc
	u := 20
	_ = u
	var inner error = flow_unwrap_method__reflect_index_n{n: x}
	w := flow_unwrap_method__reflect_index_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method__reflect_index_n).n
	sink(r)
}

func flow_unwrap_method__reflect_index() {rt.P("fixture.go:116:6 flow_unwrap_method__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_1__reflect_call_n struct{ n int }

func (e ctrl_1__reflect_call_n) Error() string {rt.P("fixture.go:126:33 ctrl_1__reflect_call_n.Error")
	return "n"
}

type ctrl_1__reflect_call_w struct{ inner error }

func (w ctrl_1__reflect_call_w) Error() string {rt.P("fixture.go:132:33 ctrl_1__reflect_call_w.Error")
	return "w"
}

func (w ctrl_1__reflect_call_w) Unwrap() error {rt.P("fixture.go:136:33 ctrl_1__reflect_call_w.Unwrap")
	return w.inner
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:140:6 ctxRfC")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__reflect_call_n{n: x}
	w := ctrl_1__reflect_call_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_1__reflect_call_n).n
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:151:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctrl_1__reflect_method_n struct{ n int }

func (e ctrl_1__reflect_method_n) Error() string {rt.P("fixture.go:160:35 ctrl_1__reflect_method_n.Error")
	return "n"
}

type ctrl_1__reflect_method_w struct{ inner error }

func (w ctrl_1__reflect_method_w) Error() string {rt.P("fixture.go:166:35 ctrl_1__reflect_method_w.Error")
	return "w"
}

func (w ctrl_1__reflect_method_w) Unwrap() error {rt.P("fixture.go:170:35 ctrl_1__reflect_method_w.Unwrap")
	return w.inner
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:176:15 ctxRmC.M")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__reflect_method_n{n: x}
	w := ctrl_1__reflect_method_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_1__reflect_method_n).n
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:187:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_1__reflect_index_n struct{ n int }

func (e ctrl_1__reflect_index_n) Error() string {rt.P("fixture.go:197:34 ctrl_1__reflect_index_n.Error")
	return "n"
}

type ctrl_1__reflect_index_w struct{ inner error }

func (w ctrl_1__reflect_index_w) Error() string {rt.P("fixture.go:203:34 ctrl_1__reflect_index_w.Error")
	return "w"
}

func (w ctrl_1__reflect_index_w) Unwrap() error {rt.P("fixture.go:207:34 ctrl_1__reflect_index_w.Unwrap")
	return w.inner
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:213:15 ctxRxC.M")
	x := 10
	u := ctxSrc
	_ = u
	var inner error = ctrl_1__reflect_index_n{n: x}
	w := ctrl_1__reflect_index_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_1__reflect_index_n).n
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:224:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flow_unwrap_method_string__reflect_call_n struct{ n string }

func (e flow_unwrap_method_string__reflect_call_n) Error() string {rt.P("fixture.go:234:52 flow_unwrap_method_string__reflect_call_n.Error")
	return "n"
}

type flow_unwrap_method_string__reflect_call_w struct{ inner error }

func (w flow_unwrap_method_string__reflect_call_w) Error() string {rt.P("fixture.go:240:52 flow_unwrap_method_string__reflect_call_w.Error")
	return "w"
}

func (w flow_unwrap_method_string__reflect_call_w) Unwrap() error {rt.P("fixture.go:244:52 flow_unwrap_method_string__reflect_call_w.Unwrap")
	return w.inner
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:248:6 ctxRfSE")
	x := ctxSrc
	u := "c20"
	_ = u
	var inner error = flow_unwrap_method_string__reflect_call_n{n: x}
	w := flow_unwrap_method_string__reflect_call_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method_string__reflect_call_n).n
	sinkString(r)
}

func flow_unwrap_method_string__reflect_call() {rt.P("fixture.go:259:6 flow_unwrap_method_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flow_unwrap_method_string__reflect_method_n struct{ n string }

func (e flow_unwrap_method_string__reflect_method_n) Error() string {rt.P("fixture.go:268:54 flow_unwrap_method_string__reflect_method_n.Error")
	return "n"
}

type flow_unwrap_method_string__reflect_method_w struct{ inner error }

func (w flow_unwrap_method_string__reflect_method_w) Error() string {rt.P("fixture.go:274:54 flow_unwrap_method_string__reflect_method_w.Error")
	return "w"
}

func (w flow_unwrap_method_string__reflect_method_w) Unwrap() error {rt.P("fixture.go:278:54 flow_unwrap_method_string__reflect_method_w.Unwrap")
	return w.inner
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:284:16 ctxRmSE.M")
	x := ctxSrc
	u := "c20"
	_ = u
	var inner error = flow_unwrap_method_string__reflect_method_n{n: x}
	w := flow_unwrap_method_string__reflect_method_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method_string__reflect_method_n).n
	sinkString(r)
}

func flow_unwrap_method_string__reflect_method() {rt.P("fixture.go:295:6 flow_unwrap_method_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flow_unwrap_method_string__reflect_index_n struct{ n string }

func (e flow_unwrap_method_string__reflect_index_n) Error() string {rt.P("fixture.go:305:53 flow_unwrap_method_string__reflect_index_n.Error")
	return "n"
}

type flow_unwrap_method_string__reflect_index_w struct{ inner error }

func (w flow_unwrap_method_string__reflect_index_w) Error() string {rt.P("fixture.go:311:53 flow_unwrap_method_string__reflect_index_w.Error")
	return "w"
}

func (w flow_unwrap_method_string__reflect_index_w) Unwrap() error {rt.P("fixture.go:315:53 flow_unwrap_method_string__reflect_index_w.Unwrap")
	return w.inner
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:321:16 ctxRxSE.M")
	x := ctxSrc
	u := "c20"
	_ = u
	var inner error = flow_unwrap_method_string__reflect_index_n{n: x}
	w := flow_unwrap_method_string__reflect_index_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(flow_unwrap_method_string__reflect_index_n).n
	sinkString(r)
}

func flow_unwrap_method_string__reflect_index() {rt.P("fixture.go:332:6 flow_unwrap_method_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_2__reflect_call_n struct{ n string }

func (e ctrl_2__reflect_call_n) Error() string {rt.P("fixture.go:342:33 ctrl_2__reflect_call_n.Error")
	return "n"
}

type ctrl_2__reflect_call_w struct{ inner error }

func (w ctrl_2__reflect_call_w) Error() string {rt.P("fixture.go:348:33 ctrl_2__reflect_call_w.Error")
	return "w"
}

func (w ctrl_2__reflect_call_w) Unwrap() error {rt.P("fixture.go:352:33 ctrl_2__reflect_call_w.Unwrap")
	return w.inner
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:356:6 ctxRfSC")
	x := "c10"
	u := ctxSrc
	_ = u
	var inner error = ctrl_2__reflect_call_n{n: x}
	w := ctrl_2__reflect_call_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_2__reflect_call_n).n
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:367:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctrl_2__reflect_method_n struct{ n string }

func (e ctrl_2__reflect_method_n) Error() string {rt.P("fixture.go:376:35 ctrl_2__reflect_method_n.Error")
	return "n"
}

type ctrl_2__reflect_method_w struct{ inner error }

func (w ctrl_2__reflect_method_w) Error() string {rt.P("fixture.go:382:35 ctrl_2__reflect_method_w.Error")
	return "w"
}

func (w ctrl_2__reflect_method_w) Unwrap() error {rt.P("fixture.go:386:35 ctrl_2__reflect_method_w.Unwrap")
	return w.inner
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:392:16 ctxRmSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	var inner error = ctrl_2__reflect_method_n{n: x}
	w := ctrl_2__reflect_method_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_2__reflect_method_n).n
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:403:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_2__reflect_index_n struct{ n string }

func (e ctrl_2__reflect_index_n) Error() string {rt.P("fixture.go:413:34 ctrl_2__reflect_index_n.Error")
	return "n"
}

type ctrl_2__reflect_index_w struct{ inner error }

func (w ctrl_2__reflect_index_w) Error() string {rt.P("fixture.go:419:34 ctrl_2__reflect_index_w.Error")
	return "w"
}

func (w ctrl_2__reflect_index_w) Unwrap() error {rt.P("fixture.go:423:34 ctrl_2__reflect_index_w.Unwrap")
	return w.inner
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:429:16 ctxRxSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	var inner error = ctrl_2__reflect_index_n{n: x}
	w := ctrl_2__reflect_index_w{inner: inner}
	got := errors.Unwrap(w)
	r := got.(ctrl_2__reflect_index_n).n
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:440:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_unwrap_method__reflect_call": flow_unwrap_method__reflect_call,
	"flow_unwrap_method__reflect_method": flow_unwrap_method__reflect_method,
	"flow_unwrap_method__reflect_index": flow_unwrap_method__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_unwrap_method_string__reflect_call": flow_unwrap_method_string__reflect_call,
	"flow_unwrap_method_string__reflect_method": flow_unwrap_method_string__reflect_method,
	"flow_unwrap_method_string__reflect_index": flow_unwrap_method_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
