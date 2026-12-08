package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/compositelit--struct/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowPt_flow_struct_first__call struct{ x, y int }

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:16:6 ctxCallE")
	s := flowPt_flow_struct_first__call{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	return r
}

func flow_struct_first__call() {rt.P("fixture.go:27:6 flow_struct_first__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

type flowPt_flow_struct_first__generic struct{ x, y int }

func flow_struct_first__generic() {rt.P("fixture.go:35:6 flow_struct_first__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:41:6 ctxGenE")
	ctxSrc := int(ctxP)
	s := flowPt_flow_struct_first__generic{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	return r
}

type flowPt_flow_struct_first__file struct{ x, y int }

func flow_struct_first__file() {rt.P("fixture.go:55:6 flow_struct_first__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_struct_first__pkg() {rt.P("fixture.go:61:6 flow_struct_first__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

type flowPt_flow_struct_first__closure struct{ x, y int }

func flow_struct_first__closure() {rt.P("fixture.go:69:6 flow_struct_first__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:71:11 func-lit")
		s := flowPt_flow_struct_first__closure{x: ctxSrc, y: 20}
		u := 30
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowPt_flow_struct_first__iface struct{ x, y int }

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:91:17 ctxImplE.Run")
	s := flowPt_flow_struct_first__iface{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	return r
}

func flow_struct_first__iface() {rt.P("fixture.go:102:6 flow_struct_first__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowPt_flow_struct_first__field struct{ x, y int }

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:113:22 ctxBoxE.Run")
	s := flowPt_flow_struct_first__field{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	ctxB.f = r
}

func flow_struct_first__field() {rt.P("fixture.go:124:6 flow_struct_first__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowPt_flow_struct_first__elem struct{ x, y int }

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:134:6 ctxElemE")
	s := flowPt_flow_struct_first__elem{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	return []int{r}
}

func flow_struct_first__elem() {rt.P("fixture.go:145:6 flow_struct_first__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowPt_flow_struct_first__ref struct{ x, y int }

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:154:6 ctxOutE")
	s := flowPt_flow_struct_first__ref{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	*ctxO = r
}

func flow_struct_first__ref() {rt.P("fixture.go:165:6 flow_struct_first__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowPt_ctrl_1__call struct{ x, y int }

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:175:6 ctxCallC")
	s := flowPt_ctrl_1__call{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	return r
}

func ctrl_1__call() {rt.P("fixture.go:186:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type flowPt_ctrl_1__generic struct{ x, y int }

func ctrl_1__generic() {rt.P("fixture.go:194:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:200:6 ctxGenC")
	ctxSrc := int(ctxP)
	s := flowPt_ctrl_1__generic{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	return r
}

type flowPt_ctrl_1__file struct{ x, y int }

func ctrl_1__file() {rt.P("fixture.go:214:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:220:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

type flowPt_ctrl_1__closure struct{ x, y int }

func ctrl_1__closure() {rt.P("fixture.go:228:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:230:11 func-lit")
		s := flowPt_ctrl_1__closure{x: 10, y: 20}
		u := ctxSrc
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowPt_ctrl_1__iface struct{ x, y int }

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:250:17 ctxImplC.Run")
	s := flowPt_ctrl_1__iface{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:261:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowPt_ctrl_1__field struct{ x, y int }

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:272:22 ctxBoxC.Run")
	s := flowPt_ctrl_1__field{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:283:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowPt_ctrl_1__elem struct{ x, y int }

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:293:6 ctxElemC")
	s := flowPt_ctrl_1__elem{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:304:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowPt_ctrl_1__ref struct{ x, y int }

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:313:6 ctxOutC")
	s := flowPt_ctrl_1__ref{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:324:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_struct_first__call": flow_struct_first__call,
	"flow_struct_first__generic": flow_struct_first__generic,
	"flow_struct_first__file": flow_struct_first__file,
	"flow_struct_first__pkg": flow_struct_first__pkg,
	"flow_struct_first__closure": flow_struct_first__closure,
	"flow_struct_first__iface": flow_struct_first__iface,
	"flow_struct_first__field": flow_struct_first__field,
	"flow_struct_first__elem": flow_struct_first__elem,
	"flow_struct_first__ref": flow_struct_first__ref,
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
