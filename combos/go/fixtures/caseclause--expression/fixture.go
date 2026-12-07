package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:13:6 ctxCallE")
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

func flow_case_match__call() {rt.P("fixture.go:31:6 flow_case_match__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_case_match__generic() {rt.P("fixture.go:36:6 flow_case_match__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:41:6 ctxGenE")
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

func flow_case_match__closure() {rt.P("fixture.go:60:6 flow_case_match__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:62:11 func-lit")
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

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:86:17 ctxImplE.Run")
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

func flow_case_match__iface() {rt.P("fixture.go:104:6 flow_case_match__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_case_match__field() {rt.P("fixture.go:112:6 flow_case_match__field")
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

func flow_case_match__elem() {rt.P("fixture.go:134:6 flow_case_match__elem")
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

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:155:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_case_match__ref() {rt.P("fixture.go:159:6 flow_case_match__ref")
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

func ctxCallI(ctxSrc int) {rt.P("fixture.go:181:6 ctxCallI")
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

func flow_case_expr__call() {rt.P("fixture.go:199:6 flow_case_expr__call")
	ctxS := source()
	ctxCallI(ctxS)
}

func flow_case_expr__generic() {rt.P("fixture.go:204:6 flow_case_expr__generic")
	ctxS := source()
	ctxGenI(ctxS)
}

func ctxGenI[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:209:6 ctxGenI")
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

func flow_case_expr__closure() {rt.P("fixture.go:228:6 flow_case_expr__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:230:11 func-lit")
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

func (ctxImplI) Run(ctxSrc int) {rt.P("fixture.go:254:17 ctxImplI.Run")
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

func flow_case_expr__iface() {rt.P("fixture.go:272:6 flow_case_expr__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxR.Run(ctxS)
}

type ctxBoxI struct{ f int }

func flow_case_expr__field() {rt.P("fixture.go:280:6 flow_case_expr__field")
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

func flow_case_expr__elem() {rt.P("fixture.go:302:6 flow_case_expr__elem")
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

func ctxStoreI(ctxP *int, ctxV int) {rt.P("fixture.go:323:6 ctxStoreI")
	*ctxP = ctxV
}

func flow_case_expr__ref() {rt.P("fixture.go:327:6 flow_case_expr__ref")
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

func ctxCallC(ctxSrc int) {rt.P("fixture.go:349:6 ctxCallC")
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

func ctrl_1__call() {rt.P("fixture.go:367:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:372:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:377:6 ctxGenC")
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

func ctrl_1__closure() {rt.P("fixture.go:396:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:398:11 func-lit")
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

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:422:17 ctxImplC.Run")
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

func ctrl_1__iface() {rt.P("fixture.go:440:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:448:6 ctrl_1__field")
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

func ctrl_1__elem() {rt.P("fixture.go:470:6 ctrl_1__elem")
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

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:491:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:495:6 ctrl_1__ref")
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
	"flow_case_match__closure": flow_case_match__closure,
	"flow_case_match__iface": flow_case_match__iface,
	"flow_case_match__field": flow_case_match__field,
	"flow_case_match__elem": flow_case_match__elem,
	"flow_case_match__ref": flow_case_match__ref,
	"flow_case_expr__call": flow_case_expr__call,
	"flow_case_expr__generic": flow_case_expr__generic,
	"flow_case_expr__closure": flow_case_expr__closure,
	"flow_case_expr__iface": flow_case_expr__iface,
	"flow_case_expr__field": flow_case_expr__field,
	"flow_case_expr__elem": flow_case_expr__elem,
	"flow_case_expr__ref": flow_case_expr__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
