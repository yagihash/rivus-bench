package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowCounter_flow_returned_capture__reflect_call(n int) func() int {rt.P("fixture.go:15:6 flowCounter_flow_returned_capture__reflect_call")
	return func() int {rt.P("fixture.go:16:9 func-lit")
		n += 0
		return n
	}
}

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:22:6 ctxRfE")
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__reflect_call(a)
	r := c()
	return r
}

func flow_returned_capture__reflect_call() {rt.P("fixture.go:31:6 flow_returned_capture__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flowCounter_flow_returned_capture__reflect_method(n int) func() int {rt.P("fixture.go:40:6 flowCounter_flow_returned_capture__reflect_method")
	return func() int {rt.P("fixture.go:41:9 func-lit")
		n += 0
		return n
	}
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:49:15 ctxRmE.M")
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__reflect_method(a)
	r := c()
	return r
}

func flow_returned_capture__reflect_method() {rt.P("fixture.go:58:6 flow_returned_capture__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flowCounter_flow_returned_capture__reflect_index(n int) func() int {rt.P("fixture.go:68:6 flowCounter_flow_returned_capture__reflect_index")
	return func() int {rt.P("fixture.go:69:9 func-lit")
		n += 0
		return n
	}
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:77:15 ctxRxE.M")
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__reflect_index(a)
	r := c()
	return r
}

func flow_returned_capture__reflect_index() {rt.P("fixture.go:86:6 flow_returned_capture__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flowCounter_ctrl_1__reflect_call(n int) func() int {rt.P("fixture.go:96:6 flowCounter_ctrl_1__reflect_call")
	return func() int {rt.P("fixture.go:97:9 func-lit")
		n += 0
		return n
	}
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:103:6 ctxRfC")
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__reflect_call(a)
	r := c()
	return r
}

func ctrl_1__reflect_call() {rt.P("fixture.go:112:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flowCounter_ctrl_1__reflect_method(n int) func() int {rt.P("fixture.go:121:6 flowCounter_ctrl_1__reflect_method")
	return func() int {rt.P("fixture.go:122:9 func-lit")
		n += 0
		return n
	}
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:130:15 ctxRmC.M")
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__reflect_method(a)
	r := c()
	return r
}

func ctrl_1__reflect_method() {rt.P("fixture.go:139:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flowCounter_ctrl_1__reflect_index(n int) func() int {rt.P("fixture.go:149:6 flowCounter_ctrl_1__reflect_index")
	return func() int {rt.P("fixture.go:150:9 func-lit")
		n += 0
		return n
	}
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:158:15 ctxRxC.M")
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__reflect_index(a)
	r := c()
	return r
}

func ctrl_1__reflect_index() {rt.P("fixture.go:167:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_returned_capture__reflect_call": flow_returned_capture__reflect_call,
	"flow_returned_capture__reflect_method": flow_returned_capture__reflect_method,
	"flow_returned_capture__reflect_index": flow_returned_capture__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
