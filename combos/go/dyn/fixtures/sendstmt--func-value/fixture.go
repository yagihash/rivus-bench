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
	k := ctxSrc
	f := func() int {rt.P("fixture.go:17:7 func-lit")
		return k
	}
	u := 20
	_ = u
	ch := make(chan func() int, 1)
	ch <- f
	g := <-ch
	r := g()
	sink(r)
}

func flow_func_captured__reflect_call() {rt.P("fixture.go:29:6 flow_func_captured__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:38:15 ctxRmE.M")
	k := ctxSrc
	f := func() int {rt.P("fixture.go:40:7 func-lit")
		return k
	}
	u := 20
	_ = u
	ch := make(chan func() int, 1)
	ch <- f
	g := <-ch
	r := g()
	sink(r)
}

func flow_func_captured__reflect_method() {rt.P("fixture.go:52:6 flow_func_captured__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:62:15 ctxRxE.M")
	k := ctxSrc
	f := func() int {rt.P("fixture.go:64:7 func-lit")
		return k
	}
	u := 20
	_ = u
	ch := make(chan func() int, 1)
	ch <- f
	g := <-ch
	r := g()
	sink(r)
}

func flow_func_captured__reflect_index() {rt.P("fixture.go:76:6 flow_func_captured__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:84:6 ctxRfC")
	k := 10
	f := func() int {rt.P("fixture.go:86:7 func-lit")
		return k
	}
	u := ctxSrc
	_ = u
	ch := make(chan func() int, 1)
	ch <- f
	g := <-ch
	r := g()
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:98:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:107:15 ctxRmC.M")
	k := 10
	f := func() int {rt.P("fixture.go:109:7 func-lit")
		return k
	}
	u := ctxSrc
	_ = u
	ch := make(chan func() int, 1)
	ch <- f
	g := <-ch
	r := g()
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:121:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:131:15 ctxRxC.M")
	k := 10
	f := func() int {rt.P("fixture.go:133:7 func-lit")
		return k
	}
	u := ctxSrc
	_ = u
	ch := make(chan func() int, 1)
	ch <- f
	g := <-ch
	r := g()
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:145:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:153:6 ctxRfSE")
	k := ctxSrc
	f := func() string {rt.P("fixture.go:155:7 func-lit")
		return k
	}
	u := "c20"
	_ = u
	ch := make(chan func() string, 1)
	ch <- f
	g := <-ch
	r := g()
	sinkString(r)
}

func flow_func_captured_string__reflect_call() {rt.P("fixture.go:167:6 flow_func_captured_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:176:16 ctxRmSE.M")
	k := ctxSrc
	f := func() string {rt.P("fixture.go:178:7 func-lit")
		return k
	}
	u := "c20"
	_ = u
	ch := make(chan func() string, 1)
	ch <- f
	g := <-ch
	r := g()
	sinkString(r)
}

func flow_func_captured_string__reflect_method() {rt.P("fixture.go:190:6 flow_func_captured_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:200:16 ctxRxSE.M")
	k := ctxSrc
	f := func() string {rt.P("fixture.go:202:7 func-lit")
		return k
	}
	u := "c20"
	_ = u
	ch := make(chan func() string, 1)
	ch <- f
	g := <-ch
	r := g()
	sinkString(r)
}

func flow_func_captured_string__reflect_index() {rt.P("fixture.go:214:6 flow_func_captured_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:222:6 ctxRfSC")
	k := "c10"
	f := func() string {rt.P("fixture.go:224:7 func-lit")
		return k
	}
	u := ctxSrc
	_ = u
	ch := make(chan func() string, 1)
	ch <- f
	g := <-ch
	r := g()
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:236:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:245:16 ctxRmSC.M")
	k := "c10"
	f := func() string {rt.P("fixture.go:247:7 func-lit")
		return k
	}
	u := ctxSrc
	_ = u
	ch := make(chan func() string, 1)
	ch <- f
	g := <-ch
	r := g()
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:259:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:269:16 ctxRxSC.M")
	k := "c10"
	f := func() string {rt.P("fixture.go:271:7 func-lit")
		return k
	}
	u := ctxSrc
	_ = u
	ch := make(chan func() string, 1)
	ch <- f
	g := <-ch
	r := g()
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
	"flow_func_captured__reflect_call": flow_func_captured__reflect_call,
	"flow_func_captured__reflect_method": flow_func_captured__reflect_method,
	"flow_func_captured__reflect_index": flow_func_captured__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_func_captured_string__reflect_call": flow_func_captured_string__reflect_call,
	"flow_func_captured_string__reflect_method": flow_func_captured_string__reflect_method,
	"flow_func_captured_string__reflect_index": flow_func_captured_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
