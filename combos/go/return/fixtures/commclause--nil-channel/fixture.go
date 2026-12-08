package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/commclause--nil-channel/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:14:6 ctxCallE")
	var none chan int
	ch := make(chan int, 1)
	a := ctxSrc
	ch <- a
	r := 0
	select {
	case v := <-none:
		r = v + 20
	case v := <-ch:
		r = v
	}
	return r
}

func flow_nil_other__call() {rt.P("fixture.go:29:6 flow_nil_other__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_nil_other__generic() {rt.P("fixture.go:35:6 flow_nil_other__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:41:6 ctxGenE")
	ctxSrc := int(ctxP)
	var none chan int
	ch := make(chan int, 1)
	a := ctxSrc
	ch <- a
	r := 0
	select {
	case v := <-none:
		r = v + 20
	case v := <-ch:
		r = v
	}
	return r
}

func flow_nil_other__file() {rt.P("fixture.go:57:6 flow_nil_other__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_nil_other__pkg() {rt.P("fixture.go:63:6 flow_nil_other__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_nil_other__closure() {rt.P("fixture.go:69:6 flow_nil_other__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:71:11 func-lit")
		var none chan int
		ch := make(chan int, 1)
		a := ctxSrc
		ch <- a
		r := 0
		select {
		case v := <-none:
			r = v + 20
		case v := <-ch:
			r = v
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:93:17 ctxImplE.Run")
	var none chan int
	ch := make(chan int, 1)
	a := ctxSrc
	ch <- a
	r := 0
	select {
	case v := <-none:
		r = v + 20
	case v := <-ch:
		r = v
	}
	return r
}

func flow_nil_other__iface() {rt.P("fixture.go:108:6 flow_nil_other__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:117:22 ctxBoxE.Run")
	var none chan int
	ch := make(chan int, 1)
	a := ctxSrc
	ch <- a
	r := 0
	select {
	case v := <-none:
		r = v + 20
	case v := <-ch:
		r = v
	}
	ctxB.f = r
}

func flow_nil_other__field() {rt.P("fixture.go:132:6 flow_nil_other__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:140:6 ctxElemE")
	var none chan int
	ch := make(chan int, 1)
	a := ctxSrc
	ch <- a
	r := 0
	select {
	case v := <-none:
		r = v + 20
	case v := <-ch:
		r = v
	}
	return []int{r}
}

func flow_nil_other__elem() {rt.P("fixture.go:155:6 flow_nil_other__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:162:6 ctxOutE")
	var none chan int
	ch := make(chan int, 1)
	a := ctxSrc
	ch <- a
	r := 0
	select {
	case v := <-none:
		r = v + 20
	case v := <-ch:
		r = v
	}
	*ctxO = r
}

func flow_nil_other__ref() {rt.P("fixture.go:177:6 flow_nil_other__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:185:6 ctxCallC")
	var none chan int
	ch := make(chan int, 1)
	a := 10
	ch <- a
	r := 0
	select {
	case v := <-none:
		r = v + ctxSrc
	case v := <-ch:
		r = v
	}
	return r
}

func ctrl_1__call() {rt.P("fixture.go:200:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:206:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:212:6 ctxGenC")
	ctxSrc := int(ctxP)
	var none chan int
	ch := make(chan int, 1)
	a := 10
	ch <- a
	r := 0
	select {
	case v := <-none:
		r = v + ctxSrc
	case v := <-ch:
		r = v
	}
	return r
}

func ctrl_1__file() {rt.P("fixture.go:228:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:234:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure() {rt.P("fixture.go:240:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:242:11 func-lit")
		var none chan int
		ch := make(chan int, 1)
		a := 10
		ch <- a
		r := 0
		select {
		case v := <-none:
			r = v + ctxSrc
		case v := <-ch:
			r = v
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:264:17 ctxImplC.Run")
	var none chan int
	ch := make(chan int, 1)
	a := 10
	ch <- a
	r := 0
	select {
	case v := <-none:
		r = v + ctxSrc
	case v := <-ch:
		r = v
	}
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:279:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:288:22 ctxBoxC.Run")
	var none chan int
	ch := make(chan int, 1)
	a := 10
	ch <- a
	r := 0
	select {
	case v := <-none:
		r = v + ctxSrc
	case v := <-ch:
		r = v
	}
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:303:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:311:6 ctxElemC")
	var none chan int
	ch := make(chan int, 1)
	a := 10
	ch <- a
	r := 0
	select {
	case v := <-none:
		r = v + ctxSrc
	case v := <-ch:
		r = v
	}
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:326:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:333:6 ctxOutC")
	var none chan int
	ch := make(chan int, 1)
	a := 10
	ch <- a
	r := 0
	select {
	case v := <-none:
		r = v + ctxSrc
	case v := <-ch:
		r = v
	}
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:348:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_nil_other__call": flow_nil_other__call,
	"flow_nil_other__generic": flow_nil_other__generic,
	"flow_nil_other__file": flow_nil_other__file,
	"flow_nil_other__pkg": flow_nil_other__pkg,
	"flow_nil_other__closure": flow_nil_other__closure,
	"flow_nil_other__iface": flow_nil_other__iface,
	"flow_nil_other__field": flow_nil_other__field,
	"flow_nil_other__elem": flow_nil_other__elem,
	"flow_nil_other__ref": flow_nil_other__ref,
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
