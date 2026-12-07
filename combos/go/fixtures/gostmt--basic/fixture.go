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

func ctxCallE(ctxSrc int) {rt.P("fixture.go:17:6 ctxCallE")
	ch := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flowSendflow_go_call__call(ch, a)
	r := <-ch
	sink(r)
}

func flow_go_call__call() {rt.P("fixture.go:27:6 flow_go_call__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flowSendflow_go_call__generic(ch chan int, v int) {rt.P("fixture.go:32:6 flowSendflow_go_call__generic")
	ch <- v
}

func flow_go_call__generic() {rt.P("fixture.go:36:6 flow_go_call__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:41:6 ctxGenE")
	ctxSrc := int(ctxP)
	ch := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flowSendflow_go_call__generic(ch, a)
	r := <-ch
	sink(r)
}

func flowSendflow_go_call__closure(ch chan int, v int) {rt.P("fixture.go:52:6 flowSendflow_go_call__closure")
	ch <- v
}

func flow_go_call__closure() {rt.P("fixture.go:56:6 flow_go_call__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:58:11 func-lit")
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

func flowSendflow_go_call__iface(ch chan int, v int) {rt.P("fixture.go:70:6 flowSendflow_go_call__iface")
	ch <- v
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:78:17 ctxImplE.Run")
	ch := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flowSendflow_go_call__iface(ch, a)
	r := <-ch
	sink(r)
}

func flow_go_call__iface() {rt.P("fixture.go:88:6 flow_go_call__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flowSendflow_go_call__field(ch chan int, v int) {rt.P("fixture.go:94:6 flowSendflow_go_call__field")
	ch <- v
}

type ctxBoxE struct{ f int }

func flow_go_call__field() {rt.P("fixture.go:100:6 flow_go_call__field")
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

func flowSendflow_go_call__elem(ch chan int, v int) {rt.P("fixture.go:114:6 flowSendflow_go_call__elem")
	ch <- v
}

func flow_go_call__elem() {rt.P("fixture.go:118:6 flow_go_call__elem")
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

func flowSendflow_go_call__ref(ch chan int, v int) {rt.P("fixture.go:131:6 flowSendflow_go_call__ref")
	ch <- v
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:135:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_go_call__ref() {rt.P("fixture.go:139:6 flow_go_call__ref")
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

func flowSendctrl_1__call(ch chan int, v int) {rt.P("fixture.go:153:6 flowSendctrl_1__call")
	ch <- v
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:157:6 ctxCallC")
	ch := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go flowSendctrl_1__call(ch, a)
	r := <-ch
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:167:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func flowSendctrl_1__generic(ch chan int, v int) {rt.P("fixture.go:172:6 flowSendctrl_1__generic")
	ch <- v
}

func ctrl_1__generic() {rt.P("fixture.go:176:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:181:6 ctxGenC")
	ctxSrc := int(ctxP)
	ch := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go flowSendctrl_1__generic(ch, a)
	r := <-ch
	sink(r)
}

func flowSendctrl_1__closure(ch chan int, v int) {rt.P("fixture.go:192:6 flowSendctrl_1__closure")
	ch <- v
}

func ctrl_1__closure() {rt.P("fixture.go:196:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:198:11 func-lit")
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

func flowSendctrl_1__iface(ch chan int, v int) {rt.P("fixture.go:210:6 flowSendctrl_1__iface")
	ch <- v
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:218:17 ctxImplC.Run")
	ch := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go flowSendctrl_1__iface(ch, a)
	r := <-ch
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:228:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func flowSendctrl_1__field(ch chan int, v int) {rt.P("fixture.go:234:6 flowSendctrl_1__field")
	ch <- v
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:240:6 ctrl_1__field")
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

func flowSendctrl_1__elem(ch chan int, v int) {rt.P("fixture.go:254:6 flowSendctrl_1__elem")
	ch <- v
}

func ctrl_1__elem() {rt.P("fixture.go:258:6 ctrl_1__elem")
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

func flowSendctrl_1__ref(ch chan int, v int) {rt.P("fixture.go:271:6 flowSendctrl_1__ref")
	ch <- v
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:275:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:279:6 ctrl_1__ref")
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
