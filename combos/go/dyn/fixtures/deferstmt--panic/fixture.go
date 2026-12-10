package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_panic_value__reflect_call_recover(a int) (r int) {rt.P("fixture.go:15:6 flow_panic_value__reflect_call_recover")
	defer func() {rt.P("fixture.go:16:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctxRfE(ctxSrc int) {rt.P("fixture.go:23:6 ctxRfE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__reflect_call_recover(a)
	sink(r)
}

func flow_panic_value__reflect_call() {rt.P("fixture.go:31:6 flow_panic_value__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flow_panic_value__reflect_method_recover(a int) (r int) {rt.P("fixture.go:38:6 flow_panic_value__reflect_method_recover")
	defer func() {rt.P("fixture.go:39:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:48:15 ctxRmE.M")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__reflect_method_recover(a)
	sink(r)
}

func flow_panic_value__reflect_method() {rt.P("fixture.go:56:6 flow_panic_value__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_panic_value__reflect_index_recover(a int) (r int) {rt.P("fixture.go:64:6 flow_panic_value__reflect_index_recover")
	defer func() {rt.P("fixture.go:65:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:74:15 ctxRxE.M")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__reflect_index_recover(a)
	sink(r)
}

func flow_panic_value__reflect_index() {rt.P("fixture.go:82:6 flow_panic_value__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_1__reflect_call_recover(a int) (r int) {rt.P("fixture.go:90:6 ctrl_1__reflect_call_recover")
	defer func() {rt.P("fixture.go:91:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:98:6 ctxRfC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__reflect_call_recover(a)
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:106:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func ctrl_1__reflect_method_recover(a int) (r int) {rt.P("fixture.go:113:6 ctrl_1__reflect_method_recover")
	defer func() {rt.P("fixture.go:114:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:123:15 ctxRmC.M")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__reflect_method_recover(a)
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:131:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_1__reflect_index_recover(a int) (r int) {rt.P("fixture.go:139:6 ctrl_1__reflect_index_recover")
	defer func() {rt.P("fixture.go:140:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:149:15 ctxRxC.M")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__reflect_index_recover(a)
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:157:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_panic_value_string__reflect_call_recover(a string) (r string) {rt.P("fixture.go:165:6 flow_panic_value_string__reflect_call_recover")
	defer func() {rt.P("fixture.go:166:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	panic(a)
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:173:6 ctxRfSE")
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_panic_value_string__reflect_call_recover(a)
	sinkString(r)
}

func flow_panic_value_string__reflect_call() {rt.P("fixture.go:181:6 flow_panic_value_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flow_panic_value_string__reflect_method_recover(a string) (r string) {rt.P("fixture.go:188:6 flow_panic_value_string__reflect_method_recover")
	defer func() {rt.P("fixture.go:189:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	panic(a)
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:198:16 ctxRmSE.M")
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_panic_value_string__reflect_method_recover(a)
	sinkString(r)
}

func flow_panic_value_string__reflect_method() {rt.P("fixture.go:206:6 flow_panic_value_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_panic_value_string__reflect_index_recover(a string) (r string) {rt.P("fixture.go:214:6 flow_panic_value_string__reflect_index_recover")
	defer func() {rt.P("fixture.go:215:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	panic(a)
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:224:16 ctxRxSE.M")
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_panic_value_string__reflect_index_recover(a)
	sinkString(r)
}

func flow_panic_value_string__reflect_index() {rt.P("fixture.go:232:6 flow_panic_value_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_2__reflect_call_recover(a string) (r string) {rt.P("fixture.go:240:6 ctrl_2__reflect_call_recover")
	defer func() {rt.P("fixture.go:241:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	panic(a)
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:248:6 ctxRfSC")
	a := "c10"
	u := ctxSrc
	_ = u
	r := ctrl_2__reflect_call_recover(a)
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:256:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func ctrl_2__reflect_method_recover(a string) (r string) {rt.P("fixture.go:263:6 ctrl_2__reflect_method_recover")
	defer func() {rt.P("fixture.go:264:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	panic(a)
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:273:16 ctxRmSC.M")
	a := "c10"
	u := ctxSrc
	_ = u
	r := ctrl_2__reflect_method_recover(a)
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:281:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_2__reflect_index_recover(a string) (r string) {rt.P("fixture.go:289:6 ctrl_2__reflect_index_recover")
	defer func() {rt.P("fixture.go:290:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	panic(a)
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:299:16 ctxRxSC.M")
	a := "c10"
	u := ctxSrc
	_ = u
	r := ctrl_2__reflect_index_recover(a)
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:307:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_panic_value__reflect_call": flow_panic_value__reflect_call,
	"flow_panic_value__reflect_method": flow_panic_value__reflect_method,
	"flow_panic_value__reflect_index": flow_panic_value__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_panic_value_string__reflect_call": flow_panic_value_string__reflect_call,
	"flow_panic_value_string__reflect_method": flow_panic_value_string__reflect_method,
	"flow_panic_value_string__reflect_index": flow_panic_value_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
