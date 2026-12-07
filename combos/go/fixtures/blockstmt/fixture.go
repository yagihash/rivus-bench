package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:13:6 ctxCallE")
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
	sink(x)
}

func flow_block_outer__call() {rt.P("fixture.go:27:6 flow_block_outer__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_block_outer__generic() {rt.P("fixture.go:32:6 flow_block_outer__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:37:6 ctxGenE")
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
	sink(x)
}

func flow_block_outer__closure() {rt.P("fixture.go:52:6 flow_block_outer__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:54:11 func-lit")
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
		sink(x)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:74:17 ctxImplE.Run")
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
	sink(x)
}

func flow_block_outer__iface() {rt.P("fixture.go:88:6 flow_block_outer__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_block_outer__field() {rt.P("fixture.go:96:6 flow_block_outer__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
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
	sink(x)
}

func flow_block_outer__elem() {rt.P("fixture.go:114:6 flow_block_outer__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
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
	sink(x)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:131:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_block_outer__ref() {rt.P("fixture.go:135:6 flow_block_outer__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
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
	sink(x)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:153:6 ctxCallC")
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
	sink(x)
}

func ctrl_1__call() {rt.P("fixture.go:167:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:172:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:177:6 ctxGenC")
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
	sink(x)
}

func ctrl_1__closure() {rt.P("fixture.go:192:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:194:11 func-lit")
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
		sink(x)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:214:17 ctxImplC.Run")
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
	sink(x)
}

func ctrl_1__iface() {rt.P("fixture.go:228:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:236:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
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
	sink(x)
}

func ctrl_1__elem() {rt.P("fixture.go:254:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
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
	sink(x)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:271:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:275:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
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
	sink(x)
}

var flowVariants = map[string]func(){
	"flow_block_outer__call": flow_block_outer__call,
	"flow_block_outer__generic": flow_block_outer__generic,
	"flow_block_outer__closure": flow_block_outer__closure,
	"flow_block_outer__iface": flow_block_outer__iface,
	"flow_block_outer__field": flow_block_outer__field,
	"flow_block_outer__elem": flow_block_outer__elem,
	"flow_block_outer__ref": flow_block_outer__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
