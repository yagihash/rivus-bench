package main

import (
	"reflect"
	"slices"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:10:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_indexfunc_predicate__reflect_call_neg(v int) bool {rt.P("fixture.go:16:6 flow_indexfunc_predicate__reflect_call_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__reflect_call_seven() int {rt.P("fixture.go:23:6 flow_indexfunc_predicate__reflect_call_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctxRfI(ctxSrc int) {rt.P("fixture.go:31:6 ctxRfI")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__reflect_call_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:36:27 func-lit")
		return flow_indexfunc_predicate__reflect_call_neg(v)
	})
	sink(i)
}

func flow_indexfunc_predicate__reflect_call() {rt.P("fixture.go:42:6 flow_indexfunc_predicate__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfI)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flow_indexfunc_predicate__reflect_method_neg(v int) bool {rt.P("fixture.go:49:6 flow_indexfunc_predicate__reflect_method_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__reflect_method_seven() int {rt.P("fixture.go:56:6 flow_indexfunc_predicate__reflect_method_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

type ctxRmI struct{}

func (ctxRmI) M(ctxSrc int) {rt.P("fixture.go:66:15 ctxRmI.M")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__reflect_method_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:71:27 func-lit")
		return flow_indexfunc_predicate__reflect_method_neg(v)
	})
	sink(i)
}

func flow_indexfunc_predicate__reflect_method() {rt.P("fixture.go:77:6 flow_indexfunc_predicate__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmI{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_indexfunc_predicate__reflect_index_neg(v int) bool {rt.P("fixture.go:85:6 flow_indexfunc_predicate__reflect_index_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__reflect_index_seven() int {rt.P("fixture.go:92:6 flow_indexfunc_predicate__reflect_index_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

type ctxRxI struct{}

func (ctxRxI) M(ctxSrc int) {rt.P("fixture.go:102:15 ctxRxI.M")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__reflect_index_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:107:27 func-lit")
		return flow_indexfunc_predicate__reflect_index_neg(v)
	})
	sink(i)
}

func flow_indexfunc_predicate__reflect_index() {rt.P("fixture.go:113:6 flow_indexfunc_predicate__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxI{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_1__reflect_call_neg(v int) bool {rt.P("fixture.go:121:6 ctrl_1__reflect_call_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__reflect_call_seven() int {rt.P("fixture.go:128:6 ctrl_1__reflect_call_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:136:6 ctxRfC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__reflect_call_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:141:27 func-lit")
		return ctrl_1__reflect_call_neg(v)
	})
	sink(i)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:147:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func ctrl_1__reflect_method_neg(v int) bool {rt.P("fixture.go:154:6 ctrl_1__reflect_method_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__reflect_method_seven() int {rt.P("fixture.go:161:6 ctrl_1__reflect_method_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:171:15 ctxRmC.M")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__reflect_method_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:176:27 func-lit")
		return ctrl_1__reflect_method_neg(v)
	})
	sink(i)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:182:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_1__reflect_index_neg(v int) bool {rt.P("fixture.go:190:6 ctrl_1__reflect_index_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__reflect_index_seven() int {rt.P("fixture.go:197:6 ctrl_1__reflect_index_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:207:15 ctxRxC.M")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__reflect_index_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:212:27 func-lit")
		return ctrl_1__reflect_index_neg(v)
	})
	sink(i)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:218:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_indexfunc_predicate_string__reflect_call_neg(v string) bool {rt.P("fixture.go:226:6 flow_indexfunc_predicate_string__reflect_call_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate_string__reflect_call_seven() string {rt.P("fixture.go:233:6 flow_indexfunc_predicate_string__reflect_call_seven")
	var z string
	if _, ok := any(z).(string); ok {
		return any("c7").(string)
	}
	return any(7).(string)
}

func ctxRfSI(ctxSrc string) {rt.P("fixture.go:241:6 ctxRfSI")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_indexfunc_predicate_string__reflect_call_seven(), x}
	i := slices.IndexFunc(s, func(v string) bool {rt.P("fixture.go:246:27 func-lit")
		return flow_indexfunc_predicate_string__reflect_call_neg(v)
	})
	sink(i)
}

func flow_indexfunc_predicate_string__reflect_call() {rt.P("fixture.go:252:6 flow_indexfunc_predicate_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSI)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flow_indexfunc_predicate_string__reflect_method_neg(v string) bool {rt.P("fixture.go:259:6 flow_indexfunc_predicate_string__reflect_method_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate_string__reflect_method_seven() string {rt.P("fixture.go:266:6 flow_indexfunc_predicate_string__reflect_method_seven")
	var z string
	if _, ok := any(z).(string); ok {
		return any("c7").(string)
	}
	return any(7).(string)
}

type ctxRmSI struct{}

func (ctxRmSI) M(ctxSrc string) {rt.P("fixture.go:276:16 ctxRmSI.M")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_indexfunc_predicate_string__reflect_method_seven(), x}
	i := slices.IndexFunc(s, func(v string) bool {rt.P("fixture.go:281:27 func-lit")
		return flow_indexfunc_predicate_string__reflect_method_neg(v)
	})
	sink(i)
}

func flow_indexfunc_predicate_string__reflect_method() {rt.P("fixture.go:287:6 flow_indexfunc_predicate_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSI{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_indexfunc_predicate_string__reflect_index_neg(v string) bool {rt.P("fixture.go:295:6 flow_indexfunc_predicate_string__reflect_index_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate_string__reflect_index_seven() string {rt.P("fixture.go:302:6 flow_indexfunc_predicate_string__reflect_index_seven")
	var z string
	if _, ok := any(z).(string); ok {
		return any("c7").(string)
	}
	return any(7).(string)
}

type ctxRxSI struct{}

func (ctxRxSI) M(ctxSrc string) {rt.P("fixture.go:312:16 ctxRxSI.M")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_indexfunc_predicate_string__reflect_index_seven(), x}
	i := slices.IndexFunc(s, func(v string) bool {rt.P("fixture.go:317:27 func-lit")
		return flow_indexfunc_predicate_string__reflect_index_neg(v)
	})
	sink(i)
}

func flow_indexfunc_predicate_string__reflect_index() {rt.P("fixture.go:323:6 flow_indexfunc_predicate_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSI{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_2__reflect_call_neg(v string) bool {rt.P("fixture.go:331:6 ctrl_2__reflect_call_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_2__reflect_call_seven() string {rt.P("fixture.go:338:6 ctrl_2__reflect_call_seven")
	var z string
	if _, ok := any(z).(string); ok {
		return any("c7").(string)
	}
	return any(7).(string)
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:346:6 ctxRfSC")
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__reflect_call_seven(), x}
	i := slices.IndexFunc(s, func(v string) bool {rt.P("fixture.go:351:27 func-lit")
		return ctrl_2__reflect_call_neg(v)
	})
	sink(i)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:357:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func ctrl_2__reflect_method_neg(v string) bool {rt.P("fixture.go:364:6 ctrl_2__reflect_method_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_2__reflect_method_seven() string {rt.P("fixture.go:371:6 ctrl_2__reflect_method_seven")
	var z string
	if _, ok := any(z).(string); ok {
		return any("c7").(string)
	}
	return any(7).(string)
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:381:16 ctxRmSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__reflect_method_seven(), x}
	i := slices.IndexFunc(s, func(v string) bool {rt.P("fixture.go:386:27 func-lit")
		return ctrl_2__reflect_method_neg(v)
	})
	sink(i)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:392:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_2__reflect_index_neg(v string) bool {rt.P("fixture.go:400:6 ctrl_2__reflect_index_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_2__reflect_index_seven() string {rt.P("fixture.go:407:6 ctrl_2__reflect_index_seven")
	var z string
	if _, ok := any(z).(string); ok {
		return any("c7").(string)
	}
	return any(7).(string)
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:417:16 ctxRxSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__reflect_index_seven(), x}
	i := slices.IndexFunc(s, func(v string) bool {rt.P("fixture.go:422:27 func-lit")
		return ctrl_2__reflect_index_neg(v)
	})
	sink(i)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:428:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_indexfunc_predicate__reflect_call": flow_indexfunc_predicate__reflect_call,
	"flow_indexfunc_predicate__reflect_method": flow_indexfunc_predicate__reflect_method,
	"flow_indexfunc_predicate__reflect_index": flow_indexfunc_predicate__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_indexfunc_predicate_string__reflect_call": flow_indexfunc_predicate_string__reflect_call,
	"flow_indexfunc_predicate_string__reflect_method": flow_indexfunc_predicate_string__reflect_method,
	"flow_indexfunc_predicate_string__reflect_index": flow_indexfunc_predicate_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
