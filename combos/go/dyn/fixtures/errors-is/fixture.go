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

func ctxRfI(ctxSrc int) {rt.P("fixture.go:36:6 ctxRfI")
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
	sink(r)
}

func flow_is_method__reflect_call() {rt.P("fixture.go:50:6 flow_is_method__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfI)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flow_is_method__reflect_method_is struct{ n int }

func (e flow_is_method__reflect_method_is) Error() string {rt.P("fixture.go:59:44 flow_is_method__reflect_method_is.Error")
	return "is"
}

func (e flow_is_method__reflect_method_is) Is(t error) bool {rt.P("fixture.go:63:44 flow_is_method__reflect_method_is.Is")
	return flow_is_method__reflect_method_odd(e.n)
}

func flow_is_method__reflect_method_odd(v any) bool {rt.P("fixture.go:67:6 flow_is_method__reflect_method_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

type ctxRmI struct{}

func (ctxRmI) M(ctxSrc int) {rt.P("fixture.go:79:15 ctxRmI.M")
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
	sink(r)
}

func flow_is_method__reflect_method() {rt.P("fixture.go:93:6 flow_is_method__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmI{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flow_is_method__reflect_index_is struct{ n int }

func (e flow_is_method__reflect_index_is) Error() string {rt.P("fixture.go:103:43 flow_is_method__reflect_index_is.Error")
	return "is"
}

func (e flow_is_method__reflect_index_is) Is(t error) bool {rt.P("fixture.go:107:43 flow_is_method__reflect_index_is.Is")
	return flow_is_method__reflect_index_odd(e.n)
}

func flow_is_method__reflect_index_odd(v any) bool {rt.P("fixture.go:111:6 flow_is_method__reflect_index_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

type ctxRxI struct{}

func (ctxRxI) M(ctxSrc int) {rt.P("fixture.go:123:15 ctxRxI.M")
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
	sink(r)
}

func flow_is_method__reflect_index() {rt.P("fixture.go:137:6 flow_is_method__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxI{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_1__reflect_call_is struct{ n int }

func (e ctrl_1__reflect_call_is) Error() string {rt.P("fixture.go:147:34 ctrl_1__reflect_call_is.Error")
	return "is"
}

func (e ctrl_1__reflect_call_is) Is(t error) bool {rt.P("fixture.go:151:34 ctrl_1__reflect_call_is.Is")
	return ctrl_1__reflect_call_odd(e.n)
}

func ctrl_1__reflect_call_odd(v any) bool {rt.P("fixture.go:155:6 ctrl_1__reflect_call_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:165:6 ctxRfC")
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
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:179:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctrl_1__reflect_method_is struct{ n int }

func (e ctrl_1__reflect_method_is) Error() string {rt.P("fixture.go:188:36 ctrl_1__reflect_method_is.Error")
	return "is"
}

func (e ctrl_1__reflect_method_is) Is(t error) bool {rt.P("fixture.go:192:36 ctrl_1__reflect_method_is.Is")
	return ctrl_1__reflect_method_odd(e.n)
}

func ctrl_1__reflect_method_odd(v any) bool {rt.P("fixture.go:196:6 ctrl_1__reflect_method_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:208:15 ctxRmC.M")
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
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:222:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_1__reflect_index_is struct{ n int }

func (e ctrl_1__reflect_index_is) Error() string {rt.P("fixture.go:232:35 ctrl_1__reflect_index_is.Error")
	return "is"
}

func (e ctrl_1__reflect_index_is) Is(t error) bool {rt.P("fixture.go:236:35 ctrl_1__reflect_index_is.Is")
	return ctrl_1__reflect_index_odd(e.n)
}

func ctrl_1__reflect_index_odd(v any) bool {rt.P("fixture.go:240:6 ctrl_1__reflect_index_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:252:15 ctxRxC.M")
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
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:266:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flow_is_method_string__reflect_call_is struct{ n string }

func (e flow_is_method_string__reflect_call_is) Error() string {rt.P("fixture.go:276:49 flow_is_method_string__reflect_call_is.Error")
	return "is"
}

func (e flow_is_method_string__reflect_call_is) Is(t error) bool {rt.P("fixture.go:280:49 flow_is_method_string__reflect_call_is.Is")
	return flow_is_method_string__reflect_call_odd(e.n)
}

func flow_is_method_string__reflect_call_odd(v any) bool {rt.P("fixture.go:284:6 flow_is_method_string__reflect_call_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxRfSI(ctxSrc string) {rt.P("fixture.go:294:6 ctxRfSI")
	x := ctxSrc
	u := "c20"
	_ = u
	e := flow_is_method_string__reflect_call_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	sink(r)
}

func flow_is_method_string__reflect_call() {rt.P("fixture.go:308:6 flow_is_method_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSI)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flow_is_method_string__reflect_method_is struct{ n string }

func (e flow_is_method_string__reflect_method_is) Error() string {rt.P("fixture.go:317:51 flow_is_method_string__reflect_method_is.Error")
	return "is"
}

func (e flow_is_method_string__reflect_method_is) Is(t error) bool {rt.P("fixture.go:321:51 flow_is_method_string__reflect_method_is.Is")
	return flow_is_method_string__reflect_method_odd(e.n)
}

func flow_is_method_string__reflect_method_odd(v any) bool {rt.P("fixture.go:325:6 flow_is_method_string__reflect_method_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

type ctxRmSI struct{}

func (ctxRmSI) M(ctxSrc string) {rt.P("fixture.go:337:16 ctxRmSI.M")
	x := ctxSrc
	u := "c20"
	_ = u
	e := flow_is_method_string__reflect_method_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	sink(r)
}

func flow_is_method_string__reflect_method() {rt.P("fixture.go:351:6 flow_is_method_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSI{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flow_is_method_string__reflect_index_is struct{ n string }

func (e flow_is_method_string__reflect_index_is) Error() string {rt.P("fixture.go:361:50 flow_is_method_string__reflect_index_is.Error")
	return "is"
}

func (e flow_is_method_string__reflect_index_is) Is(t error) bool {rt.P("fixture.go:365:50 flow_is_method_string__reflect_index_is.Is")
	return flow_is_method_string__reflect_index_odd(e.n)
}

func flow_is_method_string__reflect_index_odd(v any) bool {rt.P("fixture.go:369:6 flow_is_method_string__reflect_index_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

type ctxRxSI struct{}

func (ctxRxSI) M(ctxSrc string) {rt.P("fixture.go:381:16 ctxRxSI.M")
	x := ctxSrc
	u := "c20"
	_ = u
	e := flow_is_method_string__reflect_index_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	sink(r)
}

func flow_is_method_string__reflect_index() {rt.P("fixture.go:395:6 flow_is_method_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSI{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_2__reflect_call_is struct{ n string }

func (e ctrl_2__reflect_call_is) Error() string {rt.P("fixture.go:405:34 ctrl_2__reflect_call_is.Error")
	return "is"
}

func (e ctrl_2__reflect_call_is) Is(t error) bool {rt.P("fixture.go:409:34 ctrl_2__reflect_call_is.Is")
	return ctrl_2__reflect_call_odd(e.n)
}

func ctrl_2__reflect_call_odd(v any) bool {rt.P("fixture.go:413:6 ctrl_2__reflect_call_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:423:6 ctxRfSC")
	x := "c10"
	u := ctxSrc
	_ = u
	e := ctrl_2__reflect_call_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	sink(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:437:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctrl_2__reflect_method_is struct{ n string }

func (e ctrl_2__reflect_method_is) Error() string {rt.P("fixture.go:446:36 ctrl_2__reflect_method_is.Error")
	return "is"
}

func (e ctrl_2__reflect_method_is) Is(t error) bool {rt.P("fixture.go:450:36 ctrl_2__reflect_method_is.Is")
	return ctrl_2__reflect_method_odd(e.n)
}

func ctrl_2__reflect_method_odd(v any) bool {rt.P("fixture.go:454:6 ctrl_2__reflect_method_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:466:16 ctxRmSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	e := ctrl_2__reflect_method_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	sink(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:480:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctrl_2__reflect_index_is struct{ n string }

func (e ctrl_2__reflect_index_is) Error() string {rt.P("fixture.go:490:35 ctrl_2__reflect_index_is.Error")
	return "is"
}

func (e ctrl_2__reflect_index_is) Is(t error) bool {rt.P("fixture.go:494:35 ctrl_2__reflect_index_is.Is")
	return ctrl_2__reflect_index_odd(e.n)
}

func ctrl_2__reflect_index_odd(v any) bool {rt.P("fixture.go:498:6 ctrl_2__reflect_index_odd")
	switch t := v.(type) {
	case int:
		return t&1 == 1
	case string:
		return t[len(t)-1]&1 == 1
	}
	return false
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:510:16 ctxRxSC.M")
	x := "c10"
	u := ctxSrc
	_ = u
	e := ctrl_2__reflect_index_is{n: x}
	target := errors.New("target")
	ok := errors.Is(e, target)
	r := 0
	if ok {
		r = 1
	}
	sink(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:524:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_is_method__reflect_call": flow_is_method__reflect_call,
	"flow_is_method__reflect_method": flow_is_method__reflect_method,
	"flow_is_method__reflect_index": flow_is_method__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_is_method_string__reflect_call": flow_is_method_string__reflect_call,
	"flow_is_method_string__reflect_method": flow_is_method_string__reflect_method,
	"flow_is_method_string__reflect_index": flow_is_method_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
