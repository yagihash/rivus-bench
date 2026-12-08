package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_handoff__call_recv(ch chan int, done chan int) {rt.P("fixture.go:13:6 flow_handoff__call_recv")
	v := <-ch
	done <- v
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:18:6 ctxCallE")
	ch := make(chan int)
	done := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flow_handoff__call_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	return r
}

func flow_handoff__call() {rt.P("fixture.go:32:6 flow_handoff__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_handoff__generic_recv(ch chan int, done chan int) {rt.P("fixture.go:38:6 flow_handoff__generic_recv")
	v := <-ch
	done <- v
}

func flow_handoff__generic() {rt.P("fixture.go:43:6 flow_handoff__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:49:6 ctxGenE")
	ctxSrc := int(ctxP)
	ch := make(chan int)
	done := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flow_handoff__generic_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	return r
}

func flow_handoff__closure_recv(ch chan int, done chan int) {rt.P("fixture.go:64:6 flow_handoff__closure_recv")
	v := <-ch
	done <- v
}

func flow_handoff__closure() {rt.P("fixture.go:69:6 flow_handoff__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:71:11 func-lit")
		ch := make(chan int)
		done := make(chan int)
		a := ctxSrc
		u := 20
		_ = u
		go flow_handoff__closure_recv(ch, done)
		select {
		case ch <- a:
		}
		r := <-done
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flow_handoff__iface_recv(ch chan int, done chan int) {rt.P("fixture.go:88:6 flow_handoff__iface_recv")
	v := <-ch
	done <- v
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:97:17 ctxImplE.Run")
	ch := make(chan int)
	done := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flow_handoff__iface_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	return r
}

func flow_handoff__iface() {rt.P("fixture.go:111:6 flow_handoff__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flow_handoff__field_recv(ch chan int, done chan int) {rt.P("fixture.go:118:6 flow_handoff__field_recv")
	v := <-ch
	done <- v
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:125:22 ctxBoxE.Run")
	ch := make(chan int)
	done := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flow_handoff__field_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	ctxB.f = r
}

func flow_handoff__field() {rt.P("fixture.go:139:6 flow_handoff__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flow_handoff__elem_recv(ch chan int, done chan int) {rt.P("fixture.go:147:6 flow_handoff__elem_recv")
	v := <-ch
	done <- v
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:152:6 ctxElemE")
	ch := make(chan int)
	done := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flow_handoff__elem_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	return []int{r}
}

func flow_handoff__elem() {rt.P("fixture.go:166:6 flow_handoff__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flow_handoff__ref_recv(ch chan int, done chan int) {rt.P("fixture.go:173:6 flow_handoff__ref_recv")
	v := <-ch
	done <- v
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:178:6 ctxOutE")
	ch := make(chan int)
	done := make(chan int)
	a := ctxSrc
	u := 20
	_ = u
	go flow_handoff__ref_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	*ctxO = r
}

func flow_handoff__ref() {rt.P("fixture.go:192:6 flow_handoff__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctrl_1__call_recv(ch chan int, done chan int) {rt.P("fixture.go:200:6 ctrl_1__call_recv")
	v := <-ch
	done <- v
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:205:6 ctxCallC")
	ch := make(chan int)
	done := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go ctrl_1__call_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	return r
}

func ctrl_1__call() {rt.P("fixture.go:219:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic_recv(ch chan int, done chan int) {rt.P("fixture.go:225:6 ctrl_1__generic_recv")
	v := <-ch
	done <- v
}

func ctrl_1__generic() {rt.P("fixture.go:230:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:236:6 ctxGenC")
	ctxSrc := int(ctxP)
	ch := make(chan int)
	done := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go ctrl_1__generic_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	return r
}

func ctrl_1__closure_recv(ch chan int, done chan int) {rt.P("fixture.go:251:6 ctrl_1__closure_recv")
	v := <-ch
	done <- v
}

func ctrl_1__closure() {rt.P("fixture.go:256:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:258:11 func-lit")
		ch := make(chan int)
		done := make(chan int)
		a := 10
		u := ctxSrc
		_ = u
		go ctrl_1__closure_recv(ch, done)
		select {
		case ch <- a:
		}
		r := <-done
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func ctrl_1__iface_recv(ch chan int, done chan int) {rt.P("fixture.go:275:6 ctrl_1__iface_recv")
	v := <-ch
	done <- v
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:284:17 ctxImplC.Run")
	ch := make(chan int)
	done := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go ctrl_1__iface_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:298:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctrl_1__field_recv(ch chan int, done chan int) {rt.P("fixture.go:305:6 ctrl_1__field_recv")
	v := <-ch
	done <- v
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:312:22 ctxBoxC.Run")
	ch := make(chan int)
	done := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go ctrl_1__field_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:326:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctrl_1__elem_recv(ch chan int, done chan int) {rt.P("fixture.go:334:6 ctrl_1__elem_recv")
	v := <-ch
	done <- v
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:339:6 ctxElemC")
	ch := make(chan int)
	done := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go ctrl_1__elem_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:353:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctrl_1__ref_recv(ch chan int, done chan int) {rt.P("fixture.go:360:6 ctrl_1__ref_recv")
	v := <-ch
	done <- v
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:365:6 ctxOutC")
	ch := make(chan int)
	done := make(chan int)
	a := 10
	u := ctxSrc
	_ = u
	go ctrl_1__ref_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:379:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_handoff__call": flow_handoff__call,
	"flow_handoff__generic": flow_handoff__generic,
	"flow_handoff__closure": flow_handoff__closure,
	"flow_handoff__iface": flow_handoff__iface,
	"flow_handoff__field": flow_handoff__field,
	"flow_handoff__elem": flow_handoff__elem,
	"flow_handoff__ref": flow_handoff__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
