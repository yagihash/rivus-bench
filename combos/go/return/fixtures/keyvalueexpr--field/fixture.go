package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowPt_flow_field_key__call struct{ x, y int }

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:15:6 ctxCallE")
	s := flowPt_flow_field_key__call{y: ctxSrc, x: 20}
	r := s.y
	return r
}

func flow_field_key__call() {rt.P("fixture.go:21:6 flow_field_key__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

type flowPt_flow_field_key__generic struct{ x, y int }

func flow_field_key__generic() {rt.P("fixture.go:29:6 flow_field_key__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:35:6 ctxGenE")
	ctxSrc := int(ctxP)
	s := flowPt_flow_field_key__generic{y: ctxSrc, x: 20}
	r := s.y
	return r
}

type flowPt_flow_field_key__closure struct{ x, y int }

func flow_field_key__closure() {rt.P("fixture.go:44:6 flow_field_key__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:46:11 func-lit")
		s := flowPt_flow_field_key__closure{y: ctxSrc, x: 20}
		r := s.y
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowPt_flow_field_key__iface struct{ x, y int }

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:61:17 ctxImplE.Run")
	s := flowPt_flow_field_key__iface{y: ctxSrc, x: 20}
	r := s.y
	return r
}

func flow_field_key__iface() {rt.P("fixture.go:67:6 flow_field_key__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowPt_flow_field_key__field struct{ x, y int }

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:78:22 ctxBoxE.Run")
	s := flowPt_flow_field_key__field{y: ctxSrc, x: 20}
	r := s.y
	ctxB.f = r
}

func flow_field_key__field() {rt.P("fixture.go:84:6 flow_field_key__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowPt_flow_field_key__elem struct{ x, y int }

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:94:6 ctxElemE")
	s := flowPt_flow_field_key__elem{y: ctxSrc, x: 20}
	r := s.y
	return []int{r}
}

func flow_field_key__elem() {rt.P("fixture.go:100:6 flow_field_key__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowPt_flow_field_key__ref struct{ x, y int }

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:109:6 ctxOutE")
	s := flowPt_flow_field_key__ref{y: ctxSrc, x: 20}
	r := s.y
	*ctxO = r
}

func flow_field_key__ref() {rt.P("fixture.go:115:6 flow_field_key__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowPt_ctrl_1__call struct{ x, y int }

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:125:6 ctxCallC")
	s := flowPt_ctrl_1__call{y: 10, x: ctxSrc}
	r := s.y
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
	s := flowPt_ctrl_1__generic{y: 10, x: ctxSrc}
	r := s.y
	return r
}

type flowPt_ctrl_1__closure struct{ x, y int }

func ctrl_1__closure() {rt.P("fixture.go:154:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:156:11 func-lit")
		s := flowPt_ctrl_1__closure{y: 10, x: ctxSrc}
		r := s.y
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowPt_ctrl_1__iface struct{ x, y int }

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:171:17 ctxImplC.Run")
	s := flowPt_ctrl_1__iface{y: 10, x: ctxSrc}
	r := s.y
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
	s := flowPt_ctrl_1__field{y: 10, x: ctxSrc}
	r := s.y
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
	s := flowPt_ctrl_1__elem{y: 10, x: ctxSrc}
	r := s.y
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
	s := flowPt_ctrl_1__ref{y: 10, x: ctxSrc}
	r := s.y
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
	"flow_field_key__call": flow_field_key__call,
	"flow_field_key__generic": flow_field_key__generic,
	"flow_field_key__closure": flow_field_key__closure,
	"flow_field_key__iface": flow_field_key__iface,
	"flow_field_key__field": flow_field_key__field,
	"flow_field_key__elem": flow_field_key__elem,
	"flow_field_key__ref": flow_field_key__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
