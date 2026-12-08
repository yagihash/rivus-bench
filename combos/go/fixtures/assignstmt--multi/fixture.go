package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/assignstmt--multi/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	x := 10
	y := ctxSrc
	x, y = y, x
	_ = y
	sink(x)
}

func flow_swap__call() {rt.P("fixture.go:22:6 flow_swap__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_swap__generic() {rt.P("fixture.go:27:6 flow_swap__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:32:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := 10
	y := ctxSrc
	x, y = y, x
	_ = y
	sink(x)
}

func flow_swap__file() {rt.P("fixture.go:41:6 flow_swap__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_swap__pkg() {rt.P("fixture.go:46:6 flow_swap__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_swap__closure() {rt.P("fixture.go:51:6 flow_swap__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:53:11 func-lit")
		x := 10
		y := ctxSrc
		x, y = y, x
		_ = y
		sink(x)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:67:17 ctxImplE.Run")
	x := 10
	y := ctxSrc
	x, y = y, x
	_ = y
	sink(x)
}

func flow_swap__iface() {rt.P("fixture.go:75:6 flow_swap__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_swap__field() {rt.P("fixture.go:83:6 flow_swap__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	y := ctxSrc
	x, y = y, x
	_ = y
	sink(x)
}

func flow_swap__elem() {rt.P("fixture.go:95:6 flow_swap__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	y := ctxSrc
	x, y = y, x
	_ = y
	sink(x)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:106:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_swap__ref() {rt.P("fixture.go:110:6 flow_swap__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	y := ctxSrc
	x, y = y, x
	_ = y
	sink(x)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:122:6 ctxCallC")
	x := ctxSrc
	y := 20
	x, y = y, x
	_ = y
	sink(x)
}

func ctrl_1__call() {rt.P("fixture.go:130:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:135:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:140:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := ctxSrc
	y := 20
	x, y = y, x
	_ = y
	sink(x)
}

func ctrl_1__file() {rt.P("fixture.go:149:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:154:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:159:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:161:11 func-lit")
		x := ctxSrc
		y := 20
		x, y = y, x
		_ = y
		sink(x)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:175:17 ctxImplC.Run")
	x := ctxSrc
	y := 20
	x, y = y, x
	_ = y
	sink(x)
}

func ctrl_1__iface() {rt.P("fixture.go:183:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:191:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	y := 20
	x, y = y, x
	_ = y
	sink(x)
}

func ctrl_1__elem() {rt.P("fixture.go:203:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	y := 20
	x, y = y, x
	_ = y
	sink(x)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:214:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:218:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	y := 20
	x, y = y, x
	_ = y
	sink(x)
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:230:6 ctxCallSE")
	x := "c10"
	y := ctxSrc
	x, y = y, x
	_ = y
	sinkString(x)
}

func flow_swap_string__call() {rt.P("fixture.go:238:6 flow_swap_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flow_swap_string__generic() {rt.P("fixture.go:243:6 flow_swap_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:248:6 ctxGenSE")
	ctxSrc := string(ctxP)
	x := "c10"
	y := ctxSrc
	x, y = y, x
	_ = y
	sinkString(x)
}

func flow_swap_string__file() {rt.P("fixture.go:257:6 flow_swap_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_swap_string__pkg() {rt.P("fixture.go:262:6 flow_swap_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flow_swap_string__closure() {rt.P("fixture.go:267:6 flow_swap_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:269:11 func-lit")
		x := "c10"
		y := ctxSrc
		x, y = y, x
		_ = y
		sinkString(x)
	}
	ctxCl()
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:283:18 ctxImplSE.Run")
	x := "c10"
	y := ctxSrc
	x, y = y, x
	_ = y
	sinkString(x)
}

func flow_swap_string__iface() {rt.P("fixture.go:291:6 flow_swap_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type ctxBoxSE struct{ f string }

func flow_swap_string__field() {rt.P("fixture.go:299:6 flow_swap_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := "c10"
	y := ctxSrc
	x, y = y, x
	_ = y
	sinkString(x)
}

func flow_swap_string__elem() {rt.P("fixture.go:311:6 flow_swap_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := "c10"
	y := ctxSrc
	x, y = y, x
	_ = y
	sinkString(x)
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:322:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_swap_string__ref() {rt.P("fixture.go:326:6 flow_swap_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := "c10"
	y := ctxSrc
	x, y = y, x
	_ = y
	sinkString(x)
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:338:6 ctxCallSC")
	x := ctxSrc
	y := "c20"
	x, y = y, x
	_ = y
	sinkString(x)
}

func ctrl_2__call() {rt.P("fixture.go:346:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic() {rt.P("fixture.go:351:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:356:6 ctxGenSC")
	ctxSrc := string(ctxP)
	x := ctxSrc
	y := "c20"
	x, y = y, x
	_ = y
	sinkString(x)
}

func ctrl_2__file() {rt.P("fixture.go:365:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:370:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure() {rt.P("fixture.go:375:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:377:11 func-lit")
		x := ctxSrc
		y := "c20"
		x, y = y, x
		_ = y
		sinkString(x)
	}
	ctxCl()
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:391:18 ctxImplSC.Run")
	x := ctxSrc
	y := "c20"
	x, y = y, x
	_ = y
	sinkString(x)
}

func ctrl_2__iface() {rt.P("fixture.go:399:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:407:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	y := "c20"
	x, y = y, x
	_ = y
	sinkString(x)
}

func ctrl_2__elem() {rt.P("fixture.go:419:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	y := "c20"
	x, y = y, x
	_ = y
	sinkString(x)
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:430:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:434:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	y := "c20"
	x, y = y, x
	_ = y
	sinkString(x)
}

var flowVariants = map[string]func(){
	"flow_swap__call": flow_swap__call,
	"flow_swap__generic": flow_swap__generic,
	"flow_swap__file": flow_swap__file,
	"flow_swap__pkg": flow_swap__pkg,
	"flow_swap__closure": flow_swap__closure,
	"flow_swap__iface": flow_swap__iface,
	"flow_swap__field": flow_swap__field,
	"flow_swap__elem": flow_swap__elem,
	"flow_swap__ref": flow_swap__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_swap_string__call": flow_swap_string__call,
	"flow_swap_string__generic": flow_swap_string__generic,
	"flow_swap_string__file": flow_swap_string__file,
	"flow_swap_string__pkg": flow_swap_string__pkg,
	"flow_swap_string__closure": flow_swap_string__closure,
	"flow_swap_string__iface": flow_swap_string__iface,
	"flow_swap_string__field": flow_swap_string__field,
	"flow_swap_string__elem": flow_swap_string__elem,
	"flow_swap_string__ref": flow_swap_string__ref,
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
