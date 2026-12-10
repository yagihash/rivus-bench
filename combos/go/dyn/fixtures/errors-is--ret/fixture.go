package main

import (
	"errors"
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:10:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_is_method__reflect_call_is struct{ n int }

func (e flow_is_method__reflect_call_is) Error() string {rt.P("fixture.go:18:42 flow_is_method__reflect_call_is.Error")
	return "is"
}

func (e flow_is_method__reflect_call_is) Is(t error) bool {rt.P("fixture.go:22:42 flow_is_method__reflect_call_is.Is")
	return flow_is_method__reflect_call_odd(e.n)
}

func flow_is_method__reflect_call_odd(v any) bool {rt.P("fixture.go:26:6 flow_is_method__reflect_call_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxRfI(ctxSrc int) int {rt.P("fixture.go:36:6 ctxRfI")
	x := ctxSrc
	u := 20
	_ = u
	e := flow_is_method__reflect_call_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	return r
}

func flow_is_method__reflect_call() {rt.P("fixture.go:50:6 flow_is_method__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfI)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flow_is_method__reflect_method_is struct{ n int }

func (e flow_is_method__reflect_method_is) Error() string {rt.P("fixture.go:61:44 flow_is_method__reflect_method_is.Error")
	return "is"
}

func (e flow_is_method__reflect_method_is) Is(t error) bool {rt.P("fixture.go:65:44 flow_is_method__reflect_method_is.Is")
	return flow_is_method__reflect_method_odd(e.n)
}

func flow_is_method__reflect_method_odd(v any) bool {rt.P("fixture.go:69:6 flow_is_method__reflect_method_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

type ctxRmI struct{}

func (ctxRmI) M(ctxSrc int) int {rt.P("fixture.go:81:15 ctxRmI.M")
	x := ctxSrc
	u := 20
	_ = u
	e := flow_is_method__reflect_method_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	return r
}

func flow_is_method__reflect_method() {rt.P("fixture.go:95:6 flow_is_method__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmI{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flow_is_method__reflect_index_is struct{ n int }

func (e flow_is_method__reflect_index_is) Error() string {rt.P("fixture.go:107:43 flow_is_method__reflect_index_is.Error")
	return "is"
}

func (e flow_is_method__reflect_index_is) Is(t error) bool {rt.P("fixture.go:111:43 flow_is_method__reflect_index_is.Is")
	return flow_is_method__reflect_index_odd(e.n)
}

func flow_is_method__reflect_index_odd(v any) bool {rt.P("fixture.go:115:6 flow_is_method__reflect_index_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

type ctxRxI struct{}

func (ctxRxI) M(ctxSrc int) int {rt.P("fixture.go:127:15 ctxRxI.M")
	x := ctxSrc
	u := 20
	_ = u
	e := flow_is_method__reflect_index_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	return r
}

func flow_is_method__reflect_index() {rt.P("fixture.go:141:6 flow_is_method__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxI{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctrl_1__reflect_call_is struct{ n int }

func (e ctrl_1__reflect_call_is) Error() string {rt.P("fixture.go:153:34 ctrl_1__reflect_call_is.Error")
	return "is"
}

func (e ctrl_1__reflect_call_is) Is(t error) bool {rt.P("fixture.go:157:34 ctrl_1__reflect_call_is.Is")
	return ctrl_1__reflect_call_odd(e.n)
}

func ctrl_1__reflect_call_odd(v any) bool {rt.P("fixture.go:161:6 ctrl_1__reflect_call_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:171:6 ctxRfC")
	x := 10
	u := ctxSrc
	_ = u
	e := ctrl_1__reflect_call_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	return r
}

func ctrl_1__reflect_call() {rt.P("fixture.go:185:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctrl_1__reflect_method_is struct{ n int }

func (e ctrl_1__reflect_method_is) Error() string {rt.P("fixture.go:196:36 ctrl_1__reflect_method_is.Error")
	return "is"
}

func (e ctrl_1__reflect_method_is) Is(t error) bool {rt.P("fixture.go:200:36 ctrl_1__reflect_method_is.Is")
	return ctrl_1__reflect_method_odd(e.n)
}

func ctrl_1__reflect_method_odd(v any) bool {rt.P("fixture.go:204:6 ctrl_1__reflect_method_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:216:15 ctxRmC.M")
	x := 10
	u := ctxSrc
	_ = u
	e := ctrl_1__reflect_method_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	return r
}

func ctrl_1__reflect_method() {rt.P("fixture.go:230:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctrl_1__reflect_index_is struct{ n int }

func (e ctrl_1__reflect_index_is) Error() string {rt.P("fixture.go:242:35 ctrl_1__reflect_index_is.Error")
	return "is"
}

func (e ctrl_1__reflect_index_is) Is(t error) bool {rt.P("fixture.go:246:35 ctrl_1__reflect_index_is.Is")
	return ctrl_1__reflect_index_odd(e.n)
}

func ctrl_1__reflect_index_odd(v any) bool {rt.P("fixture.go:250:6 ctrl_1__reflect_index_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:262:15 ctxRxC.M")
	x := 10
	u := ctxSrc
	_ = u
	e := ctrl_1__reflect_index_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	return r
}

func ctrl_1__reflect_index() {rt.P("fixture.go:276:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_is_method__reflect_call": flow_is_method__reflect_call,
	"flow_is_method__reflect_method": flow_is_method__reflect_method,
	"flow_is_method__reflect_index": flow_is_method__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
