package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_handoff__reflect_call_recv(ch chan int, done chan int) {rt.P("fixture.go:15:6 flow_handoff__reflect_call_recv")
	v := <-ch
	done <- v
}

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:20:6 ctxRfE")
	ch := make(chan int)
	done := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flow_handoff__reflect_call_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	return r
}

func flow_handoff__reflect_call() {rt.P("fixture.go:34:6 flow_handoff__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flow_handoff__reflect_method_recv(ch chan int, done chan int) {rt.P("fixture.go:43:6 flow_handoff__reflect_method_recv")
	v := <-ch
	done <- v
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:50:15 ctxRmE.M")
	ch := make(chan int)
	done := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flow_handoff__reflect_method_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	return r
}

func flow_handoff__reflect_method() {rt.P("fixture.go:64:6 flow_handoff__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flow_handoff__reflect_index_recv(ch chan int, done chan int) {rt.P("fixture.go:74:6 flow_handoff__reflect_index_recv")
	v := <-ch
	done <- v
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:81:15 ctxRxE.M")
	ch := make(chan int)
	done := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flow_handoff__reflect_index_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	return r
}

func flow_handoff__reflect_index() {rt.P("fixture.go:95:6 flow_handoff__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctrl_1__reflect_call_recv(ch chan int, done chan int) {rt.P("fixture.go:105:6 ctrl_1__reflect_call_recv")
	v := <-ch
	done <- v
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:110:6 ctxRfC")
	ch := make(chan int)
	done := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go ctrl_1__reflect_call_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	return r
}

func ctrl_1__reflect_call() {rt.P("fixture.go:124:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctrl_1__reflect_method_recv(ch chan int, done chan int) {rt.P("fixture.go:133:6 ctrl_1__reflect_method_recv")
	v := <-ch
	done <- v
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:140:15 ctxRmC.M")
	ch := make(chan int)
	done := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go ctrl_1__reflect_method_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	return r
}

func ctrl_1__reflect_method() {rt.P("fixture.go:154:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctrl_1__reflect_index_recv(ch chan int, done chan int) {rt.P("fixture.go:164:6 ctrl_1__reflect_index_recv")
	v := <-ch
	done <- v
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:171:15 ctxRxC.M")
	ch := make(chan int)
	done := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go ctrl_1__reflect_index_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	return r
}

func ctrl_1__reflect_index() {rt.P("fixture.go:185:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_handoff__reflect_call": flow_handoff__reflect_call,
	"flow_handoff__reflect_method": flow_handoff__reflect_method,
	"flow_handoff__reflect_index": flow_handoff__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
