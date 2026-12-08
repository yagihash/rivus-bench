package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/commclause--send-handoff/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_handoff__call_recv(ch chan int, done chan int) {rt.P("fixture.go:14:6 flow_handoff__call_recv")
	v := <-ch
	done <- v
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:19:6 ctxCallE")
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

func flow_handoff__call() {rt.P("fixture.go:33:6 flow_handoff__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_handoff__generic_recv(ch chan int, done chan int) {rt.P("fixture.go:38:6 flow_handoff__generic_recv")
	v := <-ch
	done <- v
}

func flow_handoff__generic() {rt.P("fixture.go:43:6 flow_handoff__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:48:6 ctxGenE")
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

func flow_handoff__file_recv(ch chan int, done chan int) {rt.P("fixture.go:63:6 flow_handoff__file_recv")
	v := <-ch
	done <- v
}

func flow_handoff__file() {rt.P("fixture.go:68:6 flow_handoff__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_handoff__pkg() {rt.P("fixture.go:73:6 flow_handoff__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_handoff__closure_recv(ch chan int, done chan int) {rt.P("fixture.go:78:6 flow_handoff__closure_recv")
	v := <-ch
	done <- v
}

func flow_handoff__closure() {rt.P("fixture.go:83:6 flow_handoff__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:85:11 func-lit")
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

func flow_handoff__iface_recv(ch chan int, done chan int) {rt.P("fixture.go:101:6 flow_handoff__iface_recv")
	v := <-ch
	done <- v
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:110:17 ctxImplE.Run")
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

func flow_handoff__iface() {rt.P("fixture.go:124:6 flow_handoff__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flow_handoff__field_recv(ch chan int, done chan int) {rt.P("fixture.go:130:6 flow_handoff__field_recv")
	v := <-ch
	done <- v
}

type ctxBoxE struct{ f int }

func flow_handoff__field() {rt.P("fixture.go:137:6 flow_handoff__field")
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

func flow_handoff__elem_recv(ch chan int, done chan int) {rt.P("fixture.go:155:6 flow_handoff__elem_recv")
	v := <-ch
	done <- v
}

func flow_handoff__elem() {rt.P("fixture.go:160:6 flow_handoff__elem")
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

func flow_handoff__ref_recv(ch chan int, done chan int) {rt.P("fixture.go:177:6 flow_handoff__ref_recv")
	v := <-ch
	done <- v
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:182:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_handoff__ref() {rt.P("fixture.go:186:6 flow_handoff__ref")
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

func ctrl_1__call_recv(ch chan int, done chan int) {rt.P("fixture.go:204:6 ctrl_1__call_recv")
	v := <-ch
	done <- v
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:209:6 ctxCallC")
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

func ctrl_1__call() {rt.P("fixture.go:223:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic_recv(ch chan int, done chan int) {rt.P("fixture.go:228:6 ctrl_1__generic_recv")
	v := <-ch
	done <- v
}

func ctrl_1__generic() {rt.P("fixture.go:233:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:238:6 ctxGenC")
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

func ctrl_1__file_recv(ch chan int, done chan int) {rt.P("fixture.go:253:6 ctrl_1__file_recv")
	v := <-ch
	done <- v
}

func ctrl_1__file() {rt.P("fixture.go:258:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:263:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure_recv(ch chan int, done chan int) {rt.P("fixture.go:268:6 ctrl_1__closure_recv")
	v := <-ch
	done <- v
}

func ctrl_1__closure() {rt.P("fixture.go:273:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:275:11 func-lit")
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

func ctrl_1__iface_recv(ch chan int, done chan int) {rt.P("fixture.go:291:6 ctrl_1__iface_recv")
	v := <-ch
	done <- v
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:300:17 ctxImplC.Run")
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

func ctrl_1__iface() {rt.P("fixture.go:314:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func ctrl_1__field_recv(ch chan int, done chan int) {rt.P("fixture.go:320:6 ctrl_1__field_recv")
	v := <-ch
	done <- v
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:327:6 ctrl_1__field")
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

func ctrl_1__elem_recv(ch chan int, done chan int) {rt.P("fixture.go:345:6 ctrl_1__elem_recv")
	v := <-ch
	done <- v
}

func ctrl_1__elem() {rt.P("fixture.go:350:6 ctrl_1__elem")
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

func ctrl_1__ref_recv(ch chan int, done chan int) {rt.P("fixture.go:367:6 ctrl_1__ref_recv")
	v := <-ch
	done <- v
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:372:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:376:6 ctrl_1__ref")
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

func flow_handoff_string__call_recv(ch chan string, done chan string) {rt.P("fixture.go:394:6 flow_handoff_string__call_recv")
	v := <-ch
	done <- v
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:399:6 ctxCallSE")
	ch := make(chan string)
	done := make(chan string)
	a := ctxSrc
	u := "c20"
	_ = u
	go flow_handoff_string__call_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sinkString(r)
}

func flow_handoff_string__call() {rt.P("fixture.go:413:6 flow_handoff_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flow_handoff_string__generic_recv(ch chan string, done chan string) {rt.P("fixture.go:418:6 flow_handoff_string__generic_recv")
	v := <-ch
	done <- v
}

func flow_handoff_string__generic() {rt.P("fixture.go:423:6 flow_handoff_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:428:6 ctxGenSE")
	ctxSrc := string(ctxP)
	ch := make(chan string)
	done := make(chan string)
	a := ctxSrc
	u := "c20"
	_ = u
	go flow_handoff_string__generic_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sinkString(r)
}

func flow_handoff_string__file_recv(ch chan string, done chan string) {rt.P("fixture.go:443:6 flow_handoff_string__file_recv")
	v := <-ch
	done <- v
}

func flow_handoff_string__file() {rt.P("fixture.go:448:6 flow_handoff_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_handoff_string__pkg() {rt.P("fixture.go:453:6 flow_handoff_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flow_handoff_string__closure_recv(ch chan string, done chan string) {rt.P("fixture.go:458:6 flow_handoff_string__closure_recv")
	v := <-ch
	done <- v
}

func flow_handoff_string__closure() {rt.P("fixture.go:463:6 flow_handoff_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:465:11 func-lit")
		ch := make(chan string)
		done := make(chan string)
		a := ctxSrc
		u := "c20"
		_ = u
		go flow_handoff_string__closure_recv(ch, done)
		select {
		case ch <- a:
		}
		r := <-done
		sinkString(r)
	}
	ctxCl()
}

func flow_handoff_string__iface_recv(ch chan string, done chan string) {rt.P("fixture.go:481:6 flow_handoff_string__iface_recv")
	v := <-ch
	done <- v
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:490:18 ctxImplSE.Run")
	ch := make(chan string)
	done := make(chan string)
	a := ctxSrc
	u := "c20"
	_ = u
	go flow_handoff_string__iface_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sinkString(r)
}

func flow_handoff_string__iface() {rt.P("fixture.go:504:6 flow_handoff_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

func flow_handoff_string__field_recv(ch chan string, done chan string) {rt.P("fixture.go:510:6 flow_handoff_string__field_recv")
	v := <-ch
	done <- v
}

type ctxBoxSE struct{ f string }

func flow_handoff_string__field() {rt.P("fixture.go:517:6 flow_handoff_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	ch := make(chan string)
	done := make(chan string)
	a := ctxSrc
	u := "c20"
	_ = u
	go flow_handoff_string__field_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sinkString(r)
}

func flow_handoff_string__elem_recv(ch chan string, done chan string) {rt.P("fixture.go:535:6 flow_handoff_string__elem_recv")
	v := <-ch
	done <- v
}

func flow_handoff_string__elem() {rt.P("fixture.go:540:6 flow_handoff_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	ch := make(chan string)
	done := make(chan string)
	a := ctxSrc
	u := "c20"
	_ = u
	go flow_handoff_string__elem_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sinkString(r)
}

func flow_handoff_string__ref_recv(ch chan string, done chan string) {rt.P("fixture.go:557:6 flow_handoff_string__ref_recv")
	v := <-ch
	done <- v
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:562:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_handoff_string__ref() {rt.P("fixture.go:566:6 flow_handoff_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	ch := make(chan string)
	done := make(chan string)
	a := ctxSrc
	u := "c20"
	_ = u
	go flow_handoff_string__ref_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sinkString(r)
}

func ctrl_2__call_recv(ch chan string, done chan string) {rt.P("fixture.go:584:6 ctrl_2__call_recv")
	v := <-ch
	done <- v
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:589:6 ctxCallSC")
	ch := make(chan string)
	done := make(chan string)
	a := "c10"
	u := ctxSrc
	_ = u
	go ctrl_2__call_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:603:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic_recv(ch chan string, done chan string) {rt.P("fixture.go:608:6 ctrl_2__generic_recv")
	v := <-ch
	done <- v
}

func ctrl_2__generic() {rt.P("fixture.go:613:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:618:6 ctxGenSC")
	ctxSrc := string(ctxP)
	ch := make(chan string)
	done := make(chan string)
	a := "c10"
	u := ctxSrc
	_ = u
	go ctrl_2__generic_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sinkString(r)
}

func ctrl_2__file_recv(ch chan string, done chan string) {rt.P("fixture.go:633:6 ctrl_2__file_recv")
	v := <-ch
	done <- v
}

func ctrl_2__file() {rt.P("fixture.go:638:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:643:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure_recv(ch chan string, done chan string) {rt.P("fixture.go:648:6 ctrl_2__closure_recv")
	v := <-ch
	done <- v
}

func ctrl_2__closure() {rt.P("fixture.go:653:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:655:11 func-lit")
		ch := make(chan string)
		done := make(chan string)
		a := "c10"
		u := ctxSrc
		_ = u
		go ctrl_2__closure_recv(ch, done)
		select {
		case ch <- a:
		}
		r := <-done
		sinkString(r)
	}
	ctxCl()
}

func ctrl_2__iface_recv(ch chan string, done chan string) {rt.P("fixture.go:671:6 ctrl_2__iface_recv")
	v := <-ch
	done <- v
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:680:18 ctxImplSC.Run")
	ch := make(chan string)
	done := make(chan string)
	a := "c10"
	u := ctxSrc
	_ = u
	go ctrl_2__iface_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:694:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

func ctrl_2__field_recv(ch chan string, done chan string) {rt.P("fixture.go:700:6 ctrl_2__field_recv")
	v := <-ch
	done <- v
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:707:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	ch := make(chan string)
	done := make(chan string)
	a := "c10"
	u := ctxSrc
	_ = u
	go ctrl_2__field_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sinkString(r)
}

func ctrl_2__elem_recv(ch chan string, done chan string) {rt.P("fixture.go:725:6 ctrl_2__elem_recv")
	v := <-ch
	done <- v
}

func ctrl_2__elem() {rt.P("fixture.go:730:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	ch := make(chan string)
	done := make(chan string)
	a := "c10"
	u := ctxSrc
	_ = u
	go ctrl_2__elem_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sinkString(r)
}

func ctrl_2__ref_recv(ch chan string, done chan string) {rt.P("fixture.go:747:6 ctrl_2__ref_recv")
	v := <-ch
	done <- v
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:752:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:756:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	ch := make(chan string)
	done := make(chan string)
	a := "c10"
	u := ctxSrc
	_ = u
	go ctrl_2__ref_recv(ch, done)
	select {
	case ch <- a:
	}
	r := <-done
	sinkString(r)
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
	"flow_handoff_string__call": flow_handoff_string__call,
	"flow_handoff_string__generic": flow_handoff_string__generic,
	"flow_handoff_string__file": flow_handoff_string__file,
	"flow_handoff_string__pkg": flow_handoff_string__pkg,
	"flow_handoff_string__closure": flow_handoff_string__closure,
	"flow_handoff_string__iface": flow_handoff_string__iface,
	"flow_handoff_string__field": flow_handoff_string__field,
	"flow_handoff_string__elem": flow_handoff_string__elem,
	"flow_handoff_string__ref": flow_handoff_string__ref,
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
