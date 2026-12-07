package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/branchstmt--continue/carrier"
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
	out := 20
	for i := 0; i < 2; i++ {
		if c >= 0 && rt.D() {
			continue
		}
		out = a
	}
	sink(out)
}

func flow_continue_not_taken__call() {rt.P("fixture.go:29:6 flow_continue_not_taken__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_continue_not_taken__generic() {rt.P("fixture.go:34:6 flow_continue_not_taken__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:39:6 ctxGenE")
	ctxSrc := int(ctxP)
	a := ctxSrc
	c := 30
	u := 40
	_ = u
	out := 20
	for i := 0; i < 2; i++ {
		if c >= 0 && rt.D() {
			continue
		}
		out = a
	}
	sink(out)
}

func flow_continue_not_taken__file() {rt.P("fixture.go:55:6 flow_continue_not_taken__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_continue_not_taken__pkg() {rt.P("fixture.go:60:6 flow_continue_not_taken__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_continue_not_taken__closure() {rt.P("fixture.go:65:6 flow_continue_not_taken__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:67:11 func-lit")
		a := ctxSrc
		c := 30
		u := 40
		_ = u
		out := 20
		for i := 0; i < 2; i++ {
			if c >= 0 && rt.D() {
				continue
			}
			out = a
		}
		sink(out)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:88:17 ctxImplE.Run")
	a := ctxSrc
	c := 30
	u := 40
	_ = u
	out := 20
	for i := 0; i < 2; i++ {
		if c >= 0 && rt.D() {
			continue
		}
		out = a
	}
	sink(out)
}

func flow_continue_not_taken__iface() {rt.P("fixture.go:103:6 flow_continue_not_taken__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_continue_not_taken__field() {rt.P("fixture.go:111:6 flow_continue_not_taken__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := ctxSrc
	c := 30
	u := 40
	_ = u
	out := 20
	for i := 0; i < 2; i++ {
		if c >= 0 && rt.D() {
			continue
		}
		out = a
	}
	sink(out)
}

func flow_continue_not_taken__elem() {rt.P("fixture.go:130:6 flow_continue_not_taken__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	a := ctxSrc
	c := 30
	u := 40
	_ = u
	out := 20
	for i := 0; i < 2; i++ {
		if c >= 0 && rt.D() {
			continue
		}
		out = a
	}
	sink(out)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:148:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_continue_not_taken__ref() {rt.P("fixture.go:152:6 flow_continue_not_taken__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := ctxSrc
	c := 30
	u := 40
	_ = u
	out := 20
	for i := 0; i < 2; i++ {
		if c >= 0 && rt.D() {
			continue
		}
		out = a
	}
	sink(out)
}

func ctxCallI(ctxSrc int) {rt.P("fixture.go:171:6 ctxCallI")
	a := 10
	c := ctxSrc
	u := 40
	_ = u
	out := 20
	for i := 0; i < 2; i++ {
		if c >= 0 && rt.D() {
			continue
		}
		out = a
	}
	sink(out)
}

func flow_continue_cond__call() {rt.P("fixture.go:186:6 flow_continue_cond__call")
	ctxS := source()
	ctxCallI(ctxS)
}

func flow_continue_cond__generic() {rt.P("fixture.go:191:6 flow_continue_cond__generic")
	ctxS := source()
	ctxGenI(ctxS)
}

func ctxGenI[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:196:6 ctxGenI")
	ctxSrc := int(ctxP)
	a := 10
	c := ctxSrc
	u := 40
	_ = u
	out := 20
	for i := 0; i < 2; i++ {
		if c >= 0 && rt.D() {
			continue
		}
		out = a
	}
	sink(out)
}

func flow_continue_cond__file() {rt.P("fixture.go:212:6 flow_continue_cond__file")
	ctxS := source()
	ctxFileI(ctxS)
}

func flow_continue_cond__pkg() {rt.P("fixture.go:217:6 flow_continue_cond__pkg")
	ctxS := source()
	carrier.CtxPkgI(ctxS)
}

func flow_continue_cond__closure() {rt.P("fixture.go:222:6 flow_continue_cond__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:224:11 func-lit")
		a := 10
		c := ctxSrc
		u := 40
		_ = u
		out := 20
		for i := 0; i < 2; i++ {
			if c >= 0 && rt.D() {
				continue
			}
			out = a
		}
		sink(out)
	}
	ctxCl()
}

type ctxRunnerI interface{ Run(src int) }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) {rt.P("fixture.go:245:17 ctxImplI.Run")
	a := 10
	c := ctxSrc
	u := 40
	_ = u
	out := 20
	for i := 0; i < 2; i++ {
		if c >= 0 && rt.D() {
			continue
		}
		out = a
	}
	sink(out)
}

func flow_continue_cond__iface() {rt.P("fixture.go:260:6 flow_continue_cond__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxR.Run(ctxS)
}

type ctxBoxI struct{ f int }

func flow_continue_cond__field() {rt.P("fixture.go:268:6 flow_continue_cond__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := 10
	c := ctxSrc
	u := 40
	_ = u
	out := 20
	for i := 0; i < 2; i++ {
		if c >= 0 && rt.D() {
			continue
		}
		out = a
	}
	sink(out)
}

func flow_continue_cond__elem() {rt.P("fixture.go:287:6 flow_continue_cond__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	a := 10
	c := ctxSrc
	u := 40
	_ = u
	out := 20
	for i := 0; i < 2; i++ {
		if c >= 0 && rt.D() {
			continue
		}
		out = a
	}
	sink(out)
}

func ctxStoreI(ctxP *int, ctxV int) {rt.P("fixture.go:305:6 ctxStoreI")
	*ctxP = ctxV
}

func flow_continue_cond__ref() {rt.P("fixture.go:309:6 flow_continue_cond__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreI(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := 10
	c := ctxSrc
	u := 40
	_ = u
	out := 20
	for i := 0; i < 2; i++ {
		if c >= 0 && rt.D() {
			continue
		}
		out = a
	}
	sink(out)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:328:6 ctxCallC")
	a := 10
	c := 30
	u := ctxSrc
	_ = u
	out := 20
	for i := 0; i < 2; i++ {
		if c >= 0 && rt.D() {
			continue
		}
		out = a
	}
	sink(out)
}

func ctrl_1__call() {rt.P("fixture.go:343:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:348:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:353:6 ctxGenC")
	ctxSrc := int(ctxP)
	a := 10
	c := 30
	u := ctxSrc
	_ = u
	out := 20
	for i := 0; i < 2; i++ {
		if c >= 0 && rt.D() {
			continue
		}
		out = a
	}
	sink(out)
}

func ctrl_1__file() {rt.P("fixture.go:369:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:374:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:379:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:381:11 func-lit")
		a := 10
		c := 30
		u := ctxSrc
		_ = u
		out := 20
		for i := 0; i < 2; i++ {
			if c >= 0 && rt.D() {
				continue
			}
			out = a
		}
		sink(out)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:402:17 ctxImplC.Run")
	a := 10
	c := 30
	u := ctxSrc
	_ = u
	out := 20
	for i := 0; i < 2; i++ {
		if c >= 0 && rt.D() {
			continue
		}
		out = a
	}
	sink(out)
}

func ctrl_1__iface() {rt.P("fixture.go:417:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:425:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := 10
	c := 30
	u := ctxSrc
	_ = u
	out := 20
	for i := 0; i < 2; i++ {
		if c >= 0 && rt.D() {
			continue
		}
		out = a
	}
	sink(out)
}

func ctrl_1__elem() {rt.P("fixture.go:444:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	a := 10
	c := 30
	u := ctxSrc
	_ = u
	out := 20
	for i := 0; i < 2; i++ {
		if c >= 0 && rt.D() {
			continue
		}
		out = a
	}
	sink(out)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:462:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:466:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := 10
	c := 30
	u := ctxSrc
	_ = u
	out := 20
	for i := 0; i < 2; i++ {
		if c >= 0 && rt.D() {
			continue
		}
		out = a
	}
	sink(out)
}

var flowVariants = map[string]func(){
	"flow_continue_not_taken__call": flow_continue_not_taken__call,
	"flow_continue_not_taken__generic": flow_continue_not_taken__generic,
	"flow_continue_not_taken__file": flow_continue_not_taken__file,
	"flow_continue_not_taken__pkg": flow_continue_not_taken__pkg,
	"flow_continue_not_taken__closure": flow_continue_not_taken__closure,
	"flow_continue_not_taken__iface": flow_continue_not_taken__iface,
	"flow_continue_not_taken__field": flow_continue_not_taken__field,
	"flow_continue_not_taken__elem": flow_continue_not_taken__elem,
	"flow_continue_not_taken__ref": flow_continue_not_taken__ref,
	"flow_continue_cond__call": flow_continue_cond__call,
	"flow_continue_cond__generic": flow_continue_cond__generic,
	"flow_continue_cond__file": flow_continue_cond__file,
	"flow_continue_cond__pkg": flow_continue_cond__pkg,
	"flow_continue_cond__closure": flow_continue_cond__closure,
	"flow_continue_cond__iface": flow_continue_cond__iface,
	"flow_continue_cond__field": flow_continue_cond__field,
	"flow_continue_cond__elem": flow_continue_cond__elem,
	"flow_continue_cond__ref": flow_continue_cond__ref,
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
