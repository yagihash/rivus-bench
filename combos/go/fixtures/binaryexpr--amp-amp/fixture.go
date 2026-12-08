package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/binaryexpr--amp-amp/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sink(x)
}

func flow_then__call() {rt.P("fixture.go:25:6 flow_then__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_then__generic() {rt.P("fixture.go:30:6 flow_then__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:35:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sink(x)
}

func flow_then__file() {rt.P("fixture.go:47:6 flow_then__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_then__pkg() {rt.P("fixture.go:52:6 flow_then__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_then__closure() {rt.P("fixture.go:57:6 flow_then__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:59:11 func-lit")
		x := 10
		c := 30
		u := 40
		_ = u
		if c >= 0 && rt.D() {
			x = ctxSrc
		}
		sink(x)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:76:17 ctxImplE.Run")
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sink(x)
}

func flow_then__iface() {rt.P("fixture.go:87:6 flow_then__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_then__field() {rt.P("fixture.go:95:6 flow_then__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sink(x)
}

func flow_then__elem() {rt.P("fixture.go:110:6 flow_then__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sink(x)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:124:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_then__ref() {rt.P("fixture.go:128:6 flow_then__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	c := 30
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sink(x)
}

func ctxCallI(ctxSrc int) {rt.P("fixture.go:143:6 ctxCallI")
	x := 10
	c := ctxSrc
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

func flow_short_circuit__call() {rt.P("fixture.go:154:6 flow_short_circuit__call")
	ctxS := source()
	ctxCallI(ctxS)
}

func flow_short_circuit__generic() {rt.P("fixture.go:159:6 flow_short_circuit__generic")
	ctxS := source()
	ctxGenI(ctxS)
}

func ctxGenI[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:164:6 ctxGenI")
	ctxSrc := int(ctxP)
	x := 10
	c := ctxSrc
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

func flow_short_circuit__file() {rt.P("fixture.go:176:6 flow_short_circuit__file")
	ctxS := source()
	ctxFileI(ctxS)
}

func flow_short_circuit__pkg() {rt.P("fixture.go:181:6 flow_short_circuit__pkg")
	ctxS := source()
	carrier.CtxPkgI(ctxS)
}

func flow_short_circuit__closure() {rt.P("fixture.go:186:6 flow_short_circuit__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:188:11 func-lit")
		x := 10
		c := ctxSrc
		u := 40
		_ = u
		if c >= 0 && rt.D() {
			x = 20
		}
		sink(x)
	}
	ctxCl()
}

type ctxRunnerI interface{ Run(src int) }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) {rt.P("fixture.go:205:17 ctxImplI.Run")
	x := 10
	c := ctxSrc
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

func flow_short_circuit__iface() {rt.P("fixture.go:216:6 flow_short_circuit__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxR.Run(ctxS)
}

type ctxBoxI struct{ f int }

func flow_short_circuit__field() {rt.P("fixture.go:224:6 flow_short_circuit__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	c := ctxSrc
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

func flow_short_circuit__elem() {rt.P("fixture.go:239:6 flow_short_circuit__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	c := ctxSrc
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

func ctxStoreI(ctxP *int, ctxV int) {rt.P("fixture.go:253:6 ctxStoreI")
	*ctxP = ctxV
}

func flow_short_circuit__ref() {rt.P("fixture.go:257:6 flow_short_circuit__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreI(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	c := ctxSrc
	u := 40
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:272:6 ctxCallC")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

func ctrl_1__call() {rt.P("fixture.go:283:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:288:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:293:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

func ctrl_1__file() {rt.P("fixture.go:305:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:310:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:315:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:317:11 func-lit")
		x := 10
		c := 30
		u := ctxSrc
		_ = u
		if c >= 0 && rt.D() {
			x = 20
		}
		sink(x)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:334:17 ctxImplC.Run")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

func ctrl_1__iface() {rt.P("fixture.go:345:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:353:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

func ctrl_1__elem() {rt.P("fixture.go:368:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:382:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:386:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = 20
	}
	sink(x)
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:401:6 ctxCallSE")
	x := "c10"
	c := 30
	u := "c40"
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sinkString(x)
}

func flow_then_string__call() {rt.P("fixture.go:412:6 flow_then_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flow_then_string__generic() {rt.P("fixture.go:417:6 flow_then_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:422:6 ctxGenSE")
	ctxSrc := string(ctxP)
	x := "c10"
	c := 30
	u := "c40"
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sinkString(x)
}

func flow_then_string__file() {rt.P("fixture.go:434:6 flow_then_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_then_string__pkg() {rt.P("fixture.go:439:6 flow_then_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flow_then_string__closure() {rt.P("fixture.go:444:6 flow_then_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:446:11 func-lit")
		x := "c10"
		c := 30
		u := "c40"
		_ = u
		if c >= 0 && rt.D() {
			x = ctxSrc
		}
		sinkString(x)
	}
	ctxCl()
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:463:18 ctxImplSE.Run")
	x := "c10"
	c := 30
	u := "c40"
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sinkString(x)
}

func flow_then_string__iface() {rt.P("fixture.go:474:6 flow_then_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type ctxBoxSE struct{ f string }

func flow_then_string__field() {rt.P("fixture.go:482:6 flow_then_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := "c10"
	c := 30
	u := "c40"
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sinkString(x)
}

func flow_then_string__elem() {rt.P("fixture.go:497:6 flow_then_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := "c10"
	c := 30
	u := "c40"
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sinkString(x)
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:511:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_then_string__ref() {rt.P("fixture.go:515:6 flow_then_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := "c10"
	c := 30
	u := "c40"
	_ = u
	if c >= 0 && rt.D() {
		x = ctxSrc
	}
	sinkString(x)
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:530:6 ctxCallSC")
	x := "c10"
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = "c20"
	}
	sinkString(x)
}

func ctrl_2__call() {rt.P("fixture.go:541:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic() {rt.P("fixture.go:546:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:551:6 ctxGenSC")
	ctxSrc := string(ctxP)
	x := "c10"
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = "c20"
	}
	sinkString(x)
}

func ctrl_2__file() {rt.P("fixture.go:563:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:568:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure() {rt.P("fixture.go:573:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:575:11 func-lit")
		x := "c10"
		c := 30
		u := ctxSrc
		_ = u
		if c >= 0 && rt.D() {
			x = "c20"
		}
		sinkString(x)
	}
	ctxCl()
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:592:18 ctxImplSC.Run")
	x := "c10"
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = "c20"
	}
	sinkString(x)
}

func ctrl_2__iface() {rt.P("fixture.go:603:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:611:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := "c10"
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = "c20"
	}
	sinkString(x)
}

func ctrl_2__elem() {rt.P("fixture.go:626:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := "c10"
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = "c20"
	}
	sinkString(x)
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:640:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:644:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := "c10"
	c := 30
	u := ctxSrc
	_ = u
	if c >= 0 && rt.D() {
		x = "c20"
	}
	sinkString(x)
}

var flowVariants = map[string]func(){
	"flow_then__call": flow_then__call,
	"flow_then__generic": flow_then__generic,
	"flow_then__file": flow_then__file,
	"flow_then__pkg": flow_then__pkg,
	"flow_then__closure": flow_then__closure,
	"flow_then__iface": flow_then__iface,
	"flow_then__field": flow_then__field,
	"flow_then__elem": flow_then__elem,
	"flow_then__ref": flow_then__ref,
	"flow_short_circuit__call": flow_short_circuit__call,
	"flow_short_circuit__generic": flow_short_circuit__generic,
	"flow_short_circuit__file": flow_short_circuit__file,
	"flow_short_circuit__pkg": flow_short_circuit__pkg,
	"flow_short_circuit__closure": flow_short_circuit__closure,
	"flow_short_circuit__iface": flow_short_circuit__iface,
	"flow_short_circuit__field": flow_short_circuit__field,
	"flow_short_circuit__elem": flow_short_circuit__elem,
	"flow_short_circuit__ref": flow_short_circuit__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_then_string__call": flow_then_string__call,
	"flow_then_string__generic": flow_then_string__generic,
	"flow_then_string__file": flow_then_string__file,
	"flow_then_string__pkg": flow_then_string__pkg,
	"flow_then_string__closure": flow_then_string__closure,
	"flow_then_string__iface": flow_then_string__iface,
	"flow_then_string__field": flow_then_string__field,
	"flow_then_string__elem": flow_then_string__elem,
	"flow_then_string__ref": flow_then_string__ref,
	"ctrl_2__call": ctrl_2__call,
	"ctrl_2__generic": ctrl_2__generic,
	"ctrl_2__file": ctrl_2__file,
	"ctrl_2__pkg": ctrl_2__pkg,
	"ctrl_2__closure": ctrl_2__closure,
	"ctrl_2__iface": ctrl_2__iface,
	"ctrl_2__field": ctrl_2__field,
	"ctrl_2__elem": ctrl_2__elem,
	"ctrl_2__ref": ctrl_2__ref,
}
