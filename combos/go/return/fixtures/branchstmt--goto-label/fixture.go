package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/branchstmt--goto-label/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:14:6 ctxCallE")
	a := ctxSrc
	c := 30
	u := 40
	_ = u
	r := 20
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	return r
}

func flow_goto_not_taken__call() {rt.P("fixture.go:28:6 flow_goto_not_taken__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_goto_not_taken__generic() {rt.P("fixture.go:34:6 flow_goto_not_taken__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:40:6 ctxGenE")
	ctxSrc := int(ctxP)
	a := ctxSrc
	c := 30
	u := 40
	_ = u
	r := 20
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	return r
}

func flow_goto_not_taken__file() {rt.P("fixture.go:55:6 flow_goto_not_taken__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_goto_not_taken__pkg() {rt.P("fixture.go:61:6 flow_goto_not_taken__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_goto_not_taken__closure() {rt.P("fixture.go:67:6 flow_goto_not_taken__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:69:11 func-lit")
		a := ctxSrc
		c := 30
		u := 40
		_ = u
		r := 20
		if c >= 0 && rt.D() {
			goto skip
		}
		r = a
		skip:
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:90:17 ctxImplE.Run")
	a := ctxSrc
	c := 30
	u := 40
	_ = u
	r := 20
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	return r
}

func flow_goto_not_taken__iface() {rt.P("fixture.go:104:6 flow_goto_not_taken__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:113:22 ctxBoxE.Run")
	a := ctxSrc
	c := 30
	u := 40
	_ = u
	r := 20
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	ctxB.f = r
}

func flow_goto_not_taken__field() {rt.P("fixture.go:127:6 flow_goto_not_taken__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:135:6 ctxElemE")
	a := ctxSrc
	c := 30
	u := 40
	_ = u
	r := 20
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	return []int{r}
}

func flow_goto_not_taken__elem() {rt.P("fixture.go:149:6 flow_goto_not_taken__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:156:6 ctxOutE")
	a := ctxSrc
	c := 30
	u := 40
	_ = u
	r := 20
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	*ctxO = r
}

func flow_goto_not_taken__ref() {rt.P("fixture.go:170:6 flow_goto_not_taken__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallI(ctxSrc int) int {rt.P("fixture.go:178:6 ctxCallI")
	a := 10
	c := ctxSrc
	u := 40
	_ = u
	r := 20
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	return r
}

func flow_goto_cond__call() {rt.P("fixture.go:192:6 flow_goto_cond__call")
	ctxS := source()
	ctxR := ctxCallI(ctxS)
	sink(ctxR)
}

func flow_goto_cond__generic() {rt.P("fixture.go:198:6 flow_goto_cond__generic")
	ctxS := source()
	ctxR := ctxGenI(ctxS)
	sink(ctxR)
}

func ctxGenI[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:204:6 ctxGenI")
	ctxSrc := int(ctxP)
	a := 10
	c := ctxSrc
	u := 40
	_ = u
	r := 20
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	return r
}

func flow_goto_cond__file() {rt.P("fixture.go:219:6 flow_goto_cond__file")
	ctxS := source()
	ctxR := ctxFileI(ctxS)
	sink(ctxR)
}

func flow_goto_cond__pkg() {rt.P("fixture.go:225:6 flow_goto_cond__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgI(ctxS)
	sink(ctxR)
}

func flow_goto_cond__closure() {rt.P("fixture.go:231:6 flow_goto_cond__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:233:11 func-lit")
		a := 10
		c := ctxSrc
		u := 40
		_ = u
		r := 20
		if c >= 0 && rt.D() {
			goto skip
		}
		r = a
		skip:
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerI interface{ Run(src int) int }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) int {rt.P("fixture.go:254:17 ctxImplI.Run")
	a := 10
	c := ctxSrc
	u := 40
	_ = u
	r := 20
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	return r
}

func flow_goto_cond__iface() {rt.P("fixture.go:268:6 flow_goto_cond__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxI struct{ f int }

func (ctxB *ctxBoxI) Run(ctxSrc int) {rt.P("fixture.go:277:22 ctxBoxI.Run")
	a := 10
	c := ctxSrc
	u := 40
	_ = u
	r := 20
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	ctxB.f = r
}

func flow_goto_cond__field() {rt.P("fixture.go:291:6 flow_goto_cond__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemI(ctxSrc int) []int {rt.P("fixture.go:299:6 ctxElemI")
	a := 10
	c := ctxSrc
	u := 40
	_ = u
	r := 20
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	return []int{r}
}

func flow_goto_cond__elem() {rt.P("fixture.go:313:6 flow_goto_cond__elem")
	ctxS := source()
	ctxE := ctxElemI(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutI(ctxSrc int, ctxO *int) {rt.P("fixture.go:320:6 ctxOutI")
	a := 10
	c := ctxSrc
	u := 40
	_ = u
	r := 20
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	*ctxO = r
}

func flow_goto_cond__ref() {rt.P("fixture.go:334:6 flow_goto_cond__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutI(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:342:6 ctxCallC")
	a := 10
	c := 30
	u := ctxSrc
	_ = u
	r := 20
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	return r
}

func ctrl_1__call() {rt.P("fixture.go:356:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:362:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:368:6 ctxGenC")
	ctxSrc := int(ctxP)
	a := 10
	c := 30
	u := ctxSrc
	_ = u
	r := 20
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	return r
}

func ctrl_1__file() {rt.P("fixture.go:383:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:389:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure() {rt.P("fixture.go:395:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:397:11 func-lit")
		a := 10
		c := 30
		u := ctxSrc
		_ = u
		r := 20
		if c >= 0 && rt.D() {
			goto skip
		}
		r = a
		skip:
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:418:17 ctxImplC.Run")
	a := 10
	c := 30
	u := ctxSrc
	_ = u
	r := 20
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:432:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:441:22 ctxBoxC.Run")
	a := 10
	c := 30
	u := ctxSrc
	_ = u
	r := 20
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:455:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:463:6 ctxElemC")
	a := 10
	c := 30
	u := ctxSrc
	_ = u
	r := 20
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:477:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:484:6 ctxOutC")
	a := 10
	c := 30
	u := ctxSrc
	_ = u
	r := 20
	if c >= 0 && rt.D() {
		goto skip
	}
	r = a
	skip:
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:498:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_goto_not_taken__call": flow_goto_not_taken__call,
	"flow_goto_not_taken__generic": flow_goto_not_taken__generic,
	"flow_goto_not_taken__file": flow_goto_not_taken__file,
	"flow_goto_not_taken__pkg": flow_goto_not_taken__pkg,
	"flow_goto_not_taken__closure": flow_goto_not_taken__closure,
	"flow_goto_not_taken__iface": flow_goto_not_taken__iface,
	"flow_goto_not_taken__field": flow_goto_not_taken__field,
	"flow_goto_not_taken__elem": flow_goto_not_taken__elem,
	"flow_goto_not_taken__ref": flow_goto_not_taken__ref,
	"flow_goto_cond__call": flow_goto_cond__call,
	"flow_goto_cond__generic": flow_goto_cond__generic,
	"flow_goto_cond__file": flow_goto_cond__file,
	"flow_goto_cond__pkg": flow_goto_cond__pkg,
	"flow_goto_cond__closure": flow_goto_cond__closure,
	"flow_goto_cond__iface": flow_goto_cond__iface,
	"flow_goto_cond__field": flow_goto_cond__field,
	"flow_goto_cond__elem": flow_goto_cond__elem,
	"flow_goto_cond__ref": flow_goto_cond__ref,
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
