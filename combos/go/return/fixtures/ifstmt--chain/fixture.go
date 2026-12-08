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
	if c >= 0 && rt.D() {
		r = ctxSrc
	} else if rt.D() {
		r = 20
	} else {
		r = 30
	}
	return r
}

func flow_chain_first__call() {rt.P("fixture.go:28:6 flow_chain_first__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_chain_first__generic() {rt.P("fixture.go:34:6 flow_chain_first__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:40:6 ctxGenE")
	ctxSrc := int(ctxP)
	c := 40
	u := 50
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = ctxSrc
	} else if rt.D() {
		r = 20
	} else {
		r = 30
	}
	return r
}

func flow_chain_first__closure() {rt.P("fixture.go:56:6 flow_chain_first__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:58:11 func-lit")
		c := 40
		u := 50
		_ = u
		r := 0
		if c >= 0 && rt.D() {
			r = ctxSrc
		} else if rt.D() {
			r = 20
		} else {
			r = 30
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:80:17 ctxImplE.Run")
	c := 40
	u := 50
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = ctxSrc
	} else if rt.D() {
		r = 20
	} else {
		r = 30
	}
	return r
}

func flow_chain_first__iface() {rt.P("fixture.go:95:6 flow_chain_first__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:104:22 ctxBoxE.Run")
	c := 40
	u := 50
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = ctxSrc
	} else if rt.D() {
		r = 20
	} else {
		r = 30
	}
	ctxB.f = r
}

func flow_chain_first__field() {rt.P("fixture.go:119:6 flow_chain_first__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:127:6 ctxElemE")
	c := 40
	u := 50
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = ctxSrc
	} else if rt.D() {
		r = 20
	} else {
		r = 30
	}
	return []int{r}
}

func flow_chain_first__elem() {rt.P("fixture.go:142:6 flow_chain_first__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:149:6 ctxOutE")
	c := 40
	u := 50
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = ctxSrc
	} else if rt.D() {
		r = 20
	} else {
		r = 30
	}
	*ctxO = r
}

func flow_chain_first__ref() {rt.P("fixture.go:164:6 flow_chain_first__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallI(ctxSrc int) int {rt.P("fixture.go:172:6 ctxCallI")
	c := ctxSrc
	u := 50
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else if rt.D() {
		r = 20
	} else {
		r = 30
	}
	return r
}

func flow_chain_cond__call() {rt.P("fixture.go:187:6 flow_chain_cond__call")
	ctxS := source()
	ctxR := ctxCallI(ctxS)
	sink(ctxR)
}

func flow_chain_cond__generic() {rt.P("fixture.go:193:6 flow_chain_cond__generic")
	ctxS := source()
	ctxR := ctxGenI(ctxS)
	sink(ctxR)
}

func ctxGenI[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:199:6 ctxGenI")
	ctxSrc := int(ctxP)
	c := ctxSrc
	u := 50
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else if rt.D() {
		r = 20
	} else {
		r = 30
	}
	return r
}

func flow_chain_cond__closure() {rt.P("fixture.go:215:6 flow_chain_cond__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:217:11 func-lit")
		c := ctxSrc
		u := 50
		_ = u
		r := 0
		if c >= 0 && rt.D() {
			r = 10
		} else if rt.D() {
			r = 20
		} else {
			r = 30
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerI interface{ Run(src int) int }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) int {rt.P("fixture.go:239:17 ctxImplI.Run")
	c := ctxSrc
	u := 50
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else if rt.D() {
		r = 20
	} else {
		r = 30
	}
	return r
}

func flow_chain_cond__iface() {rt.P("fixture.go:254:6 flow_chain_cond__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxI struct{ f int }

func (ctxB *ctxBoxI) Run(ctxSrc int) {rt.P("fixture.go:263:22 ctxBoxI.Run")
	c := ctxSrc
	u := 50
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else if rt.D() {
		r = 20
	} else {
		r = 30
	}
	ctxB.f = r
}

func flow_chain_cond__field() {rt.P("fixture.go:278:6 flow_chain_cond__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemI(ctxSrc int) []int {rt.P("fixture.go:286:6 ctxElemI")
	c := ctxSrc
	u := 50
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else if rt.D() {
		r = 20
	} else {
		r = 30
	}
	return []int{r}
}

func flow_chain_cond__elem() {rt.P("fixture.go:301:6 flow_chain_cond__elem")
	ctxS := source()
	ctxE := ctxElemI(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutI(ctxSrc int, ctxO *int) {rt.P("fixture.go:308:6 ctxOutI")
	c := ctxSrc
	u := 50
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else if rt.D() {
		r = 20
	} else {
		r = 30
	}
	*ctxO = r
}

func flow_chain_cond__ref() {rt.P("fixture.go:323:6 flow_chain_cond__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutI(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:331:6 ctxCallC")
	c := 40
	u := ctxSrc
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else if rt.D() {
		r = 20
	} else {
		r = 30
	}
	return r
}

func ctrl_1__call() {rt.P("fixture.go:346:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:352:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:358:6 ctxGenC")
	ctxSrc := int(ctxP)
	c := 40
	u := ctxSrc
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else if rt.D() {
		r = 20
	} else {
		r = 30
	}
	return r
}

func ctrl_1__closure() {rt.P("fixture.go:374:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:376:11 func-lit")
		c := 40
		u := ctxSrc
		_ = u
		r := 0
		if c >= 0 && rt.D() {
			r = 10
		} else if rt.D() {
			r = 20
		} else {
			r = 30
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:398:17 ctxImplC.Run")
	c := 40
	u := ctxSrc
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else if rt.D() {
		r = 20
	} else {
		r = 30
	}
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:413:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:422:22 ctxBoxC.Run")
	c := 40
	u := ctxSrc
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else if rt.D() {
		r = 20
	} else {
		r = 30
	}
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:437:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:445:6 ctxElemC")
	c := 40
	u := ctxSrc
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else if rt.D() {
		r = 20
	} else {
		r = 30
	}
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:460:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:467:6 ctxOutC")
	c := 40
	u := ctxSrc
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else if rt.D() {
		r = 20
	} else {
		r = 30
	}
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:482:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_chain_first__call": flow_chain_first__call,
	"flow_chain_first__generic": flow_chain_first__generic,
	"flow_chain_first__closure": flow_chain_first__closure,
	"flow_chain_first__iface": flow_chain_first__iface,
	"flow_chain_first__field": flow_chain_first__field,
	"flow_chain_first__elem": flow_chain_first__elem,
	"flow_chain_first__ref": flow_chain_first__ref,
	"flow_chain_cond__call": flow_chain_cond__call,
	"flow_chain_cond__generic": flow_chain_cond__generic,
	"flow_chain_cond__closure": flow_chain_cond__closure,
	"flow_chain_cond__iface": flow_chain_cond__iface,
	"flow_chain_cond__field": flow_chain_cond__field,
	"flow_chain_cond__elem": flow_chain_cond__elem,
	"flow_chain_cond__ref": flow_chain_cond__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
