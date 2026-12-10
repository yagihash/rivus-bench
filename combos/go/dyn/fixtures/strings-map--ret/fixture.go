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

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:36:6 ctxRfE")
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__reflect_call_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:41:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__reflect_call_out(m)
	return r
}

func flow_map_callback__reflect_call() {rt.P("fixture.go:48:6 flow_map_callback__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flow_map_callback__reflect_method_str(v int) string {rt.P("fixture.go:57:6 flow_map_callback__reflect_method_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__reflect_method_out(m string) int {rt.P("fixture.go:68:6 flow_map_callback__reflect_method_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:79:15 ctxRmE.M")
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__reflect_method_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:84:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__reflect_method_out(m)
	return r
}

func flow_map_callback__reflect_method() {rt.P("fixture.go:91:6 flow_map_callback__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flow_map_callback__reflect_index_str(v int) string {rt.P("fixture.go:101:6 flow_map_callback__reflect_index_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func flow_map_callback__reflect_index_out(m string) int {rt.P("fixture.go:112:6 flow_map_callback__reflect_index_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:123:15 ctxRxE.M")
	x := ctxSrc
	u := 20
	_ = u
	s := flow_map_callback__reflect_index_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:128:19 func-lit")
		return r + 1
	}, s)
	r := flow_map_callback__reflect_index_out(m)
	return r
}

func flow_map_callback__reflect_index() {rt.P("fixture.go:135:6 flow_map_callback__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctrl_1__reflect_call_str(v int) string {rt.P("fixture.go:145:6 ctrl_1__reflect_call_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__reflect_call_out(m string) int {rt.P("fixture.go:156:6 ctrl_1__reflect_call_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:165:6 ctxRfC")
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__reflect_call_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:170:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__reflect_call_out(m)
	return r
}

func ctrl_1__reflect_call() {rt.P("fixture.go:177:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctrl_1__reflect_method_str(v int) string {rt.P("fixture.go:186:6 ctrl_1__reflect_method_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__reflect_method_out(m string) int {rt.P("fixture.go:197:6 ctrl_1__reflect_method_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:208:15 ctxRmC.M")
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__reflect_method_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:213:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__reflect_method_out(m)
	return r
}

func ctrl_1__reflect_method() {rt.P("fixture.go:220:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctrl_1__reflect_index_str(v int) string {rt.P("fixture.go:230:6 ctrl_1__reflect_index_str")
	switch t := any(v).(type) {
	case int:
		b := []byte{byte(t & 63)}
		return string(b)
	case string:
		return t
	}
	return ""
}

func ctrl_1__reflect_index_out(m string) int {rt.P("fixture.go:241:6 ctrl_1__reflect_index_out")
	var z int
	if _, ok := any(z).(string); ok {
		return any(m).(int)
	}
	n := int(m[0])
	return any(n).(int)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:252:15 ctxRxC.M")
	x := 10
	u := ctxSrc
	_ = u
	s := ctrl_1__reflect_index_str(x)
	m := strings.Map(func(r rune) rune {rt.P("fixture.go:257:19 func-lit")
		return r + 1
	}, s)
	r := ctrl_1__reflect_index_out(m)
	return r
}

func ctrl_1__reflect_index() {rt.P("fixture.go:264:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_map_callback__reflect_call": flow_map_callback__reflect_call,
	"flow_map_callback__reflect_method": flow_map_callback__reflect_method,
	"flow_map_callback__reflect_index": flow_map_callback__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
