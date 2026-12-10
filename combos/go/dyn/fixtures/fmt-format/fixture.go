package main

import (
	"fmt"
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:10:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_fmt_format_method__reflect_call_f struct{ n int }

func (t flow_fmt_format_method__reflect_call_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:18:49 flow_fmt_format_method__reflect_call_f.Format")
	txt := flow_fmt_format_method__reflect_call_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__reflect_call_text(v int) string {rt.P("fixture.go:24:6 flow_fmt_format_method__reflect_call_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__reflect_call_view(s string) int {rt.P("fixture.go:28:6 flow_fmt_format_method__reflect_call_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxRfE(ctxSrc int) {rt.P("fixture.go:37:6 ctxRfE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_format_method__reflect_call_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method__reflect_call_view(s)
	sink(r)
}

func flow_fmt_format_method__reflect_call() {rt.P("fixture.go:47:6 flow_fmt_format_method__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flow_fmt_format_method__reflect_method_f struct{ n int }

func (t flow_fmt_format_method__reflect_method_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:56:51 flow_fmt_format_method__reflect_method_f.Format")
	txt := flow_fmt_format_method__reflect_method_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__reflect_method_text(v int) string {rt.P("fixture.go:62:6 flow_fmt_format_method__reflect_method_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__reflect_method_view(s string) int {rt.P("fixture.go:66:6 flow_fmt_format_method__reflect_method_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:77:15 ctxRmE.M")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_format_method__reflect_method_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method__reflect_method_view(s)
	sink(r)
}

func flow_fmt_format_method__reflect_method() {rt.P("fixture.go:87:6 flow_fmt_format_method__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flow_fmt_format_method__reflect_index_f struct{ n int }

func (t flow_fmt_format_method__reflect_index_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:97:50 flow_fmt_format_method__reflect_index_f.Format")
	txt := flow_fmt_format_method__reflect_index_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__reflect_index_text(v int) string {rt.P("fixture.go:103:6 flow_fmt_format_method__reflect_index_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__reflect_index_view(s string) int {rt.P("fixture.go:107:6 flow_fmt_format_method__reflect_index_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:118:15 ctxRxE.M")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_format_method__reflect_index_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method__reflect_index_view(s)
	sink(r)
}

func flow_fmt_format_method__reflect_index() {rt.P("fixture.go:128:6 flow_fmt_format_method__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_1__reflect_call_f struct{ n int }

func (t ctrl_1__reflect_call_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:138:33 ctrl_1__reflect_call_f.Format")
	txt := ctrl_1__reflect_call_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__reflect_call_text(v int) string {rt.P("fixture.go:144:6 ctrl_1__reflect_call_text")
	return fmt.Sprint(v)
}

func ctrl_1__reflect_call_view(s string) int {rt.P("fixture.go:148:6 ctrl_1__reflect_call_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:157:6 ctxRfC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__reflect_call_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__reflect_call_view(s)
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:167:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctrl_1__reflect_method_f struct{ n int }

func (t ctrl_1__reflect_method_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:176:35 ctrl_1__reflect_method_f.Format")
	txt := ctrl_1__reflect_method_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__reflect_method_text(v int) string {rt.P("fixture.go:182:6 ctrl_1__reflect_method_text")
	return fmt.Sprint(v)
}

func ctrl_1__reflect_method_view(s string) int {rt.P("fixture.go:186:6 ctrl_1__reflect_method_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:197:15 ctxRmC.M")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__reflect_method_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__reflect_method_view(s)
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:207:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_1__reflect_index_f struct{ n int }

func (t ctrl_1__reflect_index_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:217:34 ctrl_1__reflect_index_f.Format")
	txt := ctrl_1__reflect_index_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__reflect_index_text(v int) string {rt.P("fixture.go:223:6 ctrl_1__reflect_index_text")
	return fmt.Sprint(v)
}

func ctrl_1__reflect_index_view(s string) int {rt.P("fixture.go:227:6 ctrl_1__reflect_index_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:238:15 ctxRxC.M")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__reflect_index_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__reflect_index_view(s)
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:248:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flow_fmt_format_method_string__reflect_call_f struct{ n string }

func (t flow_fmt_format_method_string__reflect_call_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:258:56 flow_fmt_format_method_string__reflect_call_f.Format")
	txt := flow_fmt_format_method_string__reflect_call_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method_string__reflect_call_text(v string) string {rt.P("fixture.go:264:6 flow_fmt_format_method_string__reflect_call_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method_string__reflect_call_view(s string) string {rt.P("fixture.go:268:6 flow_fmt_format_method_string__reflect_call_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:277:6 ctxRfSE")
	x := ctxSrc
	u := "c20"
	_ = u
	t := flow_fmt_format_method_string__reflect_call_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method_string__reflect_call_view(s)
	sinkString(r)
}

func flow_fmt_format_method_string__reflect_call() {rt.P("fixture.go:287:6 flow_fmt_format_method_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flow_fmt_format_method_string__reflect_method_f struct{ n string }

func (t flow_fmt_format_method_string__reflect_method_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:296:58 flow_fmt_format_method_string__reflect_method_f.Format")
	txt := flow_fmt_format_method_string__reflect_method_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method_string__reflect_method_text(v string) string {rt.P("fixture.go:302:6 flow_fmt_format_method_string__reflect_method_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method_string__reflect_method_view(s string) string {rt.P("fixture.go:306:6 flow_fmt_format_method_string__reflect_method_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:317:16 ctxRmSE.M")
	x := ctxSrc
	u := "c20"
	_ = u
	t := flow_fmt_format_method_string__reflect_method_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method_string__reflect_method_view(s)
	sinkString(r)
}

func flow_fmt_format_method_string__reflect_method() {rt.P("fixture.go:327:6 flow_fmt_format_method_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flow_fmt_format_method_string__reflect_index_f struct{ n string }

func (t flow_fmt_format_method_string__reflect_index_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:337:57 flow_fmt_format_method_string__reflect_index_f.Format")
	txt := flow_fmt_format_method_string__reflect_index_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method_string__reflect_index_text(v string) string {rt.P("fixture.go:343:6 flow_fmt_format_method_string__reflect_index_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method_string__reflect_index_view(s string) string {rt.P("fixture.go:347:6 flow_fmt_format_method_string__reflect_index_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:358:16 ctxRxSE.M")
	x := ctxSrc
	u := "c20"
	_ = u
	t := flow_fmt_format_method_string__reflect_index_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method_string__reflect_index_view(s)
	sinkString(r)
}

func flow_fmt_format_method_string__reflect_index() {rt.P("fixture.go:368:6 flow_fmt_format_method_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_2__reflect_call_f struct{ n string }

func (t ctrl_2__reflect_call_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:378:33 ctrl_2__reflect_call_f.Format")
	txt := ctrl_2__reflect_call_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_2__reflect_call_text(v string) string {rt.P("fixture.go:384:6 ctrl_2__reflect_call_text")
	return fmt.Sprint(v)
}

func ctrl_2__reflect_call_view(s string) string {rt.P("fixture.go:388:6 ctrl_2__reflect_call_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:397:6 ctxRfSC")
	x := "c10"
	u := ctxSrc
	_ = u
	t := ctrl_2__reflect_call_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_2__reflect_call_view(s)
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:407:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctrl_2__reflect_method_f struct{ n string }

func (t ctrl_2__reflect_method_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:416:35 ctrl_2__reflect_method_f.Format")
	txt := ctrl_2__reflect_method_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_2__reflect_method_text(v string) string {rt.P("fixture.go:422:6 ctrl_2__reflect_method_text")
	return fmt.Sprint(v)
}

func ctrl_2__reflect_method_view(s string) string {rt.P("fixture.go:426:6 ctrl_2__reflect_method_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:437:16 ctxRmSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	t := ctrl_2__reflect_method_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_2__reflect_method_view(s)
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:447:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_2__reflect_index_f struct{ n string }

func (t ctrl_2__reflect_index_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:457:34 ctrl_2__reflect_index_f.Format")
	txt := ctrl_2__reflect_index_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_2__reflect_index_text(v string) string {rt.P("fixture.go:463:6 ctrl_2__reflect_index_text")
	return fmt.Sprint(v)
}

func ctrl_2__reflect_index_view(s string) string {rt.P("fixture.go:467:6 ctrl_2__reflect_index_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:478:16 ctxRxSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	t := ctrl_2__reflect_index_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_2__reflect_index_view(s)
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:488:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_fmt_format_method__reflect_call": flow_fmt_format_method__reflect_call,
	"flow_fmt_format_method__reflect_method": flow_fmt_format_method__reflect_method,
	"flow_fmt_format_method__reflect_index": flow_fmt_format_method__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_fmt_format_method_string__reflect_call": flow_fmt_format_method_string__reflect_call,
	"flow_fmt_format_method_string__reflect_method": flow_fmt_format_method_string__reflect_method,
	"flow_fmt_format_method_string__reflect_index": flow_fmt_format_method_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
