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
	x := 10
	f := func() int {rt.P("fixture.go:17:7 func-lit")
		return x
	}
	x = ctxSrc
	u := 30
	_ = u
	r := f()
	return r
}

func flow_capture_by_reference__reflect_call() {rt.P("fixture.go:27:6 flow_capture_by_reference__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:38:15 ctxRmE.M")
	x := 10
	f := func() int {rt.P("fixture.go:40:7 func-lit")
		return x
	}
	x = ctxSrc
	u := 30
	_ = u
	r := f()
	return r
}

func flow_capture_by_reference__reflect_method() {rt.P("fixture.go:50:6 flow_capture_by_reference__reflect_method")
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
	x := 10
	f := func() int {rt.P("fixture.go:64:7 func-lit")
		return x
	}
	x = ctxSrc
	u := 30
	_ = u
	r := f()
	return r
}

func flow_capture_by_reference__reflect_index() {rt.P("fixture.go:74:6 flow_capture_by_reference__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:84:6 ctxRfC")
	x := ctxSrc
	f := func() int {rt.P("fixture.go:86:7 func-lit")
		return x
	}
	x = 20
	u := 30
	_ = u
	r := f()
	return r
}

func ctrl_1__reflect_call() {rt.P("fixture.go:96:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:107:15 ctxRmC.M")
	x := ctxSrc
	f := func() int {rt.P("fixture.go:109:7 func-lit")
		return x
	}
	x = 20
	u := 30
	_ = u
	r := f()
	return r
}

func ctrl_1__reflect_method() {rt.P("fixture.go:119:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:131:15 ctxRxC.M")
	x := ctxSrc
	f := func() int {rt.P("fixture.go:133:7 func-lit")
		return x
	}
	x = 20
	u := 30
	_ = u
	r := f()
	return r
}

func ctrl_1__reflect_index() {rt.P("fixture.go:143:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_capture_by_reference__reflect_call": flow_capture_by_reference__reflect_call,
	"flow_capture_by_reference__reflect_method": flow_capture_by_reference__reflect_method,
	"flow_capture_by_reference__reflect_index": flow_capture_by_reference__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
