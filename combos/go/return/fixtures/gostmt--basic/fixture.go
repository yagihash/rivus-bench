package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/gostmt--basic/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowSendflow_go_call__call(ch chan int, v int) {rt.P("fixture.go:14:6 flowSendflow_go_call__call")
	ch <- v
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:18:6 ctxCallE")
	ch := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flowSendflow_go_call__call(ch, a)
	r := <-ch
	return r
}

func flow_go_call__call() {rt.P("fixture.go:28:6 flow_go_call__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flowSendflow_go_call__generic(ch chan int, v int) {rt.P("fixture.go:34:6 flowSendflow_go_call__generic")
	ch <- v
}

func flow_go_call__generic() {rt.P("fixture.go:38:6 flow_go_call__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:44:6 ctxGenE")
	ctxSrc := int(ctxP)
	ch := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flowSendflow_go_call__generic(ch, a)
	r := <-ch
	return r
}

func flowSendflow_go_call__file(ch chan int, v int) {rt.P("fixture.go:55:6 flowSendflow_go_call__file")
	ch <- v
}

func flow_go_call__file() {rt.P("fixture.go:59:6 flow_go_call__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_go_call__pkg() {rt.P("fixture.go:65:6 flow_go_call__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flowSendflow_go_call__closure(ch chan int, v int) {rt.P("fixture.go:71:6 flowSendflow_go_call__closure")
	ch <- v
}

func flow_go_call__closure() {rt.P("fixture.go:75:6 flow_go_call__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:77:11 func-lit")
		ch := make(chan int)
		a := ctxSrc
		u := 20
		_ = u
		go flowSendflow_go_call__closure(ch, a)
		r := <-ch
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flowSendflow_go_call__iface(ch chan int, v int) {rt.P("fixture.go:90:6 flowSendflow_go_call__iface")
	ch <- v
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:98:17 ctxImplE.Run")
	ch := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flowSendflow_go_call__iface(ch, a)
	r := <-ch
	return r
}

func flow_go_call__iface() {rt.P("fixture.go:108:6 flow_go_call__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowSendflow_go_call__field(ch chan int, v int) {rt.P("fixture.go:115:6 flowSendflow_go_call__field")
	ch <- v
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:121:22 ctxBoxE.Run")
	ch := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flowSendflow_go_call__field(ch, a)
	r := <-ch
	ctxB.f = r
}

func flow_go_call__field() {rt.P("fixture.go:131:6 flow_go_call__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowSendflow_go_call__elem(ch chan int, v int) {rt.P("fixture.go:139:6 flowSendflow_go_call__elem")
	ch <- v
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:143:6 ctxElemE")
	ch := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flowSendflow_go_call__elem(ch, a)
	r := <-ch
	return []int{r}
}

func flow_go_call__elem() {rt.P("fixture.go:153:6 flow_go_call__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowSendflow_go_call__ref(ch chan int, v int) {rt.P("fixture.go:160:6 flowSendflow_go_call__ref")
	ch <- v
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:164:6 ctxOutE")
	ch := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flowSendflow_go_call__ref(ch, a)
	r := <-ch
	*ctxO = r
}

func flow_go_call__ref() {rt.P("fixture.go:174:6 flow_go_call__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func flowSendctrl_1__call(ch chan int, v int) {rt.P("fixture.go:182:6 flowSendctrl_1__call")
	ch <- v
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:186:6 ctxCallC")
	ch := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go flowSendctrl_1__call(ch, a)
	r := <-ch
	return r
}

func ctrl_1__call() {rt.P("fixture.go:196:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func flowSendctrl_1__generic(ch chan int, v int) {rt.P("fixture.go:202:6 flowSendctrl_1__generic")
	ch <- v
}

func ctrl_1__generic() {rt.P("fixture.go:206:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:212:6 ctxGenC")
	ctxSrc := int(ctxP)
	ch := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go flowSendctrl_1__generic(ch, a)
	r := <-ch
	return r
}

func flowSendctrl_1__file(ch chan int, v int) {rt.P("fixture.go:223:6 flowSendctrl_1__file")
	ch <- v
}

func ctrl_1__file() {rt.P("fixture.go:227:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:233:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func flowSendctrl_1__closure(ch chan int, v int) {rt.P("fixture.go:239:6 flowSendctrl_1__closure")
	ch <- v
}

func ctrl_1__closure() {rt.P("fixture.go:243:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:245:11 func-lit")
		ch := make(chan int)
		a := 10
		u := ctxSrc
		_ = u
		go flowSendctrl_1__closure(ch, a)
		r := <-ch
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flowSendctrl_1__iface(ch chan int, v int) {rt.P("fixture.go:258:6 flowSendctrl_1__iface")
	ch <- v
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:266:17 ctxImplC.Run")
	ch := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go flowSendctrl_1__iface(ch, a)
	r := <-ch
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:276:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowSendctrl_1__field(ch chan int, v int) {rt.P("fixture.go:283:6 flowSendctrl_1__field")
	ch <- v
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:289:22 ctxBoxC.Run")
	ch := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go flowSendctrl_1__field(ch, a)
	r := <-ch
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:299:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowSendctrl_1__elem(ch chan int, v int) {rt.P("fixture.go:307:6 flowSendctrl_1__elem")
	ch <- v
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:311:6 ctxElemC")
	ch := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go flowSendctrl_1__elem(ch, a)
	r := <-ch
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:321:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowSendctrl_1__ref(ch chan int, v int) {rt.P("fixture.go:328:6 flowSendctrl_1__ref")
	ch <- v
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:332:6 ctxOutC")
	ch := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go flowSendctrl_1__ref(ch, a)
	r := <-ch
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:342:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
