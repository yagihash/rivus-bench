package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/unaryexpr--lt-minus/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	ch := make(chan int, 2)
	a := ctxSrc
	b := 20
	u := 30
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = -5
	}
	sink(r)
}

func flow_recv_first__call() {rt.P("fixture.go:34:6 flow_recv_first__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_recv_first__generic() {rt.P("fixture.go:39:6 flow_recv_first__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:44:6 ctxGenE")
	ctxSrc := int(ctxP)
	ch := make(chan int, 2)
	a := ctxSrc
	b := 20
	u := 30
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = -5
	}
	sink(r)
}

func flow_recv_first__file() {rt.P("fixture.go:65:6 flow_recv_first__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_recv_first__pkg() {rt.P("fixture.go:70:6 flow_recv_first__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_recv_first__closure() {rt.P("fixture.go:75:6 flow_recv_first__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:77:11 func-lit")
		ch := make(chan int, 2)
		a := ctxSrc
		b := 20
		u := 30
		_ = u
		ch <- a
		ch <- b
		v := <-ch
		w, ok := <-ch
		r := v
		if rt.D() {
			r = w
		}
		if !ok {
			r = -5
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:103:17 ctxImplE.Run")
	ch := make(chan int, 2)
	a := ctxSrc
	b := 20
	u := 30
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = -5
	}
	sink(r)
}

func flow_recv_first__iface() {rt.P("fixture.go:123:6 flow_recv_first__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_recv_first__field() {rt.P("fixture.go:131:6 flow_recv_first__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	ch := make(chan int, 2)
	a := ctxSrc
	b := 20
	u := 30
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = -5
	}
	sink(r)
}

func flow_recv_first__elem() {rt.P("fixture.go:155:6 flow_recv_first__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	ch := make(chan int, 2)
	a := ctxSrc
	b := 20
	u := 30
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = -5
	}
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:178:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_recv_first__ref() {rt.P("fixture.go:182:6 flow_recv_first__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	ch := make(chan int, 2)
	a := ctxSrc
	b := 20
	u := 30
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = -5
	}
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:206:6 ctxCallC")
	ch := make(chan int, 2)
	a := 10
	b := 20
	u := ctxSrc
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = -5
	}
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:226:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:231:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:236:6 ctxGenC")
	ctxSrc := int(ctxP)
	ch := make(chan int, 2)
	a := 10
	b := 20
	u := ctxSrc
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = -5
	}
	sink(r)
}

func ctrl_1__file() {rt.P("fixture.go:257:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:262:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:267:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:269:11 func-lit")
		ch := make(chan int, 2)
		a := 10
		b := 20
		u := ctxSrc
		_ = u
		ch <- a
		ch <- b
		v := <-ch
		w, ok := <-ch
		r := v
		if rt.D() {
			r = w
		}
		if !ok {
			r = -5
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:295:17 ctxImplC.Run")
	ch := make(chan int, 2)
	a := 10
	b := 20
	u := ctxSrc
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = -5
	}
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:315:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:323:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	ch := make(chan int, 2)
	a := 10
	b := 20
	u := ctxSrc
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = -5
	}
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:347:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	ch := make(chan int, 2)
	a := 10
	b := 20
	u := ctxSrc
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = -5
	}
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:370:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:374:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	ch := make(chan int, 2)
	a := 10
	b := 20
	u := ctxSrc
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = -5
	}
	sink(r)
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:398:6 ctxCallSE")
	ch := make(chan string, 2)
	a := ctxSrc
	b := "c20"
	u := "c30"
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = "mark"
	}
	sinkString(r)
}

func flow_recv_first_string__call() {rt.P("fixture.go:418:6 flow_recv_first_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flow_recv_first_string__generic() {rt.P("fixture.go:423:6 flow_recv_first_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:428:6 ctxGenSE")
	ctxSrc := string(ctxP)
	ch := make(chan string, 2)
	a := ctxSrc
	b := "c20"
	u := "c30"
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = "mark"
	}
	sinkString(r)
}

