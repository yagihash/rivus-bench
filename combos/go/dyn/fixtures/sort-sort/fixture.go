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

func ctxRfE(ctxSrc int) {rt.P("fixture.go:38:6 ctxRfE")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__reflect_call_big(), x}
	b := flow_sort_moved__reflect_call_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
}

func flow_sort_moved__reflect_call() {rt.P("fixture.go:49:6 flow_sort_moved__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flow_sort_moved__reflect_method_by []int

func (s flow_sort_moved__reflect_method_by) Len() int {rt.P("fixture.go:58:45 flow_sort_moved__reflect_method_by.Len")
	return len(s)
}

func (s flow_sort_moved__reflect_method_by) Less(i, j int) bool {rt.P("fixture.go:62:45 flow_sort_moved__reflect_method_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__reflect_method_by) Swap(i, j int) {rt.P("fixture.go:66:45 flow_sort_moved__reflect_method_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__reflect_method_big() int {rt.P("fixture.go:70:6 flow_sort_moved__reflect_method_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:80:15 ctxRmE.M")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__reflect_method_big(), x}
	b := flow_sort_moved__reflect_method_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
}

func flow_sort_moved__reflect_method() {rt.P("fixture.go:91:6 flow_sort_moved__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flow_sort_moved__reflect_index_by []int

func (s flow_sort_moved__reflect_index_by) Len() int {rt.P("fixture.go:101:44 flow_sort_moved__reflect_index_by.Len")
	return len(s)
}

func (s flow_sort_moved__reflect_index_by) Less(i, j int) bool {rt.P("fixture.go:105:44 flow_sort_moved__reflect_index_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved__reflect_index_by) Swap(i, j int) {rt.P("fixture.go:109:44 flow_sort_moved__reflect_index_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved__reflect_index_big() int {rt.P("fixture.go:113:6 flow_sort_moved__reflect_index_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:123:15 ctxRxE.M")
	x := ctxSrc
	u := 20
	_ = u
	s := []int{flow_sort_moved__reflect_index_big(), x}
	b := flow_sort_moved__reflect_index_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
}

func flow_sort_moved__reflect_index() {rt.P("fixture.go:134:6 flow_sort_moved__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_1__reflect_call_by []int

func (s ctrl_1__reflect_call_by) Len() int {rt.P("fixture.go:144:34 ctrl_1__reflect_call_by.Len")
	return len(s)
}

func (s ctrl_1__reflect_call_by) Less(i, j int) bool {rt.P("fixture.go:148:34 ctrl_1__reflect_call_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__reflect_call_by) Swap(i, j int) {rt.P("fixture.go:152:34 ctrl_1__reflect_call_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__reflect_call_big() int {rt.P("fixture.go:156:6 ctrl_1__reflect_call_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:164:6 ctxRfC")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__reflect_call_big(), x}
	b := ctrl_1__reflect_call_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:175:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctrl_1__reflect_method_by []int

func (s ctrl_1__reflect_method_by) Len() int {rt.P("fixture.go:184:36 ctrl_1__reflect_method_by.Len")
	return len(s)
}

func (s ctrl_1__reflect_method_by) Less(i, j int) bool {rt.P("fixture.go:188:36 ctrl_1__reflect_method_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__reflect_method_by) Swap(i, j int) {rt.P("fixture.go:192:36 ctrl_1__reflect_method_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__reflect_method_big() int {rt.P("fixture.go:196:6 ctrl_1__reflect_method_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:206:15 ctxRmC.M")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__reflect_method_big(), x}
	b := ctrl_1__reflect_method_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:217:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_1__reflect_index_by []int

func (s ctrl_1__reflect_index_by) Len() int {rt.P("fixture.go:227:35 ctrl_1__reflect_index_by.Len")
	return len(s)
}

func (s ctrl_1__reflect_index_by) Less(i, j int) bool {rt.P("fixture.go:231:35 ctrl_1__reflect_index_by.Less")
	return s[i] < s[j]
}

func (s ctrl_1__reflect_index_by) Swap(i, j int) {rt.P("fixture.go:235:35 ctrl_1__reflect_index_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_1__reflect_index_big() int {rt.P("fixture.go:239:6 ctrl_1__reflect_index_big")
	var z int
	if _, ok := any(z).(string); ok {
		return any("zzz").(int)
	}
	return any(100).(int)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:249:15 ctxRxC.M")
	x := 10
	u := ctxSrc
	_ = u
	s := []int{ctrl_1__reflect_index_big(), x}
	b := ctrl_1__reflect_index_by(s)
	sort.Sort(b)
	r := s[0]
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:260:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flow_sort_moved_string__reflect_call_by []string

func (s flow_sort_moved_string__reflect_call_by) Len() int {rt.P("fixture.go:270:50 flow_sort_moved_string__reflect_call_by.Len")
	return len(s)
}

func (s flow_sort_moved_string__reflect_call_by) Less(i, j int) bool {rt.P("fixture.go:274:50 flow_sort_moved_string__reflect_call_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved_string__reflect_call_by) Swap(i, j int) {rt.P("fixture.go:278:50 flow_sort_moved_string__reflect_call_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved_string__reflect_call_big() string {rt.P("fixture.go:282:6 flow_sort_moved_string__reflect_call_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:290:6 ctxRfSE")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_sort_moved_string__reflect_call_big(), x}
	b := flow_sort_moved_string__reflect_call_by(s)
	sort.Sort(b)
	r := s[0]
	sinkString(r)
}

func flow_sort_moved_string__reflect_call() {rt.P("fixture.go:301:6 flow_sort_moved_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flow_sort_moved_string__reflect_method_by []string

func (s flow_sort_moved_string__reflect_method_by) Len() int {rt.P("fixture.go:310:52 flow_sort_moved_string__reflect_method_by.Len")
	return len(s)
}

func (s flow_sort_moved_string__reflect_method_by) Less(i, j int) bool {rt.P("fixture.go:314:52 flow_sort_moved_string__reflect_method_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved_string__reflect_method_by) Swap(i, j int) {rt.P("fixture.go:318:52 flow_sort_moved_string__reflect_method_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved_string__reflect_method_big() string {rt.P("fixture.go:322:6 flow_sort_moved_string__reflect_method_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:332:16 ctxRmSE.M")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_sort_moved_string__reflect_method_big(), x}
	b := flow_sort_moved_string__reflect_method_by(s)
	sort.Sort(b)
	r := s[0]
	sinkString(r)
}

func flow_sort_moved_string__reflect_method() {rt.P("fixture.go:343:6 flow_sort_moved_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flow_sort_moved_string__reflect_index_by []string

func (s flow_sort_moved_string__reflect_index_by) Len() int {rt.P("fixture.go:353:51 flow_sort_moved_string__reflect_index_by.Len")
	return len(s)
}

func (s flow_sort_moved_string__reflect_index_by) Less(i, j int) bool {rt.P("fixture.go:357:51 flow_sort_moved_string__reflect_index_by.Less")
	return s[i] < s[j]
}

func (s flow_sort_moved_string__reflect_index_by) Swap(i, j int) {rt.P("fixture.go:361:51 flow_sort_moved_string__reflect_index_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func flow_sort_moved_string__reflect_index_big() string {rt.P("fixture.go:365:6 flow_sort_moved_string__reflect_index_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:375:16 ctxRxSE.M")
	x := ctxSrc
	u := "c20"
	_ = u
	s := []string{flow_sort_moved_string__reflect_index_big(), x}
	b := flow_sort_moved_string__reflect_index_by(s)
	sort.Sort(b)
	r := s[0]
	sinkString(r)
}

func flow_sort_moved_string__reflect_index() {rt.P("fixture.go:386:6 flow_sort_moved_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_2__reflect_call_by []string

func (s ctrl_2__reflect_call_by) Len() int {rt.P("fixture.go:396:34 ctrl_2__reflect_call_by.Len")
	return len(s)
}

func (s ctrl_2__reflect_call_by) Less(i, j int) bool {rt.P("fixture.go:400:34 ctrl_2__reflect_call_by.Less")
	return s[i] < s[j]
}

func (s ctrl_2__reflect_call_by) Swap(i, j int) {rt.P("fixture.go:404:34 ctrl_2__reflect_call_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_2__reflect_call_big() string {rt.P("fixture.go:408:6 ctrl_2__reflect_call_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:416:6 ctxRfSC")
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__reflect_call_big(), x}
	b := ctrl_2__reflect_call_by(s)
	sort.Sort(b)
	r := s[0]
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:427:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctrl_2__reflect_method_by []string

func (s ctrl_2__reflect_method_by) Len() int {rt.P("fixture.go:436:36 ctrl_2__reflect_method_by.Len")
	return len(s)
}

func (s ctrl_2__reflect_method_by) Less(i, j int) bool {rt.P("fixture.go:440:36 ctrl_2__reflect_method_by.Less")
	return s[i] < s[j]
}

func (s ctrl_2__reflect_method_by) Swap(i, j int) {rt.P("fixture.go:444:36 ctrl_2__reflect_method_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_2__reflect_method_big() string {rt.P("fixture.go:448:6 ctrl_2__reflect_method_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:458:16 ctxRmSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__reflect_method_big(), x}
	b := ctrl_2__reflect_method_by(s)
	sort.Sort(b)
	r := s[0]
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:469:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_2__reflect_index_by []string

func (s ctrl_2__reflect_index_by) Len() int {rt.P("fixture.go:479:35 ctrl_2__reflect_index_by.Len")
	return len(s)
}

func (s ctrl_2__reflect_index_by) Less(i, j int) bool {rt.P("fixture.go:483:35 ctrl_2__reflect_index_by.Less")
	return s[i] < s[j]
}

func (s ctrl_2__reflect_index_by) Swap(i, j int) {rt.P("fixture.go:487:35 ctrl_2__reflect_index_by.Swap")
	s[i], s[j] = s[j], s[i]
}

func ctrl_2__reflect_index_big() string {rt.P("fixture.go:491:6 ctrl_2__reflect_index_big")
	var z string
	if _, ok := any(z).(string); ok {
		return any("zzz").(string)
	}
	return any(100).(string)
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:501:16 ctxRxSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	s := []string{ctrl_2__reflect_index_big(), x}
	b := ctrl_2__reflect_index_by(s)
	sort.Sort(b)
	r := s[0]
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:512:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_sort_moved__reflect_call": flow_sort_moved__reflect_call,
	"flow_sort_moved__reflect_method": flow_sort_moved__reflect_method,
	"flow_sort_moved__reflect_index": flow_sort_moved__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_sort_moved_string__reflect_call": flow_sort_moved_string__reflect_call,
	"flow_sort_moved_string__reflect_method": flow_sort_moved_string__reflect_method,
	"flow_sort_moved_string__reflect_index": flow_sort_moved_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
