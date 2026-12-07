package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/ifstmt--else/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	c := 30
	u := 40
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = ctxSrc
	} else {
		r = 20
	}
	sink(r)
}

func flow_else_then__call() {rt.P("fixture.go:27:6 flow_else_then__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_else_then__generic() {rt.P("fixture.go:32:6 flow_else_then__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:37:6 ctxGenE")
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
	sink(r)
}

func flow_else_then__file() {rt.P("fixture.go:51:6 flow_else_then__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_else_then__pkg() {rt.P("fixture.go:56:6 flow_else_then__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_else_then__closure() {rt.P("fixture.go:61:6 flow_else_then__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:63:11 func-lit")
		c := 30
		u := 40
		_ = u
		r := 0
		if c >= 0 && rt.D() {
			r = ctxSrc
		} else {
			r = 20
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:82:17 ctxImplE.Run")
	c := 30
	u := 40
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = ctxSrc
	} else {
		r = 20
	}
	sink(r)
}

func flow_else_then__iface() {rt.P("fixture.go:95:6 flow_else_then__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_else_then__field() {rt.P("fixture.go:103:6 flow_else_then__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	c := 30
	u := 40
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = ctxSrc
	} else {
		r = 20
	}
	sink(r)
}

func flow_else_then__elem() {rt.P("fixture.go:120:6 flow_else_then__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	c := 30
	u := 40
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = ctxSrc
	} else {
		r = 20
	}
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:136:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_else_then__ref() {rt.P("fixture.go:140:6 flow_else_then__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	c := 30
	u := 40
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = ctxSrc
	} else {
		r = 20
	}
	sink(r)
}

func ctxCallI(ctxSrc int) {rt.P("fixture.go:157:6 ctxCallI")
	c := ctxSrc
	u := 40
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
}

func flow_else_cond__call() {rt.P("fixture.go:170:6 flow_else_cond__call")
	ctxS := source()
	ctxCallI(ctxS)
}

func flow_else_cond__generic() {rt.P("fixture.go:175:6 flow_else_cond__generic")
	ctxS := source()
	ctxGenI(ctxS)
}

func ctxGenI[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:180:6 ctxGenI")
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
	sink(r)
}

func flow_else_cond__file() {rt.P("fixture.go:194:6 flow_else_cond__file")
	ctxS := source()
	ctxFileI(ctxS)
}

func flow_else_cond__pkg() {rt.P("fixture.go:199:6 flow_else_cond__pkg")
	ctxS := source()
	carrier.CtxPkgI(ctxS)
}

func flow_else_cond__closure() {rt.P("fixture.go:204:6 flow_else_cond__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:206:11 func-lit")
		c := ctxSrc
		u := 40
		_ = u
		r := 0
		if c >= 0 && rt.D() {
			r = 10
		} else {
			r = 20
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerI interface{ Run(src int) }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) {rt.P("fixture.go:225:17 ctxImplI.Run")
	c := ctxSrc
	u := 40
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
}

func flow_else_cond__iface() {rt.P("fixture.go:238:6 flow_else_cond__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxR.Run(ctxS)
}

type ctxBoxI struct{ f int }

func flow_else_cond__field() {rt.P("fixture.go:246:6 flow_else_cond__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	c := ctxSrc
	u := 40
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
}

func flow_else_cond__elem() {rt.P("fixture.go:263:6 flow_else_cond__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	c := ctxSrc
	u := 40
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
}

func ctxStoreI(ctxP *int, ctxV int) {rt.P("fixture.go:279:6 ctxStoreI")
	*ctxP = ctxV
}

func flow_else_cond__ref() {rt.P("fixture.go:283:6 flow_else_cond__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreI(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	c := ctxSrc
	u := 40
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:300:6 ctxCallC")
	c := 30
	u := ctxSrc
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:313:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:318:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:323:6 ctxGenC")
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
	sink(r)
}

func ctrl_1__file() {rt.P("fixture.go:337:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:342:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:347:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:349:11 func-lit")
		c := 30
		u := ctxSrc
		_ = u
		r := 0
		if c >= 0 && rt.D() {
			r = 10
		} else {
			r = 20
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:368:17 ctxImplC.Run")
	c := 30
	u := ctxSrc
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:381:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:389:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	c := 30
	u := ctxSrc
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:406:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	c := 30
	u := ctxSrc
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:422:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:426:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	c := 30
	u := ctxSrc
	_ = u
	r := 0
	if c >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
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
