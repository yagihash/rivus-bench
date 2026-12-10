package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:15:6 ctxRfE")
	m := map[int]int{0: ctxSrc}
	k := 20 & 1
	u := 30
	_ = u
	v, ok := m[k]
	if !ok {
		v = -5
	}
	return v
}

func flow_comma_ok_value__reflect_call() {rt.P("fixture.go:27:6 flow_comma_ok_value__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:38:15 ctxRmE.M")
	m := map[int]int{0: ctxSrc}
	k := 20 & 1
	u := 30
	_ = u
	v, ok := m[k]
	if !ok {
		v = -5
	}
	return v
}

func flow_comma_ok_value__reflect_method() {rt.P("fixture.go:50:6 flow_comma_ok_value__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:62:15 ctxRxE.M")
	m := map[int]int{0: ctxSrc}
	k := 20 & 1
	u := 30
	_ = u
	v, ok := m[k]
	if !ok {
		v = -5
	}
	return v
}

func flow_comma_ok_value__reflect_index() {rt.P("fixture.go:74:6 flow_comma_ok_value__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctxRfI(ctxSrc int) int {rt.P("fixture.go:84:6 ctxRfI")
	m := map[int]int{0: 10}
	k := ctxSrc & 1
	u := 30
	_ = u
	v, ok := m[k]
	if !ok {
		v = -5
	}
	return v
}

func flow_comma_ok_key__reflect_call() {rt.P("fixture.go:96:6 flow_comma_ok_key__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfI)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRmI struct{}

func (ctxRmI) M(ctxSrc int) int {rt.P("fixture.go:107:15 ctxRmI.M")
	m := map[int]int{0: 10}
	k := ctxSrc & 1
	u := 30
	_ = u
	v, ok := m[k]
	if !ok {
		v = -5
	}
	return v
}

func flow_comma_ok_key__reflect_method() {rt.P("fixture.go:119:6 flow_comma_ok_key__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmI{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRxI struct{}

func (ctxRxI) M(ctxSrc int) int {rt.P("fixture.go:131:15 ctxRxI.M")
	m := map[int]int{0: 10}
	k := ctxSrc & 1
	u := 30
	_ = u
	v, ok := m[k]
	if !ok {
		v = -5
	}
	return v
}

func flow_comma_ok_key__reflect_index() {rt.P("fixture.go:143:6 flow_comma_ok_key__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxI{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:153:6 ctxRfC")
	m := map[int]int{0: 10}
	k := 20 & 1
	u := ctxSrc
	_ = u
	v, ok := m[k]
	if !ok {
		v = -5
	}
	return v
}

func ctrl_1__reflect_call() {rt.P("fixture.go:165:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:176:15 ctxRmC.M")
	m := map[int]int{0: 10}
	k := 20 & 1
	u := ctxSrc
	_ = u
	v, ok := m[k]
	if !ok {
		v = -5
	}
	return v
}

func ctrl_1__reflect_method() {rt.P("fixture.go:188:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:200:15 ctxRxC.M")
	m := map[int]int{0: 10}
	k := 20 & 1
	u := ctxSrc
	_ = u
	v, ok := m[k]
	if !ok {
		v = -5
	}
	return v
}

func ctrl_1__reflect_index() {rt.P("fixture.go:212:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_comma_ok_value__reflect_call": flow_comma_ok_value__reflect_call,
	"flow_comma_ok_value__reflect_method": flow_comma_ok_value__reflect_method,
	"flow_comma_ok_value__reflect_index": flow_comma_ok_value__reflect_index,
	"flow_comma_ok_key__reflect_call": flow_comma_ok_key__reflect_call,
	"flow_comma_ok_key__reflect_method": flow_comma_ok_key__reflect_method,
	"flow_comma_ok_key__reflect_index": flow_comma_ok_key__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
