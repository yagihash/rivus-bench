package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/keyvalueexpr--field/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowPt_flow_field_key__call struct{ x, y int }

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:16:6 ctxCallE")
	s := flowPt_flow_field_key__call{y: ctxSrc, x: 20}
	r := s.y
	return r
}

func flow_field_key__call() {rt.P("fixture.go:22:6 flow_field_key__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

type flowPt_flow_field_key__generic struct{ x, y int }

func flow_field_key__generic() {rt.P("fixture.go:30:6 flow_field_key__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:36:6 ctxGenE")
	ctxSrc := int(ctxP)
	s := flowPt_flow_field_key__generic{y: ctxSrc, x: 20}
	r := s.y
	return r
}

type flowPt_flow_field_key__file struct{ x, y int }

func flow_field_key__file() {rt.P("fixture.go:45:6 flow_field_key__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_field_key__pkg() {rt.P("fixture.go:51:6 flow_field_key__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

type flowPt_flow_field_key__closure struct{ x, y int }

func flow_field_key__closure() {rt.P("fixture.go:59:6 flow_field_key__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:61:11 func-lit")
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

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:76:17 ctxImplE.Run")
	s := flowPt_flow_field_key__iface{y: ctxSrc, x: 20}
	r := s.y
	return r
}

func flow_field_key__iface() {rt.P("fixture.go:82:6 flow_field_key__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowPt_flow_field_key__field struct{ x, y int }

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:93:22 ctxBoxE.Run")
	s := flowPt_flow_field_key__field{y: ctxSrc, x: 20}
	r := s.y
	ctxB.f = r
}

func flow_field_key__field() {rt.P("fixture.go:99:6 flow_field_key__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowPt_flow_field_key__elem struct{ x, y int }

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:109:6 ctxElemE")
	s := flowPt_flow_field_key__elem{y: ctxSrc, x: 20}
	r := s.y
	return []int{r}
}

func flow_field_key__elem() {rt.P("fixture.go:115:6 flow_field_key__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowPt_flow_field_key__ref struct{ x, y int }

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:124:6 ctxOutE")
	s := flowPt_flow_field_key__ref{y: ctxSrc, x: 20}
	r := s.y
	*ctxO = r
}

func flow_field_key__ref() {rt.P("fixture.go:130:6 flow_field_key__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowPt_ctrl_1__call struct{ x, y int }

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:140:6 ctxCallC")
	s := flowPt_ctrl_1__call{y: 10, x: ctxSrc}
	r := s.y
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
	s := flowPt_ctrl_1__generic{y: 10, x: ctxSrc}
	r := s.y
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

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:200:17 ctxImplC.Run")
	s := flowPt_ctrl_1__iface{y: 10, x: ctxSrc}
	r := s.y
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
	s := flowPt_ctrl_1__field{y: 10, x: ctxSrc}
	r := s.y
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
	s := flowPt_ctrl_1__elem{y: 10, x: ctxSrc}
	r := s.y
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
	s := flowPt_ctrl_1__ref{y: 10, x: ctxSrc}
	r := s.y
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
	"flow_field_key__call": flow_field_key__call,
	"flow_field_key__generic": flow_field_key__generic,
	"flow_field_key__file": flow_field_key__file,
	"flow_field_key__pkg": flow_field_key__pkg,
	"flow_field_key__closure": flow_field_key__closure,
	"flow_field_key__iface": flow_field_key__iface,
	"flow_field_key__field": flow_field_key__field,
	"flow_field_key__elem": flow_field_key__elem,
	"flow_field_key__ref": flow_field_key__ref,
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
