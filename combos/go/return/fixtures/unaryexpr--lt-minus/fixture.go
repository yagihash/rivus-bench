package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/unaryexpr--lt-minus/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:14:6 ctxCallE")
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
	return r
}

func flow_recv_first__call() {rt.P("fixture.go:34:6 flow_recv_first__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_recv_first__generic() {rt.P("fixture.go:40:6 flow_recv_first__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:46:6 ctxGenE")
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
	return r
}

func flow_recv_first__file() {rt.P("fixture.go:67:6 flow_recv_first__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_recv_first__pkg() {rt.P("fixture.go:73:6 flow_recv_first__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_recv_first__closure() {rt.P("fixture.go:79:6 flow_recv_first__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:81:11 func-lit")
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
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:108:17 ctxImplE.Run")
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
	return r
}

func flow_recv_first__iface() {rt.P("fixture.go:128:6 flow_recv_first__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:137:22 ctxBoxE.Run")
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
	ctxB.f = r
}

func flow_recv_first__field() {rt.P("fixture.go:157:6 flow_recv_first__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:165:6 ctxElemE")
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
	return []int{r}
}

func flow_recv_first__elem() {rt.P("fixture.go:185:6 flow_recv_first__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:192:6 ctxOutE")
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
	*ctxO = r
}

func flow_recv_first__ref() {rt.P("fixture.go:212:6 flow_recv_first__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:220:6 ctxCallC")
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
	return r
}

func ctrl_1__call() {rt.P("fixture.go:240:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:246:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:252:6 ctxGenC")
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
	return r
}

func ctrl_1__file() {rt.P("fixture.go:273:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:279:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure() {rt.P("fixture.go:285:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:287:11 func-lit")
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
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:314:17 ctxImplC.Run")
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
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:334:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:343:22 ctxBoxC.Run")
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
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:363:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:371:6 ctxElemC")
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
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:391:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:398:6 ctxOutC")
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
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:418:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
}
