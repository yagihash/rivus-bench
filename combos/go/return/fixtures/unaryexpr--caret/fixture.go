package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/unaryexpr--caret/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:14:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	r := ^x
	return r
}

func flow_operand__call() {rt.P("fixture.go:22:6 flow_operand__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_operand__generic() {rt.P("fixture.go:28:6 flow_operand__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:34:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	r := ^x
	return r
}

func flow_operand__file() {rt.P("fixture.go:43:6 flow_operand__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_operand__pkg() {rt.P("fixture.go:49:6 flow_operand__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_operand__closure() {rt.P("fixture.go:55:6 flow_operand__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:57:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		r := ^x
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:72:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	r := ^x
	return r
}

func flow_operand__iface() {rt.P("fixture.go:80:6 flow_operand__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:89:22 ctxBoxE.Run")
	x := ctxSrc
	u := 20
	_ = u
	r := ^x
	ctxB.f = r
}

func flow_operand__field() {rt.P("fixture.go:97:6 flow_operand__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:105:6 ctxElemE")
	x := ctxSrc
	u := 20
	_ = u
	r := ^x
	return []int{r}
}

func flow_operand__elem() {rt.P("fixture.go:113:6 flow_operand__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:120:6 ctxOutE")
	x := ctxSrc
	u := 20
	_ = u
	r := ^x
	*ctxO = r
}

func flow_operand__ref() {rt.P("fixture.go:128:6 flow_operand__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:136:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	r := ^x
	return r
}

func ctrl_1__call() {rt.P("fixture.go:144:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:150:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:156:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	r := ^x
	return r
}

func ctrl_1__file() {rt.P("fixture.go:165:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:171:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure() {rt.P("fixture.go:177:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:179:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		r := ^x
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:194:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	r := ^x
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:202:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:211:22 ctxBoxC.Run")
	x := 10
	u := ctxSrc
	_ = u
	r := ^x
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:219:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:227:6 ctxElemC")
	x := 10
	u := ctxSrc
	_ = u
	r := ^x
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:235:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:242:6 ctxOutC")
	x := 10
	u := ctxSrc
	_ = u
	r := ^x
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:250:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_operand__call": flow_operand__call,
	"flow_operand__generic": flow_operand__generic,
	"flow_operand__file": flow_operand__file,
	"flow_operand__pkg": flow_operand__pkg,
	"flow_operand__closure": flow_operand__closure,
	"flow_operand__iface": flow_operand__iface,
	"flow_operand__field": flow_operand__field,
	"flow_operand__elem": flow_operand__elem,
	"flow_operand__ref": flow_operand__ref,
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
