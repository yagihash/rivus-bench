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
	var fs []func() int
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int {rt.P("fixture.go:18:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func flow_loopvar_first__reflect_call() {rt.P("fixture.go:26:6 flow_loopvar_first__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:35:15 ctxRmE.M")
	var fs []func() int
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int {rt.P("fixture.go:38:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func flow_loopvar_first__reflect_method() {rt.P("fixture.go:46:6 flow_loopvar_first__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:56:15 ctxRxE.M")
	var fs []func() int
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, 20 {
		fs = append(fs, func() int {rt.P("fixture.go:59:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func flow_loopvar_first__reflect_index() {rt.P("fixture.go:67:6 flow_loopvar_first__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:75:6 ctxRfC")
	var fs []func() int
	for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() int {rt.P("fixture.go:78:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:86:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:95:15 ctxRmC.M")
	var fs []func() int
	for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() int {rt.P("fixture.go:98:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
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
	var fs []func() int
	for i, v := 0, 10; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() int {rt.P("fixture.go:119:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:127:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:135:6 ctxRfSE")
	var fs []func() string
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, "c20" {
		fs = append(fs, func() string {rt.P("fixture.go:138:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}

func flow_loopvar_first_string__reflect_call() {rt.P("fixture.go:146:6 flow_loopvar_first_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:155:16 ctxRmSE.M")
	var fs []func() string
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, "c20" {
		fs = append(fs, func() string {rt.P("fixture.go:158:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}

func flow_loopvar_first_string__reflect_method() {rt.P("fixture.go:166:6 flow_loopvar_first_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:176:16 ctxRxSE.M")
	var fs []func() string
	for i, v := 0, ctxSrc; i < 2; i, v = i+1, "c20" {
		fs = append(fs, func() string {rt.P("fixture.go:179:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}

func flow_loopvar_first_string__reflect_index() {rt.P("fixture.go:187:6 flow_loopvar_first_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:195:6 ctxRfSC")
	var fs []func() string
	for i, v := 0, "c10"; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() string {rt.P("fixture.go:198:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:206:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:215:16 ctxRmSC.M")
	var fs []func() string
	for i, v := 0, "c10"; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() string {rt.P("fixture.go:218:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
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
	var fs []func() string
	for i, v := 0, "c10"; i < 2; i, v = i+1, ctxSrc {
		fs = append(fs, func() string {rt.P("fixture.go:239:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:247:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_loopvar_first__reflect_call": flow_loopvar_first__reflect_call,
	"flow_loopvar_first__reflect_method": flow_loopvar_first__reflect_method,
	"flow_loopvar_first__reflect_index": flow_loopvar_first__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_loopvar_first_string__reflect_call": flow_loopvar_first_string__reflect_call,
	"flow_loopvar_first_string__reflect_method": flow_loopvar_first_string__reflect_method,
	"flow_loopvar_first_string__reflect_index": flow_loopvar_first_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
