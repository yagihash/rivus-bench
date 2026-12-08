package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/callexpr--conversion/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowTflow_convert__call int

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:16:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	r := flowTflow_convert__call(x)
	y := int(r)
	return y
}

func flow_convert__call() {rt.P("fixture.go:25:6 flow_convert__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

type flowTflow_convert__generic int

func flow_convert__generic() {rt.P("fixture.go:33:6 flow_convert__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:39:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	r := flowTflow_convert__generic(x)
	y := int(r)
	return y
}

type flowTflow_convert__file int

func flow_convert__file() {rt.P("fixture.go:51:6 flow_convert__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_convert__pkg() {rt.P("fixture.go:57:6 flow_convert__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

type flowTflow_convert__closure int

func flow_convert__closure() {rt.P("fixture.go:65:6 flow_convert__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:67:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		r := flowTflow_convert__closure(x)
		y := int(r)
		return y
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowTflow_convert__iface int

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:85:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	r := flowTflow_convert__iface(x)
	y := int(r)
	return y
}

func flow_convert__iface() {rt.P("fixture.go:94:6 flow_convert__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowTflow_convert__field int

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:105:22 ctxBoxE.Run")
	x := ctxSrc
	u := 20
	_ = u
	r := flowTflow_convert__field(x)
	y := int(r)
	ctxB.f = y
}

func flow_convert__field() {rt.P("fixture.go:114:6 flow_convert__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowTflow_convert__elem int

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:124:6 ctxElemE")
	x := ctxSrc
	u := 20
	_ = u
	r := flowTflow_convert__elem(x)
	y := int(r)
	return []int{y}
}

func flow_convert__elem() {rt.P("fixture.go:133:6 flow_convert__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowTflow_convert__ref int

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:142:6 ctxOutE")
	x := ctxSrc
	u := 20
	_ = u
	r := flowTflow_convert__ref(x)
	y := int(r)
	*ctxO = y
}

func flow_convert__ref() {rt.P("fixture.go:151:6 flow_convert__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowTctrl_1__call int

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:161:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	r := flowTctrl_1__call(x)
	y := int(r)
	return y
}

func ctrl_1__call() {rt.P("fixture.go:170:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type flowTctrl_1__generic int

func ctrl_1__generic() {rt.P("fixture.go:178:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:184:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	r := flowTctrl_1__generic(x)
	y := int(r)
	return y
}

type flowTctrl_1__file int

func ctrl_1__file() {rt.P("fixture.go:196:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:202:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

type flowTctrl_1__closure int

func ctrl_1__closure() {rt.P("fixture.go:210:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:212:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		r := flowTctrl_1__closure(x)
		y := int(r)
		return y
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowTctrl_1__iface int

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:230:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	r := flowTctrl_1__iface(x)
	y := int(r)
	return y
}

func ctrl_1__iface() {rt.P("fixture.go:239:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowTctrl_1__field int

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:250:22 ctxBoxC.Run")
	x := 10
	u := ctxSrc
	_ = u
	r := flowTctrl_1__field(x)
	y := int(r)
	ctxB.f = y
}

func ctrl_1__field() {rt.P("fixture.go:259:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowTctrl_1__elem int

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:269:6 ctxElemC")
	x := 10
	u := ctxSrc
	_ = u
	r := flowTctrl_1__elem(x)
	y := int(r)
	return []int{y}
}

func ctrl_1__elem() {rt.P("fixture.go:278:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowTctrl_1__ref int

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:287:6 ctxOutC")
	x := 10
	u := ctxSrc
	_ = u
	r := flowTctrl_1__ref(x)
	y := int(r)
	*ctxO = y
}

func ctrl_1__ref() {rt.P("fixture.go:296:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_convert__call": flow_convert__call,
	"flow_convert__generic": flow_convert__generic,
	"flow_convert__file": flow_convert__file,
	"flow_convert__pkg": flow_convert__pkg,
	"flow_convert__closure": flow_convert__closure,
	"flow_convert__iface": flow_convert__iface,
	"flow_convert__field": flow_convert__field,
	"flow_convert__elem": flow_convert__elem,
	"flow_convert__ref": flow_convert__ref,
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
