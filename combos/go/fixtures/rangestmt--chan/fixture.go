package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/rangestmt--chan/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	ch := make(chan int, 1)
	a := ctxSrc
	u := 20
	_ = u
	ch <- a
	close(ch)
	r := 0
	for v := range ch {
		r = v
	}
	sink(r)
}

func flow_chan_recv__call() {rt.P("fixture.go:28:6 flow_chan_recv__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_chan_recv__generic() {rt.P("fixture.go:33:6 flow_chan_recv__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:38:6 ctxGenE")
	ctxSrc := int(ctxP)
	ch := make(chan int, 1)
	a := ctxSrc
	u := 20
	_ = u
	ch <- a
	close(ch)
	r := 0
	for v := range ch {
		r = v
	}
	sink(r)
}

func flow_chan_recv__file() {rt.P("fixture.go:53:6 flow_chan_recv__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_chan_recv__pkg() {rt.P("fixture.go:58:6 flow_chan_recv__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_chan_recv__closure() {rt.P("fixture.go:63:6 flow_chan_recv__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:65:11 func-lit")
		ch := make(chan int, 1)
		a := ctxSrc
		u := 20
		_ = u
		ch <- a
		close(ch)
		r := 0
		for v := range ch {
			r = v
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:85:17 ctxImplE.Run")
	ch := make(chan int, 1)
	a := ctxSrc
	u := 20
	_ = u
	ch <- a
	close(ch)
	r := 0
	for v := range ch {
		r = v
	}
	sink(r)
}

func flow_chan_recv__iface() {rt.P("fixture.go:99:6 flow_chan_recv__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_chan_recv__field() {rt.P("fixture.go:107:6 flow_chan_recv__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	ch := make(chan int, 1)
	a := ctxSrc
	u := 20
	_ = u
	ch <- a
	close(ch)
	r := 0
	for v := range ch {
		r = v
	}
	sink(r)
}

func flow_chan_recv__elem() {rt.P("fixture.go:125:6 flow_chan_recv__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	ch := make(chan int, 1)
	a := ctxSrc
	u := 20
	_ = u
	ch <- a
	close(ch)
	r := 0
	for v := range ch {
		r = v
	}
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:142:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_chan_recv__ref() {rt.P("fixture.go:146:6 flow_chan_recv__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	ch := make(chan int, 1)
	a := ctxSrc
	u := 20
	_ = u
	ch <- a
	close(ch)
	r := 0
	for v := range ch {
		r = v
	}
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:164:6 ctxCallC")
	ch := make(chan int, 1)
	a := 10
	u := ctxSrc
	_ = u
	ch <- a
	close(ch)
	r := 0
	for v := range ch {
		r = v
	}
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:178:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:183:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:188:6 ctxGenC")
	ctxSrc := int(ctxP)
	ch := make(chan int, 1)
	a := 10
	u := ctxSrc
	_ = u
	ch <- a
	close(ch)
	r := 0
	for v := range ch {
		r = v
	}
	sink(r)
}

func ctrl_1__file() {rt.P("fixture.go:203:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:208:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:213:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:215:11 func-lit")
		ch := make(chan int, 1)
		a := 10
		u := ctxSrc
		_ = u
		ch <- a
		close(ch)
		r := 0
		for v := range ch {
			r = v
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:235:17 ctxImplC.Run")
	ch := make(chan int, 1)
	a := 10
	u := ctxSrc
	_ = u
	ch <- a
	close(ch)
	r := 0
	for v := range ch {
		r = v
	}
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:249:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:257:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	ch := make(chan int, 1)
	a := 10
	u := ctxSrc
	_ = u
	ch <- a
	close(ch)
	r := 0
	for v := range ch {
		r = v
	}
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:275:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	ch := make(chan int, 1)
	a := 10
	u := ctxSrc
	_ = u
	ch <- a
	close(ch)
	r := 0
	for v := range ch {
		r = v
	}
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:292:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:296:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	ch := make(chan int, 1)
	a := 10
	u := ctxSrc
	_ = u
	ch <- a
	close(ch)
	r := 0
	for v := range ch {
		r = v
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_chan_recv__call": flow_chan_recv__call,
	"flow_chan_recv__generic": flow_chan_recv__generic,
	"flow_chan_recv__file": flow_chan_recv__file,
	"flow_chan_recv__pkg": flow_chan_recv__pkg,
	"flow_chan_recv__closure": flow_chan_recv__closure,
	"flow_chan_recv__iface": flow_chan_recv__iface,
	"flow_chan_recv__field": flow_chan_recv__field,
	"flow_chan_recv__elem": flow_chan_recv__elem,
	"flow_chan_recv__ref": flow_chan_recv__ref,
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
