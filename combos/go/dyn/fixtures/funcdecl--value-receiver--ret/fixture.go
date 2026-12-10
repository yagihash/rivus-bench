package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowVal_flow_receiver_copy__reflect_call struct{ n int }

func (c flowVal_flow_receiver_copy__reflect_call) get() int {rt.P("fixture.go:17:51 flowVal_flow_receiver_copy__reflect_call.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__reflect_call) bump(d int) int {rt.P("fixture.go:21:51 flowVal_flow_receiver_copy__reflect_call.bump")
	c.n += d
	return c.n
}

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:26:6 ctxRfE")
	c := flowVal_flow_receiver_copy__reflect_call{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	return r
}

func flow_receiver_copy__reflect_call() {rt.P("fixture.go:37:6 flow_receiver_copy__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowVal_flow_receiver_copy__reflect_method struct{ n int }

func (c flowVal_flow_receiver_copy__reflect_method) get() int {rt.P("fixture.go:48:53 flowVal_flow_receiver_copy__reflect_method.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__reflect_method) bump(d int) int {rt.P("fixture.go:52:53 flowVal_flow_receiver_copy__reflect_method.bump")
	c.n += d
	return c.n
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:59:15 ctxRmE.M")
	c := flowVal_flow_receiver_copy__reflect_method{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	return r
}

func flow_receiver_copy__reflect_method() {rt.P("fixture.go:70:6 flow_receiver_copy__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowVal_flow_receiver_copy__reflect_index struct{ n int }

func (c flowVal_flow_receiver_copy__reflect_index) get() int {rt.P("fixture.go:82:52 flowVal_flow_receiver_copy__reflect_index.get")
	return c.n
}

func (c flowVal_flow_receiver_copy__reflect_index) bump(d int) int {rt.P("fixture.go:86:52 flowVal_flow_receiver_copy__reflect_index.bump")
	c.n += d
	return c.n
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:93:15 ctxRxE.M")
	c := flowVal_flow_receiver_copy__reflect_index{n: ctxSrc}
	d := 20
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	return r
}

func flow_receiver_copy__reflect_index() {rt.P("fixture.go:104:6 flow_receiver_copy__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowVal_ctrl_1__reflect_call struct{ n int }

func (c flowVal_ctrl_1__reflect_call) get() int {rt.P("fixture.go:116:39 flowVal_ctrl_1__reflect_call.get")
	return c.n
}

func (c flowVal_ctrl_1__reflect_call) bump(d int) int {rt.P("fixture.go:120:39 flowVal_ctrl_1__reflect_call.bump")
	c.n += d
	return c.n
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:125:6 ctxRfC")
	c := flowVal_ctrl_1__reflect_call{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	return r
}

func ctrl_1__reflect_call() {rt.P("fixture.go:136:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowVal_ctrl_1__reflect_method struct{ n int }

func (c flowVal_ctrl_1__reflect_method) get() int {rt.P("fixture.go:147:41 flowVal_ctrl_1__reflect_method.get")
	return c.n
}

func (c flowVal_ctrl_1__reflect_method) bump(d int) int {rt.P("fixture.go:151:41 flowVal_ctrl_1__reflect_method.bump")
	c.n += d
	return c.n
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:158:15 ctxRmC.M")
	c := flowVal_ctrl_1__reflect_method{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	return r
}

func ctrl_1__reflect_method() {rt.P("fixture.go:169:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type flowVal_ctrl_1__reflect_index struct{ n int }

func (c flowVal_ctrl_1__reflect_index) get() int {rt.P("fixture.go:181:40 flowVal_ctrl_1__reflect_index.get")
	return c.n
}

func (c flowVal_ctrl_1__reflect_index) bump(d int) int {rt.P("fixture.go:185:40 flowVal_ctrl_1__reflect_index.bump")
	c.n += d
	return c.n
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:192:15 ctxRxC.M")
	c := flowVal_ctrl_1__reflect_index{n: 10}
	d := ctxSrc
	r := c.get()
	if rt.D() {
		_ = c.bump(d)
		r = c.n
	}
	return r
}

func ctrl_1__reflect_index() {rt.P("fixture.go:203:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_receiver_copy__reflect_call": flow_receiver_copy__reflect_call,
	"flow_receiver_copy__reflect_method": flow_receiver_copy__reflect_method,
	"flow_receiver_copy__reflect_index": flow_receiver_copy__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
