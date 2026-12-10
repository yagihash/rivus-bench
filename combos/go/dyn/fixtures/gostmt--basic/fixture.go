package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowSendflow_go_call__reflect_call(ch chan int, v int) {rt.P("fixture.go:15:6 flowSendflow_go_call__reflect_call")
	ch <- v
}

func ctxRfE(ctxSrc int) {rt.P("fixture.go:19:6 ctxRfE")
	ch := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flowSendflow_go_call__reflect_call(ch, a)
	r := <-ch
	sink(r)
}

func flow_go_call__reflect_call() {rt.P("fixture.go:29:6 flow_go_call__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flowSendflow_go_call__reflect_method(ch chan int, v int) {rt.P("fixture.go:36:6 flowSendflow_go_call__reflect_method")
	ch <- v
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:42:15 ctxRmE.M")
	ch := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flowSendflow_go_call__reflect_method(ch, a)
	r := <-ch
	sink(r)
}

func flow_go_call__reflect_method() {rt.P("fixture.go:52:6 flow_go_call__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowSendflow_go_call__reflect_index(ch chan int, v int) {rt.P("fixture.go:60:6 flowSendflow_go_call__reflect_index")
	ch <- v
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:66:15 ctxRxE.M")
	ch := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flowSendflow_go_call__reflect_index(ch, a)
	r := <-ch
	sink(r)
}

func flow_go_call__reflect_index() {rt.P("fixture.go:76:6 flow_go_call__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowSendctrl_1__reflect_call(ch chan int, v int) {rt.P("fixture.go:84:6 flowSendctrl_1__reflect_call")
	ch <- v
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:88:6 ctxRfC")
	ch := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go flowSendctrl_1__reflect_call(ch, a)
	r := <-ch
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:98:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flowSendctrl_1__reflect_method(ch chan int, v int) {rt.P("fixture.go:105:6 flowSendctrl_1__reflect_method")
	ch <- v
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:111:15 ctxRmC.M")
	ch := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go flowSendctrl_1__reflect_method(ch, a)
	r := <-ch
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:121:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowSendctrl_1__reflect_index(ch chan int, v int) {rt.P("fixture.go:129:6 flowSendctrl_1__reflect_index")
	ch <- v
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:135:15 ctxRxC.M")
	ch := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go flowSendctrl_1__reflect_index(ch, a)
	r := <-ch
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:145:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowSendflow_go_call_string__reflect_call(ch chan string, v string) {rt.P("fixture.go:153:6 flowSendflow_go_call_string__reflect_call")
	ch <- v
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:157:6 ctxRfSE")
	ch := make(chan string)
	a := ctxSrc
	u := "c20"
	_ = u
	go flowSendflow_go_call_string__reflect_call(ch, a)
	r := <-ch
	sinkString(r)
}

func flow_go_call_string__reflect_call() {rt.P("fixture.go:167:6 flow_go_call_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flowSendflow_go_call_string__reflect_method(ch chan string, v string) {rt.P("fixture.go:174:6 flowSendflow_go_call_string__reflect_method")
	ch <- v
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:180:16 ctxRmSE.M")
	ch := make(chan string)
	a := ctxSrc
	u := "c20"
	_ = u
	go flowSendflow_go_call_string__reflect_method(ch, a)
	r := <-ch
	sinkString(r)
}

func flow_go_call_string__reflect_method() {rt.P("fixture.go:190:6 flow_go_call_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowSendflow_go_call_string__reflect_index(ch chan string, v string) {rt.P("fixture.go:198:6 flowSendflow_go_call_string__reflect_index")
	ch <- v
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:204:16 ctxRxSE.M")
	ch := make(chan string)
	a := ctxSrc
	u := "c20"
	_ = u
	go flowSendflow_go_call_string__reflect_index(ch, a)
	r := <-ch
	sinkString(r)
}

func flow_go_call_string__reflect_index() {rt.P("fixture.go:214:6 flow_go_call_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowSendctrl_2__reflect_call(ch chan string, v string) {rt.P("fixture.go:222:6 flowSendctrl_2__reflect_call")
	ch <- v
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:226:6 ctxRfSC")
	ch := make(chan string)
	a := "c10"
	u := ctxSrc
	_ = u
	go flowSendctrl_2__reflect_call(ch, a)
	r := <-ch
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:236:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flowSendctrl_2__reflect_method(ch chan string, v string) {rt.P("fixture.go:243:6 flowSendctrl_2__reflect_method")
	ch <- v
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:249:16 ctxRmSC.M")
	ch := make(chan string)
	a := "c10"
	u := ctxSrc
	_ = u
	go flowSendctrl_2__reflect_method(ch, a)
	r := <-ch
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:259:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flowSendctrl_2__reflect_index(ch chan string, v string) {rt.P("fixture.go:267:6 flowSendctrl_2__reflect_index")
	ch <- v
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:273:16 ctxRxSC.M")
	ch := make(chan string)
	a := "c10"
	u := ctxSrc
	_ = u
	go flowSendctrl_2__reflect_index(ch, a)
	r := <-ch
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:283:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_go_call__reflect_call": flow_go_call__reflect_call,
	"flow_go_call__reflect_method": flow_go_call__reflect_method,
	"flow_go_call__reflect_index": flow_go_call__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_go_call_string__reflect_call": flow_go_call_string__reflect_call,
	"flow_go_call_string__reflect_method": flow_go_call_string__reflect_method,
	"flow_go_call_string__reflect_index": flow_go_call_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
