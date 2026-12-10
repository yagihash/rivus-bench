package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowSendflow_go_args_at_statement__reflect_call(ch chan int, v int) {rt.P("fixture.go:15:6 flowSendflow_go_args_at_statement__reflect_call")
	ch <- v
}

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:19:6 ctxRfE")
	ch := make(chan int)
	a := ctxSrc
	go flowSendflow_go_args_at_statement__reflect_call(ch, a)
	a = 20
	r := <-ch
	return r
}

func flow_go_args_at_statement__reflect_call() {rt.P("fixture.go:28:6 flow_go_args_at_statement__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flowSendflow_go_args_at_statement__reflect_method(ch chan int, v int) {rt.P("fixture.go:37:6 flowSendflow_go_args_at_statement__reflect_method")
	ch <- v
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:43:15 ctxRmE.M")
	ch := make(chan int)
	a := ctxSrc
	go flowSendflow_go_args_at_statement__reflect_method(ch, a)
	a = 20
	r := <-ch
	return r
}

func flow_go_args_at_statement__reflect_method() {rt.P("fixture.go:52:6 flow_go_args_at_statement__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flowSendflow_go_args_at_statement__reflect_index(ch chan int, v int) {rt.P("fixture.go:62:6 flowSendflow_go_args_at_statement__reflect_index")
	ch <- v
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:68:15 ctxRxE.M")
	ch := make(chan int)
	a := ctxSrc
	go flowSendflow_go_args_at_statement__reflect_index(ch, a)
	a = 20
	r := <-ch
	return r
}

func flow_go_args_at_statement__reflect_index() {rt.P("fixture.go:77:6 flow_go_args_at_statement__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flowSendctrl_1__reflect_call(ch chan int, v int) {rt.P("fixture.go:87:6 flowSendctrl_1__reflect_call")
	ch <- v
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:91:6 ctxRfC")
	ch := make(chan int)
	a := 10
	go flowSendctrl_1__reflect_call(ch, a)
	a = ctxSrc
	r := <-ch
	return r
}

func ctrl_1__reflect_call() {rt.P("fixture.go:100:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flowSendctrl_1__reflect_method(ch chan int, v int) {rt.P("fixture.go:109:6 flowSendctrl_1__reflect_method")
	ch <- v
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:115:15 ctxRmC.M")
	ch := make(chan int)
	a := 10
	go flowSendctrl_1__reflect_method(ch, a)
	a = ctxSrc
	r := <-ch
	return r
}

func ctrl_1__reflect_method() {rt.P("fixture.go:124:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flowSendctrl_1__reflect_index(ch chan int, v int) {rt.P("fixture.go:134:6 flowSendctrl_1__reflect_index")
	ch <- v
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:140:15 ctxRxC.M")
	ch := make(chan int)
	a := 10
	go flowSendctrl_1__reflect_index(ch, a)
	a = ctxSrc
	r := <-ch
	return r
}

func ctrl_1__reflect_index() {rt.P("fixture.go:149:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_go_args_at_statement__reflect_call": flow_go_args_at_statement__reflect_call,
	"flow_go_args_at_statement__reflect_method": flow_go_args_at_statement__reflect_method,
	"flow_go_args_at_statement__reflect_index": flow_go_args_at_statement__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