func flow_recv_first_string__file() {rt.P("fixture.go:449:6 flow_recv_first_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_recv_first_string__pkg() {rt.P("fixture.go:454:6 flow_recv_first_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flow_recv_first_string__closure() {rt.P("fixture.go:459:6 flow_recv_first_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:461:11 func-lit")
		ch := make(chan string, 2)
		a := ctxSrc
		b := "c20"
		u := "c30"
		_ = u
		ch <- a
		ch <- b
		v := <-ch
		w, ok := <-ch
		r := v
		if rt.D() {
			r = w
		}
		if !ok {
			r = "mark"
		}
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:487:18 ctxImplSE.Run")
	ch := make(chan string, 2)
	a := ctxSrc
	b := "c20"
	u := "c30"
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = "mark"
	}
	sinkString(r)
}

func flow_recv_first_string__iface() {rt.P("fixture.go:507:6 flow_recv_first_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type ctxBoxSE struct{ f string }

func flow_recv_first_string__field() {rt.P("fixture.go:515:6 flow_recv_first_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	ch := make(chan string, 2)
	a := ctxSrc
	b := "c20"
	u := "c30"
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = "mark"
	}
	sinkString(r)
}

func flow_recv_first_string__elem() {rt.P("fixture.go:539:6 flow_recv_first_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	ch := make(chan string, 2)
	a := ctxSrc
	b := "c20"
	u := "c30"
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = "mark"
	}
	sinkString(r)
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:562:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_recv_first_string__ref() {rt.P("fixture.go:566:6 flow_recv_first_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	ch := make(chan string, 2)
	a := ctxSrc
	b := "c20"
	u := "c30"
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = "mark"
	}
	sinkString(r)
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:590:6 ctxCallSC")
	ch := make(chan string, 2)
	a := "c10"
	b := "c20"
	u := ctxSrc
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = "mark"
	}
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:610:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic() {rt.P("fixture.go:615:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:620:6 ctxGenSC")
	ctxSrc := string(ctxP)
	ch := make(chan string, 2)
	a := "c10"
	b := "c20"
	u := ctxSrc
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = "mark"
	}
	sinkString(r)
}

func ctrl_2__file() {rt.P("fixture.go:641:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:646:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure() {rt.P("fixture.go:651:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:653:11 func-lit")
		ch := make(chan string, 2)
		a := "c10"
		b := "c20"
		u := ctxSrc
		_ = u
		ch <- a
		ch <- b
		v := <-ch
		w, ok := <-ch
		r := v
		if rt.D() {
			r = w
		}
		if !ok {
			r = "mark"
		}
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:679:18 ctxImplSC.Run")
	ch := make(chan string, 2)
	a := "c10"
	b := "c20"
	u := ctxSrc
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = "mark"
	}
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:699:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:707:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	ch := make(chan string, 2)
	a := "c10"
	b := "c20"
	u := ctxSrc
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = "mark"
	}
	sinkString(r)
}

func ctrl_2__elem() {rt.P("fixture.go:731:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	ch := make(chan string, 2)
	a := "c10"
	b := "c20"
	u := ctxSrc
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = "mark"
	}
	sinkString(r)
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:754:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:758:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	ch := make(chan string, 2)
	a := "c10"
	b := "c20"
	u := ctxSrc
	_ = u
	ch <- a
	ch <- b
	v := <-ch
	w, ok := <-ch
	r := v
	if rt.D() {
		r = w
	}
	if !ok {
		r = "mark"
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_recv_first__call": flow_recv_first__call,
	"flow_recv_first__generic": flow_recv_first__generic,
	"flow_recv_first__file": flow_recv_first__file,
	"flow_recv_first__pkg": flow_recv_first__pkg,
	"flow_recv_first__closure": flow_recv_first__closure,
	"flow_recv_first__iface": flow_recv_first__iface,
	"flow_recv_first__field": flow_recv_first__field,
	"flow_recv_first__elem": flow_recv_first__elem,
	"flow_recv_first__ref": flow_recv_first__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_recv_first_string__call": flow_recv_first_string__call,
	"flow_recv_first_string__generic": flow_recv_first_string__generic,
	"flow_recv_first_string__file": flow_recv_first_string__file,
	"flow_recv_first_string__pkg": flow_recv_first_string__pkg,
	"flow_recv_first_string__closure": flow_recv_first_string__closure,
	"flow_recv_first_string__iface": flow_recv_first_string__iface,
	"flow_recv_first_string__field": flow_recv_first_string__field,
	"flow_recv_first_string__elem": flow_recv_first_string__elem,
	"flow_recv_first_string__ref": flow_recv_first_string__ref,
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
