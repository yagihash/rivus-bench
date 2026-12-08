package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/commclause--default-first/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	ch := make(chan int, 1)
	a := ctxSrc
	b := 20
	u := 30
	_ = u
	if rt.D() {
		ch <- a
	}
	r := 0
	select {
	default:
		r = b
	case v := <-ch:
		r = v
	}
	sink(r)
}

func flow_default_ready__call() {rt.P("fixture.go:33:6 flow_default_ready__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_default_ready__generic() {rt.P("fixture.go:38:6 flow_default_ready__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:43:6 ctxGenE")
	ctxSrc := int(ctxP)
	ch := make(chan int, 1)
	a := ctxSrc
	b := 20
	u := 30
	_ = u
	if rt.D() {
		ch <- a
	}
	r := 0
	select {
	default:
		r = b
	case v := <-ch:
		r = v
	}
	sink(r)
}

func flow_default_ready__file() {rt.P("fixture.go:63:6 flow_default_ready__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_default_ready__pkg() {rt.P("fixture.go:68:6 flow_default_ready__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_default_ready__closure() {rt.P("fixture.go:73:6 flow_default_ready__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:75:11 func-lit")
		ch := make(chan int, 1)
		a := ctxSrc
		b := 20
		u := 30
		_ = u
		if rt.D() {
			ch <- a
		}
		r := 0
		select {
		default:
			r = b
		case v := <-ch:
			r = v
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:100:17 ctxImplE.Run")
	ch := make(chan int, 1)
	a := ctxSrc
	b := 20
	u := 30
	_ = u
	if rt.D() {
		ch <- a
	}
	r := 0
	select {
	default:
		r = b
	case v := <-ch:
		r = v
	}
	sink(r)
}

func flow_default_ready__iface() {rt.P("fixture.go:119:6 flow_default_ready__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_default_ready__field() {rt.P("fixture.go:127:6 flow_default_ready__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	ch := make(chan int, 1)
	a := ctxSrc
	b := 20
	u := 30
	_ = u
	if rt.D() {
		ch <- a
	}
	r := 0
	select {
	default:
		r = b
	case v := <-ch:
		r = v
	}
	sink(r)
}

func flow_default_ready__elem() {rt.P("fixture.go:150:6 flow_default_ready__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	ch := make(chan int, 1)
	a := ctxSrc
	b := 20
	u := 30
	_ = u
	if rt.D() {
		ch <- a
	}
	r := 0
	select {
	default:
		r = b
	case v := <-ch:
		r = v
	}
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:172:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_default_ready__ref() {rt.P("fixture.go:176:6 flow_default_ready__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	ch := make(chan int, 1)
	a := ctxSrc
	b := 20
	u := 30
	_ = u
	if rt.D() {
		ch <- a
	}
	r := 0
	select {
	default:
		r = b
	case v := <-ch:
		r = v
	}
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:199:6 ctxCallC")
	ch := make(chan int, 1)
	a := 10
	b := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	r := 0
	select {
	default:
		r = b
	case v := <-ch:
		r = v
	}
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:218:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:223:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:228:6 ctxGenC")
	ctxSrc := int(ctxP)
	ch := make(chan int, 1)
	a := 10
	b := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	r := 0
	select {
	default:
		r = b
	case v := <-ch:
		r = v
	}
	sink(r)
}

func ctrl_1__file() {rt.P("fixture.go:248:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:253:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:258:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:260:11 func-lit")
		ch := make(chan int, 1)
		a := 10
		b := 20
		u := ctxSrc
		_ = u
		if rt.D() {
			ch <- a
		}
		r := 0
		select {
		default:
			r = b
		case v := <-ch:
			r = v
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:285:17 ctxImplC.Run")
	ch := make(chan int, 1)
	a := 10
	b := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	r := 0
	select {
	default:
		r = b
	case v := <-ch:
		r = v
	}
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:304:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:312:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	ch := make(chan int, 1)
	a := 10
	b := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	r := 0
	select {
	default:
		r = b
	case v := <-ch:
		r = v
	}
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:335:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	ch := make(chan int, 1)
	a := 10
	b := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	r := 0
	select {
	default:
		r = b
	case v := <-ch:
		r = v
	}
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:357:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:361:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	ch := make(chan int, 1)
	a := 10
	b := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	r := 0
	select {
	default:
		r = b
	case v := <-ch:
		r = v
	}
	sink(r)
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:384:6 ctxCallSE")
	ch := make(chan string, 1)
	a := ctxSrc
	b := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		ch <- a
	}
	r := ""
	select {
	default:
		r = b
	case v := <-ch:
		r = v
	}
	sinkString(r)
}

func flow_default_ready_string__call() {rt.P("fixture.go:403:6 flow_default_ready_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flow_default_ready_string__generic() {rt.P("fixture.go:408:6 flow_default_ready_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:413:6 ctxGenSE")
	ctxSrc := string(ctxP)
	ch := make(chan string, 1)
	a := ctxSrc
	b := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		ch <- a
	}
	r := ""
	select {
	default:
		r = b
	case v := <-ch:
		r = v
	}
	sinkString(r)
}

func flow_default_ready_string__file() {rt.P("fixture.go:433:6 flow_default_ready_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_default_ready_string__pkg() {rt.P("fixture.go:438:6 flow_default_ready_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flow_default_ready_string__closure() {rt.P("fixture.go:443:6 flow_default_ready_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:445:11 func-lit")
		ch := make(chan string, 1)
		a := ctxSrc
		b := "c20"
		u := "c30"
		_ = u
		if rt.D() {
			ch <- a
		}
		r := ""
		select {
		default:
			r = b
		case v := <-ch:
			r = v
		}
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:470:18 ctxImplSE.Run")
	ch := make(chan string, 1)
	a := ctxSrc
	b := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		ch <- a
	}
	r := ""
	select {
	default:
		r = b
	case v := <-ch:
		r = v
	}
	sinkString(r)
}

func flow_default_ready_string__iface() {rt.P("fixture.go:489:6 flow_default_ready_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type ctxBoxSE struct{ f string }

func flow_default_ready_string__field() {rt.P("fixture.go:497:6 flow_default_ready_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	ch := make(chan string, 1)
	a := ctxSrc
	b := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		ch <- a
	}
	r := ""
	select {
	default:
		r = b
	case v := <-ch:
		r = v
	}
	sinkString(r)
}

func flow_default_ready_string__elem() {rt.P("fixture.go:520:6 flow_default_ready_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	ch := make(chan string, 1)
	a := ctxSrc
	b := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		ch <- a
	}
	r := ""
	select {
	default:
		r = b
	case v := <-ch:
		r = v
	}
	sinkString(r)
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:542:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_default_ready_string__ref() {rt.P("fixture.go:546:6 flow_default_ready_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	ch := make(chan string, 1)
	a := ctxSrc
	b := "c20"
	u := "c30"
	_ = u
	if rt.D() {
		ch <- a
	}
	r := ""
	select {
	default:
		r = b
	case v := <-ch:
		r = v
	}
	sinkString(r)
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:569:6 ctxCallSC")
	ch := make(chan string, 1)
	a := "c10"
	b := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	r := ""
	select {
	default:
		r = b
	case v := <-ch:
		r = v
	}
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:588:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic() {rt.P("fixture.go:593:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:598:6 ctxGenSC")
	ctxSrc := string(ctxP)
	ch := make(chan string, 1)
	a := "c10"
	b := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	r := ""
	select {
	default:
		r = b
	case v := <-ch:
		r = v
	}
	sinkString(r)
}

func ctrl_2__file() {rt.P("fixture.go:618:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:623:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure() {rt.P("fixture.go:628:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:630:11 func-lit")
		ch := make(chan string, 1)
		a := "c10"
		b := "c20"
		u := ctxSrc
		_ = u
		if rt.D() {
			ch <- a
		}
		r := ""
		select {
		default:
			r = b
		case v := <-ch:
			r = v
		}
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:655:18 ctxImplSC.Run")
	ch := make(chan string, 1)
	a := "c10"
	b := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	r := ""
	select {
	default:
		r = b
	case v := <-ch:
		r = v
	}
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:674:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:682:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	ch := make(chan string, 1)
	a := "c10"
	b := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	r := ""
	select {
	default:
		r = b
	case v := <-ch:
		r = v
	}
	sinkString(r)
}

func ctrl_2__elem() {rt.P("fixture.go:705:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	ch := make(chan string, 1)
	a := "c10"
	b := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	r := ""
	select {
	default:
		r = b
	case v := <-ch:
		r = v
	}
	sinkString(r)
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:727:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:731:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	ch := make(chan string, 1)
	a := "c10"
	b := "c20"
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- a
	}
	r := ""
	select {
	default:
		r = b
	case v := <-ch:
		r = v
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_default_ready__call": flow_default_ready__call,
	"flow_default_ready__generic": flow_default_ready__generic,
	"flow_default_ready__file": flow_default_ready__file,
	"flow_default_ready__pkg": flow_default_ready__pkg,
	"flow_default_ready__closure": flow_default_ready__closure,
	"flow_default_ready__iface": flow_default_ready__iface,
	"flow_default_ready__field": flow_default_ready__field,
	"flow_default_ready__elem": flow_default_ready__elem,
	"flow_default_ready__ref": flow_default_ready__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_default_ready_string__call": flow_default_ready_string__call,
	"flow_default_ready_string__generic": flow_default_ready_string__generic,
	"flow_default_ready_string__file": flow_default_ready_string__file,
	"flow_default_ready_string__pkg": flow_default_ready_string__pkg,
	"flow_default_ready_string__closure": flow_default_ready_string__closure,
	"flow_default_ready_string__iface": flow_default_ready_string__iface,
	"flow_default_ready_string__field": flow_default_ready_string__field,
	"flow_default_ready_string__elem": flow_default_ready_string__elem,
	"flow_default_ready_string__ref": flow_default_ready_string__ref,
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
