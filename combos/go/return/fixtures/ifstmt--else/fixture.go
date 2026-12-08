package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:13:6 ctxCallE")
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

func flow_else_then__call() {rt.P("fixture.go:26:6 flow_else_then__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_else_then__generic() {rt.P("fixture.go:32:6 flow_else_then__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:38:6 ctxGenE")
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

func flow_else_then__closure() {rt.P("fixture.go:52:6 flow_else_then__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:54:11 func-lit")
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

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:74:17 ctxImplE.Run")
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

func flow_else_then__iface() {rt.P("fixture.go:87:6 flow_else_then__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:96:22 ctxBoxE.Run")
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

func flow_else_then__field() {rt.P("fixture.go:109:6 flow_else_then__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:117:6 ctxElemE")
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

func flow_else_then__elem() {rt.P("fixture.go:130:6 flow_else_then__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:137:6 ctxOutE")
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

func flow_else_then__ref() {rt.P("fixture.go:150:6 flow_else_then__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallI(ctxSrc int) int {rt.P("fixture.go:158:6 ctxCallI")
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

func flow_else_cond__call() {rt.P("fixture.go:171:6 flow_else_cond__call")
	ctxS := source()
	ctxR := ctxCallI(ctxS)
	sink(ctxR)
}

func flow_else_cond__generic() {rt.P("fixture.go:177:6 flow_else_cond__generic")
	ctxS := source()
	ctxR := ctxGenI(ctxS)
	sink(ctxR)
}

func ctxGenI[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:183:6 ctxGenI")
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

func flow_else_cond__closure() {rt.P("fixture.go:197:6 flow_else_cond__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:199:11 func-lit")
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

func (ctxImplI) Run(ctxSrc int) int {rt.P("fixture.go:219:17 ctxImplI.Run")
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

func flow_else_cond__iface() {rt.P("fixture.go:232:6 flow_else_cond__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxI struct{ f int }

func (ctxB *ctxBoxI) Run(ctxSrc int) {rt.P("fixture.go:241:22 ctxBoxI.Run")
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

func flow_else_cond__field() {rt.P("fixture.go:254:6 flow_else_cond__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemI(ctxSrc int) []int {rt.P("fixture.go:262:6 ctxElemI")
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

func flow_else_cond__elem() {rt.P("fixture.go:275:6 flow_else_cond__elem")
	ctxS := source()
	ctxE := ctxElemI(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutI(ctxSrc int, ctxO *int) {rt.P("fixture.go:282:6 ctxOutI")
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

func flow_else_cond__ref() {rt.P("fixture.go:295:6 flow_else_cond__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutI(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:303:6 ctxCallC")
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

func ctrl_1__call() {rt.P("fixture.go:316:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:322:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:328:6 ctxGenC")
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

func ctrl_1__closure() {rt.P("fixture.go:342:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:344:11 func-lit")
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

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:364:17 ctxImplC.Run")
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

func ctrl_1__iface() {rt.P("fixture.go:377:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:386:22 ctxBoxC.Run")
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

func ctrl_1__field() {rt.P("fixture.go:399:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:407:6 ctxElemC")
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

func ctrl_1__elem() {rt.P("fixture.go:420:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:427:6 ctxOutC")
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

func ctrl_1__ref() {rt.P("fixture.go:440:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_else_then__call": flow_else_then__call,
	"flow_else_then__generic": flow_else_then__generic,
	"flow_else_then__closure": flow_else_then__closure,
	"flow_else_then__iface": flow_else_then__iface,
	"flow_else_then__field": flow_else_then__field,
	"flow_else_then__elem": flow_else_then__elem,
	"flow_else_then__ref": flow_else_then__ref,
	"flow_else_cond__call": flow_else_cond__call,
	"flow_else_cond__generic": flow_else_cond__generic,
	"flow_else_cond__closure": flow_else_cond__closure,
	"flow_else_cond__iface": flow_else_cond__iface,
	"flow_else_cond__field": flow_else_cond__field,
	"flow_else_cond__elem": flow_else_cond__elem,
	"flow_else_cond__ref": flow_else_cond__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
