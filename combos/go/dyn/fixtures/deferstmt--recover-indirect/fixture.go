package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_indirect_recover__reflect_call_try() any {rt.P("fixture.go:15:6 flow_indirect_recover__reflect_call_try")
	return recover()
}

func flow_indirect_recover__reflect_call_indirect(a int) (r int) {rt.P("fixture.go:19:6 flow_indirect_recover__reflect_call_indirect")
	defer func() {rt.P("fixture.go:20:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:24:8 func-lit")
		x := flow_indirect_recover__reflect_call_try()
		_ = x
	}()
	panic(a)
}

func ctxRfE(ctxSrc int) {rt.P("fixture.go:31:6 ctxRfE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__reflect_call_indirect(a)
	sink(r)
}

func flow_indirect_recover__reflect_call() {rt.P("fixture.go:39:6 flow_indirect_recover__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flow_indirect_recover__reflect_method_try() any {rt.P("fixture.go:46:6 flow_indirect_recover__reflect_method_try")
	return recover()
}

func flow_indirect_recover__reflect_method_indirect(a int) (r int) {rt.P("fixture.go:50:6 flow_indirect_recover__reflect_method_indirect")
	defer func() {rt.P("fixture.go:51:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:55:8 func-lit")
		x := flow_indirect_recover__reflect_method_try()
		_ = x
	}()
	panic(a)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:64:15 ctxRmE.M")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__reflect_method_indirect(a)
	sink(r)
}

func flow_indirect_recover__reflect_method() {rt.P("fixture.go:72:6 flow_indirect_recover__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_indirect_recover__reflect_index_try() any {rt.P("fixture.go:80:6 flow_indirect_recover__reflect_index_try")
	return recover()
}

func flow_indirect_recover__reflect_index_indirect(a int) (r int) {rt.P("fixture.go:84:6 flow_indirect_recover__reflect_index_indirect")
	defer func() {rt.P("fixture.go:85:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:89:8 func-lit")
		x := flow_indirect_recover__reflect_index_try()
		_ = x
	}()
	panic(a)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:98:15 ctxRxE.M")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__reflect_index_indirect(a)
	sink(r)
}

func flow_indirect_recover__reflect_index() {rt.P("fixture.go:106:6 flow_indirect_recover__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_1__reflect_call_try() any {rt.P("fixture.go:114:6 ctrl_1__reflect_call_try")
	return recover()
}

func ctrl_1__reflect_call_indirect(a int) (r int) {rt.P("fixture.go:118:6 ctrl_1__reflect_call_indirect")
	defer func() {rt.P("fixture.go:119:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:123:8 func-lit")
		x := ctrl_1__reflect_call_try()
		_ = x
	}()
	panic(a)
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:130:6 ctxRfC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__reflect_call_indirect(a)
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:138:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func ctrl_1__reflect_method_try() any {rt.P("fixture.go:145:6 ctrl_1__reflect_method_try")
	return recover()
}

func ctrl_1__reflect_method_indirect(a int) (r int) {rt.P("fixture.go:149:6 ctrl_1__reflect_method_indirect")
	defer func() {rt.P("fixture.go:150:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:154:8 func-lit")
		x := ctrl_1__reflect_method_try()
		_ = x
	}()
	panic(a)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:163:15 ctxRmC.M")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__reflect_method_indirect(a)
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:171:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_1__reflect_index_try() any {rt.P("fixture.go:179:6 ctrl_1__reflect_index_try")
	return recover()
}

func ctrl_1__reflect_index_indirect(a int) (r int) {rt.P("fixture.go:183:6 ctrl_1__reflect_index_indirect")
	defer func() {rt.P("fixture.go:184:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:188:8 func-lit")
		x := ctrl_1__reflect_index_try()
		_ = x
	}()
	panic(a)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:197:15 ctxRxC.M")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__reflect_index_indirect(a)
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:205:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_indirect_recover_string__reflect_call_try() any {rt.P("fixture.go:213:6 flow_indirect_recover_string__reflect_call_try")
	return recover()
}

func flow_indirect_recover_string__reflect_call_indirect(a string) (r string) {rt.P("fixture.go:217:6 flow_indirect_recover_string__reflect_call_indirect")
	defer func() {rt.P("fixture.go:218:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	defer func() {rt.P("fixture.go:222:8 func-lit")
		x := flow_indirect_recover_string__reflect_call_try()
		_ = x
	}()
	panic(a)
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:229:6 ctxRfSE")
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_indirect_recover_string__reflect_call_indirect(a)
	sinkString(r)
}

func flow_indirect_recover_string__reflect_call() {rt.P("fixture.go:237:6 flow_indirect_recover_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flow_indirect_recover_string__reflect_method_try() any {rt.P("fixture.go:244:6 flow_indirect_recover_string__reflect_method_try")
	return recover()
}

func flow_indirect_recover_string__reflect_method_indirect(a string) (r string) {rt.P("fixture.go:248:6 flow_indirect_recover_string__reflect_method_indirect")
	defer func() {rt.P("fixture.go:249:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	defer func() {rt.P("fixture.go:253:8 func-lit")
		x := flow_indirect_recover_string__reflect_method_try()
		_ = x
	}()
	panic(a)
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:262:16 ctxRmSE.M")
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_indirect_recover_string__reflect_method_indirect(a)
	sinkString(r)
}

func flow_indirect_recover_string__reflect_method() {rt.P("fixture.go:270:6 flow_indirect_recover_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_indirect_recover_string__reflect_index_try() any {rt.P("fixture.go:278:6 flow_indirect_recover_string__reflect_index_try")
	return recover()
}

func flow_indirect_recover_string__reflect_index_indirect(a string) (r string) {rt.P("fixture.go:282:6 flow_indirect_recover_string__reflect_index_indirect")
	defer func() {rt.P("fixture.go:283:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	defer func() {rt.P("fixture.go:287:8 func-lit")
		x := flow_indirect_recover_string__reflect_index_try()
		_ = x
	}()
	panic(a)
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:296:16 ctxRxSE.M")
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_indirect_recover_string__reflect_index_indirect(a)
	sinkString(r)
}

func flow_indirect_recover_string__reflect_index() {rt.P("fixture.go:304:6 flow_indirect_recover_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_2__reflect_call_try() any {rt.P("fixture.go:312:6 ctrl_2__reflect_call_try")
	return recover()
}

func ctrl_2__reflect_call_indirect(a string) (r string) {rt.P("fixture.go:316:6 ctrl_2__reflect_call_indirect")
	defer func() {rt.P("fixture.go:317:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	defer func() {rt.P("fixture.go:321:8 func-lit")
		x := ctrl_2__reflect_call_try()
		_ = x
	}()
	panic(a)
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:328:6 ctxRfSC")
	a := "c10"
	u := ctxSrc
	_ = u
	r := ctrl_2__reflect_call_indirect(a)
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:336:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func ctrl_2__reflect_method_try() any {rt.P("fixture.go:343:6 ctrl_2__reflect_method_try")
	return recover()
}

func ctrl_2__reflect_method_indirect(a string) (r string) {rt.P("fixture.go:347:6 ctrl_2__reflect_method_indirect")
	defer func() {rt.P("fixture.go:348:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	defer func() {rt.P("fixture.go:352:8 func-lit")
		x := ctrl_2__reflect_method_try()
		_ = x
	}()
	panic(a)
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:361:16 ctxRmSC.M")
	a := "c10"
	u := ctxSrc
	_ = u
	r := ctrl_2__reflect_method_indirect(a)
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:369:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_2__reflect_index_try() any {rt.P("fixture.go:377:6 ctrl_2__reflect_index_try")
	return recover()
}

func ctrl_2__reflect_index_indirect(a string) (r string) {rt.P("fixture.go:381:6 ctrl_2__reflect_index_indirect")
	defer func() {rt.P("fixture.go:382:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	defer func() {rt.P("fixture.go:386:8 func-lit")
		x := ctrl_2__reflect_index_try()
		_ = x
	}()
	panic(a)
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:395:16 ctxRxSC.M")
	a := "c10"
	u := ctxSrc
	_ = u
	r := ctrl_2__reflect_index_indirect(a)
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:403:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_indirect_recover__reflect_call": flow_indirect_recover__reflect_call,
	"flow_indirect_recover__reflect_method": flow_indirect_recover__reflect_method,
	"flow_indirect_recover__reflect_index": flow_indirect_recover__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_indirect_recover_string__reflect_call": flow_indirect_recover_string__reflect_call,
	"flow_indirect_recover_string__reflect_method": flow_indirect_recover_string__reflect_method,
	"flow_indirect_recover_string__reflect_index": flow_indirect_recover_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
