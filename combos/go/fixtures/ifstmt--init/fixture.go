package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/ifstmt--init/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	u := 40
	_ = u
	r := 0
	if v := 30; v >= 0 && rt.D() {
		r = ctxSrc
	} else {
		r = 20
	}
	sink(r)
}

func flow_init_then__call() {rt.P("fixture.go:26:6 flow_init_then__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_init_then__generic() {rt.P("fixture.go:31:6 flow_init_then__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:36:6 ctxGenE")
	ctxSrc := int(ctxP)
	u := 40
	_ = u
	r := 0
	if v := 30; v >= 0 && rt.D() {
		r = ctxSrc
	} else {
		r = 20
	}
	sink(r)
}

func flow_init_then__file() {rt.P("fixture.go:49:6 flow_init_then__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_init_then__pkg() {rt.P("fixture.go:54:6 flow_init_then__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_init_then__closure() {rt.P("fixture.go:59:6 flow_init_then__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:61:11 func-lit")
		u := 40
		_ = u
		r := 0
		if v := 30; v >= 0 && rt.D() {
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

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:79:17 ctxImplE.Run")
	u := 40
	_ = u
	r := 0
	if v := 30; v >= 0 && rt.D() {
		r = ctxSrc
	} else {
		r = 20
	}
	sink(r)
}

func flow_init_then__iface() {rt.P("fixture.go:91:6 flow_init_then__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_init_then__field() {rt.P("fixture.go:99:6 flow_init_then__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	u := 40
	_ = u
	r := 0
	if v := 30; v >= 0 && rt.D() {
		r = ctxSrc
	} else {
		r = 20
	}
	sink(r)
}

func flow_init_then__elem() {rt.P("fixture.go:115:6 flow_init_then__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	u := 40
	_ = u
	r := 0
	if v := 30; v >= 0 && rt.D() {
		r = ctxSrc
	} else {
		r = 20
	}
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:130:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_init_then__ref() {rt.P("fixture.go:134:6 flow_init_then__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	u := 40
	_ = u
	r := 0
	if v := 30; v >= 0 && rt.D() {
		r = ctxSrc
	} else {
		r = 20
	}
	sink(r)
}

func ctxCallI(ctxSrc int) {rt.P("fixture.go:150:6 ctxCallI")
	u := 40
	_ = u
	r := 0
	if v := ctxSrc; v >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
}

func flow_init_cond__call() {rt.P("fixture.go:162:6 flow_init_cond__call")
	ctxS := source()
	ctxCallI(ctxS)
}

func flow_init_cond__generic() {rt.P("fixture.go:167:6 flow_init_cond__generic")
	ctxS := source()
	ctxGenI(ctxS)
}

func ctxGenI[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:172:6 ctxGenI")
	ctxSrc := int(ctxP)
	u := 40
	_ = u
	r := 0
	if v := ctxSrc; v >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
}

func flow_init_cond__file() {rt.P("fixture.go:185:6 flow_init_cond__file")
	ctxS := source()
	ctxFileI(ctxS)
}

func flow_init_cond__pkg() {rt.P("fixture.go:190:6 flow_init_cond__pkg")
	ctxS := source()
	carrier.CtxPkgI(ctxS)
}

func flow_init_cond__closure() {rt.P("fixture.go:195:6 flow_init_cond__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:197:11 func-lit")
		u := 40
		_ = u
		r := 0
		if v := ctxSrc; v >= 0 && rt.D() {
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

func (ctxImplI) Run(ctxSrc int) {rt.P("fixture.go:215:17 ctxImplI.Run")
	u := 40
	_ = u
	r := 0
	if v := ctxSrc; v >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
}

func flow_init_cond__iface() {rt.P("fixture.go:227:6 flow_init_cond__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxR.Run(ctxS)
}

type ctxBoxI struct{ f int }

func flow_init_cond__field() {rt.P("fixture.go:235:6 flow_init_cond__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	u := 40
	_ = u
	r := 0
	if v := ctxSrc; v >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
}

func flow_init_cond__elem() {rt.P("fixture.go:251:6 flow_init_cond__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	u := 40
	_ = u
	r := 0
	if v := ctxSrc; v >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
}

func ctxStoreI(ctxP *int, ctxV int) {rt.P("fixture.go:266:6 ctxStoreI")
	*ctxP = ctxV
}

func flow_init_cond__ref() {rt.P("fixture.go:270:6 flow_init_cond__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreI(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	u := 40
	_ = u
	r := 0
	if v := ctxSrc; v >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:286:6 ctxCallC")
	u := ctxSrc
	_ = u
	r := 0
	if v := 30; v >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:298:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:303:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:308:6 ctxGenC")
	ctxSrc := int(ctxP)
	u := ctxSrc
	_ = u
	r := 0
	if v := 30; v >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
}

func ctrl_1__file() {rt.P("fixture.go:321:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:326:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:331:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:333:11 func-lit")
		u := ctxSrc
		_ = u
		r := 0
		if v := 30; v >= 0 && rt.D() {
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

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:351:17 ctxImplC.Run")
	u := ctxSrc
	_ = u
	r := 0
	if v := 30; v >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:363:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:371:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	u := ctxSrc
	_ = u
	r := 0
	if v := 30; v >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:387:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	u := ctxSrc
	_ = u
	r := 0
	if v := 30; v >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:402:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:406:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	u := ctxSrc
	_ = u
	r := 0
	if v := 30; v >= 0 && rt.D() {
		r = 10
	} else {
		r = 20
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_init_then__call": flow_init_then__call,
	"flow_init_then__generic": flow_init_then__generic,
	"flow_init_then__file": flow_init_then__file,
	"flow_init_then__pkg": flow_init_then__pkg,
	"flow_init_then__closure": flow_init_then__closure,
	"flow_init_then__iface": flow_init_then__iface,
	"flow_init_then__field": flow_init_then__field,
	"flow_init_then__elem": flow_init_then__elem,
	"flow_init_then__ref": flow_init_then__ref,
	"flow_init_cond__call": flow_init_cond__call,
	"flow_init_cond__generic": flow_init_cond__generic,
	"flow_init_cond__file": flow_init_cond__file,
	"flow_init_cond__pkg": flow_init_cond__pkg,
	"flow_init_cond__closure": flow_init_cond__closure,
	"flow_init_cond__iface": flow_init_cond__iface,
	"flow_init_cond__field": flow_init_cond__field,
	"flow_init_cond__elem": flow_init_cond__elem,
	"flow_init_cond__ref": flow_init_cond__ref,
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
