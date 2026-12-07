package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:13:6 ctxCallE")
	x := ctxSrc * 1000
	y := 20
	u := 30
	_ = u
	r := x / y
	sink(r)
}

func flow_left__call() {rt.P("fixture.go:22:6 flow_left__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_left__generic() {rt.P("fixture.go:27:6 flow_left__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:32:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc * 1000
	y := 20
	u := 30
	_ = u
	r := x / y
	sink(r)
}

func flow_left__closure() {rt.P("fixture.go:42:6 flow_left__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:44:11 func-lit")
		x := ctxSrc * 1000
		y := 20
		u := 30
		_ = u
		r := x / y
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:59:17 ctxImplE.Run")
	x := ctxSrc * 1000
	y := 20
	u := 30
	_ = u
	r := x / y
	sink(r)
}

func flow_left__iface() {rt.P("fixture.go:68:6 flow_left__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_left__field() {rt.P("fixture.go:76:6 flow_left__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc * 1000
	y := 20
	u := 30
	_ = u
	r := x / y
	sink(r)
}

func flow_left__elem() {rt.P("fixture.go:89:6 flow_left__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc * 1000
	y := 20
	u := 30
	_ = u
	r := x / y
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:101:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_left__ref() {rt.P("fixture.go:105:6 flow_left__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc * 1000
	y := 20
	u := 30
	_ = u
	r := x / y
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:118:6 ctxCallC")
	x := 10 * 1000
	y := 20
	u := ctxSrc
	_ = u
	r := x / y
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:127:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:132:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:137:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10 * 1000
	y := 20
	u := ctxSrc
	_ = u
	r := x / y
	sink(r)
}

func ctrl_1__closure() {rt.P("fixture.go:147:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:149:11 func-lit")
		x := 10 * 1000
		y := 20
		u := ctxSrc
		_ = u
		r := x / y
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:164:17 ctxImplC.Run")
	x := 10 * 1000
	y := 20
	u := ctxSrc
	_ = u
	r := x / y
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:173:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:181:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10 * 1000
	y := 20
	u := ctxSrc
	_ = u
	r := x / y
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:194:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10 * 1000
	y := 20
	u := ctxSrc
	_ = u
	r := x / y
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:206:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:210:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10 * 1000
	y := 20
	u := ctxSrc
	_ = u
	r := x / y
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_left__call": flow_left__call,
	"flow_left__generic": flow_left__generic,
	"flow_left__closure": flow_left__closure,
	"flow_left__iface": flow_left__iface,
	"flow_left__field": flow_left__field,
	"flow_left__elem": flow_left__elem,
	"flow_left__ref": flow_left__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
