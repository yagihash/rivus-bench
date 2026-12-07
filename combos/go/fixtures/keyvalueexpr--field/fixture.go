package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowPt_flow_field_key__call struct{ x, y int }

func ctxCallE(ctxSrc int) {rt.P("fixture.go:15:6 ctxCallE")
	s := flowPt_flow_field_key__call{y: ctxSrc, x: 20}
	r := s.y
	sink(r)
}

func flow_field_key__call() {rt.P("fixture.go:21:6 flow_field_key__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flowPt_flow_field_key__generic struct{ x, y int }

func flow_field_key__generic() {rt.P("fixture.go:28:6 flow_field_key__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:33:6 ctxGenE")
	ctxSrc := int(ctxP)
	s := flowPt_flow_field_key__generic{y: ctxSrc, x: 20}
	r := s.y
	sink(r)
}

type flowPt_flow_field_key__closure struct{ x, y int }

func flow_field_key__closure() {rt.P("fixture.go:42:6 flow_field_key__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:44:11 func-lit")
		s := flowPt_flow_field_key__closure{y: ctxSrc, x: 20}
		r := s.y
		sink(r)
	}
	ctxCl()
}

type flowPt_flow_field_key__iface struct{ x, y int }

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:58:17 ctxImplE.Run")
	s := flowPt_flow_field_key__iface{y: ctxSrc, x: 20}
	r := s.y
	sink(r)
}

func flow_field_key__iface() {rt.P("fixture.go:64:6 flow_field_key__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flowPt_flow_field_key__field struct{ x, y int }

type ctxBoxE struct{ f int }

func flow_field_key__field() {rt.P("fixture.go:74:6 flow_field_key__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	s := flowPt_flow_field_key__field{y: ctxSrc, x: 20}
	r := s.y
	sink(r)
}

type flowPt_flow_field_key__elem struct{ x, y int }

func flow_field_key__elem() {rt.P("fixture.go:86:6 flow_field_key__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	s := flowPt_flow_field_key__elem{y: ctxSrc, x: 20}
	r := s.y
	sink(r)
}

type flowPt_flow_field_key__ref struct{ x, y int }

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:97:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_field_key__ref() {rt.P("fixture.go:101:6 flow_field_key__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	s := flowPt_flow_field_key__ref{y: ctxSrc, x: 20}
	r := s.y
	sink(r)
}

type flowPt_ctrl_1__call struct{ x, y int }

func ctxCallC(ctxSrc int) {rt.P("fixture.go:113:6 ctxCallC")
	s := flowPt_ctrl_1__call{y: 10, x: ctxSrc}
	r := s.y
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:119:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type flowPt_ctrl_1__generic struct{ x, y int }

func ctrl_1__generic() {rt.P("fixture.go:126:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:131:6 ctxGenC")
	ctxSrc := int(ctxP)
	s := flowPt_ctrl_1__generic{y: 10, x: ctxSrc}
	r := s.y
	sink(r)
}

type flowPt_ctrl_1__closure struct{ x, y int }

func ctrl_1__closure() {rt.P("fixture.go:140:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:142:11 func-lit")
		s := flowPt_ctrl_1__closure{y: 10, x: ctxSrc}
		r := s.y
		sink(r)
	}
	ctxCl()
}

type flowPt_ctrl_1__iface struct{ x, y int }

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:156:17 ctxImplC.Run")
	s := flowPt_ctrl_1__iface{y: 10, x: ctxSrc}
	r := s.y
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:162:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type flowPt_ctrl_1__field struct{ x, y int }

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:172:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	s := flowPt_ctrl_1__field{y: 10, x: ctxSrc}
	r := s.y
	sink(r)
}

type flowPt_ctrl_1__elem struct{ x, y int }

func ctrl_1__elem() {rt.P("fixture.go:184:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	s := flowPt_ctrl_1__elem{y: 10, x: ctxSrc}
	r := s.y
	sink(r)
}

type flowPt_ctrl_1__ref struct{ x, y int }

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:195:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:199:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	s := flowPt_ctrl_1__ref{y: 10, x: ctxSrc}
	r := s.y
	sink(r)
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
