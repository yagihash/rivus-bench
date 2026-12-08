package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/gostmt--args/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowSendflow_go_args_at_statement__call(ch chan int, v int) {rt.P("fixture.go:14:6 flowSendflow_go_args_at_statement__call")
	ch <- v
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:18:6 ctxCallE")
	ch := make(chan int)
	a := ctxSrc
	go flowSendflow_go_args_at_statement__call(ch, a)
	a = 20
	r := <-ch
	return r
}

func flow_go_args_at_statement__call() {rt.P("fixture.go:27:6 flow_go_args_at_statement__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flowSendflow_go_args_at_statement__generic(ch chan int, v int) {rt.P("fixture.go:33:6 flowSendflow_go_args_at_statement__generic")
	ch <- v
}

func flow_go_args_at_statement__generic() {rt.P("fixture.go:37:6 flow_go_args_at_statement__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:43:6 ctxGenE")
	ctxSrc := int(ctxP)
	ch := make(chan int)
	a := ctxSrc
	go flowSendflow_go_args_at_statement__generic(ch, a)
	a = 20
	r := <-ch
	return r
}

func flowSendflow_go_args_at_statement__file(ch chan int, v int) {rt.P("fixture.go:53:6 flowSendflow_go_args_at_statement__file")
	ch <- v
}

func flow_go_args_at_statement__file() {rt.P("fixture.go:57:6 flow_go_args_at_statement__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_go_args_at_statement__pkg() {rt.P("fixture.go:63:6 flow_go_args_at_statement__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flowSendflow_go_args_at_statement__closure(ch chan int, v int) {rt.P("fixture.go:69:6 flowSendflow_go_args_at_statement__closure")
	ch <- v
}

func flow_go_args_at_statement__closure() {rt.P("fixture.go:73:6 flow_go_args_at_statement__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:75:11 func-lit")
		ch := make(chan int)
		a := ctxSrc
		go flowSendflow_go_args_at_statement__closure(ch, a)
		a = 20
		r := <-ch
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flowSendflow_go_args_at_statement__iface(ch chan int, v int) {rt.P("fixture.go:87:6 flowSendflow_go_args_at_statement__iface")
	ch <- v
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:95:17 ctxImplE.Run")
	ch := make(chan int)
	a := ctxSrc
	go flowSendflow_go_args_at_statement__iface(ch, a)
	a = 20
	r := <-ch
	return r
}

func flow_go_args_at_statement__iface() {rt.P("fixture.go:104:6 flow_go_args_at_statement__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowSendflow_go_args_at_statement__field(ch chan int, v int) {rt.P("fixture.go:111:6 flowSendflow_go_args_at_statement__field")
	ch <- v
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:117:22 ctxBoxE.Run")
	ch := make(chan int)
	a := ctxSrc
	go flowSendflow_go_args_at_statement__field(ch, a)
	a = 20
	r := <-ch
	ctxB.f = r
}

func flow_go_args_at_statement__field() {rt.P("fixture.go:126:6 flow_go_args_at_statement__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowSendflow_go_args_at_statement__elem(ch chan int, v int) {rt.P("fixture.go:134:6 flowSendflow_go_args_at_statement__elem")
	ch <- v
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:138:6 ctxElemE")
	ch := make(chan int)
	a := ctxSrc
	go flowSendflow_go_args_at_statement__elem(ch, a)
	a = 20
	r := <-ch
	return []int{r}
}

func flow_go_args_at_statement__elem() {rt.P("fixture.go:147:6 flow_go_args_at_statement__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowSendflow_go_args_at_statement__ref(ch chan int, v int) {rt.P("fixture.go:154:6 flowSendflow_go_args_at_statement__ref")
	ch <- v
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:158:6 ctxOutE")
	ch := make(chan int)
	a := ctxSrc
	go flowSendflow_go_args_at_statement__ref(ch, a)
	a = 20
	r := <-ch
	*ctxO = r
}

func flow_go_args_at_statement__ref() {rt.P("fixture.go:167:6 flow_go_args_at_statement__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func flowSendctrl_1__call(ch chan int, v int) {rt.P("fixture.go:175:6 flowSendctrl_1__call")
	ch <- v
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:179:6 ctxCallC")
	ch := make(chan int)
	a := 10
	go flowSendctrl_1__call(ch, a)
	a = ctxSrc
	r := <-ch
	return r
}

func ctrl_1__call() {rt.P("fixture.go:188:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func flowSendctrl_1__generic(ch chan int, v int) {rt.P("fixture.go:194:6 flowSendctrl_1__generic")
	ch <- v
}

func ctrl_1__generic() {rt.P("fixture.go:198:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:204:6 ctxGenC")
	ctxSrc := int(ctxP)
	ch := make(chan int)
	a := 10
	go flowSendctrl_1__generic(ch, a)
	a = ctxSrc
	r := <-ch
	return r
}

func flowSendctrl_1__file(ch chan int, v int) {rt.P("fixture.go:214:6 flowSendctrl_1__file")
	ch <- v
}

func ctrl_1__file() {rt.P("fixture.go:218:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:224:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func flowSendctrl_1__closure(ch chan int, v int) {rt.P("fixture.go:230:6 flowSendctrl_1__closure")
	ch <- v
}

func ctrl_1__closure() {rt.P("fixture.go:234:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:236:11 func-lit")
		ch := make(chan int)
		a := 10
		go flowSendctrl_1__closure(ch, a)
		a = ctxSrc
		r := <-ch
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flowSendctrl_1__iface(ch chan int, v int) {rt.P("fixture.go:248:6 flowSendctrl_1__iface")
	ch <- v
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:256:17 ctxImplC.Run")
	ch := make(chan int)
	a := 10
	go flowSendctrl_1__iface(ch, a)
	a = ctxSrc
	r := <-ch
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:265:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowSendctrl_1__field(ch chan int, v int) {rt.P("fixture.go:272:6 flowSendctrl_1__field")
	ch <- v
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:278:22 ctxBoxC.Run")
	ch := make(chan int)
	a := 10
	go flowSendctrl_1__field(ch, a)
	a = ctxSrc
	r := <-ch
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:287:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowSendctrl_1__elem(ch chan int, v int) {rt.P("fixture.go:295:6 flowSendctrl_1__elem")
	ch <- v
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:299:6 ctxElemC")
	ch := make(chan int)
	a := 10
	go flowSendctrl_1__elem(ch, a)
	a = ctxSrc
	r := <-ch
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:308:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowSendctrl_1__ref(ch chan int, v int) {rt.P("fixture.go:315:6 flowSendctrl_1__ref")
	ch <- v
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:319:6 ctxOutC")
	ch := make(chan int)
	a := 10
	go flowSendctrl_1__ref(ch, a)
	a = ctxSrc
	r := <-ch
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:328:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
