package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/gostmt--basic/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowSendflow_go_call__call(ch chan int, v int) {rt.P("fixture.go:14:6 flowSendflow_go_call__call")
	ch <- v
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:18:6 ctxCallE")
	ch := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flowSendflow_go_call__call(ch, a)
	r := <-ch
	sink(r)
}

func flow_go_call__call() {rt.P("fixture.go:28:6 flow_go_call__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flowSendflow_go_call__generic(ch chan int, v int) {rt.P("fixture.go:33:6 flowSendflow_go_call__generic")
	ch <- v
}

func flow_go_call__generic() {rt.P("fixture.go:37:6 flow_go_call__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:42:6 ctxGenE")
	ctxSrc := int(ctxP)
	ch := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flowSendflow_go_call__generic(ch, a)
	r := <-ch
	sink(r)
}

func flowSendflow_go_call__file(ch chan int, v int) {rt.P("fixture.go:53:6 flowSendflow_go_call__file")
	ch <- v
}

func flow_go_call__file() {rt.P("fixture.go:57:6 flow_go_call__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_go_call__pkg() {rt.P("fixture.go:62:6 flow_go_call__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flowSendflow_go_call__closure(ch chan int, v int) {rt.P("fixture.go:67:6 flowSendflow_go_call__closure")
	ch <- v
}

func flow_go_call__closure() {rt.P("fixture.go:71:6 flow_go_call__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:73:11 func-lit")
		ch := make(chan int)
		a := ctxSrc
		u := 20
		_ = u
		go flowSendflow_go_call__closure(ch, a)
		r := <-ch
		sink(r)
	}
	ctxCl()
}

func flowSendflow_go_call__iface(ch chan int, v int) {rt.P("fixture.go:85:6 flowSendflow_go_call__iface")
	ch <- v
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:93:17 ctxImplE.Run")
	ch := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flowSendflow_go_call__iface(ch, a)
	r := <-ch
	sink(r)
}

func flow_go_call__iface() {rt.P("fixture.go:103:6 flow_go_call__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flowSendflow_go_call__field(ch chan int, v int) {rt.P("fixture.go:109:6 flowSendflow_go_call__field")
	ch <- v
}

type ctxBoxE struct{ f int }

func flow_go_call__field() {rt.P("fixture.go:115:6 flow_go_call__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	ch := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flowSendflow_go_call__field(ch, a)
	r := <-ch
	sink(r)
}

func flowSendflow_go_call__elem(ch chan int, v int) {rt.P("fixture.go:129:6 flowSendflow_go_call__elem")
	ch <- v
}

func flow_go_call__elem() {rt.P("fixture.go:133:6 flow_go_call__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	ch := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flowSendflow_go_call__elem(ch, a)
	r := <-ch
	sink(r)
}

func flowSendflow_go_call__ref(ch chan int, v int) {rt.P("fixture.go:146:6 flowSendflow_go_call__ref")
	ch <- v
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:150:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_go_call__ref() {rt.P("fixture.go:154:6 flow_go_call__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	ch := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flowSendflow_go_call__ref(ch, a)
	r := <-ch
	sink(r)
}

func flowSendctrl_1__call(ch chan int, v int) {rt.P("fixture.go:168:6 flowSendctrl_1__call")
	ch <- v
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:172:6 ctxCallC")
	ch := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go flowSendctrl_1__call(ch, a)
	r := <-ch
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:182:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func flowSendctrl_1__generic(ch chan int, v int) {rt.P("fixture.go:187:6 flowSendctrl_1__generic")
	ch <- v
}

func ctrl_1__generic() {rt.P("fixture.go:191:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:196:6 ctxGenC")
	ctxSrc := int(ctxP)
	ch := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go flowSendctrl_1__generic(ch, a)
	r := <-ch
	sink(r)
}

func flowSendctrl_1__file(ch chan int, v int) {rt.P("fixture.go:207:6 flowSendctrl_1__file")
	ch <- v
}

func ctrl_1__file() {rt.P("fixture.go:211:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:216:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func flowSendctrl_1__closure(ch chan int, v int) {rt.P("fixture.go:221:6 flowSendctrl_1__closure")
	ch <- v
}

func ctrl_1__closure() {rt.P("fixture.go:225:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:227:11 func-lit")
		ch := make(chan int)
		a := 10
		u := ctxSrc
		_ = u
		go flowSendctrl_1__closure(ch, a)
		r := <-ch
		sink(r)
	}
	ctxCl()
}

func flowSendctrl_1__iface(ch chan int, v int) {rt.P("fixture.go:239:6 flowSendctrl_1__iface")
	ch <- v
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:247:17 ctxImplC.Run")
	ch := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go flowSendctrl_1__iface(ch, a)
	r := <-ch
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:257:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func flowSendctrl_1__field(ch chan int, v int) {rt.P("fixture.go:263:6 flowSendctrl_1__field")
	ch <- v
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:269:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	ch := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go flowSendctrl_1__field(ch, a)
	r := <-ch
	sink(r)
}

func flowSendctrl_1__elem(ch chan int, v int) {rt.P("fixture.go:283:6 flowSendctrl_1__elem")
	ch <- v
}

func ctrl_1__elem() {rt.P("fixture.go:287:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	ch := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go flowSendctrl_1__elem(ch, a)
	r := <-ch
	sink(r)
}

func flowSendctrl_1__ref(ch chan int, v int) {rt.P("fixture.go:300:6 flowSendctrl_1__ref")
	ch <- v
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:304:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:308:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	ch := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go flowSendctrl_1__ref(ch, a)
	r := <-ch
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_go_call__call": flow_go_call__call,
	"flow_go_call__generic": flow_go_call__generic,
	"flow_go_call__file": flow_go_call__file,
	"flow_go_call__pkg": flow_go_call__pkg,
	"flow_go_call__closure": flow_go_call__closure,
	"flow_go_call__iface": flow_go_call__iface,
	"flow_go_call__field": flow_go_call__field,
	"flow_go_call__elem": flow_go_call__elem,
	"flow_go_call__ref": flow_go_call__ref,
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
