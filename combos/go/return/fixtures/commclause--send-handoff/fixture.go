package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/commclause--send-handoff/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_handoff__call_recv(ch chan int, done chan int) {rt.P("fixture.go:14:6 flow_handoff__call_recv")
	v := <-ch
	done <- v
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:19:6 ctxCallE")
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

func flow_handoff__call() {rt.P("fixture.go:33:6 flow_handoff__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_handoff__generic_recv(ch chan int, done chan int) {rt.P("fixture.go:39:6 flow_handoff__generic_recv")
	v := <-ch
	done <- v
}

func flow_handoff__generic() {rt.P("fixture.go:44:6 flow_handoff__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:50:6 ctxGenE")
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

func flow_handoff__file_recv(ch chan int, done chan int) {rt.P("fixture.go:65:6 flow_handoff__file_recv")
	v := <-ch
	done <- v
}

func flow_handoff__file() {rt.P("fixture.go:70:6 flow_handoff__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_handoff__pkg() {rt.P("fixture.go:76:6 flow_handoff__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_handoff__closure_recv(ch chan int, done chan int) {rt.P("fixture.go:82:6 flow_handoff__closure_recv")
	v := <-ch
	done <- v
}

func flow_handoff__closure() {rt.P("fixture.go:87:6 flow_handoff__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:89:11 func-lit")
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

func flow_handoff__iface_recv(ch chan int, done chan int) {rt.P("fixture.go:106:6 flow_handoff__iface_recv")
	v := <-ch
	done <- v
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:115:17 ctxImplE.Run")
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

func flow_handoff__iface() {rt.P("fixture.go:129:6 flow_handoff__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flow_handoff__field_recv(ch chan int, done chan int) {rt.P("fixture.go:136:6 flow_handoff__field_recv")
	v := <-ch
	done <- v
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:143:22 ctxBoxE.Run")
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

func flow_handoff__field() {rt.P("fixture.go:157:6 flow_handoff__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flow_handoff__elem_recv(ch chan int, done chan int) {rt.P("fixture.go:165:6 flow_handoff__elem_recv")
	v := <-ch
	done <- v
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:170:6 ctxElemE")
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

func flow_handoff__elem() {rt.P("fixture.go:184:6 flow_handoff__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flow_handoff__ref_recv(ch chan int, done chan int) {rt.P("fixture.go:191:6 flow_handoff__ref_recv")
	v := <-ch
	done <- v
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:196:6 ctxOutE")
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

func flow_handoff__ref() {rt.P("fixture.go:210:6 flow_handoff__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctrl_1__call_recv(ch chan int, done chan int) {rt.P("fixture.go:218:6 ctrl_1__call_recv")
	v := <-ch
	done <- v
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:223:6 ctxCallC")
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

func ctrl_1__call() {rt.P("fixture.go:237:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic_recv(ch chan int, done chan int) {rt.P("fixture.go:243:6 ctrl_1__generic_recv")
	v := <-ch
	done <- v
}

func ctrl_1__generic() {rt.P("fixture.go:248:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:254:6 ctxGenC")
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

func ctrl_1__file_recv(ch chan int, done chan int) {rt.P("fixture.go:269:6 ctrl_1__file_recv")
	v := <-ch
	done <- v
}

func ctrl_1__file() {rt.P("fixture.go:274:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:280:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure_recv(ch chan int, done chan int) {rt.P("fixture.go:286:6 ctrl_1__closure_recv")
	v := <-ch
	done <- v
}

func ctrl_1__closure() {rt.P("fixture.go:291:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:293:11 func-lit")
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

func ctrl_1__iface_recv(ch chan int, done chan int) {rt.P("fixture.go:310:6 ctrl_1__iface_recv")
	v := <-ch
	done <- v
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:319:17 ctxImplC.Run")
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

func ctrl_1__iface() {rt.P("fixture.go:333:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctrl_1__field_recv(ch chan int, done chan int) {rt.P("fixture.go:340:6 ctrl_1__field_recv")
	v := <-ch
	done <- v
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:347:22 ctxBoxC.Run")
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

func ctrl_1__field() {rt.P("fixture.go:361:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctrl_1__elem_recv(ch chan int, done chan int) {rt.P("fixture.go:369:6 ctrl_1__elem_recv")
	v := <-ch
	done <- v
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:374:6 ctxElemC")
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

func ctrl_1__elem() {rt.P("fixture.go:388:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctrl_1__ref_recv(ch chan int, done chan int) {rt.P("fixture.go:395:6 ctrl_1__ref_recv")
	v := <-ch
	done <- v
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:400:6 ctxOutC")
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

func ctrl_1__ref() {rt.P("fixture.go:414:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_handoff__call": flow_handoff__call,
	"flow_handoff__generic": flow_handoff__generic,
	"flow_handoff__file": flow_handoff__file,
	"flow_handoff__pkg": flow_handoff__pkg,
	"flow_handoff__closure": flow_handoff__closure,
	"flow_handoff__iface": flow_handoff__iface,
	"flow_handoff__field": flow_handoff__field,
	"flow_handoff__elem": flow_handoff__elem,
	"flow_handoff__ref": flow_handoff__ref,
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
