package main

import (
	"reflect"
	"sort"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:10:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_sort_moved__reflect_call_by []int

func (s flow_sort_moved__reflect_call_by) Len() int {rt.P("fixture.go:18:43 flow_sort_moved__reflect_call_by.Len")
	return len(s)
}

func (s flow_sort_moved__reflect_call_by) Less(i, j int) bool {rt.P("fixture.go:22:43 flow_sort_moved__reflect_call_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__reflect_call_by) Swap(i, j int) {rt.P("fixture.go:26:43 flow_sort_moved__reflect_call_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__reflect_call_big() int {rt.P("fixture.go:30:6 flow_sort_moved__reflect_call_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:38:6 ctxRfE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__reflect_call_big(), x}
	b := flow_sort_moved__reflect_call_by(s)
	sort.Sort(b)
	r := s[0]
	return r
}

func flow_sort_moved__reflect_call() {rt.P("fixture.go:49:6 flow_sort_moved__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flow_sort_moved__reflect_method_by []int

func (s flow_sort_moved__reflect_method_by) Len() int {rt.P("fixture.go:60:45 flow_sort_moved__reflect_method_by.Len")
	return len(s)
}

func (s flow_sort_moved__reflect_method_by) Less(i, j int) bool {rt.P("fixture.go:64:45 flow_sort_moved__reflect_method_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__reflect_method_by) Swap(i, j int) {rt.P("fixture.go:68:45 flow_sort_moved__reflect_method_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__reflect_method_big() int {rt.P("fixture.go:72:6 flow_sort_moved__reflect_method_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:82:15 ctxRmE.M")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__reflect_method_big(), x}
	b := flow_sort_moved__reflect_method_by(s)
	sort.Sort(b)
	r := s[0]
	return r
}

func flow_sort_moved__reflect_method() {rt.P("fixture.go:93:6 flow_sort_moved__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flow_sort_moved__reflect_index_by []int

func (s flow_sort_moved__reflect_index_by) Len() int {rt.P("fixture.go:105:44 flow_sort_moved__reflect_index_by.Len")
	return len(s)
}

func (s flow_sort_moved__reflect_index_by) Less(i, j int) bool {rt.P("fixture.go:109:44 flow_sort_moved__reflect_index_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__reflect_index_by) Swap(i, j int) {rt.P("fixture.go:113:44 flow_sort_moved__reflect_index_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__reflect_index_big() int {rt.P("fixture.go:117:6 flow_sort_moved__reflect_index_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:127:15 ctxRxE.M")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__reflect_index_big(), x}
	b := flow_sort_moved__reflect_index_by(s)
	sort.Sort(b)
	r := s[0]
	return r
}

func flow_sort_moved__reflect_index() {rt.P("fixture.go:138:6 flow_sort_moved__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctrl_1__reflect_call_by []int

func (s ctrl_1__reflect_call_by) Len() int {rt.P("fixture.go:150:34 ctrl_1__reflect_call_by.Len")
	return len(s)
}

func (s ctrl_1__reflect_call_by) Less(i, j int) bool {rt.P("fixture.go:154:34 ctrl_1__reflect_call_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__reflect_call_by) Swap(i, j int) {rt.P("fixture.go:158:34 ctrl_1__reflect_call_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__reflect_call_big() int {rt.P("fixture.go:162:6 ctrl_1__reflect_call_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:170:6 ctxRfC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__reflect_call_big(), x}
	b := ctrl_1__reflect_call_by(s)
	sort.Sort(b)
	r := s[0]
	return r
}

func ctrl_1__reflect_call() {rt.P("fixture.go:181:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctrl_1__reflect_method_by []int

func (s ctrl_1__reflect_method_by) Len() int {rt.P("fixture.go:192:36 ctrl_1__reflect_method_by.Len")
	return len(s)
}

func (s ctrl_1__reflect_method_by) Less(i, j int) bool {rt.P("fixture.go:196:36 ctrl_1__reflect_method_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__reflect_method_by) Swap(i, j int) {rt.P("fixture.go:200:36 ctrl_1__reflect_method_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__reflect_method_big() int {rt.P("fixture.go:204:6 ctrl_1__reflect_method_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:214:15 ctxRmC.M")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__reflect_method_big(), x}
	b := ctrl_1__reflect_method_by(s)
	sort.Sort(b)
	r := s[0]
	return r
}

func ctrl_1__reflect_method() {rt.P("fixture.go:225:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctrl_1__reflect_index_by []int

func (s ctrl_1__reflect_index_by) Len() int {rt.P("fixture.go:237:35 ctrl_1__reflect_index_by.Len")
	return len(s)
}

func (s ctrl_1__reflect_index_by) Less(i, j int) bool {rt.P("fixture.go:241:35 ctrl_1__reflect_index_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__reflect_index_by) Swap(i, j int) {rt.P("fixture.go:245:35 ctrl_1__reflect_index_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__reflect_index_big() int {rt.P("fixture.go:249:6 ctrl_1__reflect_index_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:259:15 ctxRxC.M")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__reflect_index_big(), x}
	b := ctrl_1__reflect_index_by(s)
	sort.Sort(b)
	r := s[0]
	return r
}

func ctrl_1__reflect_index() {rt.P("fixture.go:270:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_sort_moved__reflect_call": flow_sort_moved__reflect_call,
	"flow_sort_moved__reflect_method": flow_sort_moved__reflect_method,
	"flow_sort_moved__reflect_index": flow_sort_moved__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
