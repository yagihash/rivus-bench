package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:13:6 ctxCallE")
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
	sink(r)
}

func flow_goto_not_taken__call() {rt.P("fixture.go:27:6 flow_goto_not_taken__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_goto_not_taken__generic() {rt.P("fixture.go:32:6 flow_goto_not_taken__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:37:6 ctxGenE")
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
	sink(r)
}

func flow_goto_not_taken__closure() {rt.P("fixture.go:52:6 flow_goto_not_taken__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:54:11 func-lit")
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
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:74:17 ctxImplE.Run")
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
	sink(r)
}

func flow_goto_not_taken__iface() {rt.P("fixture.go:88:6 flow_goto_not_taken__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_goto_not_taken__field() {rt.P("fixture.go:96:6 flow_goto_not_taken__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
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
	sink(r)
}

func flow_goto_not_taken__elem() {rt.P("fixture.go:114:6 flow_goto_not_taken__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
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
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:131:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_goto_not_taken__ref() {rt.P("fixture.go:135:6 flow_goto_not_taken__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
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
	sink(r)
}

func ctxCallI(ctxSrc int) {rt.P("fixture.go:153:6 ctxCallI")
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
	sink(r)
}

func flow_goto_cond__call() {rt.P("fixture.go:167:6 flow_goto_cond__call")
	ctxS := source()
	ctxCallI(ctxS)
}

func flow_goto_cond__generic() {rt.P("fixture.go:172:6 flow_goto_cond__generic")
	ctxS := source()
	ctxGenI(ctxS)
}

func ctxGenI[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:177:6 ctxGenI")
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
	sink(r)
}

func flow_goto_cond__closure() {rt.P("fixture.go:192:6 flow_goto_cond__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:194:11 func-lit")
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
		sink(r)
	}
	ctxCl()
}

type ctxRunnerI interface{ Run(src int) }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) {rt.P("fixture.go:214:17 ctxImplI.Run")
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
	sink(r)
}

func flow_goto_cond__iface() {rt.P("fixture.go:228:6 flow_goto_cond__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxR.Run(ctxS)
}

type ctxBoxI struct{ f int }

func flow_goto_cond__field() {rt.P("fixture.go:236:6 flow_goto_cond__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.f = ctxS
	ctxSrc := ctxB.f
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
	sink(r)
}

func flow_goto_cond__elem() {rt.P("fixture.go:254:6 flow_goto_cond__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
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
	sink(r)
}

func ctxStoreI(ctxP *int, ctxV int) {rt.P("fixture.go:271:6 ctxStoreI")
	*ctxP = ctxV
}

func flow_goto_cond__ref() {rt.P("fixture.go:275:6 flow_goto_cond__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreI(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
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
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:293:6 ctxCallC")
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
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:307:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:312:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:317:6 ctxGenC")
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
	sink(r)
}

func ctrl_1__closure() {rt.P("fixture.go:332:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:334:11 func-lit")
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
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:354:17 ctxImplC.Run")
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
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:368:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:376:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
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
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:394:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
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
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:411:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:415:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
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
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_goto_not_taken__call": flow_goto_not_taken__call,
	"flow_goto_not_taken__generic": flow_goto_not_taken__generic,
	"flow_goto_not_taken__closure": flow_goto_not_taken__closure,
	"flow_goto_not_taken__iface": flow_goto_not_taken__iface,
	"flow_goto_not_taken__field": flow_goto_not_taken__field,
	"flow_goto_not_taken__elem": flow_goto_not_taken__elem,
	"flow_goto_not_taken__ref": flow_goto_not_taken__ref,
	"flow_goto_cond__call": flow_goto_cond__call,
	"flow_goto_cond__generic": flow_goto_cond__generic,
	"flow_goto_cond__closure": flow_goto_cond__closure,
	"flow_goto_cond__iface": flow_goto_cond__iface,
	"flow_goto_cond__field": flow_goto_cond__field,
	"flow_goto_cond__elem": flow_goto_cond__elem,
	"flow_goto_cond__ref": flow_goto_cond__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
