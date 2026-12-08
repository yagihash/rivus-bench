package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/ifstmt--else/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:14:6 ctxCallE")
	c := 30
	u := 40
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = ctxSrc
	} else {
		r = 20
	}
	return r
}

func flow_else_then__call() {rt.P("fixture.go:27:6 flow_else_then__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_else_then__generic() {rt.P("fixture.go:33:6 flow_else_then__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:39:6 ctxGenE")
	ctxSrc := int(ctxP)
	c := 30
	u := 40
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = ctxSrc
	} else {
		r = 20
	}
	return r
}

func flow_else_then__file() {rt.P("fixture.go:53:6 flow_else_then__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_else_then__pkg() {rt.P("fixture.go:59:6 flow_else_then__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_else_then__closure() {rt.P("fixture.go:65:6 flow_else_then__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:67:11 func-lit")
		c := 30
		u := 40
		_ = u
		r := 0
		if c >= 0 && rt.D() {
			r = ctxSrc
		} else {
			r = 20
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:87:17 ctxImplE.Run")
	c := 30
	u := 40
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = ctxSrc
	} else {
		r = 20
	}
	return r
}

func flow_else_then__iface() {rt.P("fixture.go:100:6 flow_else_then__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:109:22 ctxBoxE.Run")
	c := 30
	u := 40
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = ctxSrc
	} else {
		r = 20
	}
	ctxB.f = r
}

func flow_else_then__field() {rt.P("fixture.go:122:6 flow_else_then__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:130:6 ctxElemE")
	c := 30
	u := 40
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = ctxSrc
	} else {
		r = 20
	}
	return []int{r}
}

func flow_else_then__elem() {rt.P("fixture.go:143:6 flow_else_then__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:150:6 ctxOutE")
	c := 30
	u := 40
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = ctxSrc
	} else {
		r = 20
	}
	*ctxO = r
}

func flow_else_then__ref() {rt.P("fixture.go:163:6 flow_else_then__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallI(ctxSrc int) int {rt.P("fixture.go:171:6 ctxCallI")
	c := ctxSrc
	u := 40
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	return r
}

func flow_else_cond__call() {rt.P("fixture.go:184:6 flow_else_cond__call")
	ctxS := source()
	ctxR := ctxCallI(ctxS)
	sink(ctxR)
}

func flow_else_cond__generic() {rt.P("fixture.go:190:6 flow_else_cond__generic")
	ctxS := source()
	ctxR := ctxGenI(ctxS)
	sink(ctxR)
}

func ctxGenI[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:196:6 ctxGenI")
	ctxSrc := int(ctxP)
	c := ctxSrc
	u := 40
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	return r
}

func flow_else_cond__file() {rt.P("fixture.go:210:6 flow_else_cond__file")
	ctxS := source()
	ctxR := ctxFileI(ctxS)
	sink(ctxR)
}

func flow_else_cond__pkg() {rt.P("fixture.go:216:6 flow_else_cond__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgI(ctxS)
	sink(ctxR)
}

func flow_else_cond__closure() {rt.P("fixture.go:222:6 flow_else_cond__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:224:11 func-lit")
		c := ctxSrc
		u := 40
		_ = u
		r := 0
		if c >= 0 && rt.D() {
			r = 10
		} else {
			r = 20
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerI interface{ Run(src int) int }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) int {rt.P("fixture.go:244:17 ctxImplI.Run")
	c := ctxSrc
	u := 40
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	return r
}

func flow_else_cond__iface() {rt.P("fixture.go:257:6 flow_else_cond__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxI struct{ f int }

func (ctxB *ctxBoxI) Run(ctxSrc int) {rt.P("fixture.go:266:22 ctxBoxI.Run")
	c := ctxSrc
	u := 40
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	ctxB.f = r
}

func flow_else_cond__field() {rt.P("fixture.go:279:6 flow_else_cond__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemI(ctxSrc int) []int {rt.P("fixture.go:287:6 ctxElemI")
	c := ctxSrc
	u := 40
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	return []int{r}
}

func flow_else_cond__elem() {rt.P("fixture.go:300:6 flow_else_cond__elem")
	ctxS := source()
	ctxE := ctxElemI(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutI(ctxSrc int, ctxO *int) {rt.P("fixture.go:307:6 ctxOutI")
	c := ctxSrc
	u := 40
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	*ctxO = r
}

func flow_else_cond__ref() {rt.P("fixture.go:320:6 flow_else_cond__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutI(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:328:6 ctxCallC")
	c := 30
	u := ctxSrc
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	return r
}

func ctrl_1__call() {rt.P("fixture.go:341:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:347:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:353:6 ctxGenC")
	ctxSrc := int(ctxP)
	c := 30
	u := ctxSrc
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	return r
}

func ctrl_1__file() {rt.P("fixture.go:367:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:373:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure() {rt.P("fixture.go:379:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:381:11 func-lit")
		c := 30
		u := ctxSrc
		_ = u
		r := 0
		if c >= 0 && rt.D() {
			r = 10
		} else {
			r = 20
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:401:17 ctxImplC.Run")
	c := 30
	u := ctxSrc
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:414:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:423:22 ctxBoxC.Run")
	c := 30
	u := ctxSrc
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:436:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:444:6 ctxElemC")
	c := 30
	u := ctxSrc
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:457:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:464:6 ctxOutC")
	c := 30
	u := ctxSrc
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:477:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_else_then__call": flow_else_then__call,
	"flow_else_then__generic": flow_else_then__generic,
	"flow_else_then__file": flow_else_then__file,
	"flow_else_then__pkg": flow_else_then__pkg,
	"flow_else_then__closure": flow_else_then__closure,
	"flow_else_then__iface": flow_else_then__iface,
	"flow_else_then__field": flow_else_then__field,
	"flow_else_then__elem": flow_else_then__elem,
	"flow_else_then__ref": flow_else_then__ref,
	"flow_else_cond__call": flow_else_cond__call,
	"flow_else_cond__generic": flow_else_cond__generic,
	"flow_else_cond__file": flow_else_cond__file,
	"flow_else_cond__pkg": flow_else_cond__pkg,
	"flow_else_cond__closure": flow_else_cond__closure,
	"flow_else_cond__iface": flow_else_cond__iface,
	"flow_else_cond__field": flow_else_cond__field,
	"flow_else_cond__elem": flow_else_cond__elem,
	"flow_else_cond__ref": flow_else_cond__ref,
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
