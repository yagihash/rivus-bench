package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowPtr_flow_receiver_keep__reflect_call struct{ n int }

func (c *flowPtr_flow_receiver_keep__reflect_call) set(v int) {rt.P("fixture.go:17:52 flowPtr_flow_receiver_keep__reflect_call.set")
	c.n = v
}

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:21:6 ctxRfE")
	c := flowPtr_flow_receiver_keep__reflect_call{n: ctxSrc}
	v := 20
	u := 30
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	return r
}

func flow_receiver_keep__reflect_call() {rt.P("fixture.go:33:6 flow_receiver_keep__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowPtr_flow_receiver_keep__reflect_method struct{ n int }

func (c *flowPtr_flow_receiver_keep__reflect_method) set(v int) {rt.P("fixture.go:44:54 flowPtr_flow_receiver_keep__reflect_method.set")
	c.n = v
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:50:15 ctxRmE.M")
	c := flowPtr_flow_receiver_keep__reflect_method{n: ctxSrc}
	v := 20
	u := 30
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	return r
}

func flow_receiver_keep__reflect_method() {rt.P("fixture.go:62:6 flow_receiver_keep__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowPtr_flow_receiver_keep__reflect_index struct{ n int }

func (c *flowPtr_flow_receiver_keep__reflect_index) set(v int) {rt.P("fixture.go:74:53 flowPtr_flow_receiver_keep__reflect_index.set")
	c.n = v
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:80:15 ctxRxE.M")
	c := flowPtr_flow_receiver_keep__reflect_index{n: ctxSrc}
	v := 20
	u := 30
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	return r
}

func flow_receiver_keep__reflect_index() {rt.P("fixture.go:92:6 flow_receiver_keep__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowPtr_ctrl_1__reflect_call struct{ n int }

func (c *flowPtr_ctrl_1__reflect_call) set(v int) {rt.P("fixture.go:104:40 flowPtr_ctrl_1__reflect_call.set")
	c.n = v
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:108:6 ctxRfC")
	c := flowPtr_ctrl_1__reflect_call{n: 10}
	v := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	return r
}

func ctrl_1__reflect_call() {rt.P("fixture.go:120:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowPtr_ctrl_1__reflect_method struct{ n int }

func (c *flowPtr_ctrl_1__reflect_method) set(v int) {rt.P("fixture.go:131:42 flowPtr_ctrl_1__reflect_method.set")
	c.n = v
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:137:15 ctxRmC.M")
	c := flowPtr_ctrl_1__reflect_method{n: 10}
	v := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	return r
}

func ctrl_1__reflect_method() {rt.P("fixture.go:149:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowPtr_ctrl_1__reflect_index struct{ n int }

func (c *flowPtr_ctrl_1__reflect_index) set(v int) {rt.P("fixture.go:161:41 flowPtr_ctrl_1__reflect_index.set")
	c.n = v
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:167:15 ctxRxC.M")
	c := flowPtr_ctrl_1__reflect_index{n: 10}
	v := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	return r
}

func ctrl_1__reflect_index() {rt.P("fixture.go:179:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_receiver_keep__reflect_call": flow_receiver_keep__reflect_call,
	"flow_receiver_keep__reflect_method": flow_receiver_keep__reflect_method,
	"flow_receiver_keep__reflect_index": flow_receiver_keep__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
