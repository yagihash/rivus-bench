package main

import (
	"reflect"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_call_effect__reflect_call_work(p *int, v int) int {rt.P("fixture.go:15:6 flow_call_effect__reflect_call_work")
	*p = v
	return v
}

func ctxRfE(ctxSrc int) int {rt.P("fixture.go:20:6 ctxRfE")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__reflect_call_work(&x, a)
	return x
}

func flow_call_effect__reflect_call() {rt.P("fixture.go:29:6 flow_call_effect__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flow_call_effect__reflect_method_work(p *int, v int) int {rt.P("fixture.go:38:6 flow_call_effect__reflect_method_work")
	*p = v
	return v
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) int {rt.P("fixture.go:45:15 ctxRmE.M")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__reflect_method_work(&x, a)
	return x
}

func flow_call_effect__reflect_method() {rt.P("fixture.go:54:6 flow_call_effect__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func flow_call_effect__reflect_index_work(p *int, v int) int {rt.P("fixture.go:64:6 flow_call_effect__reflect_index_work")
	*p = v
	return v
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) int {rt.P("fixture.go:71:15 ctxRxE.M")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__reflect_index_work(&x, a)
	return x
}

func flow_call_effect__reflect_index() {rt.P("fixture.go:80:6 flow_call_effect__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctrl_1__reflect_call_work(p *int, v int) int {rt.P("fixture.go:90:6 ctrl_1__reflect_call_work")
	*p = v
	return v
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:95:6 ctxRfC")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__reflect_call_work(&x, a)
	return x
}

func ctrl_1__reflect_call() {rt.P("fixture.go:104:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctrl_1__reflect_method_work(p *int, v int) int {rt.P("fixture.go:113:6 ctrl_1__reflect_method_work")
	*p = v
	return v
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:120:15 ctxRmC.M")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__reflect_method_work(&x, a)
	return x
}

func ctrl_1__reflect_method() {rt.P("fixture.go:129:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctrl_1__reflect_index_work(p *int, v int) int {rt.P("fixture.go:139:6 ctrl_1__reflect_index_work")
	*p = v
	return v
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:146:15 ctxRxC.M")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__reflect_index_work(&x, a)
	return x
}

func ctrl_1__reflect_index() {rt.P("fixture.go:155:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_call_effect__reflect_call": flow_call_effect__reflect_call,
	"flow_call_effect__reflect_method": flow_call_effect__reflect_method,
	"flow_call_effect__reflect_index": flow_call_effect__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
