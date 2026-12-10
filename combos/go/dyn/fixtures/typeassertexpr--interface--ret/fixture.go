package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowGetter_flow_assert_interface__reflect_call interface{ get() int }

type flowG_flow_assert_interface__reflect_call struct{ n int }

func (g flowG_flow_assert_interface__reflect_call) get() int {rt.P("fixture.go:19:52 flowG_flow_assert_interface__reflect_call.get")
	return g.n
}

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:23:6 ctxRfE")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__reflect_call{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__reflect_call)
	r := -5
	if ok {
		r = s.get()
	}
	return r
}

func flow_assert_interface__reflect_call() {rt.P("fixture.go:36:6 flow_assert_interface__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowGetter_flow_assert_interface__reflect_method interface{ get() int }

type flowG_flow_assert_interface__reflect_method struct{ n int }

func (g flowG_flow_assert_interface__reflect_method) get() int {rt.P("fixture.go:49:54 flowG_flow_assert_interface__reflect_method.get")
	return g.n
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:55:15 ctxRmE.M")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__reflect_method{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__reflect_method)
	r := -5
	if ok {
		r = s.get()
	}
	return r
}

func flow_assert_interface__reflect_method() {rt.P("fixture.go:68:6 flow_assert_interface__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowGetter_flow_assert_interface__reflect_index interface{ get() int }

type flowG_flow_assert_interface__reflect_index struct{ n int }

func (g flowG_flow_assert_interface__reflect_index) get() int {rt.P("fixture.go:82:53 flowG_flow_assert_interface__reflect_index.get")
	return g.n
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:88:15 ctxRxE.M")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__reflect_index{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__reflect_index)
	r := -5
	if ok {
		r = s.get()
	}
	return r
}

func flow_assert_interface__reflect_index() {rt.P("fixture.go:101:6 flow_assert_interface__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowGetter_ctrl_1__reflect_call interface{ get() int }

type flowG_ctrl_1__reflect_call struct{ n int }

func (g flowG_ctrl_1__reflect_call) get() int {rt.P("fixture.go:115:37 flowG_ctrl_1__reflect_call.get")
	return g.n
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:119:6 ctxRfC")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__reflect_call{n: x}
	s, ok := i.(flowGetter_ctrl_1__reflect_call)
	r := -5
	if ok {
		r = s.get()
	}
	return r
}

func ctrl_1__reflect_call() {rt.P("fixture.go:132:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowGetter_ctrl_1__reflect_method interface{ get() int }

type flowG_ctrl_1__reflect_method struct{ n int }

func (g flowG_ctrl_1__reflect_method) get() int {rt.P("fixture.go:145:39 flowG_ctrl_1__reflect_method.get")
	return g.n
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:151:15 ctxRmC.M")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__reflect_method{n: x}
	s, ok := i.(flowGetter_ctrl_1__reflect_method)
	r := -5
	if ok {
		r = s.get()
	}
	return r
}

func ctrl_1__reflect_method() {rt.P("fixture.go:164:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowGetter_ctrl_1__reflect_index interface{ get() int }

type flowG_ctrl_1__reflect_index struct{ n int }

func (g flowG_ctrl_1__reflect_index) get() int {rt.P("fixture.go:178:38 flowG_ctrl_1__reflect_index.get")
	return g.n
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:184:15 ctxRxC.M")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__reflect_index{n: x}
	s, ok := i.(flowGetter_ctrl_1__reflect_index)
	r := -5
	if ok {
		r = s.get()
	}
	return r
}

func ctrl_1__reflect_index() {rt.P("fixture.go:197:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_assert_interface__reflect_call": flow_assert_interface__reflect_call,
	"flow_assert_interface__reflect_method": flow_assert_interface__reflect_method,
	"flow_assert_interface__reflect_index": flow_assert_interface__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
