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
	s := []int{ctxSrc, 20}
	var fs []func() int
	for _, v := range s {
		fs = append(fs, func() int {rt.P("fixture.go:19:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func flow_loopvar_capture__reflect_call() {rt.P("fixture.go:27:6 flow_loopvar_capture__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmE struct{}

func (ctxRmE) M(ctxSrc int) {rt.P("fixture.go:36:15 ctxRmE.M")
	s := []int{ctxSrc, 20}
	var fs []func() int
	for _, v := range s {
		fs = append(fs, func() int {rt.P("fixture.go:40:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func flow_loopvar_capture__reflect_method() {rt.P("fixture.go:48:6 flow_loopvar_capture__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxE struct{}

func (ctxRxE) M(ctxSrc int) {rt.P("fixture.go:58:15 ctxRxE.M")
	s := []int{ctxSrc, 20}
	var fs []func() int
	for _, v := range s {
		fs = append(fs, func() int {rt.P("fixture.go:62:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func flow_loopvar_capture__reflect_index() {rt.P("fixture.go:70:6 flow_loopvar_capture__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfC(ctxSrc int) {rt.P("fixture.go:78:6 ctxRfC")
	s := []int{10, ctxSrc}
	var fs []func() int
	for _, v := range s {
		fs = append(fs, func() int {rt.P("fixture.go:82:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func ctrl_1__reflect_call() {rt.P("fixture.go:90:6 ctrl_1__reflect_call")
	ctxS := source()
	ctxF := reflect.ValueOf(ctxRfC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmC struct{}

func (ctxRmC) M(ctxSrc int) {rt.P("fixture.go:99:15 ctxRmC.M")
	s := []int{10, ctxSrc}
	var fs []func() int
	for _, v := range s {
		fs = append(fs, func() int {rt.P("fixture.go:103:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func ctrl_1__reflect_method() {rt.P("fixture.go:111:6 ctrl_1__reflect_method")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRmC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxC struct{}

func (ctxRxC) M(ctxSrc int) {rt.P("fixture.go:121:15 ctxRxC.M")
	s := []int{10, ctxSrc}
	var fs []func() int
	for _, v := range s {
		fs = append(fs, func() int {rt.P("fixture.go:125:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sink(r)
}

func ctrl_1__reflect_index() {rt.P("fixture.go:133:6 ctrl_1__reflect_index")
	ctxS := source()
	ctxT := reflect.ValueOf(ctxRxC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfSE(ctxSrc string) {rt.P("fixture.go:141:6 ctxRfSE")
	s := []string{ctxSrc, "c20"}
	var fs []func() string
	for _, v := range s {
		fs = append(fs, func() string {rt.P("fixture.go:145:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}

func flow_loopvar_capture_string__reflect_call() {rt.P("fixture.go:153:6 flow_loopvar_capture_string__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSE)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmSE struct{}

func (ctxRmSE) M(ctxSrc string) {rt.P("fixture.go:162:16 ctxRmSE.M")
	s := []string{ctxSrc, "c20"}
	var fs []func() string
	for _, v := range s {
		fs = append(fs, func() string {rt.P("fixture.go:166:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}

func flow_loopvar_capture_string__reflect_method() {rt.P("fixture.go:174:6 flow_loopvar_capture_string__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSE{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxSE struct{}

func (ctxRxSE) M(ctxSrc string) {rt.P("fixture.go:184:16 ctxRxSE.M")
	s := []string{ctxSrc, "c20"}
	var fs []func() string
	for _, v := range s {
		fs = append(fs, func() string {rt.P("fixture.go:188:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}

func flow_loopvar_capture_string__reflect_index() {rt.P("fixture.go:196:6 flow_loopvar_capture_string__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSE{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

func ctxRfSC(ctxSrc string) {rt.P("fixture.go:204:6 ctxRfSC")
	s := []string{"c10", ctxSrc}
	var fs []func() string
	for _, v := range s {
		fs = append(fs, func() string {rt.P("fixture.go:208:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}

func ctrl_2__reflect_call() {rt.P("fixture.go:216:6 ctrl_2__reflect_call")
	ctxS := sourceString()
	ctxF := reflect.ValueOf(ctxRfSC)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxF.Call(ctxA)
}

type ctxRmSC struct{}

func (ctxRmSC) M(ctxSrc string) {rt.P("fixture.go:225:16 ctxRmSC.M")
	s := []string{"c10", ctxSrc}
	var fs []func() string
	for _, v := range s {
		fs = append(fs, func() string {rt.P("fixture.go:229:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}

func ctrl_2__reflect_method() {rt.P("fixture.go:237:6 ctrl_2__reflect_method")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRmSC{})
	ctxM := ctxT.MethodByName("M")
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

type ctxRxSC struct{}

func (ctxRxSC) M(ctxSrc string) {rt.P("fixture.go:247:16 ctxRxSC.M")
	s := []string{"c10", ctxSrc}
	var fs []func() string
	for _, v := range s {
		fs = append(fs, func() string {rt.P("fixture.go:251:19 func-lit")
			return v
		})
	}
	r := fs[0]()
	sinkString(r)
}

func ctrl_2__reflect_index() {rt.P("fixture.go:259:6 ctrl_2__reflect_index")
	ctxS := sourceString()
	ctxT := reflect.ValueOf(ctxRxSC{})
	ctxM := ctxT.Method(0)
	ctxA := []reflect.Value{reflect.ValueOf(ctxS)}
	ctxM.Call(ctxA)
}

var flowVariants = map[string]func(){
	"flow_loopvar_capture__reflect_call": flow_loopvar_capture__reflect_call,
	"flow_loopvar_capture__reflect_method": flow_loopvar_capture__reflect_method,
	"flow_loopvar_capture__reflect_index": flow_loopvar_capture__reflect_index,
	"ctrl_1__reflect_call": ctrl_1__reflect_call,
	"ctrl_1__reflect_method": ctrl_1__reflect_method,
	"ctrl_1__reflect_index": ctrl_1__reflect_index,
	"flow_loopvar_capture_string__reflect_call": flow_loopvar_capture_string__reflect_call,
	"flow_loopvar_capture_string__reflect_method": flow_loopvar_capture_string__reflect_method,
	"flow_loopvar_capture_string__reflect_index": flow_loopvar_capture_string__reflect_index,
	"ctrl_2__reflect_call": ctrl_2__reflect_call,
	"ctrl_2__reflect_method": ctrl_2__reflect_method,
	"ctrl_2__reflect_index": ctrl_2__reflect_index,
}
