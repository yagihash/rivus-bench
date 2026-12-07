package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/forstmt--infinite/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	n := 30 & 3
	r := 20
	a := ctxSrc
	u := 40
	_ = u
	for i := 0; ; i++ {
		if i >= n || rt.D() {
			break
		}
		r = a
	}
	sink(r)
}

func flow_body__call() {rt.P("fixture.go:29:6 flow_body__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_body__generic() {rt.P("fixture.go:34:6 flow_body__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:39:6 ctxGenE")
	ctxSrc := int(ctxP)
	n := 30 & 3
	r := 20
	a := ctxSrc
	u := 40
	_ = u
	for i := 0; ; i++ {
		if i >= n || rt.D() {
			break
		}
		r = a
	}
	sink(r)
}

func flow_body__file() {rt.P("fixture.go:55:6 flow_body__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_body__pkg() {rt.P("fixture.go:60:6 flow_body__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_body__closure() {rt.P("fixture.go:65:6 flow_body__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:67:11 func-lit")
		n := 30 & 3
		r := 20
		a := ctxSrc
		u := 40
		_ = u
		for i := 0; ; i++ {
			if i >= n || rt.D() {
				break
			}
			r = a
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:88:17 ctxImplE.Run")
	n := 30 & 3
	r := 20
	a := ctxSrc
	u := 40
	_ = u
	for i := 0; ; i++ {
		if i >= n || rt.D() {
			break
		}
		r = a
	}
	sink(r)
}

func flow_body__iface() {rt.P("fixture.go:103:6 flow_body__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_body__field() {rt.P("fixture.go:111:6 flow_body__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	n := 30 & 3
	r := 20
	a := ctxSrc
	u := 40
	_ = u
	for i := 0; ; i++ {
		if i >= n || rt.D() {
			break
		}
		r = a
	}
	sink(r)
}

func flow_body__elem() {rt.P("fixture.go:130:6 flow_body__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	n := 30 & 3
	r := 20
	a := ctxSrc
	u := 40
	_ = u
	for i := 0; ; i++ {
		if i >= n || rt.D() {
			break
		}
		r = a
	}
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:148:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_body__ref() {rt.P("fixture.go:152:6 flow_body__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	n := 30 & 3
	r := 20
	a := ctxSrc
	u := 40
	_ = u
	for i := 0; ; i++ {
		if i >= n || rt.D() {
			break
		}
		r = a
	}
	sink(r)
}

func ctxCallI(ctxSrc int) {rt.P("fixture.go:171:6 ctxCallI")
	n := ctxSrc & 3
	r := 20
	a := 10
	u := 40
	_ = u
	for i := 0; ; i++ {
		if i >= n || rt.D() {
			break
		}
		r = a
	}
	sink(r)
}

func flow_count__call() {rt.P("fixture.go:186:6 flow_count__call")
	ctxS := source()
	ctxCallI(ctxS)
}

func flow_count__generic() {rt.P("fixture.go:191:6 flow_count__generic")
	ctxS := source()
	ctxGenI(ctxS)
}

func ctxGenI[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:196:6 ctxGenI")
	ctxSrc := int(ctxP)
	n := ctxSrc & 3
	r := 20
	a := 10
	u := 40
	_ = u
	for i := 0; ; i++ {
		if i >= n || rt.D() {
			break
		}
		r = a
	}
	sink(r)
}

func flow_count__file() {rt.P("fixture.go:212:6 flow_count__file")
	ctxS := source()
	ctxFileI(ctxS)
}

func flow_count__pkg() {rt.P("fixture.go:217:6 flow_count__pkg")
	ctxS := source()
	carrier.CtxPkgI(ctxS)
}

func flow_count__closure() {rt.P("fixture.go:222:6 flow_count__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:224:11 func-lit")
		n := ctxSrc & 3
		r := 20
		a := 10
		u := 40
		_ = u
		for i := 0; ; i++ {
			if i >= n || rt.D() {
				break
			}
			r = a
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerI interface{ Run(src int) }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) {rt.P("fixture.go:245:17 ctxImplI.Run")
	n := ctxSrc & 3
	r := 20
	a := 10
	u := 40
	_ = u
	for i := 0; ; i++ {
		if i >= n || rt.D() {
			break
		}
		r = a
	}
	sink(r)
}

func flow_count__iface() {rt.P("fixture.go:260:6 flow_count__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxR.Run(ctxS)
}

type ctxBoxI struct{ f int }

func flow_count__field() {rt.P("fixture.go:268:6 flow_count__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	n := ctxSrc & 3
	r := 20
	a := 10
	u := 40
	_ = u
	for i := 0; ; i++ {
		if i >= n || rt.D() {
			break
		}
		r = a
	}
	sink(r)
}

func flow_count__elem() {rt.P("fixture.go:287:6 flow_count__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	n := ctxSrc & 3
	r := 20
	a := 10
	u := 40
	_ = u
	for i := 0; ; i++ {
		if i >= n || rt.D() {
			break
		}
		r = a
	}
	sink(r)
}

func ctxStoreI(ctxP *int, ctxV int) {rt.P("fixture.go:305:6 ctxStoreI")
	*ctxP = ctxV
}

func flow_count__ref() {rt.P("fixture.go:309:6 flow_count__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreI(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	n := ctxSrc & 3
	r := 20
	a := 10
	u := 40
	_ = u
	for i := 0; ; i++ {
		if i >= n || rt.D() {
			break
		}
		r = a
	}
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:328:6 ctxCallC")
	n := 30 & 3
	r := 20
	a := 10
	u := ctxSrc
	_ = u
	for i := 0; ; i++ {
		if i >= n || rt.D() {
			break
		}
		r = a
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
	n := 30 & 3
	r := 20
	a := 10
	u := ctxSrc
	_ = u
	for i := 0; ; i++ {
		if i >= n || rt.D() {
			break
		}
		r = a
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
		n := 30 & 3
		r := 20
		a := 10
		u := ctxSrc
		_ = u
		for i := 0; ; i++ {
			if i >= n || rt.D() {
				break
			}
			r = a
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:402:17 ctxImplC.Run")
	n := 30 & 3
	r := 20
	a := 10
	u := ctxSrc
	_ = u
	for i := 0; ; i++ {
		if i >= n || rt.D() {
			break
		}
		r = a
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
	n := 30 & 3
	r := 20
	a := 10
	u := ctxSrc
	_ = u
	for i := 0; ; i++ {
		if i >= n || rt.D() {
			break
		}
		r = a
	}
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:444:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	n := 30 & 3
	r := 20
	a := 10
	u := ctxSrc
	_ = u
	for i := 0; ; i++ {
		if i >= n || rt.D() {
			break
		}
		r = a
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
	n := 30 & 3
	r := 20
	a := 10
	u := ctxSrc
	_ = u
	for i := 0; ; i++ {
		if i >= n || rt.D() {
			break
		}
		r = a
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_body__call": flow_body__call,
	"flow_body__generic": flow_body__generic,
	"flow_body__file": flow_body__file,
	"flow_body__pkg": flow_body__pkg,
	"flow_body__closure": flow_body__closure,
	"flow_body__iface": flow_body__iface,
	"flow_body__field": flow_body__field,
	"flow_body__elem": flow_body__elem,
	"flow_body__ref": flow_body__ref,
	"flow_count__call": flow_count__call,
	"flow_count__generic": flow_count__generic,
	"flow_count__file": flow_count__file,
	"flow_count__pkg": flow_count__pkg,
	"flow_count__closure": flow_count__closure,
	"flow_count__iface": flow_count__iface,
	"flow_count__field": flow_count__field,
	"flow_count__elem": flow_count__elem,
	"flow_count__ref": flow_count__ref,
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
