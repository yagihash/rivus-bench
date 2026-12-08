package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowSendflow_go_call__call(ch chan int, v int) {rt.P("fixture.go:13:6 flowSendflow_go_call__call")
	ch <- v
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:17:6 ctxCallE")
	ch := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flowSendflow_go_call__call(ch, a)
	r := <-ch
	return r
}

func flow_go_call__call() {rt.P("fixture.go:27:6 flow_go_call__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flowSendflow_go_call__generic(ch chan int, v int) {rt.P("fixture.go:33:6 flowSendflow_go_call__generic")
	ch <- v
}

func flow_go_call__generic() {rt.P("fixture.go:37:6 flow_go_call__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:43:6 ctxGenE")
	ctxSrc := int(ctxP)
	ch := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flowSendflow_go_call__generic(ch, a)
	r := <-ch
	return r
}

func flowSendflow_go_call__closure(ch chan int, v int) {rt.P("fixture.go:54:6 flowSendflow_go_call__closure")
	ch <- v
}

func flow_go_call__closure() {rt.P("fixture.go:58:6 flow_go_call__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:60:11 func-lit")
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

func flowSendflow_go_call__iface(ch chan int, v int) {rt.P("fixture.go:73:6 flowSendflow_go_call__iface")
	ch <- v
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:81:17 ctxImplE.Run")
	ch := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flowSendflow_go_call__iface(ch, a)
	r := <-ch
	return r
}

func flow_go_call__iface() {rt.P("fixture.go:91:6 flow_go_call__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowSendflow_go_call__field(ch chan int, v int) {rt.P("fixture.go:98:6 flowSendflow_go_call__field")
	ch <- v
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:104:22 ctxBoxE.Run")
	ch := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flowSendflow_go_call__field(ch, a)
	r := <-ch
	ctxB.f = r
}

func flow_go_call__field() {rt.P("fixture.go:114:6 flow_go_call__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowSendflow_go_call__elem(ch chan int, v int) {rt.P("fixture.go:122:6 flowSendflow_go_call__elem")
	ch <- v
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:126:6 ctxElemE")
	ch := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flowSendflow_go_call__elem(ch, a)
	r := <-ch
	return []int{r}
}

func flow_go_call__elem() {rt.P("fixture.go:136:6 flow_go_call__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowSendflow_go_call__ref(ch chan int, v int) {rt.P("fixture.go:143:6 flowSendflow_go_call__ref")
	ch <- v
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:147:6 ctxOutE")
	ch := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flowSendflow_go_call__ref(ch, a)
	r := <-ch
	*ctxO = r
}

func flow_go_call__ref() {rt.P("fixture.go:157:6 flow_go_call__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func flowSendctrl_1__call(ch chan int, v int) {rt.P("fixture.go:165:6 flowSendctrl_1__call")
	ch <- v
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:169:6 ctxCallC")
	ch := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go flowSendctrl_1__call(ch, a)
	r := <-ch
	return r
}

func ctrl_1__call() {rt.P("fixture.go:179:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func flowSendctrl_1__generic(ch chan int, v int) {rt.P("fixture.go:185:6 flowSendctrl_1__generic")
	ch <- v
}

func ctrl_1__generic() {rt.P("fixture.go:189:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:195:6 ctxGenC")
	ctxSrc := int(ctxP)
	ch := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go flowSendctrl_1__generic(ch, a)
	r := <-ch
	return r
}

func flowSendctrl_1__closure(ch chan int, v int) {rt.P("fixture.go:206:6 flowSendctrl_1__closure")
	ch <- v
}

func ctrl_1__closure() {rt.P("fixture.go:210:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:212:11 func-lit")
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

func flowSendctrl_1__iface(ch chan int, v int) {rt.P("fixture.go:225:6 flowSendctrl_1__iface")
	ch <- v
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:233:17 ctxImplC.Run")
	ch := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go flowSendctrl_1__iface(ch, a)
	r := <-ch
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:243:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowSendctrl_1__field(ch chan int, v int) {rt.P("fixture.go:250:6 flowSendctrl_1__field")
	ch <- v
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:256:22 ctxBoxC.Run")
	ch := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go flowSendctrl_1__field(ch, a)
	r := <-ch
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:266:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowSendctrl_1__elem(ch chan int, v int) {rt.P("fixture.go:274:6 flowSendctrl_1__elem")
	ch <- v
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:278:6 ctxElemC")
	ch := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go flowSendctrl_1__elem(ch, a)
	r := <-ch
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:288:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowSendctrl_1__ref(ch chan int, v int) {rt.P("fixture.go:295:6 flowSendctrl_1__ref")
	ch <- v
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:299:6 ctxOutC")
	ch := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go flowSendctrl_1__ref(ch, a)
	r := <-ch
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:309:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_go_call__call": flow_go_call__call,
	"flow_go_call__generic": flow_go_call__generic,
	"flow_go_call__closure": flow_go_call__closure,
	"flow_go_call__iface": flow_go_call__iface,
	"flow_go_call__field": flow_go_call__field,
	"flow_go_call__elem": flow_go_call__elem,
	"flow_go_call__ref": flow_go_call__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
