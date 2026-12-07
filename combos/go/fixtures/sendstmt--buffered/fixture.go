package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:13:6 ctxCallE")
	ch := make(chan int, 2)
	a := ctxSrc
	b := 20
	ch <- a
	ch <- b
	r := <-ch
	sink(r)
}

func flow_buffered_first__call() {rt.P("fixture.go:23:6 flow_buffered_first__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_buffered_first__generic() {rt.P("fixture.go:28:6 flow_buffered_first__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:33:6 ctxGenE")
	ctxSrc := int(ctxP)
	ch := make(chan int, 2)
	a := ctxSrc
	b := 20
	ch <- a
	ch <- b
	r := <-ch
	sink(r)
}

func flow_buffered_first__closure() {rt.P("fixture.go:44:6 flow_buffered_first__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:46:11 func-lit")
		ch := make(chan int, 2)
		a := ctxSrc
		b := 20
		ch <- a
		ch <- b
		r := <-ch
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:62:17 ctxImplE.Run")
	ch := make(chan int, 2)
	a := ctxSrc
	b := 20
	ch <- a
	ch <- b
	r := <-ch
	sink(r)
}

func flow_buffered_first__iface() {rt.P("fixture.go:72:6 flow_buffered_first__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_buffered_first__field() {rt.P("fixture.go:80:6 flow_buffered_first__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	ch := make(chan int, 2)
	a := ctxSrc
	b := 20
	ch <- a
	ch <- b
	r := <-ch
	sink(r)
}

func flow_buffered_first__elem() {rt.P("fixture.go:94:6 flow_buffered_first__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	ch := make(chan int, 2)
	a := ctxSrc
	b := 20
	ch <- a
	ch <- b
	r := <-ch
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:107:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_buffered_first__ref() {rt.P("fixture.go:111:6 flow_buffered_first__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	ch := make(chan int, 2)
	a := ctxSrc
	b := 20
	ch <- a
	ch <- b
	r := <-ch
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:125:6 ctxCallC")
	ch := make(chan int, 2)
	a := 10
	b := ctxSrc
	ch <- a
	ch <- b
	r := <-ch
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:135:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:140:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:145:6 ctxGenC")
	ctxSrc := int(ctxP)
	ch := make(chan int, 2)
	a := 10
	b := ctxSrc
	ch <- a
	ch <- b
	r := <-ch
	sink(r)
}

func ctrl_1__closure() {rt.P("fixture.go:156:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:158:11 func-lit")
		ch := make(chan int, 2)
		a := 10
		b := ctxSrc
		ch <- a
		ch <- b
		r := <-ch
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:174:17 ctxImplC.Run")
	ch := make(chan int, 2)
	a := 10
	b := ctxSrc
	ch <- a
	ch <- b
	r := <-ch
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:184:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:192:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	ch := make(chan int, 2)
	a := 10
	b := ctxSrc
	ch <- a
	ch <- b
	r := <-ch
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:206:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	ch := make(chan int, 2)
	a := 10
	b := ctxSrc
	ch <- a
	ch <- b
	r := <-ch
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:219:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:223:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	ch := make(chan int, 2)
	a := 10
	b := ctxSrc
	ch <- a
	ch <- b
	r := <-ch
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_buffered_first__call": flow_buffered_first__call,
	"flow_buffered_first__generic": flow_buffered_first__generic,
	"flow_buffered_first__closure": flow_buffered_first__closure,
	"flow_buffered_first__iface": flow_buffered_first__iface,
	"flow_buffered_first__field": flow_buffered_first__field,
	"flow_buffered_first__elem": flow_buffered_first__elem,
	"flow_buffered_first__ref": flow_buffered_first__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
