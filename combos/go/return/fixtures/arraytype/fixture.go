package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/arraytype/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:14:6 ctxCallE")
	a := [2]int{ctxSrc, -5}
	b := a
	a[0] = 20
	return b[0]
}

func flow_array_copy__call() {rt.P("fixture.go:21:6 flow_array_copy__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_array_copy__generic() {rt.P("fixture.go:27:6 flow_array_copy__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:33:6 ctxGenE")
	ctxSrc := int(ctxP)
	a := [2]int{ctxSrc, -5}
	b := a
	a[0] = 20
	return b[0]
}

func flow_array_copy__file() {rt.P("fixture.go:41:6 flow_array_copy__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_array_copy__pkg() {rt.P("fixture.go:47:6 flow_array_copy__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_array_copy__closure() {rt.P("fixture.go:53:6 flow_array_copy__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:55:11 func-lit")
		a := [2]int{ctxSrc, -5}
		b := a
		a[0] = 20
		return b[0]
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:69:17 ctxImplE.Run")
	a := [2]int{ctxSrc, -5}
	b := a
	a[0] = 20
	return b[0]
}

func flow_array_copy__iface() {rt.P("fixture.go:76:6 flow_array_copy__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:85:22 ctxBoxE.Run")
	a := [2]int{ctxSrc, -5}
	b := a
	a[0] = 20
	ctxB.f = b[0]
}

func flow_array_copy__field() {rt.P("fixture.go:92:6 flow_array_copy__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:100:6 ctxElemE")
	a := [2]int{ctxSrc, -5}
	b := a
	a[0] = 20
	return []int{b[0]}
}

func flow_array_copy__elem() {rt.P("fixture.go:107:6 flow_array_copy__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:114:6 ctxOutE")
	a := [2]int{ctxSrc, -5}
	b := a
	a[0] = 20
	*ctxO = b[0]
}

func flow_array_copy__ref() {rt.P("fixture.go:121:6 flow_array_copy__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:129:6 ctxCallC")
	a := [2]int{10, -5}
	b := a
	a[0] = ctxSrc
	return b[0]
}

func ctrl_1__call() {rt.P("fixture.go:136:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:142:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:148:6 ctxGenC")
	ctxSrc := int(ctxP)
	a := [2]int{10, -5}
	b := a
	a[0] = ctxSrc
	return b[0]
}

func ctrl_1__file() {rt.P("fixture.go:156:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:162:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure() {rt.P("fixture.go:168:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:170:11 func-lit")
		a := [2]int{10, -5}
		b := a
		a[0] = ctxSrc
		return b[0]
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:184:17 ctxImplC.Run")
	a := [2]int{10, -5}
	b := a
	a[0] = ctxSrc
	return b[0]
}

func ctrl_1__iface() {rt.P("fixture.go:191:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:200:22 ctxBoxC.Run")
	a := [2]int{10, -5}
	b := a
	a[0] = ctxSrc
	ctxB.f = b[0]
}

func ctrl_1__field() {rt.P("fixture.go:207:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:215:6 ctxElemC")
	a := [2]int{10, -5}
	b := a
	a[0] = ctxSrc
	return []int{b[0]}
}

func ctrl_1__elem() {rt.P("fixture.go:222:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:229:6 ctxOutC")
	a := [2]int{10, -5}
	b := a
	a[0] = ctxSrc
	*ctxO = b[0]
}

func ctrl_1__ref() {rt.P("fixture.go:236:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_array_copy__call": flow_array_copy__call,
	"flow_array_copy__generic": flow_array_copy__generic,
	"flow_array_copy__file": flow_array_copy__file,
	"flow_array_copy__pkg": flow_array_copy__pkg,
	"flow_array_copy__closure": flow_array_copy__closure,
	"flow_array_copy__iface": flow_array_copy__iface,
	"flow_array_copy__field": flow_array_copy__field,
	"flow_array_copy__elem": flow_array_copy__elem,
	"flow_array_copy__ref": flow_array_copy__ref,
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
