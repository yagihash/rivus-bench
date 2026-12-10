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

func ctxRfI(ctxSrc int) int {rt.P("fixture.go:31:6 ctxRfI")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__reflect_call_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:36:27 func-lit")
		return flow_indexfunc_predicate__reflect_call_neg(v)
	})
	return i
}

func flow_indexfunc_predicate__reflect_call() {rt.P("fixture.go:42:6 flow_indexfunc_predicate__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfI)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flow_indexfunc_predicate__reflect_method_neg(v int) bool {rt.P("fixture.go:51:6 flow_indexfunc_predicate__reflect_method_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__reflect_method_seven() int {rt.P("fixture.go:58:6 flow_indexfunc_predicate__reflect_method_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

type ctxRmI struct{}

func (ctxRmI) M(ctxSrc int) int {rt.P("fixture.go:68:15 ctxRmI.M")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__reflect_method_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:73:27 func-lit")
		return flow_indexfunc_predicate__reflect_method_neg(v)
	})
	return i
}

func flow_indexfunc_predicate__reflect_method() {rt.P("fixture.go:79:6 flow_indexfunc_predicate__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmI{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flow_indexfunc_predicate__reflect_index_neg(v int) bool {rt.P("fixture.go:89:6 flow_indexfunc_predicate__reflect_index_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func flow_indexfunc_predicate__reflect_index_seven() int {rt.P("fixture.go:96:6 flow_indexfunc_predicate__reflect_index_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

type ctxRxI struct{}

func (ctxRxI) M(ctxSrc int) int {rt.P("fixture.go:106:15 ctxRxI.M")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_indexfunc_predicate__reflect_index_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:111:27 func-lit")
		return flow_indexfunc_predicate__reflect_index_neg(v)
	})
	return i
}

func flow_indexfunc_predicate__reflect_index() {rt.P("fixture.go:117:6 flow_indexfunc_predicate__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxI{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctrl_1__reflect_call_neg(v int) bool {rt.P("fixture.go:127:6 ctrl_1__reflect_call_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__reflect_call_seven() int {rt.P("fixture.go:134:6 ctrl_1__reflect_call_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:142:6 ctxRfC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__reflect_call_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:147:27 func-lit")
		return ctrl_1__reflect_call_neg(v)
	})
	return i
}

func ctrl_1__reflect_call() {rt.P("fixture.go:153:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctrl_1__reflect_method_neg(v int) bool {rt.P("fixture.go:162:6 ctrl_1__reflect_method_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__reflect_method_seven() int {rt.P("fixture.go:169:6 ctrl_1__reflect_method_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:179:15 ctxRmC.M")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__reflect_method_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:184:27 func-lit")
		return ctrl_1__reflect_method_neg(v)
	})
	return i
}

func ctrl_1__reflect_method() {rt.P("fixture.go:190:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctrl_1__reflect_index_neg(v int) bool {rt.P("fixture.go:200:6 ctrl_1__reflect_index_neg")
	if s, ok := any(v).(string); ok {
		return len(s) > 3 && s[3] == '-'
	}
	return any(v).(int) < 0
}

func ctrl_1__reflect_index_seven() int {rt.P("fixture.go:207:6 ctrl_1__reflect_index_seven")
	var z int
	if _, ok := any(z).(string); ok {
		return any("c7").(int)
	}
	return any(7).(int)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:217:15 ctxRxC.M")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__reflect_index_seven(), x}
	i := slices.IndexFunc(s, func(v int) bool {rt.P("fixture.go:222:27 func-lit")
		return ctrl_1__reflect_index_neg(v)
	})
	return i
}

func ctrl_1__reflect_index() {rt.P("fixture.go:228:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_indexfunc_predicate__reflect_call": flow_indexfunc_predicate__reflect_call,
	"flow_indexfunc_predicate__reflect_method": flow_indexfunc_predicate__reflect_method,
	"flow_indexfunc_predicate__reflect_index": flow_indexfunc_predicate__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
