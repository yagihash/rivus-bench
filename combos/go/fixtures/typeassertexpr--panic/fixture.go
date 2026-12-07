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
}
