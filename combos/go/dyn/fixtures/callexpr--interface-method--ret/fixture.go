package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowAdderflow_iface_receiver__reflect_call interface{ add(n int) int }

type flowImplflow_iface_receiver__reflect_call struct{ base int }

func (a flowImplflow_iface_receiver__reflect_call) add(n int) int {rt.P("fixture.go:19:52 flowImplflow_iface_receiver__reflect_call.add")
	return a.base + n
}

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:23:6 ctxRfE")
	var s flowAdderflow_iface_receiver__reflect_call = flowImplflow_iface_receiver__reflect_call{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	return r
}

func flow_iface_receiver__reflect_call() {rt.P("fixture.go:32:6 flow_iface_receiver__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowAdderflow_iface_receiver__reflect_method interface{ add(n int) int }

type flowImplflow_iface_receiver__reflect_method struct{ base int }

func (a flowImplflow_iface_receiver__reflect_method) add(n int) int {rt.P("fixture.go:45:54 flowImplflow_iface_receiver__reflect_method.add")
	return a.base + n
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:51:15 ctxRmE.M")
	var s flowAdderflow_iface_receiver__reflect_method = flowImplflow_iface_receiver__reflect_method{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	return r
}

func flow_iface_receiver__reflect_method() {rt.P("fixture.go:60:6 flow_iface_receiver__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowAdderflow_iface_receiver__reflect_index interface{ add(n int) int }

type flowImplflow_iface_receiver__reflect_index struct{ base int }

func (a flowImplflow_iface_receiver__reflect_index) add(n int) int {rt.P("fixture.go:74:53 flowImplflow_iface_receiver__reflect_index.add")
	return a.base + n
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:80:15 ctxRxE.M")
	var s flowAdderflow_iface_receiver__reflect_index = flowImplflow_iface_receiver__reflect_index{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	return r
}

func flow_iface_receiver__reflect_index() {rt.P("fixture.go:89:6 flow_iface_receiver__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowAdderctrl_1__reflect_call interface{ add(n int) int }

type flowImplctrl_1__reflect_call struct{ base int }

func (a flowImplctrl_1__reflect_call) add(n int) int {rt.P("fixture.go:103:39 flowImplctrl_1__reflect_call.add")
	return a.base + n
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:107:6 ctxRfC")
	var s flowAdderctrl_1__reflect_call = flowImplctrl_1__reflect_call{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	return r
}

func ctrl_1__reflect_call() {rt.P("fixture.go:116:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowAdderctrl_1__reflect_method interface{ add(n int) int }

type flowImplctrl_1__reflect_method struct{ base int }

func (a flowImplctrl_1__reflect_method) add(n int) int {rt.P("fixture.go:129:41 flowImplctrl_1__reflect_method.add")
	return a.base + n
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:135:15 ctxRmC.M")
	var s flowAdderctrl_1__reflect_method = flowImplctrl_1__reflect_method{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	return r
}

func ctrl_1__reflect_method() {rt.P("fixture.go:144:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowAdderctrl_1__reflect_index interface{ add(n int) int }

type flowImplctrl_1__reflect_index struct{ base int }

func (a flowImplctrl_1__reflect_index) add(n int) int {rt.P("fixture.go:158:40 flowImplctrl_1__reflect_index.add")
	return a.base + n
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:164:15 ctxRxC.M")
	var s flowAdderctrl_1__reflect_index = flowImplctrl_1__reflect_index{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	return r
}

func ctrl_1__reflect_index() {rt.P("fixture.go:173:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_iface_receiver__reflect_call": flow_iface_receiver__reflect_call,
	"flow_iface_receiver__reflect_method": flow_iface_receiver__reflect_method,
	"flow_iface_receiver__reflect_index": flow_iface_receiver__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
