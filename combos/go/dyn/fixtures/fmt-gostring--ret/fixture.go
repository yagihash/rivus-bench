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

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:36:6 ctxRfE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_gostring_method__reflect_call_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method__reflect_call_view(s)
	return r
}

func flow_fmt_gostring_method__reflect_call() {rt.P("fixture.go:46:6 flow_fmt_gostring_method__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flow_fmt_gostring_method__reflect_method_gs struct{ n int }

func (t flow_fmt_gostring_method__reflect_method_gs) GoString() string {rt.P("fixture.go:57:54 flow_fmt_gostring_method__reflect_method_gs.GoString")
	txt := flow_fmt_gostring_method__reflect_method_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__reflect_method_text(v int) string {rt.P("fixture.go:62:6 flow_fmt_gostring_method__reflect_method_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__reflect_method_view(s string) int {rt.P("fixture.go:66:6 flow_fmt_gostring_method__reflect_method_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:77:15 ctxRmE.M")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_gostring_method__reflect_method_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method__reflect_method_view(s)
	return r
}

func flow_fmt_gostring_method__reflect_method() {rt.P("fixture.go:87:6 flow_fmt_gostring_method__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flow_fmt_gostring_method__reflect_index_gs struct{ n int }

func (t flow_fmt_gostring_method__reflect_index_gs) GoString() string {rt.P("fixture.go:99:53 flow_fmt_gostring_method__reflect_index_gs.GoString")
	txt := flow_fmt_gostring_method__reflect_index_text(t.n)
	return "g" + txt
}

func flow_fmt_gostring_method__reflect_index_text(v int) string {rt.P("fixture.go:104:6 flow_fmt_gostring_method__reflect_index_text")
	return fmt.Sprint(v)
}

func flow_fmt_gostring_method__reflect_index_view(s string) int {rt.P("fixture.go:108:6 flow_fmt_gostring_method__reflect_index_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:119:15 ctxRxE.M")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_gostring_method__reflect_index_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := flow_fmt_gostring_method__reflect_index_view(s)
	return r
}

func flow_fmt_gostring_method__reflect_index() {rt.P("fixture.go:129:6 flow_fmt_gostring_method__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctrl_1__reflect_call_gs struct{ n int }

func (t ctrl_1__reflect_call_gs) GoString() string {rt.P("fixture.go:141:34 ctrl_1__reflect_call_gs.GoString")
	txt := ctrl_1__reflect_call_text(t.n)
	return "g" + txt
}

func ctrl_1__reflect_call_text(v int) string {rt.P("fixture.go:146:6 ctrl_1__reflect_call_text")
	return fmt.Sprint(v)
}

func ctrl_1__reflect_call_view(s string) int {rt.P("fixture.go:150:6 ctrl_1__reflect_call_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:159:6 ctxRfC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__reflect_call_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1__reflect_call_view(s)
	return r
}

func ctrl_1__reflect_call() {rt.P("fixture.go:169:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctrl_1__reflect_method_gs struct{ n int }

func (t ctrl_1__reflect_method_gs) GoString() string {rt.P("fixture.go:180:36 ctrl_1__reflect_method_gs.GoString")
	txt := ctrl_1__reflect_method_text(t.n)
	return "g" + txt
}

func ctrl_1__reflect_method_text(v int) string {rt.P("fixture.go:185:6 ctrl_1__reflect_method_text")
	return fmt.Sprint(v)
}

func ctrl_1__reflect_method_view(s string) int {rt.P("fixture.go:189:6 ctrl_1__reflect_method_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:200:15 ctxRmC.M")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__reflect_method_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1__reflect_method_view(s)
	return r
}

func ctrl_1__reflect_method() {rt.P("fixture.go:210:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctrl_1__reflect_index_gs struct{ n int }

func (t ctrl_1__reflect_index_gs) GoString() string {rt.P("fixture.go:222:35 ctrl_1__reflect_index_gs.GoString")
	txt := ctrl_1__reflect_index_text(t.n)
	return "g" + txt
}

func ctrl_1__reflect_index_text(v int) string {rt.P("fixture.go:227:6 ctrl_1__reflect_index_text")
	return fmt.Sprint(v)
}

func ctrl_1__reflect_index_view(s string) int {rt.P("fixture.go:231:6 ctrl_1__reflect_index_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:242:15 ctxRxC.M")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__reflect_index_gs{n: x}
	s := fmt.Sprintf("%#v", t)
	r := ctrl_1__reflect_index_view(s)
	return r
}

func ctrl_1__reflect_index() {rt.P("fixture.go:252:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_fmt_gostring_method__reflect_call": flow_fmt_gostring_method__reflect_call,
	"flow_fmt_gostring_method__reflect_method": flow_fmt_gostring_method__reflect_method,
	"flow_fmt_gostring_method__reflect_index": flow_fmt_gostring_method__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
