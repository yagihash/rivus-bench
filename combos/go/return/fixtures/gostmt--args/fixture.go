package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowSendflow_go_args_at_statement__call(ch chan int, v int) {rt.P("fixture.go:13:6 flowSendflow_go_args_at_statement__call")
	ch <- v
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:17:6 ctxCallE")
	ch := make(chan int)
	a := ctxSrc
	go flowSendflow_go_args_at_statement__call(ch, a)
	a = 20
	r := <-ch
	return r
}

func flow_go_args_at_statement__call() {rt.P("fixture.go:26:6 flow_go_args_at_statement__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flowSendflow_go_args_at_statement__generic(ch chan int, v int) {rt.P("fixture.go:32:6 flowSendflow_go_args_at_statement__generic")
	ch <- v
}

func flow_go_args_at_statement__generic() {rt.P("fixture.go:36:6 flow_go_args_at_statement__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:42:6 ctxGenE")
	ctxSrc := int(ctxP)
	ch := make(chan int)
	a := ctxSrc
	go flowSendflow_go_args_at_statement__generic(ch, a)
	a = 20
	r := <-ch
	return r
}

func flowSendflow_go_args_at_statement__closure(ch chan int, v int) {rt.P("fixture.go:52:6 flowSendflow_go_args_at_statement__closure")
	ch <- v
}

func flow_go_args_at_statement__closure() {rt.P("fixture.go:56:6 flow_go_args_at_statement__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:58:11 func-lit")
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

func flowSendflow_go_args_at_statement__iface(ch chan int, v int) {rt.P("fixture.go:70:6 flowSendflow_go_args_at_statement__iface")
	ch <- v
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:78:17 ctxImplE.Run")
	ch := make(chan int)
	a := ctxSrc
	go flowSendflow_go_args_at_statement__iface(ch, a)
	a = 20
	r := <-ch
	return r
}

func flow_go_args_at_statement__iface() {rt.P("fixture.go:87:6 flow_go_args_at_statement__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowSendflow_go_args_at_statement__field(ch chan int, v int) {rt.P("fixture.go:94:6 flowSendflow_go_args_at_statement__field")
	ch <- v
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:100:22 ctxBoxE.Run")
	ch := make(chan int)
	a := ctxSrc
	go flowSendflow_go_args_at_statement__field(ch, a)
	a = 20
	r := <-ch
	ctxB.f = r
}

func flow_go_args_at_statement__field() {rt.P("fixture.go:109:6 flow_go_args_at_statement__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowSendflow_go_args_at_statement__elem(ch chan int, v int) {rt.P("fixture.go:117:6 flowSendflow_go_args_at_statement__elem")
	ch <- v
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:121:6 ctxElemE")
	ch := make(chan int)
	a := ctxSrc
	go flowSendflow_go_args_at_statement__elem(ch, a)
	a = 20
	r := <-ch
	return []int{r}
}

func flow_go_args_at_statement__elem() {rt.P("fixture.go:130:6 flow_go_args_at_statement__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowSendflow_go_args_at_statement__ref(ch chan int, v int) {rt.P("fixture.go:137:6 flowSendflow_go_args_at_statement__ref")
	ch <- v
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:141:6 ctxOutE")
	ch := make(chan int)
	a := ctxSrc
	go flowSendflow_go_args_at_statement__ref(ch, a)
	a = 20
	r := <-ch
	*ctxO = r
}

func flow_go_args_at_statement__ref() {rt.P("fixture.go:150:6 flow_go_args_at_statement__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func flowSendctrl_1__call(ch chan int, v int) {rt.P("fixture.go:158:6 flowSendctrl_1__call")
	ch <- v
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:162:6 ctxCallC")
	ch := make(chan int)
	a := 10
	go flowSendctrl_1__call(ch, a)
	a = ctxSrc
	r := <-ch
	return r
}

func ctrl_1__call() {rt.P("fixture.go:171:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func flowSendctrl_1__generic(ch chan int, v int) {rt.P("fixture.go:177:6 flowSendctrl_1__generic")
	ch <- v
}

func ctrl_1__generic() {rt.P("fixture.go:181:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:187:6 ctxGenC")
	ctxSrc := int(ctxP)
	ch := make(chan int)
	a := 10
	go flowSendctrl_1__generic(ch, a)
	a = ctxSrc
	r := <-ch
	return r
}

func flowSendctrl_1__closure(ch chan int, v int) {rt.P("fixture.go:197:6 flowSendctrl_1__closure")
	ch <- v
}

func ctrl_1__closure() {rt.P("fixture.go:201:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:203:11 func-lit")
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

func flowSendctrl_1__iface(ch chan int, v int) {rt.P("fixture.go:215:6 flowSendctrl_1__iface")
	ch <- v
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:223:17 ctxImplC.Run")
	ch := make(chan int)
	a := 10
	go flowSendctrl_1__iface(ch, a)
	a = ctxSrc
	r := <-ch
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:232:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowSendctrl_1__field(ch chan int, v int) {rt.P("fixture.go:239:6 flowSendctrl_1__field")
	ch <- v
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:245:22 ctxBoxC.Run")
	ch := make(chan int)
	a := 10
	go flowSendctrl_1__field(ch, a)
	a = ctxSrc
	r := <-ch
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:254:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowSendctrl_1__elem(ch chan int, v int) {rt.P("fixture.go:262:6 flowSendctrl_1__elem")
	ch <- v
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:266:6 ctxElemC")
	ch := make(chan int)
	a := 10
	go flowSendctrl_1__elem(ch, a)
	a = ctxSrc
	r := <-ch
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:275:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowSendctrl_1__ref(ch chan int, v int) {rt.P("fixture.go:282:6 flowSendctrl_1__ref")
	ch <- v
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:286:6 ctxOutC")
	ch := make(chan int)
	a := 10
	go flowSendctrl_1__ref(ch, a)
	a = ctxSrc
	r := <-ch
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:295:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_go_args_at_statement__call": flow_go_args_at_statement__call,
	"flow_go_args_at_statement__generic": flow_go_args_at_statement__generic,
	"flow_go_args_at_statement__closure": flow_go_args_at_statement__closure,
	"flow_go_args_at_statement__iface": flow_go_args_at_statement__iface,
	"flow_go_args_at_statement__field": flow_go_args_at_statement__field,
	"flow_go_args_at_statement__elem": flow_go_args_at_statement__elem,
	"flow_go_args_at_statement__ref": flow_go_args_at_statement__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
