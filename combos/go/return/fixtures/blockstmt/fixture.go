package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/blockstmt/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:14:6 ctxCallE")
	x := ctxSrc
	{
		x := 20
		_ = x
	}
	{
		if rt.D() {
			x = 30
		}
	}
	return x
}

func flow_block_outer__call() {rt.P("fixture.go:28:6 flow_block_outer__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_block_outer__generic() {rt.P("fixture.go:34:6 flow_block_outer__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:40:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	{
		x := 20
		_ = x
	}
	{
		if rt.D() {
			x = 30
		}
	}
	return x
}

func flow_block_outer__file() {rt.P("fixture.go:55:6 flow_block_outer__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_block_outer__pkg() {rt.P("fixture.go:61:6 flow_block_outer__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_block_outer__closure() {rt.P("fixture.go:67:6 flow_block_outer__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:69:11 func-lit")
		x := ctxSrc
		{
			x := 20
			_ = x
		}
		{
			if rt.D() {
				x = 30
			}
		}
		return x
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:90:17 ctxImplE.Run")
	x := ctxSrc
	{
		x := 20
		_ = x
	}
	{
		if rt.D() {
			x = 30
		}
	}
	return x
}

func flow_block_outer__iface() {rt.P("fixture.go:104:6 flow_block_outer__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:113:22 ctxBoxE.Run")
	x := ctxSrc
	{
		x := 20
		_ = x
	}
	{
		if rt.D() {
			x = 30
		}
	}
	ctxB.f = x
}

func flow_block_outer__field() {rt.P("fixture.go:127:6 flow_block_outer__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:135:6 ctxElemE")
	x := ctxSrc
	{
		x := 20
		_ = x
	}
	{
		if rt.D() {
			x = 30
		}
	}
	return []int{x}
}

func flow_block_outer__elem() {rt.P("fixture.go:149:6 flow_block_outer__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:156:6 ctxOutE")
	x := ctxSrc
	{
		x := 20
		_ = x
	}
	{
		if rt.D() {
			x = 30
		}
	}
	*ctxO = x
}

func flow_block_outer__ref() {rt.P("fixture.go:170:6 flow_block_outer__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:178:6 ctxCallC")
	x := 10
	{
		x := ctxSrc
		_ = x
	}
	{
		if rt.D() {
			x = 30
		}
	}
	return x
}

func ctrl_1__call() {rt.P("fixture.go:192:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:198:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:204:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	{
		x := ctxSrc
		_ = x
	}
	{
		if rt.D() {
			x = 30
		}
	}
	return x
}

func ctrl_1__file() {rt.P("fixture.go:219:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:225:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure() {rt.P("fixture.go:231:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:233:11 func-lit")
		x := 10
		{
			x := ctxSrc
			_ = x
		}
		{
			if rt.D() {
				x = 30
			}
		}
		return x
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:254:17 ctxImplC.Run")
	x := 10
	{
		x := ctxSrc
		_ = x
	}
	{
		if rt.D() {
			x = 30
		}
	}
	return x
}

func ctrl_1__iface() {rt.P("fixture.go:268:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:277:22 ctxBoxC.Run")
	x := 10
	{
		x := ctxSrc
		_ = x
	}
	{
		if rt.D() {
			x = 30
		}
	}
	ctxB.f = x
}

func ctrl_1__field() {rt.P("fixture.go:291:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:299:6 ctxElemC")
	x := 10
	{
		x := ctxSrc
		_ = x
	}
	{
		if rt.D() {
			x = 30
		}
	}
	return []int{x}
}

func ctrl_1__elem() {rt.P("fixture.go:313:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:320:6 ctxOutC")
	x := 10
	{
		x := ctxSrc
		_ = x
	}
	{
		if rt.D() {
			x = 30
		}
	}
	*ctxO = x
}

func ctrl_1__ref() {rt.P("fixture.go:334:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_block_outer__call": flow_block_outer__call,
	"flow_block_outer__generic": flow_block_outer__generic,
	"flow_block_outer__file": flow_block_outer__file,
	"flow_block_outer__pkg": flow_block_outer__pkg,
	"flow_block_outer__closure": flow_block_outer__closure,
	"flow_block_outer__iface": flow_block_outer__iface,
	"flow_block_outer__field": flow_block_outer__field,
	"flow_block_outer__elem": flow_block_outer__elem,
	"flow_block_outer__ref": flow_block_outer__ref,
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
