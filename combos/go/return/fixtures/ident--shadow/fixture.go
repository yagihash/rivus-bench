package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/ident--shadow/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:14:6 ctxCallE")
	x := ctxSrc
	if rt.D() {
		x := 20
		_ = x
	}
	return x
}

func flow_outer__call() {rt.P("fixture.go:23:6 flow_outer__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_outer__generic() {rt.P("fixture.go:29:6 flow_outer__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:35:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	if rt.D() {
		x := 20
		_ = x
	}
	return x
}

func flow_outer__file() {rt.P("fixture.go:45:6 flow_outer__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_outer__pkg() {rt.P("fixture.go:51:6 flow_outer__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_outer__closure() {rt.P("fixture.go:57:6 flow_outer__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:59:11 func-lit")
		x := ctxSrc
		if rt.D() {
			x := 20
			_ = x
		}
		return x
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:75:17 ctxImplE.Run")
	x := ctxSrc
	if rt.D() {
		x := 20
		_ = x
	}
	return x
}

func flow_outer__iface() {rt.P("fixture.go:84:6 flow_outer__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:93:22 ctxBoxE.Run")
	x := ctxSrc
	if rt.D() {
		x := 20
		_ = x
	}
	ctxB.f = x
}

func flow_outer__field() {rt.P("fixture.go:102:6 flow_outer__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:110:6 ctxElemE")
	x := ctxSrc
	if rt.D() {
		x := 20
		_ = x
	}
	return []int{x}
}

func flow_outer__elem() {rt.P("fixture.go:119:6 flow_outer__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:126:6 ctxOutE")
	x := ctxSrc
	if rt.D() {
		x := 20
		_ = x
	}
	*ctxO = x
}

func flow_outer__ref() {rt.P("fixture.go:135:6 flow_outer__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:143:6 ctxCallC")
	x := 10
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	return x
}

func ctrl_1__call() {rt.P("fixture.go:152:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:158:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:164:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	return x
}

func ctrl_1__file() {rt.P("fixture.go:174:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:180:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure() {rt.P("fixture.go:186:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:188:11 func-lit")
		x := 10
		if rt.D() {
			x := ctxSrc
			_ = x
		}
		return x
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:204:17 ctxImplC.Run")
	x := 10
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	return x
}

func ctrl_1__iface() {rt.P("fixture.go:213:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:222:22 ctxBoxC.Run")
	x := 10
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	ctxB.f = x
}

func ctrl_1__field() {rt.P("fixture.go:231:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:239:6 ctxElemC")
	x := 10
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	return []int{x}
}

func ctrl_1__elem() {rt.P("fixture.go:248:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:255:6 ctxOutC")
	x := 10
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	*ctxO = x
}

func ctrl_1__ref() {rt.P("fixture.go:264:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_outer__call": flow_outer__call,
	"flow_outer__generic": flow_outer__generic,
	"flow_outer__file": flow_outer__file,
	"flow_outer__pkg": flow_outer__pkg,
	"flow_outer__closure": flow_outer__closure,
	"flow_outer__iface": flow_outer__iface,
	"flow_outer__field": flow_outer__field,
	"flow_outer__elem": flow_outer__elem,
	"flow_outer__ref": flow_outer__ref,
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
