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

func ctxRfE(ctxSrc int) {rt.P("fixture.go:21:6 ctxRfE")
	c := flowPtr_flow_receiver_keep__reflect_call{n: ctxSrc}
	v := 20
	u := 30
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sink(r)
}

func flow_receiver_keep__reflect_call() {rt.P("fixture.go:33:6 flow_receiver_keep__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowPtr_flow_receiver_keep__reflect_method struct{ n int }

func (c *flowPtr_flow_receiver_keep__reflect_method) set(v int) {rt.P("fixture.go:42:54 flowPtr_flow_receiver_keep__reflect_method.set")
	c.n = v
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:48:15 ctxRmE.M")
	c := flowPtr_flow_receiver_keep__reflect_method{n: ctxSrc}
	v := 20
	u := 30
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sink(r)
}

func flow_receiver_keep__reflect_method() {rt.P("fixture.go:60:6 flow_receiver_keep__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowPtr_flow_receiver_keep__reflect_index struct{ n int }

func (c *flowPtr_flow_receiver_keep__reflect_index) set(v int) {rt.P("fixture.go:70:53 flowPtr_flow_receiver_keep__reflect_index.set")
	c.n = v
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:76:15 ctxRxE.M")
	c := flowPtr_flow_receiver_keep__reflect_index{n: ctxSrc}
	v := 20
	u := 30
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sink(r)
}

func flow_receiver_keep__reflect_index() {rt.P("fixture.go:88:6 flow_receiver_keep__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowPtr_ctrl_1__reflect_call struct{ n int }

func (c *flowPtr_ctrl_1__reflect_call) set(v int) {rt.P("fixture.go:98:40 flowPtr_ctrl_1__reflect_call.set")
	c.n = v
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:102:6 ctxRfC")
	c := flowPtr_ctrl_1__reflect_call{n: 10}
	v := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:114:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowPtr_ctrl_1__reflect_method struct{ n int }

func (c *flowPtr_ctrl_1__reflect_method) set(v int) {rt.P("fixture.go:123:42 flowPtr_ctrl_1__reflect_method.set")
	c.n = v
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:129:15 ctxRmC.M")
	c := flowPtr_ctrl_1__reflect_method{n: 10}
	v := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:141:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowPtr_ctrl_1__reflect_index struct{ n int }

func (c *flowPtr_ctrl_1__reflect_index) set(v int) {rt.P("fixture.go:151:41 flowPtr_ctrl_1__reflect_index.set")
	c.n = v
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:157:15 ctxRxC.M")
	c := flowPtr_ctrl_1__reflect_index{n: 10}
	v := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:169:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowPtr_flow_receiver_keep_string__reflect_call struct{ n string }

func (c *flowPtr_flow_receiver_keep_string__reflect_call) set(v string) {rt.P("fixture.go:179:59 flowPtr_flow_receiver_keep_string__reflect_call.set")
	c.n = v
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:183:6 ctxRfSE")
	c := flowPtr_flow_receiver_keep_string__reflect_call{n: ctxSrc}
	v := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sinkString(r)
}

func flow_receiver_keep_string__reflect_call() {rt.P("fixture.go:195:6 flow_receiver_keep_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowPtr_flow_receiver_keep_string__reflect_method struct{ n string }

func (c *flowPtr_flow_receiver_keep_string__reflect_method) set(v string) {rt.P("fixture.go:204:61 flowPtr_flow_receiver_keep_string__reflect_method.set")
	c.n = v
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:210:16 ctxRmSE.M")
	c := flowPtr_flow_receiver_keep_string__reflect_method{n: ctxSrc}
	v := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sinkString(r)
}

func flow_receiver_keep_string__reflect_method() {rt.P("fixture.go:222:6 flow_receiver_keep_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowPtr_flow_receiver_keep_string__reflect_index struct{ n string }

func (c *flowPtr_flow_receiver_keep_string__reflect_index) set(v string) {rt.P("fixture.go:232:60 flowPtr_flow_receiver_keep_string__reflect_index.set")
	c.n = v
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:238:16 ctxRxSE.M")
	c := flowPtr_flow_receiver_keep_string__reflect_index{n: ctxSrc}
	v := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sinkString(r)
}

func flow_receiver_keep_string__reflect_index() {rt.P("fixture.go:250:6 flow_receiver_keep_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowPtr_ctrl_2__reflect_call struct{ n string }

func (c *flowPtr_ctrl_2__reflect_call) set(v string) {rt.P("fixture.go:260:40 flowPtr_ctrl_2__reflect_call.set")
	c.n = v
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:264:6 ctxRfSC")
	c := flowPtr_ctrl_2__reflect_call{n: "c10"}
	v := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:276:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type flowPtr_ctrl_2__reflect_method struct{ n string }

func (c *flowPtr_ctrl_2__reflect_method) set(v string) {rt.P("fixture.go:285:42 flowPtr_ctrl_2__reflect_method.set")
	c.n = v
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:291:16 ctxRmSC.M")
	c := flowPtr_ctrl_2__reflect_method{n: "c10"}
	v := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:303:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type flowPtr_ctrl_2__reflect_index struct{ n string }

func (c *flowPtr_ctrl_2__reflect_index) set(v string) {rt.P("fixture.go:313:41 flowPtr_ctrl_2__reflect_index.set")
	c.n = v
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:319:16 ctxRxSC.M")
	c := flowPtr_ctrl_2__reflect_index{n: "c10"}
	v := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		c.set(v)
	}
	r := c.n
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:331:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_receiver_keep__reflect_call": flow_receiver_keep__reflect_call,
	"flow_receiver_keep__reflect_method": flow_receiver_keep__reflect_method,
	"flow_receiver_keep__reflect_index": flow_receiver_keep__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_receiver_keep_string__reflect_call": flow_receiver_keep_string__reflect_call,
	"flow_receiver_keep_string__reflect_method": flow_receiver_keep_string__reflect_method,
	"flow_receiver_keep_string__reflect_index": flow_receiver_keep_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
