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

func flowSendflow_go_call_string__call(ch chan string, v string) {rt.P("fixture.go:322:6 flowSendflow_go_call_string__call")
	ch <- v
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:326:6 ctxCallSE")
	ch := make(chan string)
	a := ctxSrc
	u := "c20"
	_ = u
	go flowSendflow_go_call_string__call(ch, a)
	r := <-ch
	sinkString(r)
}

func flow_go_call_string__call() {rt.P("fixture.go:336:6 flow_go_call_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flowSendflow_go_call_string__generic(ch chan string, v string) {rt.P("fixture.go:341:6 flowSendflow_go_call_string__generic")
	ch <- v
}

func flow_go_call_string__generic() {rt.P("fixture.go:345:6 flow_go_call_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:350:6 ctxGenSE")
	ctxSrc := string(ctxP)
	ch := make(chan string)
	a := ctxSrc
	u := "c20"
	_ = u
	go flowSendflow_go_call_string__generic(ch, a)
	r := <-ch
	sinkString(r)
}

func flowSendflow_go_call_string__file(ch chan string, v string) {rt.P("fixture.go:361:6 flowSendflow_go_call_string__file")
	ch <- v
}

func flow_go_call_string__file() {rt.P("fixture.go:365:6 flow_go_call_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_go_call_string__pkg() {rt.P("fixture.go:370:6 flow_go_call_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flowSendflow_go_call_string__closure(ch chan string, v string) {rt.P("fixture.go:375:6 flowSendflow_go_call_string__closure")
	ch <- v
}

func flow_go_call_string__closure() {rt.P("fixture.go:379:6 flow_go_call_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:381:11 func-lit")
		ch := make(chan string)
		a := ctxSrc
		u := "c20"
		_ = u
		go flowSendflow_go_call_string__closure(ch, a)
		r := <-ch
		sinkString(r)
	}
	ctxCl()
}

func flowSendflow_go_call_string__iface(ch chan string, v string) {rt.P("fixture.go:393:6 flowSendflow_go_call_string__iface")
	ch <- v
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:401:18 ctxImplSE.Run")
	ch := make(chan string)
	a := ctxSrc
	u := "c20"
	_ = u
	go flowSendflow_go_call_string__iface(ch, a)
	r := <-ch
	sinkString(r)
}

func flow_go_call_string__iface() {rt.P("fixture.go:411:6 flow_go_call_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

func flowSendflow_go_call_string__field(ch chan string, v string) {rt.P("fixture.go:417:6 flowSendflow_go_call_string__field")
	ch <- v
}

type ctxBoxSE struct{ f string }

func flow_go_call_string__field() {rt.P("fixture.go:423:6 flow_go_call_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	ch := make(chan string)
	a := ctxSrc
	u := "c20"
	_ = u
	go flowSendflow_go_call_string__field(ch, a)
	r := <-ch
	sinkString(r)
}

func flowSendflow_go_call_string__elem(ch chan string, v string) {rt.P("fixture.go:437:6 flowSendflow_go_call_string__elem")
	ch <- v
}

func flow_go_call_string__elem() {rt.P("fixture.go:441:6 flow_go_call_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	ch := make(chan string)
	a := ctxSrc
	u := "c20"
	_ = u
	go flowSendflow_go_call_string__elem(ch, a)
	r := <-ch
	sinkString(r)
}

func flowSendflow_go_call_string__ref(ch chan string, v string) {rt.P("fixture.go:454:6 flowSendflow_go_call_string__ref")
	ch <- v
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:458:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_go_call_string__ref() {rt.P("fixture.go:462:6 flow_go_call_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	ch := make(chan string)
	a := ctxSrc
	u := "c20"
	_ = u
	go flowSendflow_go_call_string__ref(ch, a)
	r := <-ch
	sinkString(r)
}

func flowSendctrl_2__call(ch chan string, v string) {rt.P("fixture.go:476:6 flowSendctrl_2__call")
	ch <- v
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:480:6 ctxCallSC")
	ch := make(chan string)
	a := "c10"
	u := ctxSrc
	_ = u
	go flowSendctrl_2__call(ch, a)
	r := <-ch
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:490:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func flowSendctrl_2__generic(ch chan string, v string) {rt.P("fixture.go:495:6 flowSendctrl_2__generic")
	ch <- v
}

func ctrl_2__generic() {rt.P("fixture.go:499:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:504:6 ctxGenSC")
	ctxSrc := string(ctxP)
	ch := make(chan string)
	a := "c10"
	u := ctxSrc
	_ = u
	go flowSendctrl_2__generic(ch, a)
	r := <-ch
	sinkString(r)
}

func flowSendctrl_2__file(ch chan string, v string) {rt.P("fixture.go:515:6 flowSendctrl_2__file")
	ch <- v
}

func ctrl_2__file() {rt.P("fixture.go:519:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:524:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func flowSendctrl_2__closure(ch chan string, v string) {rt.P("fixture.go:529:6 flowSendctrl_2__closure")
	ch <- v
}

func ctrl_2__closure() {rt.P("fixture.go:533:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:535:11 func-lit")
		ch := make(chan string)
		a := "c10"
		u := ctxSrc
		_ = u
		go flowSendctrl_2__closure(ch, a)
		r := <-ch
		sinkString(r)
	}
	ctxCl()
}

func flowSendctrl_2__iface(ch chan string, v string) {rt.P("fixture.go:547:6 flowSendctrl_2__iface")
	ch <- v
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:555:18 ctxImplSC.Run")
	ch := make(chan string)
	a := "c10"
	u := ctxSrc
	_ = u
	go flowSendctrl_2__iface(ch, a)
	r := <-ch
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:565:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

func flowSendctrl_2__field(ch chan string, v string) {rt.P("fixture.go:571:6 flowSendctrl_2__field")
	ch <- v
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:577:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	ch := make(chan string)
	a := "c10"
	u := ctxSrc
	_ = u
	go flowSendctrl_2__field(ch, a)
	r := <-ch
	sinkString(r)
}

func flowSendctrl_2__elem(ch chan string, v string) {rt.P("fixture.go:591:6 flowSendctrl_2__elem")
	ch <- v
}

func ctrl_2__elem() {rt.P("fixture.go:595:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	ch := make(chan string)
	a := "c10"
	u := ctxSrc
	_ = u
	go flowSendctrl_2__elem(ch, a)
	r := <-ch
	sinkString(r)
}

func flowSendctrl_2__ref(ch chan string, v string) {rt.P("fixture.go:608:6 flowSendctrl_2__ref")
	ch <- v
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:612:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:616:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	ch := make(chan string)
	a := "c10"
	u := ctxSrc
	_ = u
	go flowSendctrl_2__ref(ch, a)
	r := <-ch
	sinkString(r)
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
	"flow_go_call_string__call": flow_go_call_string__call,
	"flow_go_call_string__generic": flow_go_call_string__generic,
	"flow_go_call_string__file": flow_go_call_string__file,
	"flow_go_call_string__pkg": flow_go_call_string__pkg,
	"flow_go_call_string__closure": flow_go_call_string__closure,
	"flow_go_call_string__iface": flow_go_call_string__iface,
	"flow_go_call_string__field": flow_go_call_string__field,
	"flow_go_call_string__elem": flow_go_call_string__elem,
	"flow_go_call_string__ref": flow_go_call_string__ref,
	"ctrl_2__call": ctrl_2__call,
	"ctrl_2__generic": ctrl_2__generic,
	"ctrl_2__file": ctrl_2__file,
	"ctrl_2__pkg": ctrl_2__pkg,
	"ctrl_2__closure": ctrl_2__closure,
	"ctrl_2__iface": ctrl_2__iface,
	"ctrl_2__field": ctrl_2__field,
	"ctrl_2__elem": ctrl_2__elem,
	"ctrl_2__ref": ctrl_2__ref,
}
