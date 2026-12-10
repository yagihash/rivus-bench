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

func ctxRfE(ctxSrc int) {rt.P("fixture.go:20:6 ctxRfE")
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
	sink(r)
}

func flow_handoff__reflect_call() {rt.P("fixture.go:34:6 flow_handoff__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flow_handoff__reflect_method_recv(ch chan int, done chan int) {rt.P("fixture.go:41:6 flow_handoff__reflect_method_recv")
	v := <-ch
	done <- v
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:48:15 ctxRmE.M")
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
	sink(r)
}

func flow_handoff__reflect_method() {rt.P("fixture.go:62:6 flow_handoff__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_handoff__reflect_index_recv(ch chan int, done chan int) {rt.P("fixture.go:70:6 flow_handoff__reflect_index_recv")
	v := <-ch
	done <- v
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:77:15 ctxRxE.M")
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
	sink(r)
}

func flow_handoff__reflect_index() {rt.P("fixture.go:91:6 flow_handoff__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_1__reflect_call_recv(ch chan int, done chan int) {rt.P("fixture.go:99:6 ctrl_1__reflect_call_recv")
	v := <-ch
	done <- v
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:104:6 ctxRfC")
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
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:118:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func ctrl_1__reflect_method_recv(ch chan int, done chan int) {rt.P("fixture.go:125:6 ctrl_1__reflect_method_recv")
	v := <-ch
	done <- v
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:132:15 ctxRmC.M")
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
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:146:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_1__reflect_index_recv(ch chan int, done chan int) {rt.P("fixture.go:154:6 ctrl_1__reflect_index_recv")
	v := <-ch
	done <- v
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:161:15 ctxRxC.M")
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
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:175:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_handoff_string__reflect_call_recv(ch chan string, done chan string) {rt.P("fixture.go:183:6 flow_handoff_string__reflect_call_recv")
	v := <-ch
	done <- v
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:188:6 ctxRfSE")
	ch := make(chan string)
	done := make(chan string)
	a := ctxSrc
	u := "c20"
	_ = u
	go flow_handoff_string__reflect_call_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sinkString(r)
}

func flow_handoff_string__reflect_call() {rt.P("fixture.go:202:6 flow_handoff_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func flow_handoff_string__reflect_method_recv(ch chan string, done chan string) {rt.P("fixture.go:209:6 flow_handoff_string__reflect_method_recv")
	v := <-ch
	done <- v
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:216:16 ctxRmSE.M")
	ch := make(chan string)
	done := make(chan string)
	a := ctxSrc
	u := "c20"
	_ = u
	go flow_handoff_string__reflect_method_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sinkString(r)
}

func flow_handoff_string__reflect_method() {rt.P("fixture.go:230:6 flow_handoff_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func flow_handoff_string__reflect_index_recv(ch chan string, done chan string) {rt.P("fixture.go:238:6 flow_handoff_string__reflect_index_recv")
	v := <-ch
	done <- v
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:245:16 ctxRxSE.M")
	ch := make(chan string)
	done := make(chan string)
	a := ctxSrc
	u := "c20"
	_ = u
	go flow_handoff_string__reflect_index_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sinkString(r)
}

func flow_handoff_string__reflect_index() {rt.P("fixture.go:259:6 flow_handoff_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_2__reflect_call_recv(ch chan string, done chan string) {rt.P("fixture.go:267:6 ctrl_2__reflect_call_recv")
	v := <-ch
	done <- v
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:272:6 ctxRfSC")
	ch := make(chan string)
	done := make(chan string)
	a := "c10"
	u := ctxSrc
	_ = u
	go ctrl_2__reflect_call_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:286:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

func ctrl_2__reflect_method_recv(ch chan string, done chan string) {rt.P("fixture.go:293:6 ctrl_2__reflect_method_recv")
	v := <-ch
	done <- v
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:300:16 ctxRmSC.M")
	ch := make(chan string)
	done := make(chan string)
	a := "c10"
	u := ctxSrc
	_ = u
	go ctrl_2__reflect_method_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:314:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctrl_2__reflect_index_recv(ch chan string, done chan string) {rt.P("fixture.go:322:6 ctrl_2__reflect_index_recv")
	v := <-ch
	done <- v
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:329:16 ctxRxSC.M")
	ch := make(chan string)
	done := make(chan string)
	a := "c10"
	u := ctxSrc
	_ = u
	go ctrl_2__reflect_index_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:343:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_handoff__reflect_call": flow_handoff__reflect_call,
	"flow_handoff__reflect_method": flow_handoff__reflect_method,
	"flow_handoff__reflect_index": flow_handoff__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_handoff_string__reflect_call": flow_handoff_string__reflect_call,
	"flow_handoff_string__reflect_method": flow_handoff_string__reflect_method,
	"flow_handoff_string__reflect_index": flow_handoff_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
