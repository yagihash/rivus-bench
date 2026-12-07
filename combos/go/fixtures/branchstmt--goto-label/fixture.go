package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/branchstmt--goto-label/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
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

func flow_goto_not_taken__call() {rt.P("fixture.go:28:6 flow_goto_not_taken__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_goto_not_taken__generic() {rt.P("fixture.go:33:6 flow_goto_not_taken__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:38:6 ctxGenE")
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

func flow_goto_not_taken__file() {rt.P("fixture.go:53:6 flow_goto_not_taken__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_goto_not_taken__pkg() {rt.P("fixture.go:58:6 flow_goto_not_taken__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_goto_not_taken__closure() {rt.P("fixture.go:63:6 flow_goto_not_taken__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:65:11 func-lit")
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

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:85:17 ctxImplE.Run")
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

func flow_goto_not_taken__iface() {rt.P("fixture.go:99:6 flow_goto_not_taken__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_goto_not_taken__field() {rt.P("fixture.go:107:6 flow_goto_not_taken__field")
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

func flow_goto_not_taken__elem() {rt.P("fixture.go:125:6 flow_goto_not_taken__elem")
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

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:142:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_goto_not_taken__ref() {rt.P("fixture.go:146:6 flow_goto_not_taken__ref")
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

func ctxCallI(ctxSrc int) {rt.P("fixture.go:164:6 ctxCallI")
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

func flow_goto_cond__call() {rt.P("fixture.go:178:6 flow_goto_cond__call")
	ctxS := source()
	ctxCallI(ctxS)
}

func flow_goto_cond__generic() {rt.P("fixture.go:183:6 flow_goto_cond__generic")
	ctxS := source()
	ctxGenI(ctxS)
}

func ctxGenI[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:188:6 ctxGenI")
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

func flow_goto_cond__file() {rt.P("fixture.go:203:6 flow_goto_cond__file")
	ctxS := source()
	ctxFileI(ctxS)
}

func flow_goto_cond__pkg() {rt.P("fixture.go:208:6 flow_goto_cond__pkg")
	ctxS := source()
	carrier.CtxPkgI(ctxS)
}

func flow_goto_cond__closure() {rt.P("fixture.go:213:6 flow_goto_cond__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:215:11 func-lit")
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

func (ctxImplI) Run(ctxSrc int) {rt.P("fixture.go:235:17 ctxImplI.Run")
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

func flow_goto_cond__iface() {rt.P("fixture.go:249:6 flow_goto_cond__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxR.Run(ctxS)
}

type ctxBoxI struct{ f int }

func flow_goto_cond__field() {rt.P("fixture.go:257:6 flow_goto_cond__field")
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

func flow_goto_cond__elem() {rt.P("fixture.go:275:6 flow_goto_cond__elem")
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

func ctxStoreI(ctxP *int, ctxV int) {rt.P("fixture.go:292:6 ctxStoreI")
	*ctxP = ctxV
}

func flow_goto_cond__ref() {rt.P("fixture.go:296:6 flow_goto_cond__ref")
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

func ctxCallC(ctxSrc int) {rt.P("fixture.go:314:6 ctxCallC")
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

func ctrl_1__call() {rt.P("fixture.go:328:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:333:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:338:6 ctxGenC")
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

func ctrl_1__file() {rt.P("fixture.go:353:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:358:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:363:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:365:11 func-lit")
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

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:385:17 ctxImplC.Run")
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

func ctrl_1__iface() {rt.P("fixture.go:399:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:407:6 ctrl_1__field")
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

func ctrl_1__elem() {rt.P("fixture.go:425:6 ctrl_1__elem")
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

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:442:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:446:6 ctrl_1__ref")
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
