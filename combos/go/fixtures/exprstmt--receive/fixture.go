package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/exprstmt--receive/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	ch := make(chan int, 2)
	a := 10
	b := ctxSrc
	ch <- a
	ch <- b
	<-ch
	r := <-ch
	sink(r)
}

func flow_receive_next__call() {rt.P("fixture.go:25:6 flow_receive_next__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_receive_next__generic() {rt.P("fixture.go:30:6 flow_receive_next__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:35:6 ctxGenE")
	ctxSrc := int(ctxP)
	ch := make(chan int, 2)
	a := 10
	b := ctxSrc
	ch <- a
	ch <- b
	<-ch
	r := <-ch
	sink(r)
}

func flow_receive_next__file() {rt.P("fixture.go:47:6 flow_receive_next__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_receive_next__pkg() {rt.P("fixture.go:52:6 flow_receive_next__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_receive_next__closure() {rt.P("fixture.go:57:6 flow_receive_next__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:59:11 func-lit")
		ch := make(chan int, 2)
		a := 10
		b := ctxSrc
		ch <- a
		ch <- b
		<-ch
		r := <-ch
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:76:17 ctxImplE.Run")
	ch := make(chan int, 2)
	a := 10
	b := ctxSrc
	ch <- a
	ch <- b
	<-ch
	r := <-ch
	sink(r)
}

func flow_receive_next__iface() {rt.P("fixture.go:87:6 flow_receive_next__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_receive_next__field() {rt.P("fixture.go:95:6 flow_receive_next__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	ch := make(chan int, 2)
	a := 10
	b := ctxSrc
	ch <- a
	ch <- b
	<-ch
	r := <-ch
	sink(r)
}

func flow_receive_next__elem() {rt.P("fixture.go:110:6 flow_receive_next__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	ch := make(chan int, 2)
	a := 10
	b := ctxSrc
	ch <- a
	ch <- b
	<-ch
	r := <-ch
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:124:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_receive_next__ref() {rt.P("fixture.go:128:6 flow_receive_next__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	ch := make(chan int, 2)
	a := 10
	b := ctxSrc
	ch <- a
	ch <- b
	<-ch
	r := <-ch
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:143:6 ctxCallC")
	ch := make(chan int, 2)
	a := ctxSrc
	b := 20
	ch <- a
	ch <- b
	<-ch
	r := <-ch
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:154:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:159:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:164:6 ctxGenC")
	ctxSrc := int(ctxP)
	ch := make(chan int, 2)
	a := ctxSrc
	b := 20
	ch <- a
	ch <- b
	<-ch
	r := <-ch
	sink(r)
}

func ctrl_1__file() {rt.P("fixture.go:176:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:181:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:186:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:188:11 func-lit")
		ch := make(chan int, 2)
		a := ctxSrc
		b := 20
		ch <- a
		ch <- b
		<-ch
		r := <-ch
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:205:17 ctxImplC.Run")
	ch := make(chan int, 2)
	a := ctxSrc
	b := 20
	ch <- a
	ch <- b
	<-ch
	r := <-ch
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:216:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:224:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	ch := make(chan int, 2)
	a := ctxSrc
	b := 20
	ch <- a
	ch <- b
	<-ch
	r := <-ch
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:239:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	ch := make(chan int, 2)
	a := ctxSrc
	b := 20
	ch <- a
	ch <- b
	<-ch
	r := <-ch
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:253:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:257:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	ch := make(chan int, 2)
	a := ctxSrc
	b := 20
	ch <- a
	ch <- b
	<-ch
	r := <-ch
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_receive_next__call": flow_receive_next__call,
	"flow_receive_next__generic": flow_receive_next__generic,
	"flow_receive_next__file": flow_receive_next__file,
	"flow_receive_next__pkg": flow_receive_next__pkg,
	"flow_receive_next__closure": flow_receive_next__closure,
	"flow_receive_next__iface": flow_receive_next__iface,
	"flow_receive_next__field": flow_receive_next__field,
	"flow_receive_next__elem": flow_receive_next__elem,
	"flow_receive_next__ref": flow_receive_next__ref,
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
