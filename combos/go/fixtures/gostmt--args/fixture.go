package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/gostmt--args/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowSendflow_go_args_at_statement__call(ch chan int, v int) {rt.P("fixture.go:14:6 flowSendflow_go_args_at_statement__call")
	ch <- v
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:18:6 ctxCallE")
	ch := make(chan int)
	a := ctxSrc
	go flowSendflow_go_args_at_statement__call(ch, a)
	a = 20
	r := <-ch
	sink(r)
}

func flow_go_args_at_statement__call() {rt.P("fixture.go:27:6 flow_go_args_at_statement__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flowSendflow_go_args_at_statement__generic(ch chan int, v int) {rt.P("fixture.go:32:6 flowSendflow_go_args_at_statement__generic")
	ch <- v
}

func flow_go_args_at_statement__generic() {rt.P("fixture.go:36:6 flow_go_args_at_statement__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:41:6 ctxGenE")
	ctxSrc := int(ctxP)
	ch := make(chan int)
	a := ctxSrc
	go flowSendflow_go_args_at_statement__generic(ch, a)
	a = 20
	r := <-ch
	sink(r)
}

func flowSendflow_go_args_at_statement__file(ch chan int, v int) {rt.P("fixture.go:51:6 flowSendflow_go_args_at_statement__file")
	ch <- v
}

func flow_go_args_at_statement__file() {rt.P("fixture.go:55:6 flow_go_args_at_statement__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_go_args_at_statement__pkg() {rt.P("fixture.go:60:6 flow_go_args_at_statement__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flowSendflow_go_args_at_statement__closure(ch chan int, v int) {rt.P("fixture.go:65:6 flowSendflow_go_args_at_statement__closure")
	ch <- v
}

func flow_go_args_at_statement__closure() {rt.P("fixture.go:69:6 flow_go_args_at_statement__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:71:11 func-lit")
		ch := make(chan int)
		a := ctxSrc
		go flowSendflow_go_args_at_statement__closure(ch, a)
		a = 20
		r := <-ch
		sink(r)
	}
	ctxCl()
}

func flowSendflow_go_args_at_statement__iface(ch chan int, v int) {rt.P("fixture.go:82:6 flowSendflow_go_args_at_statement__iface")
	ch <- v
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:90:17 ctxImplE.Run")
	ch := make(chan int)
	a := ctxSrc
	go flowSendflow_go_args_at_statement__iface(ch, a)
	a = 20
	r := <-ch
	sink(r)
}

func flow_go_args_at_statement__iface() {rt.P("fixture.go:99:6 flow_go_args_at_statement__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flowSendflow_go_args_at_statement__field(ch chan int, v int) {rt.P("fixture.go:105:6 flowSendflow_go_args_at_statement__field")
	ch <- v
}

type ctxBoxE struct{ f int }

func flow_go_args_at_statement__field() {rt.P("fixture.go:111:6 flow_go_args_at_statement__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	ch := make(chan int)
	a := ctxSrc
	go flowSendflow_go_args_at_statement__field(ch, a)
	a = 20
	r := <-ch
	sink(r)
}

func flowSendflow_go_args_at_statement__elem(ch chan int, v int) {rt.P("fixture.go:124:6 flowSendflow_go_args_at_statement__elem")
	ch <- v
}

func flow_go_args_at_statement__elem() {rt.P("fixture.go:128:6 flow_go_args_at_statement__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	ch := make(chan int)
	a := ctxSrc
	go flowSendflow_go_args_at_statement__elem(ch, a)
	a = 20
	r := <-ch
	sink(r)
}

func flowSendflow_go_args_at_statement__ref(ch chan int, v int) {rt.P("fixture.go:140:6 flowSendflow_go_args_at_statement__ref")
	ch <- v
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:144:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_go_args_at_statement__ref() {rt.P("fixture.go:148:6 flow_go_args_at_statement__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	ch := make(chan int)
	a := ctxSrc
	go flowSendflow_go_args_at_statement__ref(ch, a)
	a = 20
	r := <-ch
	sink(r)
}

func flowSendctrl_1__call(ch chan int, v int) {rt.P("fixture.go:161:6 flowSendctrl_1__call")
	ch <- v
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:165:6 ctxCallC")
	ch := make(chan int)
	a := 10
	go flowSendctrl_1__call(ch, a)
	a = ctxSrc
	r := <-ch
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:174:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func flowSendctrl_1__generic(ch chan int, v int) {rt.P("fixture.go:179:6 flowSendctrl_1__generic")
	ch <- v
}

func ctrl_1__generic() {rt.P("fixture.go:183:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:188:6 ctxGenC")
	ctxSrc := int(ctxP)
	ch := make(chan int)
	a := 10
	go flowSendctrl_1__generic(ch, a)
	a = ctxSrc
	r := <-ch
	sink(r)
}

func flowSendctrl_1__file(ch chan int, v int) {rt.P("fixture.go:198:6 flowSendctrl_1__file")
	ch <- v
}

func ctrl_1__file() {rt.P("fixture.go:202:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:207:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func flowSendctrl_1__closure(ch chan int, v int) {rt.P("fixture.go:212:6 flowSendctrl_1__closure")
	ch <- v
}

func ctrl_1__closure() {rt.P("fixture.go:216:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:218:11 func-lit")
		ch := make(chan int)
		a := 10
		go flowSendctrl_1__closure(ch, a)
		a = ctxSrc
		r := <-ch
		sink(r)
	}
	ctxCl()
}

func flowSendctrl_1__iface(ch chan int, v int) {rt.P("fixture.go:229:6 flowSendctrl_1__iface")
	ch <- v
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:237:17 ctxImplC.Run")
	ch := make(chan int)
	a := 10
	go flowSendctrl_1__iface(ch, a)
	a = ctxSrc
	r := <-ch
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:246:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func flowSendctrl_1__field(ch chan int, v int) {rt.P("fixture.go:252:6 flowSendctrl_1__field")
	ch <- v
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:258:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	ch := make(chan int)
	a := 10
	go flowSendctrl_1__field(ch, a)
	a = ctxSrc
	r := <-ch
	sink(r)
}

func flowSendctrl_1__elem(ch chan int, v int) {rt.P("fixture.go:271:6 flowSendctrl_1__elem")
	ch <- v
}

func ctrl_1__elem() {rt.P("fixture.go:275:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	ch := make(chan int)
	a := 10
	go flowSendctrl_1__elem(ch, a)
	a = ctxSrc
	r := <-ch
	sink(r)
}

func flowSendctrl_1__ref(ch chan int, v int) {rt.P("fixture.go:287:6 flowSendctrl_1__ref")
	ch <- v
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:291:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:295:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	ch := make(chan int)
	a := 10
	go flowSendctrl_1__ref(ch, a)
	a = ctxSrc
	r := <-ch
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_go_args_at_statement__call": flow_go_args_at_statement__call,
	"flow_go_args_at_statement__generic": flow_go_args_at_statement__generic,
	"flow_go_args_at_statement__file": flow_go_args_at_statement__file,
	"flow_go_args_at_statement__pkg": flow_go_args_at_statement__pkg,
	"flow_go_args_at_statement__closure": flow_go_args_at_statement__closure,
	"flow_go_args_at_statement__iface": flow_go_args_at_statement__iface,
	"flow_go_args_at_statement__field": flow_go_args_at_statement__field,
	"flow_go_args_at_statement__elem": flow_go_args_at_statement__elem,
	"flow_go_args_at_statement__ref": flow_go_args_at_statement__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
