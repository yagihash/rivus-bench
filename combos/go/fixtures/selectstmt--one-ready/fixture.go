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
	other := make(chan int, 1)
	a := ctxSrc
	b := 20
	_ = b
	ch <- a
	r := 0
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = -5
	}
	sink(r)
}

func flow_select_recv__call() {rt.P("fixture.go:30:6 flow_select_recv__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_select_recv__generic() {rt.P("fixture.go:35:6 flow_select_recv__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:40:6 ctxGenE")
	ctxSrc := int(ctxP)
	ch := make(chan int, 1)
	other := make(chan int, 1)
	a := ctxSrc
	b := 20
	_ = b
	ch <- a
	r := 0
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = -5
	}
	sink(r)
}

func flow_select_recv__closure() {rt.P("fixture.go:58:6 flow_select_recv__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:60:11 func-lit")
		ch := make(chan int, 1)
		other := make(chan int, 1)
		a := ctxSrc
		b := 20
		_ = b
		ch <- a
		r := 0
		select {
		case v := <-ch:
			r = v
		case <-other:
			r = -5
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:83:17 ctxImplE.Run")
	ch := make(chan int, 1)
	other := make(chan int, 1)
	a := ctxSrc
	b := 20
	_ = b
	ch <- a
	r := 0
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = -5
	}
	sink(r)
}

func flow_select_recv__iface() {rt.P("fixture.go:100:6 flow_select_recv__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_select_recv__field() {rt.P("fixture.go:108:6 flow_select_recv__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	ch := make(chan int, 1)
	other := make(chan int, 1)
	a := ctxSrc
	b := 20
	_ = b
	ch <- a
	r := 0
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = -5
	}
	sink(r)
}

func flow_select_recv__elem() {rt.P("fixture.go:129:6 flow_select_recv__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	ch := make(chan int, 1)
	other := make(chan int, 1)
	a := ctxSrc
	b := 20
	_ = b
	ch <- a
	r := 0
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = -5
	}
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:149:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_select_recv__ref() {rt.P("fixture.go:153:6 flow_select_recv__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	ch := make(chan int, 1)
	other := make(chan int, 1)
	a := ctxSrc
	b := 20
	_ = b
	ch <- a
	r := 0
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = -5
	}
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:174:6 ctxCallC")
	ch := make(chan int, 1)
	other := make(chan int, 1)
	a := 10
	b := ctxSrc
	_ = b
	ch <- a
	r := 0
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = -5
	}
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:191:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:196:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:201:6 ctxGenC")
	ctxSrc := int(ctxP)
	ch := make(chan int, 1)
	other := make(chan int, 1)
	a := 10
	b := ctxSrc
	_ = b
	ch <- a
	r := 0
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = -5
	}
	sink(r)
}

func ctrl_1__closure() {rt.P("fixture.go:219:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:221:11 func-lit")
		ch := make(chan int, 1)
		other := make(chan int, 1)
		a := 10
		b := ctxSrc
		_ = b
		ch <- a
		r := 0
		select {
		case v := <-ch:
			r = v
		case <-other:
			r = -5
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:244:17 ctxImplC.Run")
	ch := make(chan int, 1)
	other := make(chan int, 1)
	a := 10
	b := ctxSrc
	_ = b
	ch <- a
	r := 0
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = -5
	}
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:261:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:269:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	ch := make(chan int, 1)
	other := make(chan int, 1)
	a := 10
	b := ctxSrc
	_ = b
	ch <- a
	r := 0
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = -5
	}
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:290:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	ch := make(chan int, 1)
	other := make(chan int, 1)
	a := 10
	b := ctxSrc
	_ = b
	ch <- a
	r := 0
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = -5
	}
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:310:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:314:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	ch := make(chan int, 1)
	other := make(chan int, 1)
	a := 10
	b := ctxSrc
	_ = b
	ch <- a
	r := 0
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = -5
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_select_recv__call": flow_select_recv__call,
	"flow_select_recv__generic": flow_select_recv__generic,
	"flow_select_recv__closure": flow_select_recv__closure,
	"flow_select_recv__iface": flow_select_recv__iface,
	"flow_select_recv__field": flow_select_recv__field,
	"flow_select_recv__elem": flow_select_recv__elem,
	"flow_select_recv__ref": flow_select_recv__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
