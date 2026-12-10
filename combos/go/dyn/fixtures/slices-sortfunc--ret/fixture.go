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

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:24:6 ctxRfE")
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
	return r
}

func flow_sortfunc_moved__reflect_call() {rt.P("fixture.go:42:6 flow_sortfunc_moved__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flow_sortfunc_moved__reflect_method_big() int {rt.P("fixture.go:51:6 flow_sortfunc_moved__reflect_method_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:61:15 ctxRmE.M")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sortfunc_moved__reflect_method_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:66:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	return r
}

func flow_sortfunc_moved__reflect_method() {rt.P("fixture.go:79:6 flow_sortfunc_moved__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flow_sortfunc_moved__reflect_index_big() int {rt.P("fixture.go:89:6 flow_sortfunc_moved__reflect_index_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:99:15 ctxRxE.M")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sortfunc_moved__reflect_index_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:104:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	return r
}

func flow_sortfunc_moved__reflect_index() {rt.P("fixture.go:117:6 flow_sortfunc_moved__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctrl_1__reflect_call_big() int {rt.P("fixture.go:127:6 ctrl_1__reflect_call_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:135:6 ctxRfC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__reflect_call_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:140:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	return r
}

func ctrl_1__reflect_call() {rt.P("fixture.go:153:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctrl_1__reflect_method_big() int {rt.P("fixture.go:162:6 ctrl_1__reflect_method_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:172:15 ctxRmC.M")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__reflect_method_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:177:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	return r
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

func ctrl_1__reflect_index_big() int {rt.P("fixture.go:200:6 ctrl_1__reflect_index_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:210:15 ctxRxC.M")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__reflect_index_big(), x}
	slices.SortFunc(s, func(a, b int) int {rt.P("fixture.go:215:21 func-lit")
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	r := s[0]
	return r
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
	"flow_sortfunc_moved__reflect_call": flow_sortfunc_moved__reflect_call,
	"flow_sortfunc_moved__reflect_method": flow_sortfunc_moved__reflect_method,
	"flow_sortfunc_moved__reflect_index": flow_sortfunc_moved__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
