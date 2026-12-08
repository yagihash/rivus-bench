package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/switchstmt--tagless/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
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
	sink(r)
}

func flow_tagless_first__call() {rt.P("fixture.go:30:6 flow_tagless_first__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_tagless_first__generic() {rt.P("fixture.go:35:6 flow_tagless_first__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:40:6 ctxGenE")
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
	sink(r)
}

func flow_tagless_first__file() {rt.P("fixture.go:57:6 flow_tagless_first__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_tagless_first__pkg() {rt.P("fixture.go:62:6 flow_tagless_first__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_tagless_first__closure() {rt.P("fixture.go:67:6 flow_tagless_first__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:69:11 func-lit")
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
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:91:17 ctxImplE.Run")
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
	sink(r)
}

func flow_tagless_first__iface() {rt.P("fixture.go:107:6 flow_tagless_first__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_tagless_first__field() {rt.P("fixture.go:115:6 flow_tagless_first__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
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
	sink(r)
}

func flow_tagless_first__elem() {rt.P("fixture.go:135:6 flow_tagless_first__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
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
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:154:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_tagless_first__ref() {rt.P("fixture.go:158:6 flow_tagless_first__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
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
	sink(r)
}

func ctxCallI(ctxSrc int) {rt.P("fixture.go:178:6 ctxCallI")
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
	sink(r)
}

func flow_tagless_cond__call() {rt.P("fixture.go:194:6 flow_tagless_cond__call")
	ctxS := source()
	ctxCallI(ctxS)
}

func flow_tagless_cond__generic() {rt.P("fixture.go:199:6 flow_tagless_cond__generic")
	ctxS := source()
	ctxGenI(ctxS)
}

func ctxGenI[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:204:6 ctxGenI")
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
	sink(r)
}

func flow_tagless_cond__file() {rt.P("fixture.go:221:6 flow_tagless_cond__file")
	ctxS := source()
	ctxFileI(ctxS)
}

func flow_tagless_cond__pkg() {rt.P("fixture.go:226:6 flow_tagless_cond__pkg")
	ctxS := source()
	carrier.CtxPkgI(ctxS)
}

func flow_tagless_cond__closure() {rt.P("fixture.go:231:6 flow_tagless_cond__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:233:11 func-lit")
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
		sink(r)
	}
	ctxCl()
}

type ctxRunnerI interface{ Run(src int) }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) {rt.P("fixture.go:255:17 ctxImplI.Run")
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
	sink(r)
}

func flow_tagless_cond__iface() {rt.P("fixture.go:271:6 flow_tagless_cond__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxR.Run(ctxS)
}

type ctxBoxI struct{ f int }

func flow_tagless_cond__field() {rt.P("fixture.go:279:6 flow_tagless_cond__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.f = ctxS
	ctxSrc := ctxB.f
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
	sink(r)
}

func flow_tagless_cond__elem() {rt.P("fixture.go:299:6 flow_tagless_cond__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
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
	sink(r)
}

func ctxStoreI(ctxP *int, ctxV int) {rt.P("fixture.go:318:6 ctxStoreI")
	*ctxP = ctxV
}

func flow_tagless_cond__ref() {rt.P("fixture.go:322:6 flow_tagless_cond__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreI(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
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
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:342:6 ctxCallC")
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
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:358:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:363:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:368:6 ctxGenC")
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
	sink(r)
}

func ctrl_1__file() {rt.P("fixture.go:385:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:390:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:395:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:397:11 func-lit")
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
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:419:17 ctxImplC.Run")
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
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:435:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:443:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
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
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:463:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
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
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:482:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:486:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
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
	sink(r)
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:506:6 ctxCallSE")
	c := 40
	u := "c50"
	_ = u
	r := ""
	switch {
	case c >= 0 && rt.D():
		r = ctxSrc
	case rt.D():
		r = "c20"
	default:
		r = "c30"
	}
	sinkString(r)
}

func flow_tagless_first_string__call() {rt.P("fixture.go:522:6 flow_tagless_first_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flow_tagless_first_string__generic() {rt.P("fixture.go:527:6 flow_tagless_first_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:532:6 ctxGenSE")
	ctxSrc := string(ctxP)
	c := 40
	u := "c50"
	_ = u
	r := ""
	switch {
	case c >= 0 && rt.D():
		r = ctxSrc
	case rt.D():
		r = "c20"
	default:
		r = "c30"
	}
	sinkString(r)
}

func flow_tagless_first_string__file() {rt.P("fixture.go:549:6 flow_tagless_first_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_tagless_first_string__pkg() {rt.P("fixture.go:554:6 flow_tagless_first_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flow_tagless_first_string__closure() {rt.P("fixture.go:559:6 flow_tagless_first_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:561:11 func-lit")
		c := 40
		u := "c50"
		_ = u
		r := ""
		switch {
		case c >= 0 && rt.D():
			r = ctxSrc
		case rt.D():
			r = "c20"
		default:
			r = "c30"
		}
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:583:18 ctxImplSE.Run")
	c := 40
	u := "c50"
	_ = u
	r := ""
	switch {
	case c >= 0 && rt.D():
		r = ctxSrc
	case rt.D():
		r = "c20"
	default:
		r = "c30"
	}
	sinkString(r)
}

func flow_tagless_first_string__iface() {rt.P("fixture.go:599:6 flow_tagless_first_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type ctxBoxSE struct{ f string }

func flow_tagless_first_string__field() {rt.P("fixture.go:607:6 flow_tagless_first_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	c := 40
	u := "c50"
	_ = u
	r := ""
	switch {
	case c >= 0 && rt.D():
		r = ctxSrc
	case rt.D():
		r = "c20"
	default:
		r = "c30"
	}
	sinkString(r)
}

func flow_tagless_first_string__elem() {rt.P("fixture.go:627:6 flow_tagless_first_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	c := 40
	u := "c50"
	_ = u
	r := ""
	switch {
	case c >= 0 && rt.D():
		r = ctxSrc
	case rt.D():
		r = "c20"
	default:
		r = "c30"
	}
	sinkString(r)
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:646:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_tagless_first_string__ref() {rt.P("fixture.go:650:6 flow_tagless_first_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	c := 40
	u := "c50"
	_ = u
	r := ""
	switch {
	case c >= 0 && rt.D():
		r = ctxSrc
	case rt.D():
		r = "c20"
	default:
		r = "c30"
	}
	sinkString(r)
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:670:6 ctxCallSC")
	c := 40
	u := ctxSrc
	_ = u
	r := ""
	switch {
	case c >= 0 && rt.D():
		r = "c10"
	case rt.D():
		r = "c20"
	default:
		r = "c30"
	}
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:686:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic() {rt.P("fixture.go:691:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:696:6 ctxGenSC")
	ctxSrc := string(ctxP)
	c := 40
	u := ctxSrc
	_ = u
	r := ""
	switch {
	case c >= 0 && rt.D():
		r = "c10"
	case rt.D():
		r = "c20"
	default:
		r = "c30"
	}
	sinkString(r)
}

func ctrl_2__file() {rt.P("fixture.go:713:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:718:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure() {rt.P("fixture.go:723:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:725:11 func-lit")
		c := 40
		u := ctxSrc
		_ = u
		r := ""
		switch {
		case c >= 0 && rt.D():
			r = "c10"
		case rt.D():
			r = "c20"
		default:
			r = "c30"
		}
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:747:18 ctxImplSC.Run")
	c := 40
	u := ctxSrc
	_ = u
	r := ""
	switch {
	case c >= 0 && rt.D():
		r = "c10"
	case rt.D():
		r = "c20"
	default:
		r = "c30"
	}
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:763:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:771:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	c := 40
	u := ctxSrc
	_ = u
	r := ""
	switch {
	case c >= 0 && rt.D():
		r = "c10"
	case rt.D():
		r = "c20"
	default:
		r = "c30"
	}
	sinkString(r)
}

func ctrl_2__elem() {rt.P("fixture.go:791:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	c := 40
	u := ctxSrc
	_ = u
	r := ""
	switch {
	case c >= 0 && rt.D():
		r = "c10"
	case rt.D():
		r = "c20"
	default:
		r = "c30"
	}
	sinkString(r)
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:810:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:814:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	c := 40
	u := ctxSrc
	_ = u
	r := ""
	switch {
	case c >= 0 && rt.D():
		r = "c10"
	case rt.D():
		r = "c20"
	default:
		r = "c30"
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_tagless_first__call": flow_tagless_first__call,
	"flow_tagless_first__generic": flow_tagless_first__generic,
	"flow_tagless_first__file": flow_tagless_first__file,
	"flow_tagless_first__pkg": flow_tagless_first__pkg,
	"flow_tagless_first__closure": flow_tagless_first__closure,
	"flow_tagless_first__iface": flow_tagless_first__iface,
	"flow_tagless_first__field": flow_tagless_first__field,
	"flow_tagless_first__elem": flow_tagless_first__elem,
	"flow_tagless_first__ref": flow_tagless_first__ref,
	"flow_tagless_cond__call": flow_tagless_cond__call,
	"flow_tagless_cond__generic": flow_tagless_cond__generic,
	"flow_tagless_cond__file": flow_tagless_cond__file,
	"flow_tagless_cond__pkg": flow_tagless_cond__pkg,
	"flow_tagless_cond__closure": flow_tagless_cond__closure,
	"flow_tagless_cond__iface": flow_tagless_cond__iface,
	"flow_tagless_cond__field": flow_tagless_cond__field,
	"flow_tagless_cond__elem": flow_tagless_cond__elem,
	"flow_tagless_cond__ref": flow_tagless_cond__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_tagless_first_string__call": flow_tagless_first_string__call,
	"flow_tagless_first_string__generic": flow_tagless_first_string__generic,
	"flow_tagless_first_string__file": flow_tagless_first_string__file,
	"flow_tagless_first_string__pkg": flow_tagless_first_string__pkg,
	"flow_tagless_first_string__closure": flow_tagless_first_string__closure,
	"flow_tagless_first_string__iface": flow_tagless_first_string__iface,
	"flow_tagless_first_string__field": flow_tagless_first_string__field,
	"flow_tagless_first_string__elem": flow_tagless_first_string__elem,
	"flow_tagless_first_string__ref": flow_tagless_first_string__ref,
	"ctrl_2__call": ctrl_2__call,
	"ctrl_2__generic": ctrl_2__generic,
	"ctrl_2__file": ctrl_2__file,
	"ctrl_2__pkg": ctrl_2__pkg,
	"ctrl_2__closure": ctrl_2__closure,
	"ctrl_2__iface": ctrl_2__iface,
	"ctrl_2__field": ctrl_2__field,
	"ctrl_2__elem": ctrl_2__elem,
	"ctrl_2__ref": ctrl_2__ref,
}
