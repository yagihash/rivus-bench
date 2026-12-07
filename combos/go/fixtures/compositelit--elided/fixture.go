package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowPt_flow_elided_field__call struct{ x, y int }

func ctxCallE(ctxSrc int) {rt.P("fixture.go:15:6 ctxCallE")
	s := []flowPt_flow_elided_field__call{{x: ctxSrc, y: 20}}
	r := s[0].x
	sink(r)
}

func flow_elided_field__call() {rt.P("fixture.go:21:6 flow_elided_field__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flowPt_flow_elided_field__generic struct{ x, y int }

func flow_elided_field__generic() {rt.P("fixture.go:28:6 flow_elided_field__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:33:6 ctxGenE")
	ctxSrc := int(ctxP)
	s := []flowPt_flow_elided_field__generic{{x: ctxSrc, y: 20}}
	r := s[0].x
	sink(r)
}

type flowPt_flow_elided_field__closure struct{ x, y int }

func flow_elided_field__closure() {rt.P("fixture.go:42:6 flow_elided_field__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:44:11 func-lit")
		s := []flowPt_flow_elided_field__closure{{x: ctxSrc, y: 20}}
		r := s[0].x
		sink(r)
	}
	ctxCl()
}

type flowPt_flow_elided_field__iface struct{ x, y int }

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:58:17 ctxImplE.Run")
	s := []flowPt_flow_elided_field__iface{{x: ctxSrc, y: 20}}
	r := s[0].x
	sink(r)
}

func flow_elided_field__iface() {rt.P("fixture.go:64:6 flow_elided_field__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flowPt_flow_elided_field__field struct{ x, y int }

type ctxBoxE struct{ f int }

func flow_elided_field__field() {rt.P("fixture.go:74:6 flow_elided_field__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	s := []flowPt_flow_elided_field__field{{x: ctxSrc, y: 20}}
	r := s[0].x
	sink(r)
}

type flowPt_flow_elided_field__elem struct{ x, y int }

func flow_elided_field__elem() {rt.P("fixture.go:86:6 flow_elided_field__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	s := []flowPt_flow_elided_field__elem{{x: ctxSrc, y: 20}}
	r := s[0].x
	sink(r)
}

type flowPt_flow_elided_field__ref struct{ x, y int }

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:97:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_elided_field__ref() {rt.P("fixture.go:101:6 flow_elided_field__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	s := []flowPt_flow_elided_field__ref{{x: ctxSrc, y: 20}}
	r := s[0].x
	sink(r)
}

type flowPt_ctrl_1__call struct{ x, y int }

func ctxCallC(ctxSrc int) {rt.P("fixture.go:113:6 ctxCallC")
	s := []flowPt_ctrl_1__call{{x: 10, y: ctxSrc}}
	r := s[0].x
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
	s := []flowPt_ctrl_1__generic{{x: 10, y: ctxSrc}}
	r := s[0].x
	sink(r)
}

type flowPt_ctrl_1__closure struct{ x, y int }

func ctrl_1__closure() {rt.P("fixture.go:140:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:142:11 func-lit")
		s := []flowPt_ctrl_1__closure{{x: 10, y: ctxSrc}}
		r := s[0].x
		sink(r)
	}
	ctxCl()
}

type flowPt_ctrl_1__iface struct{ x, y int }

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:156:17 ctxImplC.Run")
	s := []flowPt_ctrl_1__iface{{x: 10, y: ctxSrc}}
	r := s[0].x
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
	s := []flowPt_ctrl_1__field{{x: 10, y: ctxSrc}}
	r := s[0].x
	sink(r)
}

type flowPt_ctrl_1__elem struct{ x, y int }

func ctrl_1__elem() {rt.P("fixture.go:184:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	s := []flowPt_ctrl_1__elem{{x: 10, y: ctxSrc}}
	r := s[0].x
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
	s := []flowPt_ctrl_1__ref{{x: 10, y: ctxSrc}}
	r := s[0].x
	sink(r)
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
