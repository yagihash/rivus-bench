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

func ctxCallE(ctxSrc int) {rt.P("fixture.go:18:6 ctxCallE")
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
	sink(r)
}

func flow_handoff__call() {rt.P("fixture.go:32:6 flow_handoff__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_handoff__generic_recv(ch chan int, done chan int) {rt.P("fixture.go:37:6 flow_handoff__generic_recv")
	v := <-ch
	done <- v
}

func flow_handoff__generic() {rt.P("fixture.go:42:6 flow_handoff__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:47:6 ctxGenE")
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
	sink(r)
}

func flow_handoff__closure_recv(ch chan int, done chan int) {rt.P("fixture.go:62:6 flow_handoff__closure_recv")
	v := <-ch
	done <- v
}

func flow_handoff__closure() {rt.P("fixture.go:67:6 flow_handoff__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:69:11 func-lit")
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
		sink(r)
	}
	ctxCl()
}

func flow_handoff__iface_recv(ch chan int, done chan int) {rt.P("fixture.go:85:6 flow_handoff__iface_recv")
	v := <-ch
	done <- v
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:94:17 ctxImplE.Run")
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
	sink(r)
}

func flow_handoff__iface() {rt.P("fixture.go:108:6 flow_handoff__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flow_handoff__field_recv(ch chan int, done chan int) {rt.P("fixture.go:114:6 flow_handoff__field_recv")
	v := <-ch
	done <- v
}

type ctxBoxE struct{ f int }

func flow_handoff__field() {rt.P("fixture.go:121:6 flow_handoff__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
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
	sink(r)
}

func flow_handoff__elem_recv(ch chan int, done chan int) {rt.P("fixture.go:139:6 flow_handoff__elem_recv")
	v := <-ch
	done <- v
}

func flow_handoff__elem() {rt.P("fixture.go:144:6 flow_handoff__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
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
	sink(r)
}

func flow_handoff__ref_recv(ch chan int, done chan int) {rt.P("fixture.go:161:6 flow_handoff__ref_recv")
	v := <-ch
	done <- v
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:166:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_handoff__ref() {rt.P("fixture.go:170:6 flow_handoff__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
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
	sink(r)
}

func ctrl_1__call_recv(ch chan int, done chan int) {rt.P("fixture.go:188:6 ctrl_1__call_recv")
	v := <-ch
	done <- v
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:193:6 ctxCallC")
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
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:207:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic_recv(ch chan int, done chan int) {rt.P("fixture.go:212:6 ctrl_1__generic_recv")
	v := <-ch
	done <- v
}

func ctrl_1__generic() {rt.P("fixture.go:217:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:222:6 ctxGenC")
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
	sink(r)
}

func ctrl_1__closure_recv(ch chan int, done chan int) {rt.P("fixture.go:237:6 ctrl_1__closure_recv")
	v := <-ch
	done <- v
}

func ctrl_1__closure() {rt.P("fixture.go:242:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:244:11 func-lit")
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
		sink(r)
	}
	ctxCl()
}

func ctrl_1__iface_recv(ch chan int, done chan int) {rt.P("fixture.go:260:6 ctrl_1__iface_recv")
	v := <-ch
	done <- v
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:269:17 ctxImplC.Run")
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
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:283:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func ctrl_1__field_recv(ch chan int, done chan int) {rt.P("fixture.go:289:6 ctrl_1__field_recv")
	v := <-ch
	done <- v
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:296:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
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
	sink(r)
}

func ctrl_1__elem_recv(ch chan int, done chan int) {rt.P("fixture.go:314:6 ctrl_1__elem_recv")
	v := <-ch
	done <- v
}

func ctrl_1__elem() {rt.P("fixture.go:319:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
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
	sink(r)
}

func ctrl_1__ref_recv(ch chan int, done chan int) {rt.P("fixture.go:336:6 ctrl_1__ref_recv")
	v := <-ch
	done <- v
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:341:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:345:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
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
	sink(r)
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
