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

func flow_sortfunc_moved__reflect_call_big() int {rt.P("fixture.go:16:6 flow_sortfunc_moved__reflect_call_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxRfE(ctxSrc int) {rt.P("fixture.go:24:6 ctxRfE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sortfunc_moved__reflect_call_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:29:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sink(r)
}

func flow_sortfunc_moved__reflect_call() {rt.P("fixture.go:42:6 flow_sortfunc_moved__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flow_sortfunc_moved__reflect_method_big() int {rt.P("fixture.go:49:6 flow_sortfunc_moved__reflect_method_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:59:15 ctxRmE.M")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sortfunc_moved__reflect_method_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:64:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sink(r)
}

func flow_sortfunc_moved__reflect_method() {rt.P("fixture.go:77:6 flow_sortfunc_moved__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_sortfunc_moved__reflect_index_big() int {rt.P("fixture.go:85:6 flow_sortfunc_moved__reflect_index_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:95:15 ctxRxE.M")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sortfunc_moved__reflect_index_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:100:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sink(r)
}

func flow_sortfunc_moved__reflect_index() {rt.P("fixture.go:113:6 flow_sortfunc_moved__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_1__reflect_call_big() int {rt.P("fixture.go:121:6 ctrl_1__reflect_call_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:129:6 ctxRfC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__reflect_call_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:134:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:147:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func ctrl_1__reflect_method_big() int {rt.P("fixture.go:154:6 ctrl_1__reflect_method_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:164:15 ctxRmC.M")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__reflect_method_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:169:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:182:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_1__reflect_index_big() int {rt.P("fixture.go:190:6 ctrl_1__reflect_index_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:200:15 ctxRxC.M")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__reflect_index_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:205:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:218:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_sortfunc_moved_string__reflect_call_big() string {rt.P("fixture.go:226:6 flow_sortfunc_moved_string__reflect_call_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:234:6 ctxRfSE")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_sortfunc_moved_string__reflect_call_big(), x}
	slices.SortFunc(s, func(a, b string) int {rt.P("fixture.go:239:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sinkString(r)
}

func flow_sortfunc_moved_string__reflect_call() {rt.P("fixture.go:252:6 flow_sortfunc_moved_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flow_sortfunc_moved_string__reflect_method_big() string {rt.P("fixture.go:259:6 flow_sortfunc_moved_string__reflect_method_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:269:16 ctxRmSE.M")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_sortfunc_moved_string__reflect_method_big(), x}
	slices.SortFunc(s, func(a, b string) int {rt.P("fixture.go:274:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sinkString(r)
}

func flow_sortfunc_moved_string__reflect_method() {rt.P("fixture.go:287:6 flow_sortfunc_moved_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_sortfunc_moved_string__reflect_index_big() string {rt.P("fixture.go:295:6 flow_sortfunc_moved_string__reflect_index_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:305:16 ctxRxSE.M")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_sortfunc_moved_string__reflect_index_big(), x}
	slices.SortFunc(s, func(a, b string) int {rt.P("fixture.go:310:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sinkString(r)
}

func flow_sortfunc_moved_string__reflect_index() {rt.P("fixture.go:323:6 flow_sortfunc_moved_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_2__reflect_call_big() string {rt.P("fixture.go:331:6 ctrl_2__reflect_call_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:339:6 ctxRfSC")
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__reflect_call_big(), x}
	slices.SortFunc(s, func(a, b string) int {rt.P("fixture.go:344:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:357:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func ctrl_2__reflect_method_big() string {rt.P("fixture.go:364:6 ctrl_2__reflect_method_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:374:16 ctxRmSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__reflect_method_big(), x}
	slices.SortFunc(s, func(a, b string) int {rt.P("fixture.go:379:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:392:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_2__reflect_index_big() string {rt.P("fixture.go:400:6 ctrl_2__reflect_index_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:410:16 ctxRxSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__reflect_index_big(), x}
	slices.SortFunc(s, func(a, b string) int {rt.P("fixture.go:415:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:428:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_sortfunc_moved__reflect_call": flow_sortfunc_moved__reflect_call,
	"flow_sortfunc_moved__reflect_method": flow_sortfunc_moved__reflect_method,
	"flow_sortfunc_moved__reflect_index": flow_sortfunc_moved__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_sortfunc_moved_string__reflect_call": flow_sortfunc_moved_string__reflect_call,
	"flow_sortfunc_moved_string__reflect_method": flow_sortfunc_moved_string__reflect_method,
	"flow_sortfunc_moved_string__reflect_index": flow_sortfunc_moved_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
