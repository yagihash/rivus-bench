package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/typeassertexpr--panic/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	x := ctxSrc
	y := 20
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	sink(v)
}

func flow_assert_single__call() {rt.P("fixture.go:24:6 flow_assert_single__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_assert_single__generic() {rt.P("fixture.go:29:6 flow_assert_single__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:34:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	y := 20
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	sink(v)
}

func flow_assert_single__file() {rt.P("fixture.go:45:6 flow_assert_single__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_assert_single__pkg() {rt.P("fixture.go:50:6 flow_assert_single__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_assert_single__closure() {rt.P("fixture.go:55:6 flow_assert_single__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:57:11 func-lit")
		x := ctxSrc
		y := 20
		var i any = x
		var j any = y
		_ = j
		v := i.(int)
		sink(v)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:73:17 ctxImplE.Run")
	x := ctxSrc
	y := 20
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	sink(v)
}

func flow_assert_single__iface() {rt.P("fixture.go:83:6 flow_assert_single__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_assert_single__field() {rt.P("fixture.go:91:6 flow_assert_single__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	y := 20
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	sink(v)
}

func flow_assert_single__elem() {rt.P("fixture.go:105:6 flow_assert_single__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	y := 20
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	sink(v)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:118:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_assert_single__ref() {rt.P("fixture.go:122:6 flow_assert_single__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	y := 20
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	sink(v)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:136:6 ctxCallC")
	x := 10
	y := ctxSrc
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	sink(v)
}

func ctrl_1__call() {rt.P("fixture.go:146:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:151:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:156:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	y := ctxSrc
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	sink(v)
}

func ctrl_1__file() {rt.P("fixture.go:167:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:172:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:177:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:179:11 func-lit")
		x := 10
		y := ctxSrc
		var i any = x
		var j any = y
		_ = j
		v := i.(int)
		sink(v)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:195:17 ctxImplC.Run")
	x := 10
	y := ctxSrc
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	sink(v)
}

func ctrl_1__iface() {rt.P("fixture.go:205:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:213:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	y := ctxSrc
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	sink(v)
}

func ctrl_1__elem() {rt.P("fixture.go:227:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	y := ctxSrc
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	sink(v)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:240:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:244:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	y := ctxSrc
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	sink(v)
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:258:6 ctxCallSE")
	x := ctxSrc
	y := "c20"
	var i any = x
	var j any = y
	_ = j
	v := i.(string)
	sinkString(v)
}

func flow_assert_single_string__call() {rt.P("fixture.go:268:6 flow_assert_single_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flow_assert_single_string__generic() {rt.P("fixture.go:273:6 flow_assert_single_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:278:6 ctxGenSE")
	ctxSrc := string(ctxP)
	x := ctxSrc
	y := "c20"
	var i any = x
	var j any = y
	_ = j
	v := i.(string)
	sinkString(v)
}

func flow_assert_single_string__file() {rt.P("fixture.go:289:6 flow_assert_single_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_assert_single_string__pkg() {rt.P("fixture.go:294:6 flow_assert_single_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flow_assert_single_string__closure() {rt.P("fixture.go:299:6 flow_assert_single_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:301:11 func-lit")
		x := ctxSrc
		y := "c20"
		var i any = x
		var j any = y
		_ = j
		v := i.(string)
		sinkString(v)
	}
	ctxCl()
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:317:18 ctxImplSE.Run")
	x := ctxSrc
	y := "c20"
	var i any = x
	var j any = y
	_ = j
	v := i.(string)
	sinkString(v)
}

func flow_assert_single_string__iface() {rt.P("fixture.go:327:6 flow_assert_single_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type ctxBoxSE struct{ f string }

func flow_assert_single_string__field() {rt.P("fixture.go:335:6 flow_assert_single_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	y := "c20"
	var i any = x
	var j any = y
	_ = j
	v := i.(string)
	sinkString(v)
}

func flow_assert_single_string__elem() {rt.P("fixture.go:349:6 flow_assert_single_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	y := "c20"
	var i any = x
	var j any = y
	_ = j
	v := i.(string)
	sinkString(v)
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:362:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_assert_single_string__ref() {rt.P("fixture.go:366:6 flow_assert_single_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	y := "c20"
	var i any = x
	var j any = y
	_ = j
	v := i.(string)
	sinkString(v)
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:380:6 ctxCallSC")
	x := "c10"
	y := ctxSrc
	var i any = x
	var j any = y
	_ = j
	v := i.(string)
	sinkString(v)
}

func ctrl_2__call() {rt.P("fixture.go:390:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic() {rt.P("fixture.go:395:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:400:6 ctxGenSC")
	ctxSrc := string(ctxP)
	x := "c10"
	y := ctxSrc
	var i any = x
	var j any = y
	_ = j
	v := i.(string)
	sinkString(v)
}

func ctrl_2__file() {rt.P("fixture.go:411:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:416:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure() {rt.P("fixture.go:421:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:423:11 func-lit")
		x := "c10"
		y := ctxSrc
		var i any = x
		var j any = y
		_ = j
		v := i.(string)
		sinkString(v)
	}
	ctxCl()
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:439:18 ctxImplSC.Run")
	x := "c10"
	y := ctxSrc
	var i any = x
	var j any = y
	_ = j
	v := i.(string)
	sinkString(v)
}

func ctrl_2__iface() {rt.P("fixture.go:449:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:457:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := "c10"
	y := ctxSrc
	var i any = x
	var j any = y
	_ = j
	v := i.(string)
	sinkString(v)
}

func ctrl_2__elem() {rt.P("fixture.go:471:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := "c10"
	y := ctxSrc
	var i any = x
	var j any = y
	_ = j
	v := i.(string)
	sinkString(v)
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:484:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:488:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := "c10"
	y := ctxSrc
	var i any = x
	var j any = y
	_ = j
	v := i.(string)
	sinkString(v)
}

var flowVariants = map[string]func(){
	"flow_assert_single__call": flow_assert_single__call,
	"flow_assert_single__generic": flow_assert_single__generic,
	"flow_assert_single__file": flow_assert_single__file,
	"flow_assert_single__pkg": flow_assert_single__pkg,
	"flow_assert_single__closure": flow_assert_single__closure,
	"flow_assert_single__iface": flow_assert_single__iface,
	"flow_assert_single__field": flow_assert_single__field,
	"flow_assert_single__elem": flow_assert_single__elem,
	"flow_assert_single__ref": flow_assert_single__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_assert_single_string__call": flow_assert_single_string__call,
	"flow_assert_single_string__generic": flow_assert_single_string__generic,
	"flow_assert_single_string__file": flow_assert_single_string__file,
	"flow_assert_single_string__pkg": flow_assert_single_string__pkg,
	"flow_assert_single_string__closure": flow_assert_single_string__closure,
	"flow_assert_single_string__iface": flow_assert_single_string__iface,
	"flow_assert_single_string__field": flow_assert_single_string__field,
	"flow_assert_single_string__elem": flow_assert_single_string__elem,
	"flow_assert_single_string__ref": flow_assert_single_string__ref,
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
