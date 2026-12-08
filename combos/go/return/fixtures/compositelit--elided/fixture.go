package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/compositelit--elided/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowPt_flow_elided_field__call struct{ x, y int }

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:16:6 ctxCallE")
	s := []flowPt_flow_elided_field__call{{x: ctxSrc, y: 20}}
	r := s[0].x
	return r
}

func flow_elided_field__call() {rt.P("fixture.go:22:6 flow_elided_field__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

type flowPt_flow_elided_field__generic struct{ x, y int }

func flow_elided_field__generic() {rt.P("fixture.go:30:6 flow_elided_field__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:36:6 ctxGenE")
	ctxSrc := int(ctxP)
	s := []flowPt_flow_elided_field__generic{{x: ctxSrc, y: 20}}
	r := s[0].x
	return r
}

type flowPt_flow_elided_field__file struct{ x, y int }

func flow_elided_field__file() {rt.P("fixture.go:45:6 flow_elided_field__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_elided_field__pkg() {rt.P("fixture.go:51:6 flow_elided_field__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

type flowPt_flow_elided_field__closure struct{ x, y int }

func flow_elided_field__closure() {rt.P("fixture.go:59:6 flow_elided_field__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:61:11 func-lit")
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

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:76:17 ctxImplE.Run")
	s := []flowPt_flow_elided_field__iface{{x: ctxSrc, y: 20}}
	r := s[0].x
	return r
}

func flow_elided_field__iface() {rt.P("fixture.go:82:6 flow_elided_field__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowPt_flow_elided_field__field struct{ x, y int }

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:93:22 ctxBoxE.Run")
	s := []flowPt_flow_elided_field__field{{x: ctxSrc, y: 20}}
	r := s[0].x
	ctxB.f = r
}

func flow_elided_field__field() {rt.P("fixture.go:99:6 flow_elided_field__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowPt_flow_elided_field__elem struct{ x, y int }

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:109:6 ctxElemE")
	s := []flowPt_flow_elided_field__elem{{x: ctxSrc, y: 20}}
	r := s[0].x
	return []int{r}
}

func flow_elided_field__elem() {rt.P("fixture.go:115:6 flow_elided_field__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowPt_flow_elided_field__ref struct{ x, y int }

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:124:6 ctxOutE")
	s := []flowPt_flow_elided_field__ref{{x: ctxSrc, y: 20}}
	r := s[0].x
	*ctxO = r
}

func flow_elided_field__ref() {rt.P("fixture.go:130:6 flow_elided_field__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowPt_ctrl_1__call struct{ x, y int }

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:140:6 ctxCallC")
	s := []flowPt_ctrl_1__call{{x: 10, y: ctxSrc}}
	r := s[0].x
	return r
}

func ctrl_1__call() {rt.P("fixture.go:146:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type flowPt_ctrl_1__generic struct{ x, y int }

func ctrl_1__generic() {rt.P("fixture.go:154:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:160:6 ctxGenC")
	ctxSrc := int(ctxP)
	s := []flowPt_ctrl_1__generic{{x: 10, y: ctxSrc}}
	r := s[0].x
	return r
}

type flowPt_ctrl_1__file struct{ x, y int }

func ctrl_1__file() {rt.P("fixture.go:169:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:175:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

type flowPt_ctrl_1__closure struct{ x, y int }

func ctrl_1__closure() {rt.P("fixture.go:183:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:185:11 func-lit")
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

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:200:17 ctxImplC.Run")
	s := []flowPt_ctrl_1__iface{{x: 10, y: ctxSrc}}
	r := s[0].x
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:206:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowPt_ctrl_1__field struct{ x, y int }

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:217:22 ctxBoxC.Run")
	s := []flowPt_ctrl_1__field{{x: 10, y: ctxSrc}}
	r := s[0].x
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:223:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowPt_ctrl_1__elem struct{ x, y int }

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:233:6 ctxElemC")
	s := []flowPt_ctrl_1__elem{{x: 10, y: ctxSrc}}
	r := s[0].x
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:239:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowPt_ctrl_1__ref struct{ x, y int }

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:248:6 ctxOutC")
	s := []flowPt_ctrl_1__ref{{x: 10, y: ctxSrc}}
	r := s[0].x
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:254:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_elided_field__call": flow_elided_field__call,
	"flow_elided_field__generic": flow_elided_field__generic,
	"flow_elided_field__file": flow_elided_field__file,
	"flow_elided_field__pkg": flow_elided_field__pkg,
	"flow_elided_field__closure": flow_elided_field__closure,
	"flow_elided_field__iface": flow_elided_field__iface,
	"flow_elided_field__field": flow_elided_field__field,
	"flow_elided_field__elem": flow_elided_field__elem,
	"flow_elided_field__ref": flow_elided_field__ref,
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
