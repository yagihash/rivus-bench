package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:13:6 ctxCallE")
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
	return r
}

func flow_case_match__call() {rt.P("fixture.go:31:6 flow_case_match__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_case_match__generic() {rt.P("fixture.go:37:6 flow_case_match__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:43:6 ctxGenE")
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
	return r
}

func flow_case_match__closure() {rt.P("fixture.go:62:6 flow_case_match__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:64:11 func-lit")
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
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:89:17 ctxImplE.Run")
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
	return r
}

func flow_case_match__iface() {rt.P("fixture.go:107:6 flow_case_match__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:116:22 ctxBoxE.Run")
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
	ctxB.f = r
}

func flow_case_match__field() {rt.P("fixture.go:134:6 flow_case_match__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:142:6 ctxElemE")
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
	return []int{r}
}

func flow_case_match__elem() {rt.P("fixture.go:160:6 flow_case_match__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:167:6 ctxOutE")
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
	*ctxO = r
}

func flow_case_match__ref() {rt.P("fixture.go:185:6 flow_case_match__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallI(ctxSrc int) int {rt.P("fixture.go:193:6 ctxCallI")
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
	return r
}

func flow_case_expr__call() {rt.P("fixture.go:211:6 flow_case_expr__call")
	ctxS := source()
	ctxR := ctxCallI(ctxS)
	sink(ctxR)
}

func flow_case_expr__generic() {rt.P("fixture.go:217:6 flow_case_expr__generic")
	ctxS := source()
	ctxR := ctxGenI(ctxS)
	sink(ctxR)
}

func ctxGenI[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:223:6 ctxGenI")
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
	return r
}

func flow_case_expr__closure() {rt.P("fixture.go:242:6 flow_case_expr__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:244:11 func-lit")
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
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerI interface{ Run(src int) int }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) int {rt.P("fixture.go:269:17 ctxImplI.Run")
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
	return r
}

func flow_case_expr__iface() {rt.P("fixture.go:287:6 flow_case_expr__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxI struct{ f int }

func (ctxB *ctxBoxI) Run(ctxSrc int) {rt.P("fixture.go:296:22 ctxBoxI.Run")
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
	ctxB.f = r
}

func flow_case_expr__field() {rt.P("fixture.go:314:6 flow_case_expr__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemI(ctxSrc int) []int {rt.P("fixture.go:322:6 ctxElemI")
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
	return []int{r}
}

func flow_case_expr__elem() {rt.P("fixture.go:340:6 flow_case_expr__elem")
	ctxS := source()
	ctxE := ctxElemI(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutI(ctxSrc int, ctxO *int) {rt.P("fixture.go:347:6 ctxOutI")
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
	*ctxO = r
}

func flow_case_expr__ref() {rt.P("fixture.go:365:6 flow_case_expr__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutI(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:373:6 ctxCallC")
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
	return r
}

func ctrl_1__call() {rt.P("fixture.go:391:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:397:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:403:6 ctxGenC")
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
	return r
}

func ctrl_1__closure() {rt.P("fixture.go:422:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:424:11 func-lit")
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
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:449:17 ctxImplC.Run")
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
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:467:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:476:22 ctxBoxC.Run")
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
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:494:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:502:6 ctxElemC")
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
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:520:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:527:6 ctxOutC")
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
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:545:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
