package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/caseclause--expression/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	t := 0
	k := 30 & 1
	u := 40
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = ctxSrc
	default:
		r = 20
	}
	sink(r)
}

func flow_case_match__call() {rt.P("fixture.go:32:6 flow_case_match__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_case_match__generic() {rt.P("fixture.go:37:6 flow_case_match__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:42:6 ctxGenE")
	ctxSrc := int(ctxP)
	t := 0
	k := 30 & 1
	u := 40
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = ctxSrc
	default:
		r = 20
	}
	sink(r)
}

func flow_case_match__file() {rt.P("fixture.go:61:6 flow_case_match__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_case_match__pkg() {rt.P("fixture.go:66:6 flow_case_match__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_case_match__closure() {rt.P("fixture.go:71:6 flow_case_match__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:73:11 func-lit")
		t := 0
		k := 30 & 1
		u := 40
		_ = u
		if rt.D() {
			k = 1
		}
		r := 0
		switch t {
		case k:
			r = ctxSrc
		default:
			r = 20
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:97:17 ctxImplE.Run")
	t := 0
	k := 30 & 1
	u := 40
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = ctxSrc
	default:
		r = 20
	}
	sink(r)
}

func flow_case_match__iface() {rt.P("fixture.go:115:6 flow_case_match__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_case_match__field() {rt.P("fixture.go:123:6 flow_case_match__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	t := 0
	k := 30 & 1
	u := 40
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = ctxSrc
	default:
		r = 20
	}
	sink(r)
}

func flow_case_match__elem() {rt.P("fixture.go:145:6 flow_case_match__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	t := 0
	k := 30 & 1
	u := 40
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = ctxSrc
	default:
		r = 20
	}
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:166:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_case_match__ref() {rt.P("fixture.go:170:6 flow_case_match__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	t := 0
	k := 30 & 1
	u := 40
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = ctxSrc
	default:
		r = 20
	}
	sink(r)
}

func ctxCallI(ctxSrc int) {rt.P("fixture.go:192:6 ctxCallI")
	t := 0
	k := ctxSrc & 1
	u := 40
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = 10
	default:
		r = 20
	}
	sink(r)
}

func flow_case_expr__call() {rt.P("fixture.go:210:6 flow_case_expr__call")
	ctxS := source()
	ctxCallI(ctxS)
}

func flow_case_expr__generic() {rt.P("fixture.go:215:6 flow_case_expr__generic")
	ctxS := source()
	ctxGenI(ctxS)
}

func ctxGenI[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:220:6 ctxGenI")
	ctxSrc := int(ctxP)
	t := 0
	k := ctxSrc & 1
	u := 40
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = 10
	default:
		r = 20
	}
	sink(r)
}

func flow_case_expr__file() {rt.P("fixture.go:239:6 flow_case_expr__file")
	ctxS := source()
	ctxFileI(ctxS)
}

func flow_case_expr__pkg() {rt.P("fixture.go:244:6 flow_case_expr__pkg")
	ctxS := source()
	carrier.CtxPkgI(ctxS)
}

func flow_case_expr__closure() {rt.P("fixture.go:249:6 flow_case_expr__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:251:11 func-lit")
		t := 0
		k := ctxSrc & 1
		u := 40
		_ = u
		if rt.D() {
			k = 1
		}
		r := 0
		switch t {
		case k:
			r = 10
		default:
			r = 20
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerI interface{ Run(src int) }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) {rt.P("fixture.go:275:17 ctxImplI.Run")
	t := 0
	k := ctxSrc & 1
	u := 40
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = 10
	default:
		r = 20
	}
	sink(r)
}

func flow_case_expr__iface() {rt.P("fixture.go:293:6 flow_case_expr__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxR.Run(ctxS)
}

type ctxBoxI struct{ f int }

func flow_case_expr__field() {rt.P("fixture.go:301:6 flow_case_expr__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	t := 0
	k := ctxSrc & 1
	u := 40
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = 10
	default:
		r = 20
	}
	sink(r)
}

func flow_case_expr__elem() {rt.P("fixture.go:323:6 flow_case_expr__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	t := 0
	k := ctxSrc & 1
	u := 40
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = 10
	default:
		r = 20
	}
	sink(r)
}

func ctxStoreI(ctxP *int, ctxV int) {rt.P("fixture.go:344:6 ctxStoreI")
	*ctxP = ctxV
}

func flow_case_expr__ref() {rt.P("fixture.go:348:6 flow_case_expr__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreI(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	t := 0
	k := ctxSrc & 1
	u := 40
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = 10
	default:
		r = 20
	}
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:370:6 ctxCallC")
	t := 0
	k := 30 & 1
	u := ctxSrc
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = 10
	default:
		r = 20
	}
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:388:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:393:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:398:6 ctxGenC")
	ctxSrc := int(ctxP)
	t := 0
	k := 30 & 1
	u := ctxSrc
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = 10
	default:
		r = 20
	}
	sink(r)
}

func ctrl_1__file() {rt.P("fixture.go:417:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:422:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:427:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:429:11 func-lit")
		t := 0
		k := 30 & 1
		u := ctxSrc
		_ = u
		if rt.D() {
			k = 1
		}
		r := 0
		switch t {
		case k:
			r = 10
		default:
			r = 20
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:453:17 ctxImplC.Run")
	t := 0
	k := 30 & 1
	u := ctxSrc
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = 10
	default:
		r = 20
	}
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:471:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:479:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	t := 0
	k := 30 & 1
	u := ctxSrc
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = 10
	default:
		r = 20
	}
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:501:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	t := 0
	k := 30 & 1
	u := ctxSrc
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = 10
	default:
		r = 20
	}
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:522:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:526:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	t := 0
	k := 30 & 1
	u := ctxSrc
	_ = u
	if rt.D() {
		k = 1
	}
	r := 0
	switch t {
	case k:
		r = 10
	default:
		r = 20
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_case_match__call": flow_case_match__call,
	"flow_case_match__generic": flow_case_match__generic,
	"flow_case_match__file": flow_case_match__file,
	"flow_case_match__pkg": flow_case_match__pkg,
	"flow_case_match__closure": flow_case_match__closure,
	"flow_case_match__iface": flow_case_match__iface,
	"flow_case_match__field": flow_case_match__field,
	"flow_case_match__elem": flow_case_match__elem,
	"flow_case_match__ref": flow_case_match__ref,
	"flow_case_expr__call": flow_case_expr__call,
	"flow_case_expr__generic": flow_case_expr__generic,
	"flow_case_expr__file": flow_case_expr__file,
	"flow_case_expr__pkg": flow_case_expr__pkg,
	"flow_case_expr__closure": flow_case_expr__closure,
	"flow_case_expr__iface": flow_case_expr__iface,
	"flow_case_expr__field": flow_case_expr__field,
	"flow_case_expr__elem": flow_case_expr__elem,
	"flow_case_expr__ref": flow_case_expr__ref,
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
