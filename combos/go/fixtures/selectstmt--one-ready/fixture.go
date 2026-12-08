package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/selectstmt--one-ready/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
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

func flow_select_recv__call() {rt.P("fixture.go:31:6 flow_select_recv__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_select_recv__generic() {rt.P("fixture.go:36:6 flow_select_recv__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:41:6 ctxGenE")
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

func flow_select_recv__file() {rt.P("fixture.go:59:6 flow_select_recv__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_select_recv__pkg() {rt.P("fixture.go:64:6 flow_select_recv__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_select_recv__closure() {rt.P("fixture.go:69:6 flow_select_recv__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:71:11 func-lit")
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

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:94:17 ctxImplE.Run")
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

func flow_select_recv__iface() {rt.P("fixture.go:111:6 flow_select_recv__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_select_recv__field() {rt.P("fixture.go:119:6 flow_select_recv__field")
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

func flow_select_recv__elem() {rt.P("fixture.go:140:6 flow_select_recv__elem")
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

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:160:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_select_recv__ref() {rt.P("fixture.go:164:6 flow_select_recv__ref")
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

func ctxCallC(ctxSrc int) {rt.P("fixture.go:185:6 ctxCallC")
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

func ctrl_1__call() {rt.P("fixture.go:202:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:207:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:212:6 ctxGenC")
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

func ctrl_1__file() {rt.P("fixture.go:230:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:235:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:240:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:242:11 func-lit")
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

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:265:17 ctxImplC.Run")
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

func ctrl_1__iface() {rt.P("fixture.go:282:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:290:6 ctrl_1__field")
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

func ctrl_1__elem() {rt.P("fixture.go:311:6 ctrl_1__elem")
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

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:331:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:335:6 ctrl_1__ref")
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

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:356:6 ctxCallSE")
	ch := make(chan string, 1)
	other := make(chan string, 1)
	a := ctxSrc
	b := "c20"
	_ = b
	ch <- a
	r := ""
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = "mark"
	}
	sinkString(r)
}

func flow_select_recv_string__call() {rt.P("fixture.go:373:6 flow_select_recv_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flow_select_recv_string__generic() {rt.P("fixture.go:378:6 flow_select_recv_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:383:6 ctxGenSE")
	ctxSrc := string(ctxP)
	ch := make(chan string, 1)
	other := make(chan string, 1)
	a := ctxSrc
	b := "c20"
	_ = b
	ch <- a
	r := ""
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = "mark"
	}
	sinkString(r)
}

func flow_select_recv_string__file() {rt.P("fixture.go:401:6 flow_select_recv_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_select_recv_string__pkg() {rt.P("fixture.go:406:6 flow_select_recv_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flow_select_recv_string__closure() {rt.P("fixture.go:411:6 flow_select_recv_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:413:11 func-lit")
		ch := make(chan string, 1)
		other := make(chan string, 1)
		a := ctxSrc
		b := "c20"
		_ = b
		ch <- a
		r := ""
		select {
		case v := <-ch:
			r = v
		case <-other:
			r = "mark"
		}
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:436:18 ctxImplSE.Run")
	ch := make(chan string, 1)
	other := make(chan string, 1)
	a := ctxSrc
	b := "c20"
	_ = b
	ch <- a
	r := ""
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = "mark"
	}
	sinkString(r)
}

func flow_select_recv_string__iface() {rt.P("fixture.go:453:6 flow_select_recv_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type ctxBoxSE struct{ f string }

func flow_select_recv_string__field() {rt.P("fixture.go:461:6 flow_select_recv_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	ch := make(chan string, 1)
	other := make(chan string, 1)
	a := ctxSrc
	b := "c20"
	_ = b
	ch <- a
	r := ""
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = "mark"
	}
	sinkString(r)
}

func flow_select_recv_string__elem() {rt.P("fixture.go:482:6 flow_select_recv_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	ch := make(chan string, 1)
	other := make(chan string, 1)
	a := ctxSrc
	b := "c20"
	_ = b
	ch <- a
	r := ""
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = "mark"
	}
	sinkString(r)
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:502:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_select_recv_string__ref() {rt.P("fixture.go:506:6 flow_select_recv_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	ch := make(chan string, 1)
	other := make(chan string, 1)
	a := ctxSrc
	b := "c20"
	_ = b
	ch <- a
	r := ""
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = "mark"
	}
	sinkString(r)
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:527:6 ctxCallSC")
	ch := make(chan string, 1)
	other := make(chan string, 1)
	a := "c10"
	b := ctxSrc
	_ = b
	ch <- a
	r := ""
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = "mark"
	}
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:544:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic() {rt.P("fixture.go:549:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:554:6 ctxGenSC")
	ctxSrc := string(ctxP)
	ch := make(chan string, 1)
	other := make(chan string, 1)
	a := "c10"
	b := ctxSrc
	_ = b
	ch <- a
	r := ""
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = "mark"
	}
	sinkString(r)
}

func ctrl_2__file() {rt.P("fixture.go:572:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:577:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure() {rt.P("fixture.go:582:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:584:11 func-lit")
		ch := make(chan string, 1)
		other := make(chan string, 1)
		a := "c10"
		b := ctxSrc
		_ = b
		ch <- a
		r := ""
		select {
		case v := <-ch:
			r = v
		case <-other:
			r = "mark"
		}
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:607:18 ctxImplSC.Run")
	ch := make(chan string, 1)
	other := make(chan string, 1)
	a := "c10"
	b := ctxSrc
	_ = b
	ch <- a
	r := ""
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = "mark"
	}
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:624:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:632:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	ch := make(chan string, 1)
	other := make(chan string, 1)
	a := "c10"
	b := ctxSrc
	_ = b
	ch <- a
	r := ""
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = "mark"
	}
	sinkString(r)
}

func ctrl_2__elem() {rt.P("fixture.go:653:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	ch := make(chan string, 1)
	other := make(chan string, 1)
	a := "c10"
	b := ctxSrc
	_ = b
	ch <- a
	r := ""
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = "mark"
	}
	sinkString(r)
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:673:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:677:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	ch := make(chan string, 1)
	other := make(chan string, 1)
	a := "c10"
	b := ctxSrc
	_ = b
	ch <- a
	r := ""
	select {
	case v := <-ch:
		r = v
	case <-other:
		r = "mark"
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_select_recv__call": flow_select_recv__call,
	"flow_select_recv__generic": flow_select_recv__generic,
	"flow_select_recv__file": flow_select_recv__file,
	"flow_select_recv__pkg": flow_select_recv__pkg,
	"flow_select_recv__closure": flow_select_recv__closure,
	"flow_select_recv__iface": flow_select_recv__iface,
	"flow_select_recv__field": flow_select_recv__field,
	"flow_select_recv__elem": flow_select_recv__elem,
	"flow_select_recv__ref": flow_select_recv__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_select_recv_string__call": flow_select_recv_string__call,
	"flow_select_recv_string__generic": flow_select_recv_string__generic,
	"flow_select_recv_string__file": flow_select_recv_string__file,
	"flow_select_recv_string__pkg": flow_select_recv_string__pkg,
	"flow_select_recv_string__closure": flow_select_recv_string__closure,
	"flow_select_recv_string__iface": flow_select_recv_string__iface,
	"flow_select_recv_string__field": flow_select_recv_string__field,
	"flow_select_recv_string__elem": flow_select_recv_string__elem,
	"flow_select_recv_string__ref": flow_select_recv_string__ref,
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
