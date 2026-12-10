package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_dynamic_first__reflect_call_get interface{ get() int }

type flow_dynamic_first__reflect_call_x struct{ n int }

func (x flow_dynamic_first__reflect_call_x) get() int {rt.P("fixture.go:19:45 flow_dynamic_first__reflect_call_x.get")
	return x.n
}

type flow_dynamic_first__reflect_call_y struct{ n int }

func (y flow_dynamic_first__reflect_call_y) get() int {rt.P("fixture.go:25:45 flow_dynamic_first__reflect_call_y.get")
	return y.n + -5
}

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:29:6 ctxRfE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	var i flow_dynamic_first__reflect_call_get = flow_dynamic_first__reflect_call_x{n: x}
	if rt.D() {
		i = flow_dynamic_first__reflect_call_y{n: y}
	}
	r := i.get()
	return r
}

func flow_dynamic_first__reflect_call() {rt.P("fixture.go:42:6 flow_dynamic_first__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flow_dynamic_first__reflect_method_get interface{ get() int }

type flow_dynamic_first__reflect_method_x struct{ n int }

func (x flow_dynamic_first__reflect_method_x) get() int {rt.P("fixture.go:55:47 flow_dynamic_first__reflect_method_x.get")
	return x.n
}

type flow_dynamic_first__reflect_method_y struct{ n int }

func (y flow_dynamic_first__reflect_method_y) get() int {rt.P("fixture.go:61:47 flow_dynamic_first__reflect_method_y.get")
	return y.n + -5
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:67:15 ctxRmE.M")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	var i flow_dynamic_first__reflect_method_get = flow_dynamic_first__reflect_method_x{n: x}
	if rt.D() {
		i = flow_dynamic_first__reflect_method_y{n: y}
	}
	r := i.get()
	return r
}

func flow_dynamic_first__reflect_method() {rt.P("fixture.go:80:6 flow_dynamic_first__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flow_dynamic_first__reflect_index_get interface{ get() int }

type flow_dynamic_first__reflect_index_x struct{ n int }

func (x flow_dynamic_first__reflect_index_x) get() int {rt.P("fixture.go:94:46 flow_dynamic_first__reflect_index_x.get")
	return x.n
}

type flow_dynamic_first__reflect_index_y struct{ n int }

func (y flow_dynamic_first__reflect_index_y) get() int {rt.P("fixture.go:100:46 flow_dynamic_first__reflect_index_y.get")
	return y.n + -5
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:106:15 ctxRxE.M")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	var i flow_dynamic_first__reflect_index_get = flow_dynamic_first__reflect_index_x{n: x}
	if rt.D() {
		i = flow_dynamic_first__reflect_index_y{n: y}
	}
	r := i.get()
	return r
}

func flow_dynamic_first__reflect_index() {rt.P("fixture.go:119:6 flow_dynamic_first__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctrl_1__reflect_call_get interface{ get() int }

type ctrl_1__reflect_call_x struct{ n int }

func (x ctrl_1__reflect_call_x) get() int {rt.P("fixture.go:133:33 ctrl_1__reflect_call_x.get")
	return x.n
}

type ctrl_1__reflect_call_y struct{ n int }

func (y ctrl_1__reflect_call_y) get() int {rt.P("fixture.go:139:33 ctrl_1__reflect_call_y.get")
	return y.n + -5
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:143:6 ctxRfC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	var i ctrl_1__reflect_call_get = ctrl_1__reflect_call_x{n: x}
	if rt.D() {
		i = ctrl_1__reflect_call_y{n: y}
	}
	r := i.get()
	return r
}

func ctrl_1__reflect_call() {rt.P("fixture.go:156:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctrl_1__reflect_method_get interface{ get() int }

type ctrl_1__reflect_method_x struct{ n int }

func (x ctrl_1__reflect_method_x) get() int {rt.P("fixture.go:169:35 ctrl_1__reflect_method_x.get")
	return x.n
}

type ctrl_1__reflect_method_y struct{ n int }

func (y ctrl_1__reflect_method_y) get() int {rt.P("fixture.go:175:35 ctrl_1__reflect_method_y.get")
	return y.n + -5
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:181:15 ctxRmC.M")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	var i ctrl_1__reflect_method_get = ctrl_1__reflect_method_x{n: x}
	if rt.D() {
		i = ctrl_1__reflect_method_y{n: y}
	}
	r := i.get()
	return r
}

func ctrl_1__reflect_method() {rt.P("fixture.go:194:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctrl_1__reflect_index_get interface{ get() int }

type ctrl_1__reflect_index_x struct{ n int }

func (x ctrl_1__reflect_index_x) get() int {rt.P("fixture.go:208:34 ctrl_1__reflect_index_x.get")
	return x.n
}

type ctrl_1__reflect_index_y struct{ n int }

func (y ctrl_1__reflect_index_y) get() int {rt.P("fixture.go:214:34 ctrl_1__reflect_index_y.get")
	return y.n + -5
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:220:15 ctxRxC.M")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	var i ctrl_1__reflect_index_get = ctrl_1__reflect_index_x{n: x}
	if rt.D() {
		i = ctrl_1__reflect_index_y{n: y}
	}
	r := i.get()
	return r
}

func ctrl_1__reflect_index() {rt.P("fixture.go:233:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_dynamic_first__reflect_call": flow_dynamic_first__reflect_call,
	"flow_dynamic_first__reflect_method": flow_dynamic_first__reflect_method,
	"flow_dynamic_first__reflect_index": flow_dynamic_first__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
