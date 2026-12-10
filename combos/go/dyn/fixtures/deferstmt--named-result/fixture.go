package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_defer_result__reflect_call_named(a int) (r int) {rt.P("fixture.go:15:6 flow_defer_result__reflect_call_named")
	defer func() {rt.P("fixture.go:16:8 func-lit")
		r += a
	}()
	return 0
}

func ctxRfE(ctxSrc int) {rt.P("fixture.go:22:6 ctxRfE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__reflect_call_named(a)
	sink(r)
}

func flow_defer_result__reflect_call() {rt.P("fixture.go:30:6 flow_defer_result__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flow_defer_result__reflect_method_named(a int) (r int) {rt.P("fixture.go:37:6 flow_defer_result__reflect_method_named")
	defer func() {rt.P("fixture.go:38:8 func-lit")
		r += a
	}()
	return 0
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:46:15 ctxRmE.M")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__reflect_method_named(a)
	sink(r)
}

func flow_defer_result__reflect_method() {rt.P("fixture.go:54:6 flow_defer_result__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_defer_result__reflect_index_named(a int) (r int) {rt.P("fixture.go:62:6 flow_defer_result__reflect_index_named")
	defer func() {rt.P("fixture.go:63:8 func-lit")
		r += a
	}()
	return 0
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:71:15 ctxRxE.M")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__reflect_index_named(a)
	sink(r)
}

func flow_defer_result__reflect_index() {rt.P("fixture.go:79:6 flow_defer_result__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_1__reflect_call_named(a int) (r int) {rt.P("fixture.go:87:6 ctrl_1__reflect_call_named")
	defer func() {rt.P("fixture.go:88:8 func-lit")
		r += a
	}()
	return 0
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:94:6 ctxRfC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__reflect_call_named(a)
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:102:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func ctrl_1__reflect_method_named(a int) (r int) {rt.P("fixture.go:109:6 ctrl_1__reflect_method_named")
	defer func() {rt.P("fixture.go:110:8 func-lit")
		r += a
	}()
	return 0
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:118:15 ctxRmC.M")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__reflect_method_named(a)
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:126:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_1__reflect_index_named(a int) (r int) {rt.P("fixture.go:134:6 ctrl_1__reflect_index_named")
	defer func() {rt.P("fixture.go:135:8 func-lit")
		r += a
	}()
	return 0
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:143:15 ctxRxC.M")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__reflect_index_named(a)
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:151:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_defer_result_string__reflect_call_named(a string) (r string) {rt.P("fixture.go:159:6 flow_defer_result_string__reflect_call_named")
	defer func() {rt.P("fixture.go:160:8 func-lit")
		r += a
	}()
	return ""
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:166:6 ctxRfSE")
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_defer_result_string__reflect_call_named(a)
	sinkString(r)
}

func flow_defer_result_string__reflect_call() {rt.P("fixture.go:174:6 flow_defer_result_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flow_defer_result_string__reflect_method_named(a string) (r string) {rt.P("fixture.go:181:6 flow_defer_result_string__reflect_method_named")
	defer func() {rt.P("fixture.go:182:8 func-lit")
		r += a
	}()
	return ""
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:190:16 ctxRmSE.M")
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_defer_result_string__reflect_method_named(a)
	sinkString(r)
}

func flow_defer_result_string__reflect_method() {rt.P("fixture.go:198:6 flow_defer_result_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_defer_result_string__reflect_index_named(a string) (r string) {rt.P("fixture.go:206:6 flow_defer_result_string__reflect_index_named")
	defer func() {rt.P("fixture.go:207:8 func-lit")
		r += a
	}()
	return ""
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:215:16 ctxRxSE.M")
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_defer_result_string__reflect_index_named(a)
	sinkString(r)
}

func flow_defer_result_string__reflect_index() {rt.P("fixture.go:223:6 flow_defer_result_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_2__reflect_call_named(a string) (r string) {rt.P("fixture.go:231:6 ctrl_2__reflect_call_named")
	defer func() {rt.P("fixture.go:232:8 func-lit")
		r += a
	}()
	return ""
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:238:6 ctxRfSC")
	a := "c10"
	u := ctxSrc
	_ = u
	r := ctrl_2__reflect_call_named(a)
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:246:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func ctrl_2__reflect_method_named(a string) (r string) {rt.P("fixture.go:253:6 ctrl_2__reflect_method_named")
	defer func() {rt.P("fixture.go:254:8 func-lit")
		r += a
	}()
	return ""
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:262:16 ctxRmSC.M")
	a := "c10"
	u := ctxSrc
	_ = u
	r := ctrl_2__reflect_method_named(a)
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:270:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_2__reflect_index_named(a string) (r string) {rt.P("fixture.go:278:6 ctrl_2__reflect_index_named")
	defer func() {rt.P("fixture.go:279:8 func-lit")
		r += a
	}()
	return ""
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:287:16 ctxRxSC.M")
	a := "c10"
	u := ctxSrc
	_ = u
	r := ctrl_2__reflect_index_named(a)
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:295:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_defer_result__reflect_call": flow_defer_result__reflect_call,
	"flow_defer_result__reflect_method": flow_defer_result__reflect_method,
	"flow_defer_result__reflect_index": flow_defer_result__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_defer_result_string__reflect_call": flow_defer_result_string__reflect_call,
	"flow_defer_result_string__reflect_method": flow_defer_result_string__reflect_method,
	"flow_defer_result_string__reflect_index": flow_defer_result_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
