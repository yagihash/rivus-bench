package main

import (
	"reflect"
	"strings"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:10:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_map_callback__reflect_call_str(v int) string {rt.P("fixture.go:16:6 flow_map_callback__reflect_call_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__reflect_call_out(m string) int {rt.P("fixture.go:27:6 flow_map_callback__reflect_call_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctxRfE(ctxSrc int) {rt.P("fixture.go:36:6 ctxRfE")
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__reflect_call_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:41:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__reflect_call_out(m)
	sink(r)
}

func flow_map_callback__reflect_call() {rt.P("fixture.go:48:6 flow_map_callback__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flow_map_callback__reflect_method_str(v int) string {rt.P("fixture.go:55:6 flow_map_callback__reflect_method_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__reflect_method_out(m string) int {rt.P("fixture.go:66:6 flow_map_callback__reflect_method_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:77:15 ctxRmE.M")
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__reflect_method_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:82:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__reflect_method_out(m)
	sink(r)
}

func flow_map_callback__reflect_method() {rt.P("fixture.go:89:6 flow_map_callback__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_map_callback__reflect_index_str(v int) string {rt.P("fixture.go:97:6 flow_map_callback__reflect_index_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__reflect_index_out(m string) int {rt.P("fixture.go:108:6 flow_map_callback__reflect_index_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:119:15 ctxRxE.M")
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__reflect_index_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:124:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__reflect_index_out(m)
	sink(r)
}

func flow_map_callback__reflect_index() {rt.P("fixture.go:131:6 flow_map_callback__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_1__reflect_call_str(v int) string {rt.P("fixture.go:139:6 ctrl_1__reflect_call_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__reflect_call_out(m string) int {rt.P("fixture.go:150:6 ctrl_1__reflect_call_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:159:6 ctxRfC")
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__reflect_call_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:164:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__reflect_call_out(m)
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:171:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func ctrl_1__reflect_method_str(v int) string {rt.P("fixture.go:178:6 ctrl_1__reflect_method_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__reflect_method_out(m string) int {rt.P("fixture.go:189:6 ctrl_1__reflect_method_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:200:15 ctxRmC.M")
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__reflect_method_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:205:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__reflect_method_out(m)
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:212:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_1__reflect_index_str(v int) string {rt.P("fixture.go:220:6 ctrl_1__reflect_index_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__reflect_index_out(m string) int {rt.P("fixture.go:231:6 ctrl_1__reflect_index_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:242:15 ctxRxC.M")
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__reflect_index_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:247:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__reflect_index_out(m)
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:254:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_map_callback_string__reflect_call_str(v string) string {rt.P("fixture.go:262:6 flow_map_callback_string__reflect_call_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback_string__reflect_call_out(m string) string {rt.P("fixture.go:273:6 flow_map_callback_string__reflect_call_out")
	var z string
	if _, ok := any(z).(string); ok {
		return any(m).(string)
	}
	n := int(m[0])
	return any(n).(string)
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:282:6 ctxRfSE")
	x := ctxSrc
	u := "c20"
	_ = u
	s := flow_map_callback_string__reflect_call_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:287:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback_string__reflect_call_out(m)
	sinkString(r)
}

func flow_map_callback_string__reflect_call() {rt.P("fixture.go:294:6 flow_map_callback_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flow_map_callback_string__reflect_method_str(v string) string {rt.P("fixture.go:301:6 flow_map_callback_string__reflect_method_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback_string__reflect_method_out(m string) string {rt.P("fixture.go:312:6 flow_map_callback_string__reflect_method_out")
	var z string
	if _, ok := any(z).(string); ok {
		return any(m).(string)
	}
	n := int(m[0])
	return any(n).(string)
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:323:16 ctxRmSE.M")
	x := ctxSrc
	u := "c20"
	_ = u
	s := flow_map_callback_string__reflect_method_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:328:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback_string__reflect_method_out(m)
	sinkString(r)
}

func flow_map_callback_string__reflect_method() {rt.P("fixture.go:335:6 flow_map_callback_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_map_callback_string__reflect_index_str(v string) string {rt.P("fixture.go:343:6 flow_map_callback_string__reflect_index_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback_string__reflect_index_out(m string) string {rt.P("fixture.go:354:6 flow_map_callback_string__reflect_index_out")
	var z string
	if _, ok := any(z).(string); ok {
		return any(m).(string)
	}
	n := int(m[0])
	return any(n).(string)
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:365:16 ctxRxSE.M")
	x := ctxSrc
	u := "c20"
	_ = u
	s := flow_map_callback_string__reflect_index_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:370:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback_string__reflect_index_out(m)
	sinkString(r)
}

func flow_map_callback_string__reflect_index() {rt.P("fixture.go:377:6 flow_map_callback_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_2__reflect_call_str(v string) string {rt.P("fixture.go:385:6 ctrl_2__reflect_call_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_2__reflect_call_out(m string) string {rt.P("fixture.go:396:6 ctrl_2__reflect_call_out")
	var z string
	if _, ok := any(z).(string); ok {
		return any(m).(string)
	}
	n := int(m[0])
	return any(n).(string)
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:405:6 ctxRfSC")
	x := "c10"
	u := ctxSrc
	_ = u
	s := ctrl_2__reflect_call_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:410:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_2__reflect_call_out(m)
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:417:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func ctrl_2__reflect_method_str(v string) string {rt.P("fixture.go:424:6 ctrl_2__reflect_method_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_2__reflect_method_out(m string) string {rt.P("fixture.go:435:6 ctrl_2__reflect_method_out")
	var z string
	if _, ok := any(z).(string); ok {
		return any(m).(string)
	}
	n := int(m[0])
	return any(n).(string)
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:446:16 ctxRmSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	s := ctrl_2__reflect_method_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:451:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_2__reflect_method_out(m)
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:458:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_2__reflect_index_str(v string) string {rt.P("fixture.go:466:6 ctrl_2__reflect_index_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_2__reflect_index_out(m string) string {rt.P("fixture.go:477:6 ctrl_2__reflect_index_out")
	var z string
	if _, ok := any(z).(string); ok {
		return any(m).(string)
	}
	n := int(m[0])
	return any(n).(string)
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:488:16 ctxRxSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	s := ctrl_2__reflect_index_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:493:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_2__reflect_index_out(m)
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:500:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_map_callback__reflect_call": flow_map_callback__reflect_call,
	"flow_map_callback__reflect_method": flow_map_callback__reflect_method,
	"flow_map_callback__reflect_index": flow_map_callback__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_map_callback_string__reflect_call": flow_map_callback_string__reflect_call,
	"flow_map_callback_string__reflect_method": flow_map_callback_string__reflect_method,
	"flow_map_callback_string__reflect_index": flow_map_callback_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
