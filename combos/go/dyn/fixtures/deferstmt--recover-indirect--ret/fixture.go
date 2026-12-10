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

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:31:6 ctxRfE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__reflect_call_indirect(a)
	return r
}

func flow_indirect_recover__reflect_call() {rt.P("fixture.go:39:6 flow_indirect_recover__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flow_indirect_recover__reflect_method_try() any {rt.P("fixture.go:48:6 flow_indirect_recover__reflect_method_try")
	return recover()
}

func flow_indirect_recover__reflect_method_indirect(a int) (r int) {rt.P("fixture.go:52:6 flow_indirect_recover__reflect_method_indirect")
	defer func() {rt.P("fixture.go:53:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:57:8 func-lit")
		x := flow_indirect_recover__reflect_method_try()
		_ = x
	}()
	panic(a)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:66:15 ctxRmE.M")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__reflect_method_indirect(a)
	return r
}

func flow_indirect_recover__reflect_method() {rt.P("fixture.go:74:6 flow_indirect_recover__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flow_indirect_recover__reflect_index_try() any {rt.P("fixture.go:84:6 flow_indirect_recover__reflect_index_try")
	return recover()
}

func flow_indirect_recover__reflect_index_indirect(a int) (r int) {rt.P("fixture.go:88:6 flow_indirect_recover__reflect_index_indirect")
	defer func() {rt.P("fixture.go:89:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:93:8 func-lit")
		x := flow_indirect_recover__reflect_index_try()
		_ = x
	}()
	panic(a)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:102:15 ctxRxE.M")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__reflect_index_indirect(a)
	return r
}

func flow_indirect_recover__reflect_index() {rt.P("fixture.go:110:6 flow_indirect_recover__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctrl_1__reflect_call_try() any {rt.P("fixture.go:120:6 ctrl_1__reflect_call_try")
	return recover()
}

func ctrl_1__reflect_call_indirect(a int) (r int) {rt.P("fixture.go:124:6 ctrl_1__reflect_call_indirect")
	defer func() {rt.P("fixture.go:125:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:129:8 func-lit")
		x := ctrl_1__reflect_call_try()
		_ = x
	}()
	panic(a)
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:136:6 ctxRfC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__reflect_call_indirect(a)
	return r
}

func ctrl_1__reflect_call() {rt.P("fixture.go:144:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctrl_1__reflect_method_try() any {rt.P("fixture.go:153:6 ctrl_1__reflect_method_try")
	return recover()
}

func ctrl_1__reflect_method_indirect(a int) (r int) {rt.P("fixture.go:157:6 ctrl_1__reflect_method_indirect")
	defer func() {rt.P("fixture.go:158:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:162:8 func-lit")
		x := ctrl_1__reflect_method_try()
		_ = x
	}()
	panic(a)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:171:15 ctxRmC.M")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__reflect_method_indirect(a)
	return r
}

func ctrl_1__reflect_method() {rt.P("fixture.go:179:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctrl_1__reflect_index_try() any {rt.P("fixture.go:189:6 ctrl_1__reflect_index_try")
	return recover()
}

func ctrl_1__reflect_index_indirect(a int) (r int) {rt.P("fixture.go:193:6 ctrl_1__reflect_index_indirect")
	defer func() {rt.P("fixture.go:194:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:198:8 func-lit")
		x := ctrl_1__reflect_index_try()
		_ = x
	}()
	panic(a)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:207:15 ctxRxC.M")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__reflect_index_indirect(a)
	return r
}

func ctrl_1__reflect_index() {rt.P("fixture.go:215:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_indirect_recover__reflect_call": flow_indirect_recover__reflect_call,
	"flow_indirect_recover__reflect_method": flow_indirect_recover__reflect_method,
	"flow_indirect_recover__reflect_index": flow_indirect_recover__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
