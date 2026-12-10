package main

import (
	"reflect"
	"sort"

	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:10:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxRfI(ctxSrc int) int {rt.P("fixture.go:16:6 ctxRfI")
	x := ctxSrc
	u := 20
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:21:22 func-lit")
		return j >= k
	})
	return i
}

func flow_search_predicate__reflect_call() {rt.P("fixture.go:27:6 flow_search_predicate__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfI)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRmI struct{}

func (ctxRmI) M(ctxSrc int) int {rt.P("fixture.go:38:15 ctxRmI.M")
	x := ctxSrc
	u := 20
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:43:22 func-lit")
		return j >= k
	})
	return i
}

func flow_search_predicate__reflect_method() {rt.P("fixture.go:49:6 flow_search_predicate__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmI{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRxI struct{}

func (ctxRxI) M(ctxSrc int) int {rt.P("fixture.go:61:15 ctxRxI.M")
	x := ctxSrc
	u := 20
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:66:22 func-lit")
		return j >= k
	})
	return i
}

func flow_search_predicate__reflect_index() {rt.P("fixture.go:72:6 flow_search_predicate__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxI{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

func ctxRfC(ctxSrc int) int {rt.P("fixture.go:82:6 ctxRfC")
	x := 10
	u := ctxSrc
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:87:22 func-lit")
		return j >= k
	})
	return i
}

func ctrl_1__reflect_call() {rt.P("fixture.go:93:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxF.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) int {rt.P("fixture.go:104:15 ctxRmC.M")
	x := 10
	u := ctxSrc
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:109:22 func-lit")
		return j >= k
	})
	return i
}

func ctrl_1__reflect_method() {rt.P("fixture.go:115:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) int {rt.P("fixture.go:127:15 ctxRxC.M")
	x := 10
	u := ctxSrc
	_ = u
	k := x & 3
	i := sort.Search(4, func(j int) bool {rt.P("fixture.go:132:22 func-lit")
		return j >= k
	})
	return i
}

func ctrl_1__reflect_index() {rt.P("fixture.go:138:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxV := ctxM.Call(ctxA)[0]
	ctxR := ctxV.Interface().(int)
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_search_predicate__reflect_call": flow_search_predicate__reflect_call,
	"flow_search_predicate__reflect_method": flow_search_predicate__reflect_method,
	"flow_search_predicate__reflect_index": flow_search_predicate__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
}
