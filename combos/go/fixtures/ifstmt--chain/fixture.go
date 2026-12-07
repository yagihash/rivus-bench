package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/ifstmt--chain/carrier"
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
	if c >= 0 && rt.D() {
		r = ctxSrc
	} else if rt.D() {
		r = 20
	} else {
		r = 30
	}
	sink(r)
}

func flow_chain_first__call() {rt.P("fixture.go:29:6 flow_chain_first__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_chain_first__generic() {rt.P("fixture.go:34:6 flow_chain_first__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:39:6 ctxGenE")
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
	sink(r)
}

func flow_chain_first__file() {rt.P("fixture.go:55:6 flow_chain_first__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_chain_first__pkg() {rt.P("fixture.go:60:6 flow_chain_first__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_chain_first__closure() {rt.P("fixture.go:65:6 flow_chain_first__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:67:11 func-lit")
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
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:88:17 ctxImplE.Run")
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
	sink(r)
}

func flow_chain_first__iface() {rt.P("fixture.go:103:6 flow_chain_first__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_chain_first__field() {rt.P("fixture.go:111:6 flow_chain_first__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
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
	sink(r)
}

func flow_chain_first__elem() {rt.P("fixture.go:130:6 flow_chain_first__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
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
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:148:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_chain_first__ref() {rt.P("fixture.go:152:6 flow_chain_first__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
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
	sink(r)
}

func ctxCallI(ctxSrc int) {rt.P("fixture.go:171:6 ctxCallI")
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
	sink(r)
}

func flow_chain_cond__call() {rt.P("fixture.go:186:6 flow_chain_cond__call")
	ctxS := source()
	ctxCallI(ctxS)
}

func flow_chain_cond__generic() {rt.P("fixture.go:191:6 flow_chain_cond__generic")
	ctxS := source()
	ctxGenI(ctxS)
}

func ctxGenI[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:196:6 ctxGenI")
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
	sink(r)
}

func flow_chain_cond__file() {rt.P("fixture.go:212:6 flow_chain_cond__file")
	ctxS := source()
	ctxFileI(ctxS)
}

func flow_chain_cond__pkg() {rt.P("fixture.go:217:6 flow_chain_cond__pkg")
	ctxS := source()
	carrier.CtxPkgI(ctxS)
}

func flow_chain_cond__closure() {rt.P("fixture.go:222:6 flow_chain_cond__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:224:11 func-lit")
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
		sink(r)
	}
	ctxCl()
}

type ctxRunnerI interface{ Run(src int) }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) {rt.P("fixture.go:245:17 ctxImplI.Run")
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
	sink(r)
}

func flow_chain_cond__iface() {rt.P("fixture.go:260:6 flow_chain_cond__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxR.Run(ctxS)
}

type ctxBoxI struct{ f int }

func flow_chain_cond__field() {rt.P("fixture.go:268:6 flow_chain_cond__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.f = ctxS
	ctxSrc := ctxB.f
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
	sink(r)
}

func flow_chain_cond__elem() {rt.P("fixture.go:287:6 flow_chain_cond__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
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
	sink(r)
}

func ctxStoreI(ctxP *int, ctxV int) {rt.P("fixture.go:305:6 ctxStoreI")
	*ctxP = ctxV
}

func flow_chain_cond__ref() {rt.P("fixture.go:309:6 flow_chain_cond__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreI(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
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
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:328:6 ctxCallC")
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
	sink(r)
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
	sink(r)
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
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:402:17 ctxImplC.Run")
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
	sink(r)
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
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:444:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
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
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:462:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:466:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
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
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_chain_first__call": flow_chain_first__call,
	"flow_chain_first__generic": flow_chain_first__generic,
	"flow_chain_first__file": flow_chain_first__file,
	"flow_chain_first__pkg": flow_chain_first__pkg,
	"flow_chain_first__closure": flow_chain_first__closure,
	"flow_chain_first__iface": flow_chain_first__iface,
	"flow_chain_first__field": flow_chain_first__field,
	"flow_chain_first__elem": flow_chain_first__elem,
	"flow_chain_first__ref": flow_chain_first__ref,
	"flow_chain_cond__call": flow_chain_cond__call,
	"flow_chain_cond__generic": flow_chain_cond__generic,
	"flow_chain_cond__file": flow_chain_cond__file,
	"flow_chain_cond__pkg": flow_chain_cond__pkg,
	"flow_chain_cond__closure": flow_chain_cond__closure,
	"flow_chain_cond__iface": flow_chain_cond__iface,
	"flow_chain_cond__field": flow_chain_cond__field,
	"flow_chain_cond__elem": flow_chain_cond__elem,
	"flow_chain_cond__ref": flow_chain_cond__ref,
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
