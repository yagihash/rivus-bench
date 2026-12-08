package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/typeassertexpr--panic/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:14:6 ctxCallE")
	x := ctxSrc
	y := 20
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	return v
}

func flow_assert_single__call() {rt.P("fixture.go:24:6 flow_assert_single__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_assert_single__generic() {rt.P("fixture.go:30:6 flow_assert_single__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:36:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	y := 20
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	return v
}

func flow_assert_single__file() {rt.P("fixture.go:47:6 flow_assert_single__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_assert_single__pkg() {rt.P("fixture.go:53:6 flow_assert_single__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_assert_single__closure() {rt.P("fixture.go:59:6 flow_assert_single__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:61:11 func-lit")
		x := ctxSrc
		y := 20
		var i any = x
		var j any = y
		_ = j
		v := i.(int)
		return v
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:78:17 ctxImplE.Run")
	x := ctxSrc
	y := 20
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	return v
}

func flow_assert_single__iface() {rt.P("fixture.go:88:6 flow_assert_single__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:97:22 ctxBoxE.Run")
	x := ctxSrc
	y := 20
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	ctxB.f = v
}

func flow_assert_single__field() {rt.P("fixture.go:107:6 flow_assert_single__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:115:6 ctxElemE")
	x := ctxSrc
	y := 20
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	return []int{v}
}

func flow_assert_single__elem() {rt.P("fixture.go:125:6 flow_assert_single__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:132:6 ctxOutE")
	x := ctxSrc
	y := 20
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	*ctxO = v
}

func flow_assert_single__ref() {rt.P("fixture.go:142:6 flow_assert_single__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:150:6 ctxCallC")
	x := 10
	y := ctxSrc
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	return v
}

func ctrl_1__call() {rt.P("fixture.go:160:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:166:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:172:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	y := ctxSrc
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	return v
}

func ctrl_1__file() {rt.P("fixture.go:183:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:189:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure() {rt.P("fixture.go:195:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:197:11 func-lit")
		x := 10
		y := ctxSrc
		var i any = x
		var j any = y
		_ = j
		v := i.(int)
		return v
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:214:17 ctxImplC.Run")
	x := 10
	y := ctxSrc
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	return v
}

func ctrl_1__iface() {rt.P("fixture.go:224:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:233:22 ctxBoxC.Run")
	x := 10
	y := ctxSrc
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	ctxB.f = v
}

func ctrl_1__field() {rt.P("fixture.go:243:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:251:6 ctxElemC")
	x := 10
	y := ctxSrc
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	return []int{v}
}

func ctrl_1__elem() {rt.P("fixture.go:261:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:268:6 ctxOutC")
	x := 10
	y := ctxSrc
	var i any = x
	var j any = y
	_ = j
	v := i.(int)
	*ctxO = v
}

func ctrl_1__ref() {rt.P("fixture.go:278:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
