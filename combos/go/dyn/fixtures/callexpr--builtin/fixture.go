package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowHiflow_builtin_append__reflect_call() int {rt.P("fixture.go:15:6 flowHiflow_builtin_append__reflect_call")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxRfE(ctxSrc int) {rt.P("fixture.go:26:6 ctxRfE")
	a := ctxSrc
	b := 20
	c := 50
	u := 30
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_append__reflect_call()
	lo := min(top, c)
	sink(hi + lo)
}

func flow_builtin_append__reflect_call() {rt.P("fixture.go:41:6 flow_builtin_append__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flowHiflow_builtin_append__reflect_method() int {rt.P("fixture.go:48:6 flowHiflow_builtin_append__reflect_method")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:61:15 ctxRmE.M")
	a := ctxSrc
	b := 20
	c := 50
	u := 30
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_append__reflect_method()
	lo := min(top, c)
	sink(hi + lo)
}

func flow_builtin_append__reflect_method() {rt.P("fixture.go:76:6 flow_builtin_append__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowHiflow_builtin_append__reflect_index() int {rt.P("fixture.go:84:6 flowHiflow_builtin_append__reflect_index")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:97:15 ctxRxE.M")
	a := ctxSrc
	b := 20
	c := 50
	u := 30
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_append__reflect_index()
	lo := min(top, c)
	sink(hi + lo)
}

func flow_builtin_append__reflect_index() {rt.P("fixture.go:112:6 flow_builtin_append__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowHictrl_1__reflect_call() int {rt.P("fixture.go:120:6 flowHictrl_1__reflect_call")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:131:6 ctxRfC")
	a := 10
	b := 20
	c := 50
	u := ctxSrc
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHictrl_1__reflect_call()
	lo := min(top, c)
	sink(hi + lo)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:146:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flowHictrl_1__reflect_method() int {rt.P("fixture.go:153:6 flowHictrl_1__reflect_method")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:166:15 ctxRmC.M")
	a := 10
	b := 20
	c := 50
	u := ctxSrc
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHictrl_1__reflect_method()
	lo := min(top, c)
	sink(hi + lo)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:181:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowHictrl_1__reflect_index() int {rt.P("fixture.go:189:6 flowHictrl_1__reflect_index")
	var z int
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:202:15 ctxRxC.M")
	a := 10
	b := 20
	c := 50
	u := ctxSrc
	_ = u
	s := append([]int{}, a)
	t := make([]int, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHictrl_1__reflect_index()
	lo := min(top, c)
	sink(hi + lo)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:217:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowHiflow_builtin_append_string__reflect_call() string {rt.P("fixture.go:225:6 flowHiflow_builtin_append_string__reflect_call")
	var z string
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:236:6 ctxRfSE")
	a := ctxSrc
	b := "c20"
	c := "c50"
	u := "c30"
	_ = u
	s := append([]string{}, a)
	t := make([]string, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_append_string__reflect_call()
	lo := min(top, c)
	sinkString(hi + lo)
}

func flow_builtin_append_string__reflect_call() {rt.P("fixture.go:251:6 flow_builtin_append_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flowHiflow_builtin_append_string__reflect_method() string {rt.P("fixture.go:258:6 flowHiflow_builtin_append_string__reflect_method")
	var z string
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:271:16 ctxRmSE.M")
	a := ctxSrc
	b := "c20"
	c := "c50"
	u := "c30"
	_ = u
	s := append([]string{}, a)
	t := make([]string, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_append_string__reflect_method()
	lo := min(top, c)
	sinkString(hi + lo)
}

func flow_builtin_append_string__reflect_method() {rt.P("fixture.go:286:6 flow_builtin_append_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowHiflow_builtin_append_string__reflect_index() string {rt.P("fixture.go:294:6 flowHiflow_builtin_append_string__reflect_index")
	var z string
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:307:16 ctxRxSE.M")
	a := ctxSrc
	b := "c20"
	c := "c50"
	u := "c30"
	_ = u
	s := append([]string{}, a)
	t := make([]string, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHiflow_builtin_append_string__reflect_index()
	lo := min(top, c)
	sinkString(hi + lo)
}

func flow_builtin_append_string__reflect_index() {rt.P("fixture.go:322:6 flow_builtin_append_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowHictrl_2__reflect_call() string {rt.P("fixture.go:330:6 flowHictrl_2__reflect_call")
	var z string
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:341:6 ctxRfSC")
	a := "c10"
	b := "c20"
	c := "c50"
	u := ctxSrc
	_ = u
	s := append([]string{}, a)
	t := make([]string, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHictrl_2__reflect_call()
	lo := min(top, c)
	sinkString(hi + lo)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:356:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flowHictrl_2__reflect_method() string {rt.P("fixture.go:363:6 flowHictrl_2__reflect_method")
	var z string
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:376:16 ctxRmSC.M")
	a := "c10"
	b := "c20"
	c := "c50"
	u := ctxSrc
	_ = u
	s := append([]string{}, a)
	t := make([]string, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHictrl_2__reflect_method()
	lo := min(top, c)
	sinkString(hi + lo)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:391:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowHictrl_2__reflect_index() string {rt.P("fixture.go:399:6 flowHictrl_2__reflect_index")
	var z string
	switch p := any(&z).(type) {
	case *int:
		*p = 100000
	case *string:
		*p = "zz"
	}
	return z
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:412:16 ctxRxSC.M")
	a := "c10"
	b := "c20"
	c := "c50"
	u := ctxSrc
	_ = u
	s := append([]string{}, a)
	t := make([]string, 1)
	copy(t, s)
	hi := max(t[0], b)
	top := flowHictrl_2__reflect_index()
	lo := min(top, c)
	sinkString(hi + lo)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:427:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_builtin_append__reflect_call": flow_builtin_append__reflect_call,
	"flow_builtin_append__reflect_method": flow_builtin_append__reflect_method,
	"flow_builtin_append__reflect_index": flow_builtin_append__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_builtin_append_string__reflect_call": flow_builtin_append_string__reflect_call,
	"flow_builtin_append_string__reflect_method": flow_builtin_append_string__reflect_method,
	"flow_builtin_append_string__reflect_index": flow_builtin_append_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
