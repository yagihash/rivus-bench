package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowPt_flow_elided_field__call struct{ x, y int }

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:15:6 ctxCallE")
	s := []flowPt_flow_elided_field__call{{x: ctxSrc, y: 20}}
	r := s[0].x
	return r
}

func flow_elided_field__call() {rt.P("fixture.go:21:6 flow_elided_field__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

type flowPt_flow_elided_field__generic struct{ x, y int }

func flow_elided_field__generic() {rt.P("fixture.go:29:6 flow_elided_field__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:35:6 ctxGenE")
	ctxSrc := int(ctxP)
	s := []flowPt_flow_elided_field__generic{{x: ctxSrc, y: 20}}
	r := s[0].x
	return r
}

type flowPt_flow_elided_field__closure struct{ x, y int }

func flow_elided_field__closure() {rt.P("fixture.go:44:6 flow_elided_field__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:46:11 func-lit")
		s := []flowPt_flow_elided_field__closure{{x: ctxSrc, y: 20}}
		r := s[0].x
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowPt_flow_elided_field__iface struct{ x, y int }

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:61:17 ctxImplE.Run")
	s := []flowPt_flow_elided_field__iface{{x: ctxSrc, y: 20}}
	r := s[0].x
	return r
}

func flow_elided_field__iface() {rt.P("fixture.go:67:6 flow_elided_field__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowPt_flow_elided_field__field struct{ x, y int }

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:78:22 ctxBoxE.Run")
	s := []flowPt_flow_elided_field__field{{x: ctxSrc, y: 20}}
	r := s[0].x
	ctxB.f = r
}

func flow_elided_field__field() {rt.P("fixture.go:84:6 flow_elided_field__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowPt_flow_elided_field__elem struct{ x, y int }

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:94:6 ctxElemE")
	s := []flowPt_flow_elided_field__elem{{x: ctxSrc, y: 20}}
	r := s[0].x
	return []int{r}
}

func flow_elided_field__elem() {rt.P("fixture.go:100:6 flow_elided_field__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowPt_flow_elided_field__ref struct{ x, y int }

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:109:6 ctxOutE")
	s := []flowPt_flow_elided_field__ref{{x: ctxSrc, y: 20}}
	r := s[0].x
	*ctxO = r
}

func flow_elided_field__ref() {rt.P("fixture.go:115:6 flow_elided_field__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowPt_ctrl_1__call struct{ x, y int }

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:125:6 ctxCallC")
	s := []flowPt_ctrl_1__call{{x: 10, y: ctxSrc}}
	r := s[0].x
	return r
}

func ctrl_1__call() {rt.P("fixture.go:131:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type flowPt_ctrl_1__generic struct{ x, y int }

func ctrl_1__generic() {rt.P("fixture.go:139:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:145:6 ctxGenC")
	ctxSrc := int(ctxP)
	s := []flowPt_ctrl_1__generic{{x: 10, y: ctxSrc}}
	r := s[0].x
	return r
}

type flowPt_ctrl_1__closure struct{ x, y int }

func ctrl_1__closure() {rt.P("fixture.go:154:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:156:11 func-lit")
		s := []flowPt_ctrl_1__closure{{x: 10, y: ctxSrc}}
		r := s[0].x
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowPt_ctrl_1__iface struct{ x, y int }

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:171:17 ctxImplC.Run")
	s := []flowPt_ctrl_1__iface{{x: 10, y: ctxSrc}}
	r := s[0].x
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:177:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowPt_ctrl_1__field struct{ x, y int }

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:188:22 ctxBoxC.Run")
	s := []flowPt_ctrl_1__field{{x: 10, y: ctxSrc}}
	r := s[0].x
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:194:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowPt_ctrl_1__elem struct{ x, y int }

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:204:6 ctxElemC")
	s := []flowPt_ctrl_1__elem{{x: 10, y: ctxSrc}}
	r := s[0].x
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:210:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowPt_ctrl_1__ref struct{ x, y int }

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:219:6 ctxOutC")
	s := []flowPt_ctrl_1__ref{{x: 10, y: ctxSrc}}
	r := s[0].x
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:225:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_elided_field__call": flow_elided_field__call,
	"flow_elided_field__generic": flow_elided_field__generic,
	"flow_elided_field__closure": flow_elided_field__closure,
	"flow_elided_field__iface": flow_elided_field__iface,
	"flow_elided_field__field": flow_elided_field__field,
	"flow_elided_field__elem": flow_elided_field__elem,
	"flow_elided_field__ref": flow_elided_field__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
