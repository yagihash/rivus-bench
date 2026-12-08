package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:13:6 ctxCallE")
	ch := make(chan int, 1)
	a := ctxSrc
	v := 20
	ch <- a
	select {
	case v = <-ch:
	}
	return v
}

func flow_recv_assign__call() {rt.P("fixture.go:24:6 flow_recv_assign__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_recv_assign__generic() {rt.P("fixture.go:30:6 flow_recv_assign__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:36:6 ctxGenE")
	ctxSrc := int(ctxP)
	ch := make(chan int, 1)
	a := ctxSrc
	v := 20
	ch <- a
	select {
	case v = <-ch:
	}
	return v
}

func flow_recv_assign__closure() {rt.P("fixture.go:48:6 flow_recv_assign__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:50:11 func-lit")
		ch := make(chan int, 1)
		a := ctxSrc
		v := 20
		ch <- a
		select {
		case v = <-ch:
		}
		return v
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:68:17 ctxImplE.Run")
	ch := make(chan int, 1)
	a := ctxSrc
	v := 20
	ch <- a
	select {
	case v = <-ch:
	}
	return v
}

func flow_recv_assign__iface() {rt.P("fixture.go:79:6 flow_recv_assign__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:88:22 ctxBoxE.Run")
	ch := make(chan int, 1)
	a := ctxSrc
	v := 20
	ch <- a
	select {
	case v = <-ch:
	}
	ctxB.f = v
}

func flow_recv_assign__field() {rt.P("fixture.go:99:6 flow_recv_assign__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:107:6 ctxElemE")
	ch := make(chan int, 1)
	a := ctxSrc
	v := 20
	ch <- a
	select {
	case v = <-ch:
	}
	return []int{v}
}

func flow_recv_assign__elem() {rt.P("fixture.go:118:6 flow_recv_assign__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:125:6 ctxOutE")
	ch := make(chan int, 1)
	a := ctxSrc
	v := 20
	ch <- a
	select {
	case v = <-ch:
	}
	*ctxO = v
}

func flow_recv_assign__ref() {rt.P("fixture.go:136:6 flow_recv_assign__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:144:6 ctxCallC")
	ch := make(chan int, 1)
	a := 10
	v := ctxSrc
	ch <- a
	select {
	case v = <-ch:
	}
	return v
}

func ctrl_1__call() {rt.P("fixture.go:155:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:161:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:167:6 ctxGenC")
	ctxSrc := int(ctxP)
	ch := make(chan int, 1)
	a := 10
	v := ctxSrc
	ch <- a
	select {
	case v = <-ch:
	}
	return v
}

func ctrl_1__closure() {rt.P("fixture.go:179:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:181:11 func-lit")
		ch := make(chan int, 1)
		a := 10
		v := ctxSrc
		ch <- a
		select {
		case v = <-ch:
		}
		return v
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:199:17 ctxImplC.Run")
	ch := make(chan int, 1)
	a := 10
	v := ctxSrc
	ch <- a
	select {
	case v = <-ch:
	}
	return v
}

func ctrl_1__iface() {rt.P("fixture.go:210:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:219:22 ctxBoxC.Run")
	ch := make(chan int, 1)
	a := 10
	v := ctxSrc
	ch <- a
	select {
	case v = <-ch:
	}
	ctxB.f = v
}

func ctrl_1__field() {rt.P("fixture.go:230:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:238:6 ctxElemC")
	ch := make(chan int, 1)
	a := 10
	v := ctxSrc
	ch <- a
	select {
	case v = <-ch:
	}
	return []int{v}
}

func ctrl_1__elem() {rt.P("fixture.go:249:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:256:6 ctxOutC")
	ch := make(chan int, 1)
	a := 10
	v := ctxSrc
	ch <- a
	select {
	case v = <-ch:
	}
	*ctxO = v
}

func ctrl_1__ref() {rt.P("fixture.go:267:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_recv_assign__call": flow_recv_assign__call,
	"flow_recv_assign__generic": flow_recv_assign__generic,
	"flow_recv_assign__closure": flow_recv_assign__closure,
	"flow_recv_assign__iface": flow_recv_assign__iface,
	"flow_recv_assign__field": flow_recv_assign__field,
	"flow_recv_assign__elem": flow_recv_assign__elem,
	"flow_recv_assign__ref": flow_recv_assign__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
