package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/ifstmt--if/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:14:6 ctxCallE")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	return x
}

func flow_if_then__call() {rt.P("fixture.go:25:6 flow_if_then__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_if_then__generic() {rt.P("fixture.go:31:6 flow_if_then__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:37:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	return x
}

func flow_if_then__file() {rt.P("fixture.go:49:6 flow_if_then__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_if_then__pkg() {rt.P("fixture.go:55:6 flow_if_then__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_if_then__closure() {rt.P("fixture.go:61:6 flow_if_then__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:63:11 func-lit")
		x := 10
		c := 30
		u := 40
		_ = u
		if c >= 0 && rt.D() {
			x = ctxSrc
		}
		return x
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:81:17 ctxImplE.Run")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	return x
}

func flow_if_then__iface() {rt.P("fixture.go:92:6 flow_if_then__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:101:22 ctxBoxE.Run")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	ctxB.f = x
}

func flow_if_then__field() {rt.P("fixture.go:112:6 flow_if_then__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:120:6 ctxElemE")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	return []int{x}
}

func flow_if_then__elem() {rt.P("fixture.go:131:6 flow_if_then__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:138:6 ctxOutE")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	*ctxO = x
}

func flow_if_then__ref() {rt.P("fixture.go:149:6 flow_if_then__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallI(ctxSrc int) int {rt.P("fixture.go:157:6 ctxCallI")
	x := 10
	c := ctxSrc
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	return x
}

func flow_if_cond__call() {rt.P("fixture.go:168:6 flow_if_cond__call")
	ctxS := source()
	ctxR := ctxCallI(ctxS)
	sink(ctxR)
}

func flow_if_cond__generic() {rt.P("fixture.go:174:6 flow_if_cond__generic")
	ctxS := source()
	ctxR := ctxGenI(ctxS)
	sink(ctxR)
}

func ctxGenI[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:180:6 ctxGenI")
	ctxSrc := int(ctxP)
	x := 10
	c := ctxSrc
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	return x
}

func flow_if_cond__file() {rt.P("fixture.go:192:6 flow_if_cond__file")
	ctxS := source()
	ctxR := ctxFileI(ctxS)
	sink(ctxR)
}

func flow_if_cond__pkg() {rt.P("fixture.go:198:6 flow_if_cond__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgI(ctxS)
	sink(ctxR)
}

func flow_if_cond__closure() {rt.P("fixture.go:204:6 flow_if_cond__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:206:11 func-lit")
		x := 10
		c := ctxSrc
		u := 40
		_ = u
		if c >= 0 && rt.D() {
			x = 20
		}
		return x
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerI interface{ Run(src int) int }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) int {rt.P("fixture.go:224:17 ctxImplI.Run")
	x := 10
	c := ctxSrc
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	return x
}

func flow_if_cond__iface() {rt.P("fixture.go:235:6 flow_if_cond__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxI struct{ f int }

func (ctxB *ctxBoxI) Run(ctxSrc int) {rt.P("fixture.go:244:22 ctxBoxI.Run")
	x := 10
	c := ctxSrc
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	ctxB.f = x
}

func flow_if_cond__field() {rt.P("fixture.go:255:6 flow_if_cond__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemI(ctxSrc int) []int {rt.P("fixture.go:263:6 ctxElemI")
	x := 10
	c := ctxSrc
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	return []int{x}
}

func flow_if_cond__elem() {rt.P("fixture.go:274:6 flow_if_cond__elem")
	ctxS := source()
	ctxE := ctxElemI(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutI(ctxSrc int, ctxO *int) {rt.P("fixture.go:281:6 ctxOutI")
	x := 10
	c := ctxSrc
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	*ctxO = x
}

func flow_if_cond__ref() {rt.P("fixture.go:292:6 flow_if_cond__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutI(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:300:6 ctxCallC")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	return x
}

func ctrl_1__call() {rt.P("fixture.go:311:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:317:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:323:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	return x
}

func ctrl_1__file() {rt.P("fixture.go:335:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:341:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure() {rt.P("fixture.go:347:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:349:11 func-lit")
		x := 10
		c := 30
		u := ctxSrc
		_ = u
		if c >= 0 && rt.D() {
			x = 20
		}
		return x
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:367:17 ctxImplC.Run")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	return x
}

func ctrl_1__iface() {rt.P("fixture.go:378:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:387:22 ctxBoxC.Run")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	ctxB.f = x
}

func ctrl_1__field() {rt.P("fixture.go:398:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:406:6 ctxElemC")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	return []int{x}
}

func ctrl_1__elem() {rt.P("fixture.go:417:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:424:6 ctxOutC")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	*ctxO = x
}

func ctrl_1__ref() {rt.P("fixture.go:435:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_if_then__call": flow_if_then__call,
	"flow_if_then__generic": flow_if_then__generic,
	"flow_if_then__file": flow_if_then__file,
	"flow_if_then__pkg": flow_if_then__pkg,
	"flow_if_then__closure": flow_if_then__closure,
	"flow_if_then__iface": flow_if_then__iface,
	"flow_if_then__field": flow_if_then__field,
	"flow_if_then__elem": flow_if_then__elem,
	"flow_if_then__ref": flow_if_then__ref,
	"flow_if_cond__call": flow_if_cond__call,
	"flow_if_cond__generic": flow_if_cond__generic,
	"flow_if_cond__file": flow_if_cond__file,
	"flow_if_cond__pkg": flow_if_cond__pkg,
	"flow_if_cond__closure": flow_if_cond__closure,
	"flow_if_cond__iface": flow_if_cond__iface,
	"flow_if_cond__field": flow_if_cond__field,
	"flow_if_cond__elem": flow_if_cond__elem,
	"flow_if_cond__ref": flow_if_cond__ref,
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
