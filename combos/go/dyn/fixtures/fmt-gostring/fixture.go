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

type flow_fmt_gostring_method__reflect_call_gs struct{ n int }

func (t flow_fmt_gostring_method__reflect_call_gs) GoString() string {rt.P("fixture.go:18:52 flow_fmt_gostring_method__reflect_call_gs.GoString")
	txt := flow_fmt_gostring_method__reflect_call_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__reflect_call_text(v int) string {rt.P("fixture.go:23:6 flow_fmt_gostring_method__reflect_call_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__reflect_call_view(s string) int {rt.P("fixture.go:27:6 flow_fmt_gostring_method__reflect_call_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxRfE(ctxSrc int) {rt.P("fixture.go:36:6 ctxRfE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_gostring_method__reflect_call_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method__reflect_call_view(s)
	sink(r)
}

func flow_fmt_gostring_method__reflect_call() {rt.P("fixture.go:46:6 flow_fmt_gostring_method__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flow_fmt_gostring_method__reflect_method_gs struct{ n int }

func (t flow_fmt_gostring_method__reflect_method_gs) GoString() string {rt.P("fixture.go:55:54 flow_fmt_gostring_method__reflect_method_gs.GoString")
	txt := flow_fmt_gostring_method__reflect_method_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__reflect_method_text(v int) string {rt.P("fixture.go:60:6 flow_fmt_gostring_method__reflect_method_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__reflect_method_view(s string) int {rt.P("fixture.go:64:6 flow_fmt_gostring_method__reflect_method_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:75:15 ctxRmE.M")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_gostring_method__reflect_method_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method__reflect_method_view(s)
	sink(r)
}

func flow_fmt_gostring_method__reflect_method() {rt.P("fixture.go:85:6 flow_fmt_gostring_method__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flow_fmt_gostring_method__reflect_index_gs struct{ n int }

func (t flow_fmt_gostring_method__reflect_index_gs) GoString() string {rt.P("fixture.go:95:53 flow_fmt_gostring_method__reflect_index_gs.GoString")
	txt := flow_fmt_gostring_method__reflect_index_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__reflect_index_text(v int) string {rt.P("fixture.go:100:6 flow_fmt_gostring_method__reflect_index_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__reflect_index_view(s string) int {rt.P("fixture.go:104:6 flow_fmt_gostring_method__reflect_index_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:115:15 ctxRxE.M")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_gostring_method__reflect_index_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method__reflect_index_view(s)
	sink(r)
}

func flow_fmt_gostring_method__reflect_index() {rt.P("fixture.go:125:6 flow_fmt_gostring_method__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_1__reflect_call_gs struct{ n int }

func (t ctrl_1__reflect_call_gs) GoString() string {rt.P("fixture.go:135:34 ctrl_1__reflect_call_gs.GoString")
	txt := ctrl_1__reflect_call_text(t.n)
	return "g" + txt
}

func ctrl_1__reflect_call_text(v int) string {rt.P("fixture.go:140:6 ctrl_1__reflect_call_text")
	return fmt.Sprint(v)
}

func ctrl_1__reflect_call_view(s string) int {rt.P("fixture.go:144:6 ctrl_1__reflect_call_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:153:6 ctxRfC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__reflect_call_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1__reflect_call_view(s)
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:163:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctrl_1__reflect_method_gs struct{ n int }

func (t ctrl_1__reflect_method_gs) GoString() string {rt.P("fixture.go:172:36 ctrl_1__reflect_method_gs.GoString")
	txt := ctrl_1__reflect_method_text(t.n)
	return "g" + txt
}

func ctrl_1__reflect_method_text(v int) string {rt.P("fixture.go:177:6 ctrl_1__reflect_method_text")
	return fmt.Sprint(v)
}

func ctrl_1__reflect_method_view(s string) int {rt.P("fixture.go:181:6 ctrl_1__reflect_method_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:192:15 ctxRmC.M")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__reflect_method_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1__reflect_method_view(s)
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:202:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_1__reflect_index_gs struct{ n int }

func (t ctrl_1__reflect_index_gs) GoString() string {rt.P("fixture.go:212:35 ctrl_1__reflect_index_gs.GoString")
	txt := ctrl_1__reflect_index_text(t.n)
	return "g" + txt
}

func ctrl_1__reflect_index_text(v int) string {rt.P("fixture.go:217:6 ctrl_1__reflect_index_text")
	return fmt.Sprint(v)
}

func ctrl_1__reflect_index_view(s string) int {rt.P("fixture.go:221:6 ctrl_1__reflect_index_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:232:15 ctxRxC.M")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__reflect_index_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1__reflect_index_view(s)
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:242:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flow_fmt_gostring_method_string__reflect_call_gs struct{ n string }

func (t flow_fmt_gostring_method_string__reflect_call_gs) GoString() string {rt.P("fixture.go:252:59 flow_fmt_gostring_method_string__reflect_call_gs.GoString")
	txt := flow_fmt_gostring_method_string__reflect_call_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method_string__reflect_call_text(v string) string {rt.P("fixture.go:257:6 flow_fmt_gostring_method_string__reflect_call_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method_string__reflect_call_view(s string) string {rt.P("fixture.go:261:6 flow_fmt_gostring_method_string__reflect_call_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:270:6 ctxRfSE")
	x := ctxSrc
	u := "c20"
	_ = u
	t := flow_fmt_gostring_method_string__reflect_call_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method_string__reflect_call_view(s)
	sinkString(r)
}

func flow_fmt_gostring_method_string__reflect_call() {rt.P("fixture.go:280:6 flow_fmt_gostring_method_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flow_fmt_gostring_method_string__reflect_method_gs struct{ n string }

func (t flow_fmt_gostring_method_string__reflect_method_gs) GoString() string {rt.P("fixture.go:289:61 flow_fmt_gostring_method_string__reflect_method_gs.GoString")
	txt := flow_fmt_gostring_method_string__reflect_method_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method_string__reflect_method_text(v string) string {rt.P("fixture.go:294:6 flow_fmt_gostring_method_string__reflect_method_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method_string__reflect_method_view(s string) string {rt.P("fixture.go:298:6 flow_fmt_gostring_method_string__reflect_method_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:309:16 ctxRmSE.M")
	x := ctxSrc
	u := "c20"
	_ = u
	t := flow_fmt_gostring_method_string__reflect_method_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method_string__reflect_method_view(s)
	sinkString(r)
}

func flow_fmt_gostring_method_string__reflect_method() {rt.P("fixture.go:319:6 flow_fmt_gostring_method_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flow_fmt_gostring_method_string__reflect_index_gs struct{ n string }

func (t flow_fmt_gostring_method_string__reflect_index_gs) GoString() string {rt.P("fixture.go:329:60 flow_fmt_gostring_method_string__reflect_index_gs.GoString")
	txt := flow_fmt_gostring_method_string__reflect_index_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method_string__reflect_index_text(v string) string {rt.P("fixture.go:334:6 flow_fmt_gostring_method_string__reflect_index_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method_string__reflect_index_view(s string) string {rt.P("fixture.go:338:6 flow_fmt_gostring_method_string__reflect_index_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:349:16 ctxRxSE.M")
	x := ctxSrc
	u := "c20"
	_ = u
	t := flow_fmt_gostring_method_string__reflect_index_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method_string__reflect_index_view(s)
	sinkString(r)
}

func flow_fmt_gostring_method_string__reflect_index() {rt.P("fixture.go:359:6 flow_fmt_gostring_method_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_2__reflect_call_gs struct{ n string }

func (t ctrl_2__reflect_call_gs) GoString() string {rt.P("fixture.go:369:34 ctrl_2__reflect_call_gs.GoString")
	txt := ctrl_2__reflect_call_text(t.n)
	return "g" + txt
}

func ctrl_2__reflect_call_text(v string) string {rt.P("fixture.go:374:6 ctrl_2__reflect_call_text")
	return fmt.Sprint(v)
}

func ctrl_2__reflect_call_view(s string) string {rt.P("fixture.go:378:6 ctrl_2__reflect_call_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:387:6 ctxRfSC")
	x := "c10"
	u := ctxSrc
	_ = u
	t := ctrl_2__reflect_call_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_2__reflect_call_view(s)
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:397:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctrl_2__reflect_method_gs struct{ n string }

func (t ctrl_2__reflect_method_gs) GoString() string {rt.P("fixture.go:406:36 ctrl_2__reflect_method_gs.GoString")
	txt := ctrl_2__reflect_method_text(t.n)
	return "g" + txt
}

func ctrl_2__reflect_method_text(v string) string {rt.P("fixture.go:411:6 ctrl_2__reflect_method_text")
	return fmt.Sprint(v)
}

func ctrl_2__reflect_method_view(s string) string {rt.P("fixture.go:415:6 ctrl_2__reflect_method_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:426:16 ctxRmSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	t := ctrl_2__reflect_method_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_2__reflect_method_view(s)
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:436:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_2__reflect_index_gs struct{ n string }

func (t ctrl_2__reflect_index_gs) GoString() string {rt.P("fixture.go:446:35 ctrl_2__reflect_index_gs.GoString")
	txt := ctrl_2__reflect_index_text(t.n)
	return "g" + txt
}

func ctrl_2__reflect_index_text(v string) string {rt.P("fixture.go:451:6 ctrl_2__reflect_index_text")
	return fmt.Sprint(v)
}

func ctrl_2__reflect_index_view(s string) string {rt.P("fixture.go:455:6 ctrl_2__reflect_index_view")
	var z string
	if _, ok := any(z).(string); ok {
		return any(s).(string)
	}
	n := len(s)
	return any(n).(string)
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:466:16 ctxRxSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	t := ctrl_2__reflect_index_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_2__reflect_index_view(s)
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:476:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_fmt_gostring_method__reflect_call": flow_fmt_gostring_method__reflect_call,
	"flow_fmt_gostring_method__reflect_method": flow_fmt_gostring_method__reflect_method,
	"flow_fmt_gostring_method__reflect_index": flow_fmt_gostring_method__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_fmt_gostring_method_string__reflect_call": flow_fmt_gostring_method_string__reflect_call,
	"flow_fmt_gostring_method_string__reflect_method": flow_fmt_gostring_method_string__reflect_method,
	"flow_fmt_gostring_method_string__reflect_index": flow_fmt_gostring_method_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
