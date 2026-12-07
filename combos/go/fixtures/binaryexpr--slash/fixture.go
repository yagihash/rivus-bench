package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/binaryexpr--slash/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	x := ctxSrc * 1000
	y := 20
	u := 30
	_ = u
	r := x / y
	sink(r)
}

func flow_left__call() {rt.P("fixture.go:23:6 flow_left__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_left__generic() {rt.P("fixture.go:28:6 flow_left__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:33:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc * 1000
	y := 20
	u := 30
	_ = u
	r := x / y
	sink(r)
}

func flow_left__file() {rt.P("fixture.go:43:6 flow_left__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_left__pkg() {rt.P("fixture.go:48:6 flow_left__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_left__closure() {rt.P("fixture.go:53:6 flow_left__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:55:11 func-lit")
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

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:70:17 ctxImplE.Run")
	x := ctxSrc * 1000
	y := 20
	u := 30
	_ = u
	r := x / y
	sink(r)
}

func flow_left__iface() {rt.P("fixture.go:79:6 flow_left__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_left__field() {rt.P("fixture.go:87:6 flow_left__field")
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

func flow_left__elem() {rt.P("fixture.go:100:6 flow_left__elem")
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

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:112:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_left__ref() {rt.P("fixture.go:116:6 flow_left__ref")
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

func ctxCallC(ctxSrc int) {rt.P("fixture.go:129:6 ctxCallC")
	x := 10 * 1000
	y := 20
	u := ctxSrc
	_ = u
	r := x / y
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:138:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:143:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:148:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10 * 1000
	y := 20
	u := ctxSrc
	_ = u
	r := x / y
	sink(r)
}

func ctrl_1__file() {rt.P("fixture.go:158:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:163:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:168:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:170:11 func-lit")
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

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:185:17 ctxImplC.Run")
	x := 10 * 1000
	y := 20
	u := ctxSrc
	_ = u
	r := x / y
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:194:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:202:6 ctrl_1__field")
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

func ctrl_1__elem() {rt.P("fixture.go:215:6 ctrl_1__elem")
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

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:227:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:231:6 ctrl_1__ref")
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
	"flow_left__file": flow_left__file,
	"flow_left__pkg": flow_left__pkg,
	"flow_left__closure": flow_left__closure,
	"flow_left__iface": flow_left__iface,
	"flow_left__field": flow_left__field,
	"flow_left__elem": flow_left__elem,
	"flow_left__ref": flow_left__ref,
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
