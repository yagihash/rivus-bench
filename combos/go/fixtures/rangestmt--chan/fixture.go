package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:13:6 ctxCallE")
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

func flow_chan_recv__call() {rt.P("fixture.go:27:6 flow_chan_recv__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_chan_recv__generic() {rt.P("fixture.go:32:6 flow_chan_recv__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:37:6 ctxGenE")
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

func flow_chan_recv__closure() {rt.P("fixture.go:52:6 flow_chan_recv__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:54:11 func-lit")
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

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:74:17 ctxImplE.Run")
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

func flow_chan_recv__iface() {rt.P("fixture.go:88:6 flow_chan_recv__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_chan_recv__field() {rt.P("fixture.go:96:6 flow_chan_recv__field")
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

func flow_chan_recv__elem() {rt.P("fixture.go:114:6 flow_chan_recv__elem")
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

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:131:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_chan_recv__ref() {rt.P("fixture.go:135:6 flow_chan_recv__ref")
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

func ctxCallC(ctxSrc int) {rt.P("fixture.go:153:6 ctxCallC")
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

func ctrl_1__call() {rt.P("fixture.go:167:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:172:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:177:6 ctxGenC")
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

func ctrl_1__closure() {rt.P("fixture.go:192:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:194:11 func-lit")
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

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:214:17 ctxImplC.Run")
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

func ctrl_1__iface() {rt.P("fixture.go:228:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:236:6 ctrl_1__field")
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

func ctrl_1__elem() {rt.P("fixture.go:254:6 ctrl_1__elem")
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

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:271:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:275:6 ctrl_1__ref")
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
	"flow_chan_recv__closure": flow_chan_recv__closure,
	"flow_chan_recv__iface": flow_chan_recv__iface,
	"flow_chan_recv__field": flow_chan_recv__field,
	"flow_chan_recv__elem": flow_chan_recv__elem,
	"flow_chan_recv__ref": flow_chan_recv__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
