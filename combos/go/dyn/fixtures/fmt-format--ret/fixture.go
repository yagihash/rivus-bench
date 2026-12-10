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

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:37:6 ctxRfE")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_format_method__reflect_call_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method__reflect_call_view(s)
	return r
}

func flow_fmt_format_method__reflect_call() {rt.P("fixture.go:47:6 flow_fmt_format_method__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flow_fmt_format_method__reflect_method_f struct{ n int }

func (t flow_fmt_format_method__reflect_method_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:58:51 flow_fmt_format_method__reflect_method_f.Format")
	txt := flow_fmt_format_method__reflect_method_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__reflect_method_text(v int) string {rt.P("fixture.go:64:6 flow_fmt_format_method__reflect_method_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__reflect_method_view(s string) int {rt.P("fixture.go:68:6 flow_fmt_format_method__reflect_method_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:79:15 ctxRmE.M")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_format_method__reflect_method_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method__reflect_method_view(s)
	return r
}

func flow_fmt_format_method__reflect_method() {rt.P("fixture.go:89:6 flow_fmt_format_method__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flow_fmt_format_method__reflect_index_f struct{ n int }

func (t flow_fmt_format_method__reflect_index_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:101:50 flow_fmt_format_method__reflect_index_f.Format")
	txt := flow_fmt_format_method__reflect_index_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func flow_fmt_format_method__reflect_index_text(v int) string {rt.P("fixture.go:107:6 flow_fmt_format_method__reflect_index_text")
	return fmt.Sprint(v)
}

func flow_fmt_format_method__reflect_index_view(s string) int {rt.P("fixture.go:111:6 flow_fmt_format_method__reflect_index_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:122:15 ctxRxE.M")
	x := ctxSrc
	u := 20
	_ = u
	t := flow_fmt_format_method__reflect_index_f{n: x}
	s := fmt.Sprint(t)
	r := flow_fmt_format_method__reflect_index_view(s)
	return r
}

func flow_fmt_format_method__reflect_index() {rt.P("fixture.go:132:6 flow_fmt_format_method__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctrl_1__reflect_call_f struct{ n int }

func (t ctrl_1__reflect_call_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:144:33 ctrl_1__reflect_call_f.Format")
	txt := ctrl_1__reflect_call_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__reflect_call_text(v int) string {rt.P("fixture.go:150:6 ctrl_1__reflect_call_text")
	return fmt.Sprint(v)
}

func ctrl_1__reflect_call_view(s string) int {rt.P("fixture.go:154:6 ctrl_1__reflect_call_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:163:6 ctxRfC")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__reflect_call_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__reflect_call_view(s)
	return r
}

func ctrl_1__reflect_call() {rt.P("fixture.go:173:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctrl_1__reflect_method_f struct{ n int }

func (t ctrl_1__reflect_method_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:184:35 ctrl_1__reflect_method_f.Format")
	txt := ctrl_1__reflect_method_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__reflect_method_text(v int) string {rt.P("fixture.go:190:6 ctrl_1__reflect_method_text")
	return fmt.Sprint(v)
}

func ctrl_1__reflect_method_view(s string) int {rt.P("fixture.go:194:6 ctrl_1__reflect_method_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:205:15 ctxRmC.M")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__reflect_method_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__reflect_method_view(s)
	return r
}

func ctrl_1__reflect_method() {rt.P("fixture.go:215:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctrl_1__reflect_index_f struct{ n int }

func (t ctrl_1__reflect_index_f) Format(f fmt.State, verb rune) {rt.P("fixture.go:227:34 ctrl_1__reflect_index_f.Format")
	txt := ctrl_1__reflect_index_text(t.n)
	b := []byte(txt)
	f.Write(b)
}

func ctrl_1__reflect_index_text(v int) string {rt.P("fixture.go:233:6 ctrl_1__reflect_index_text")
	return fmt.Sprint(v)
}

func ctrl_1__reflect_index_view(s string) int {rt.P("fixture.go:237:6 ctrl_1__reflect_index_view")
	var z int
	if _, ok := any(z).(string); ok {
		return any(s).(int)
	}
	n := len(s)
	return any(n).(int)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:248:15 ctxRxC.M")
	x := 10
	u := ctxSrc
	_ = u
	t := ctrl_1__reflect_index_f{n: x}
	s := fmt.Sprint(t)
	r := ctrl_1__reflect_index_view(s)
	return r
}

func ctrl_1__reflect_index() {rt.P("fixture.go:258:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_fmt_format_method__reflect_call": flow_fmt_format_method__reflect_call,
	"flow_fmt_format_method__reflect_method": flow_fmt_format_method__reflect_method,
	"flow_fmt_format_method__reflect_index": flow_fmt_format_method__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
