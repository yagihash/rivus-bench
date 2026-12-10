package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxRfE(ctxSrc int) {rt.P("fixture.go:15:6 ctxRfE")
	ch := make(chan int, 1)
	a := ctxSrc
	v := 20
	ch <- a
	select {
	case v = <-ch:
	}
	sink(v)
}

func flow_recv_assign__reflect_call() {rt.P("fixture.go:26:6 flow_recv_assign__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:35:15 ctxRmE.M")
	ch := make(chan int, 1)
	a := ctxSrc
	v := 20
	ch <- a
	select {
	case v = <-ch:
	}
	sink(v)
}

func flow_recv_assign__reflect_method() {rt.P("fixture.go:46:6 flow_recv_assign__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:56:15 ctxRxE.M")
	ch := make(chan int, 1)
	a := ctxSrc
	v := 20
	ch <- a
	select {
	case v = <-ch:
	}
	sink(v)
}

func flow_recv_assign__reflect_index() {rt.P("fixture.go:67:6 flow_recv_assign__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:75:6 ctxRfC")
	ch := make(chan int, 1)
	a := 10
	v := ctxSrc
	ch <- a
	select {
	case v = <-ch:
	}
	sink(v)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:86:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:95:15 ctxRmC.M")
	ch := make(chan int, 1)
	a := 10
	v := ctxSrc
	ch <- a
	select {
	case v = <-ch:
	}
	sink(v)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:106:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:116:15 ctxRxC.M")
	ch := make(chan int, 1)
	a := 10
	v := ctxSrc
	ch <- a
	select {
	case v = <-ch:
	}
	sink(v)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:127:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:135:6 ctxRfSE")
	ch := make(chan string, 1)
	a := ctxSrc
	v := "c20"
	ch <- a
	select {
	case v = <-ch:
	}
	sinkString(v)
}

func flow_recv_assign_string__reflect_call() {rt.P("fixture.go:146:6 flow_recv_assign_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:155:16 ctxRmSE.M")
	ch := make(chan string, 1)
	a := ctxSrc
	v := "c20"
	ch <- a
	select {
	case v = <-ch:
	}
	sinkString(v)
}

func flow_recv_assign_string__reflect_method() {rt.P("fixture.go:166:6 flow_recv_assign_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:176:16 ctxRxSE.M")
	ch := make(chan string, 1)
	a := ctxSrc
	v := "c20"
	ch <- a
	select {
	case v = <-ch:
	}
	sinkString(v)
}

func flow_recv_assign_string__reflect_index() {rt.P("fixture.go:187:6 flow_recv_assign_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:195:6 ctxRfSC")
	ch := make(chan string, 1)
	a := "c10"
	v := ctxSrc
	ch <- a
	select {
	case v = <-ch:
	}
	sinkString(v)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:206:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:215:16 ctxRmSC.M")
	ch := make(chan string, 1)
	a := "c10"
	v := ctxSrc
	ch <- a
	select {
	case v = <-ch:
	}
	sinkString(v)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:226:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:236:16 ctxRxSC.M")
	ch := make(chan string, 1)
	a := "c10"
	v := ctxSrc
	ch <- a
	select {
	case v = <-ch:
	}
	sinkString(v)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:247:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_recv_assign__reflect_call": flow_recv_assign__reflect_call,
	"flow_recv_assign__reflect_method": flow_recv_assign__reflect_method,
	"flow_recv_assign__reflect_index": flow_recv_assign__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_recv_assign_string__reflect_call": flow_recv_assign_string__reflect_call,
	"flow_recv_assign_string__reflect_method": flow_recv_assign_string__reflect_method,
	"flow_recv_assign_string__reflect_index": flow_recv_assign_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
