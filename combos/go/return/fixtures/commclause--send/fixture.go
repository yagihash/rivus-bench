package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/commclause--send/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:14:6 ctxCallE")
	ch := make(chan int, 1)
	a := ctxSrc
	b := 20
	u := 30
	_ = u
	if rt.D() {
		ch <- b
	}
	select {
	case ch <- a:
	default:
	}
	r := <-ch
	return r
}

func flow_send_ready__call() {rt.P("fixture.go:31:6 flow_send_ready__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_send_ready__generic() {rt.P("fixture.go:37:6 flow_send_ready__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:43:6 ctxGenE")
	ctxSrc := int(ctxP)
	ch := make(chan int, 1)
	a := ctxSrc
	b := 20
	u := 30
	_ = u
	if rt.D() {
		ch <- b
	}
	select {
	case ch <- a:
	default:
	}
	r := <-ch
	return r
}

func flow_send_ready__file() {rt.P("fixture.go:61:6 flow_send_ready__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_send_ready__pkg() {rt.P("fixture.go:67:6 flow_send_ready__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_send_ready__closure() {rt.P("fixture.go:73:6 flow_send_ready__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:75:11 func-lit")
		ch := make(chan int, 1)
		a := ctxSrc
		b := 20
		u := 30
		_ = u
		if rt.D() {
			ch <- b
		}
		select {
		case ch <- a:
		default:
		}
		r := <-ch
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:99:17 ctxImplE.Run")
	ch := make(chan int, 1)
	a := ctxSrc
	b := 20
	u := 30
	_ = u
	if rt.D() {
		ch <- b
	}
	select {
	case ch <- a:
	default:
	}
	r := <-ch
	return r
}

func flow_send_ready__iface() {rt.P("fixture.go:116:6 flow_send_ready__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:125:22 ctxBoxE.Run")
	ch := make(chan int, 1)
	a := ctxSrc
	b := 20
	u := 30
	_ = u
	if rt.D() {
		ch <- b
	}
	select {
	case ch <- a:
	default:
	}
	r := <-ch
	ctxB.f = r
}

func flow_send_ready__field() {rt.P("fixture.go:142:6 flow_send_ready__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:150:6 ctxElemE")
	ch := make(chan int, 1)
	a := ctxSrc
	b := 20
	u := 30
	_ = u
	if rt.D() {
		ch <- b
	}
	select {
	case ch <- a:
	default:
	}
	r := <-ch
	return []int{r}
}

func flow_send_ready__elem() {rt.P("fixture.go:167:6 flow_send_ready__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:174:6 ctxOutE")
	ch := make(chan int, 1)
	a := ctxSrc
	b := 20
	u := 30
	_ = u
	if rt.D() {
		ch <- b
	}
	select {
	case ch <- a:
	default:
	}
	r := <-ch
	*ctxO = r
}

func flow_send_ready__ref() {rt.P("fixture.go:191:6 flow_send_ready__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:199:6 ctxCallC")
	ch := make(chan int, 1)
	a := 10
	b := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- b
	}
	select {
	case ch <- a:
	default:
	}
	r := <-ch
	return r
}

func ctrl_1__call() {rt.P("fixture.go:216:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:222:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:228:6 ctxGenC")
	ctxSrc := int(ctxP)
	ch := make(chan int, 1)
	a := 10
	b := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- b
	}
	select {
	case ch <- a:
	default:
	}
	r := <-ch
	return r
}

func ctrl_1__file() {rt.P("fixture.go:246:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:252:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure() {rt.P("fixture.go:258:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:260:11 func-lit")
		ch := make(chan int, 1)
		a := 10
		b := 20
		u := ctxSrc
		_ = u
		if rt.D() {
			ch <- b
		}
		select {
		case ch <- a:
		default:
		}
		r := <-ch
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:284:17 ctxImplC.Run")
	ch := make(chan int, 1)
	a := 10
	b := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- b
	}
	select {
	case ch <- a:
	default:
	}
	r := <-ch
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:301:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:310:22 ctxBoxC.Run")
	ch := make(chan int, 1)
	a := 10
	b := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- b
	}
	select {
	case ch <- a:
	default:
	}
	r := <-ch
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:327:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:335:6 ctxElemC")
	ch := make(chan int, 1)
	a := 10
	b := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- b
	}
	select {
	case ch <- a:
	default:
	}
	r := <-ch
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:352:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:359:6 ctxOutC")
	ch := make(chan int, 1)
	a := 10
	b := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		ch <- b
	}
	select {
	case ch <- a:
	default:
	}
	r := <-ch
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:376:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_send_ready__call": flow_send_ready__call,
	"flow_send_ready__generic": flow_send_ready__generic,
	"flow_send_ready__file": flow_send_ready__file,
	"flow_send_ready__pkg": flow_send_ready__pkg,
	"flow_send_ready__closure": flow_send_ready__closure,
	"flow_send_ready__iface": flow_send_ready__iface,
	"flow_send_ready__field": flow_send_ready__field,
	"flow_send_ready__elem": flow_send_ready__elem,
	"flow_send_ready__ref": flow_send_ready__ref,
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
