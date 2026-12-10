package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_param_call__reflect_call_apply(f func(int) int, n int) int {rt.P("fixture.go:15:6 flow_param_call__reflect_call_apply")
	return f(n)
}

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:19:6 ctxRfE")
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:23:7 func-lit")
		return n
	}
	r := flow_param_call__reflect_call_apply(f, x)
	return r
}

func flow_param_call__reflect_call() {rt.P("fixture.go:30:6 flow_param_call__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flow_param_call__reflect_method_apply(f func(int) int, n int) int {rt.P("fixture.go:39:6 flow_param_call__reflect_method_apply")
	return f(n)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:45:15 ctxRmE.M")
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:49:7 func-lit")
		return n
	}
	r := flow_param_call__reflect_method_apply(f, x)
	return r
}

func flow_param_call__reflect_method() {rt.P("fixture.go:56:6 flow_param_call__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flow_param_call__reflect_index_apply(f func(int) int, n int) int {rt.P("fixture.go:66:6 flow_param_call__reflect_index_apply")
	return f(n)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:72:15 ctxRxE.M")
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:76:7 func-lit")
		return n
	}
	r := flow_param_call__reflect_index_apply(f, x)
	return r
}

func flow_param_call__reflect_index() {rt.P("fixture.go:83:6 flow_param_call__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctrl_1__reflect_call_apply(f func(int) int, n int) int {rt.P("fixture.go:93:6 ctrl_1__reflect_call_apply")
	return f(n)
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:97:6 ctxRfC")
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("fixture.go:101:7 func-lit")
		return n
	}
	r := ctrl_1__reflect_call_apply(f, x)
	return r
}

func ctrl_1__reflect_call() {rt.P("fixture.go:108:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctrl_1__reflect_method_apply(f func(int) int, n int) int {rt.P("fixture.go:117:6 ctrl_1__reflect_method_apply")
	return f(n)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:123:15 ctxRmC.M")
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("fixture.go:127:7 func-lit")
		return n
	}
	r := ctrl_1__reflect_method_apply(f, x)
	return r
}

func ctrl_1__reflect_method() {rt.P("fixture.go:134:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctrl_1__reflect_index_apply(f func(int) int, n int) int {rt.P("fixture.go:144:6 ctrl_1__reflect_index_apply")
	return f(n)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:150:15 ctxRxC.M")
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("fixture.go:154:7 func-lit")
		return n
	}
	r := ctrl_1__reflect_index_apply(f, x)
	return r
}

func ctrl_1__reflect_index() {rt.P("fixture.go:161:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_param_call__reflect_call": flow_param_call__reflect_call,
	"flow_param_call__reflect_method": flow_param_call__reflect_method,
	"flow_param_call__reflect_index": flow_param_call__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
