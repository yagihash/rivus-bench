package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowPt_flow_struct_first__call struct{ x, y int }

func ctxCallE(ctxSrc int) {rt.P("fixture.go:15:6 ctxCallE")
	s := flowPt_flow_struct_first__call{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func flow_struct_first__call() {rt.P("fixture.go:26:6 flow_struct_first__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flowPt_flow_struct_first__generic struct{ x, y int }

func flow_struct_first__generic() {rt.P("fixture.go:33:6 flow_struct_first__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:38:6 ctxGenE")
	ctxSrc := int(ctxP)
	s := flowPt_flow_struct_first__generic{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

type flowPt_flow_struct_first__closure struct{ x, y int }

func flow_struct_first__closure() {rt.P("fixture.go:52:6 flow_struct_first__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:54:11 func-lit")
		s := flowPt_flow_struct_first__closure{x: ctxSrc, y: 20}
		u := 30
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		sink(r)
	}
	ctxCl()
}

type flowPt_flow_struct_first__iface struct{ x, y int }

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:73:17 ctxImplE.Run")
	s := flowPt_flow_struct_first__iface{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func flow_struct_first__iface() {rt.P("fixture.go:84:6 flow_struct_first__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flowPt_flow_struct_first__field struct{ x, y int }

type ctxBoxE struct{ f int }

func flow_struct_first__field() {rt.P("fixture.go:94:6 flow_struct_first__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	s := flowPt_flow_struct_first__field{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

type flowPt_flow_struct_first__elem struct{ x, y int }

func flow_struct_first__elem() {rt.P("fixture.go:111:6 flow_struct_first__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	s := flowPt_flow_struct_first__elem{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

type flowPt_flow_struct_first__ref struct{ x, y int }

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:127:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_struct_first__ref() {rt.P("fixture.go:131:6 flow_struct_first__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	s := flowPt_flow_struct_first__ref{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

type flowPt_ctrl_1__call struct{ x, y int }

func ctxCallC(ctxSrc int) {rt.P("fixture.go:148:6 ctxCallC")
	s := flowPt_ctrl_1__call{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:159:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type flowPt_ctrl_1__generic struct{ x, y int }

func ctrl_1__generic() {rt.P("fixture.go:166:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:171:6 ctxGenC")
	ctxSrc := int(ctxP)
	s := flowPt_ctrl_1__generic{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

type flowPt_ctrl_1__closure struct{ x, y int }

func ctrl_1__closure() {rt.P("fixture.go:185:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:187:11 func-lit")
		s := flowPt_ctrl_1__closure{x: 10, y: 20}
		u := ctxSrc
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		sink(r)
	}
	ctxCl()
}

type flowPt_ctrl_1__iface struct{ x, y int }

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:206:17 ctxImplC.Run")
	s := flowPt_ctrl_1__iface{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:217:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type flowPt_ctrl_1__field struct{ x, y int }

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:227:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	s := flowPt_ctrl_1__field{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

type flowPt_ctrl_1__elem struct{ x, y int }

func ctrl_1__elem() {rt.P("fixture.go:244:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	s := flowPt_ctrl_1__elem{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

type flowPt_ctrl_1__ref struct{ x, y int }

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:260:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:264:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	s := flowPt_ctrl_1__ref{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_struct_first__call": flow_struct_first__call,
	"flow_struct_first__generic": flow_struct_first__generic,
	"flow_struct_first__closure": flow_struct_first__closure,
	"flow_struct_first__iface": flow_struct_first__iface,
	"flow_struct_first__field": flow_struct_first__field,
	"flow_struct_first__elem": flow_struct_first__elem,
	"flow_struct_first__ref": flow_struct_first__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
