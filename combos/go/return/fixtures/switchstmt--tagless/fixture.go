package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:13:6 ctxCallE")
	c := 40
	u := 50
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = ctxSrc
	case rt.D():
		r = 20
	default:
		r = 30
	}
	return r
}

func flow_tagless_first__call() {rt.P("fixture.go:29:6 flow_tagless_first__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_tagless_first__generic() {rt.P("fixture.go:35:6 flow_tagless_first__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:41:6 ctxGenE")
	ctxSrc := int(ctxP)
	c := 40
	u := 50
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = ctxSrc
	case rt.D():
		r = 20
	default:
		r = 30
	}
	return r
}

func flow_tagless_first__closure() {rt.P("fixture.go:58:6 flow_tagless_first__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:60:11 func-lit")
		c := 40
		u := 50
		_ = u
		r := 0
		switch {
		case c >= 0 && rt.D():
			r = ctxSrc
		case rt.D():
			r = 20
		default:
			r = 30
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:83:17 ctxImplE.Run")
	c := 40
	u := 50
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = ctxSrc
	case rt.D():
		r = 20
	default:
		r = 30
	}
	return r
}

func flow_tagless_first__iface() {rt.P("fixture.go:99:6 flow_tagless_first__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:108:22 ctxBoxE.Run")
	c := 40
	u := 50
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = ctxSrc
	case rt.D():
		r = 20
	default:
		r = 30
	}
	ctxB.f = r
}

func flow_tagless_first__field() {rt.P("fixture.go:124:6 flow_tagless_first__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:132:6 ctxElemE")
	c := 40
	u := 50
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = ctxSrc
	case rt.D():
		r = 20
	default:
		r = 30
	}
	return []int{r}
}

func flow_tagless_first__elem() {rt.P("fixture.go:148:6 flow_tagless_first__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:155:6 ctxOutE")
	c := 40
	u := 50
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = ctxSrc
	case rt.D():
		r = 20
	default:
		r = 30
	}
	*ctxO = r
}

func flow_tagless_first__ref() {rt.P("fixture.go:171:6 flow_tagless_first__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallI(ctxSrc int) int {rt.P("fixture.go:179:6 ctxCallI")
	c := ctxSrc
	u := 50
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = 10
	case rt.D():
		r = 20
	default:
		r = 30
	}
	return r
}

func flow_tagless_cond__call() {rt.P("fixture.go:195:6 flow_tagless_cond__call")
	ctxS := source()
	ctxR := ctxCallI(ctxS)
	sink(ctxR)
}

func flow_tagless_cond__generic() {rt.P("fixture.go:201:6 flow_tagless_cond__generic")
	ctxS := source()
	ctxR := ctxGenI(ctxS)
	sink(ctxR)
}

func ctxGenI[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:207:6 ctxGenI")
	ctxSrc := int(ctxP)
	c := ctxSrc
	u := 50
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = 10
	case rt.D():
		r = 20
	default:
		r = 30
	}
	return r
}

func flow_tagless_cond__closure() {rt.P("fixture.go:224:6 flow_tagless_cond__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:226:11 func-lit")
		c := ctxSrc
		u := 50
		_ = u
		r := 0
		switch {
		case c >= 0 && rt.D():
			r = 10
		case rt.D():
			r = 20
		default:
			r = 30
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerI interface{ Run(src int) int }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) int {rt.P("fixture.go:249:17 ctxImplI.Run")
	c := ctxSrc
	u := 50
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = 10
	case rt.D():
		r = 20
	default:
		r = 30
	}
	return r
}

func flow_tagless_cond__iface() {rt.P("fixture.go:265:6 flow_tagless_cond__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxI struct{ f int }

func (ctxB *ctxBoxI) Run(ctxSrc int) {rt.P("fixture.go:274:22 ctxBoxI.Run")
	c := ctxSrc
	u := 50
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = 10
	case rt.D():
		r = 20
	default:
		r = 30
	}
	ctxB.f = r
}

func flow_tagless_cond__field() {rt.P("fixture.go:290:6 flow_tagless_cond__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemI(ctxSrc int) []int {rt.P("fixture.go:298:6 ctxElemI")
	c := ctxSrc
	u := 50
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = 10
	case rt.D():
		r = 20
	default:
		r = 30
	}
	return []int{r}
}

func flow_tagless_cond__elem() {rt.P("fixture.go:314:6 flow_tagless_cond__elem")
	ctxS := source()
	ctxE := ctxElemI(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutI(ctxSrc int, ctxO *int) {rt.P("fixture.go:321:6 ctxOutI")
	c := ctxSrc
	u := 50
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = 10
	case rt.D():
		r = 20
	default:
		r = 30
	}
	*ctxO = r
}

func flow_tagless_cond__ref() {rt.P("fixture.go:337:6 flow_tagless_cond__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutI(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:345:6 ctxCallC")
	c := 40
	u := ctxSrc
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = 10
	case rt.D():
		r = 20
	default:
		r = 30
	}
	return r
}

func ctrl_1__call() {rt.P("fixture.go:361:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:367:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:373:6 ctxGenC")
	ctxSrc := int(ctxP)
	c := 40
	u := ctxSrc
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = 10
	case rt.D():
		r = 20
	default:
		r = 30
	}
	return r
}

func ctrl_1__closure() {rt.P("fixture.go:390:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:392:11 func-lit")
		c := 40
		u := ctxSrc
		_ = u
		r := 0
		switch {
		case c >= 0 && rt.D():
			r = 10
		case rt.D():
			r = 20
		default:
			r = 30
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:415:17 ctxImplC.Run")
	c := 40
	u := ctxSrc
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = 10
	case rt.D():
		r = 20
	default:
		r = 30
	}
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:431:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:440:22 ctxBoxC.Run")
	c := 40
	u := ctxSrc
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = 10
	case rt.D():
		r = 20
	default:
		r = 30
	}
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:456:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:464:6 ctxElemC")
	c := 40
	u := ctxSrc
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = 10
	case rt.D():
		r = 20
	default:
		r = 30
	}
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:480:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:487:6 ctxOutC")
	c := 40
	u := ctxSrc
	_ = u
	r := 0
	switch {
	case c >= 0 && rt.D():
		r = 10
	case rt.D():
		r = 20
	default:
		r = 30
	}
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:503:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_tagless_first__call": flow_tagless_first__call,
	"flow_tagless_first__generic": flow_tagless_first__generic,
	"flow_tagless_first__closure": flow_tagless_first__closure,
	"flow_tagless_first__iface": flow_tagless_first__iface,
	"flow_tagless_first__field": flow_tagless_first__field,
	"flow_tagless_first__elem": flow_tagless_first__elem,
	"flow_tagless_first__ref": flow_tagless_first__ref,
	"flow_tagless_cond__call": flow_tagless_cond__call,
	"flow_tagless_cond__generic": flow_tagless_cond__generic,
	"flow_tagless_cond__closure": flow_tagless_cond__closure,
	"flow_tagless_cond__iface": flow_tagless_cond__iface,
	"flow_tagless_cond__field": flow_tagless_cond__field,
	"flow_tagless_cond__elem": flow_tagless_cond__elem,
	"flow_tagless_cond__ref": flow_tagless_cond__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
