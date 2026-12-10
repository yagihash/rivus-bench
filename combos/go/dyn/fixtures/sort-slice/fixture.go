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

func flow_slice_moved__reflect_call_big() int {rt.P("fixture.go:16:6 flow_slice_moved__reflect_call_big")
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
	s := []int{flow_slice_moved__reflect_call_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:29:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

func flow_slice_moved__reflect_call() {rt.P("fixture.go:36:6 flow_slice_moved__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flow_slice_moved__reflect_method_big() int {rt.P("fixture.go:43:6 flow_slice_moved__reflect_method_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:53:15 ctxRmE.M")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_slice_moved__reflect_method_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:58:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

func flow_slice_moved__reflect_method() {rt.P("fixture.go:65:6 flow_slice_moved__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_slice_moved__reflect_index_big() int {rt.P("fixture.go:73:6 flow_slice_moved__reflect_index_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:83:15 ctxRxE.M")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_slice_moved__reflect_index_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:88:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

func flow_slice_moved__reflect_index() {rt.P("fixture.go:95:6 flow_slice_moved__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_1__reflect_call_big() int {rt.P("fixture.go:103:6 ctrl_1__reflect_call_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:111:6 ctxRfC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__reflect_call_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:116:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:123:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func ctrl_1__reflect_method_big() int {rt.P("fixture.go:130:6 ctrl_1__reflect_method_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:140:15 ctxRmC.M")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__reflect_method_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:145:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:152:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_1__reflect_index_big() int {rt.P("fixture.go:160:6 ctrl_1__reflect_index_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:170:15 ctxRxC.M")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__reflect_index_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:175:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:182:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_slice_moved_string__reflect_call_big() string {rt.P("fixture.go:190:6 flow_slice_moved_string__reflect_call_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:198:6 ctxRfSE")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_slice_moved_string__reflect_call_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:203:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sinkString(r)
}

func flow_slice_moved_string__reflect_call() {rt.P("fixture.go:210:6 flow_slice_moved_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flow_slice_moved_string__reflect_method_big() string {rt.P("fixture.go:217:6 flow_slice_moved_string__reflect_method_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:227:16 ctxRmSE.M")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_slice_moved_string__reflect_method_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:232:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sinkString(r)
}

func flow_slice_moved_string__reflect_method() {rt.P("fixture.go:239:6 flow_slice_moved_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_slice_moved_string__reflect_index_big() string {rt.P("fixture.go:247:6 flow_slice_moved_string__reflect_index_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:257:16 ctxRxSE.M")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_slice_moved_string__reflect_index_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:262:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sinkString(r)
}

func flow_slice_moved_string__reflect_index() {rt.P("fixture.go:269:6 flow_slice_moved_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_2__reflect_call_big() string {rt.P("fixture.go:277:6 ctrl_2__reflect_call_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:285:6 ctxRfSC")
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__reflect_call_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:290:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:297:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func ctrl_2__reflect_method_big() string {rt.P("fixture.go:304:6 ctrl_2__reflect_method_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:314:16 ctxRmSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__reflect_method_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:319:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:326:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_2__reflect_index_big() string {rt.P("fixture.go:334:6 ctrl_2__reflect_index_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:344:16 ctxRxSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__reflect_index_big(), x}
	sort.Slice(s, func(i, j int) bool {rt.P("fixture.go:349:16 func-lit")
		return s[i] < s[j]
	})
	r := s[0]
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:356:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_slice_moved__reflect_call": flow_slice_moved__reflect_call,
	"flow_slice_moved__reflect_method": flow_slice_moved__reflect_method,
	"flow_slice_moved__reflect_index": flow_slice_moved__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_slice_moved_string__reflect_call": flow_slice_moved_string__reflect_call,
	"flow_slice_moved_string__reflect_method": flow_slice_moved_string__reflect_method,
	"flow_slice_moved_string__reflect_index": flow_slice_moved_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
