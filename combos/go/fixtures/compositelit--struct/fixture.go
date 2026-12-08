package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/compositelit--struct/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowPt_flow_struct_first__call struct{ x, y int }

func ctxCallE(ctxSrc int) {rt.P("fixture.go:16:6 ctxCallE")
	s := flowPt_flow_struct_first__call{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func flow_struct_first__call() {rt.P("fixture.go:27:6 flow_struct_first__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flowPt_flow_struct_first__generic struct{ x, y int }

func flow_struct_first__generic() {rt.P("fixture.go:34:6 flow_struct_first__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:39:6 ctxGenE")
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

type flowPt_flow_struct_first__file struct{ x, y int }

func flow_struct_first__file() {rt.P("fixture.go:53:6 flow_struct_first__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_struct_first__pkg() {rt.P("fixture.go:58:6 flow_struct_first__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

type flowPt_flow_struct_first__closure struct{ x, y int }

func flow_struct_first__closure() {rt.P("fixture.go:65:6 flow_struct_first__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:67:11 func-lit")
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

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:86:17 ctxImplE.Run")
	s := flowPt_flow_struct_first__iface{x: ctxSrc, y: 20}
	u := 30
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func flow_struct_first__iface() {rt.P("fixture.go:97:6 flow_struct_first__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flowPt_flow_struct_first__field struct{ x, y int }

type ctxBoxE struct{ f int }

func flow_struct_first__field() {rt.P("fixture.go:107:6 flow_struct_first__field")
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

func flow_struct_first__elem() {rt.P("fixture.go:124:6 flow_struct_first__elem")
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

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:140:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_struct_first__ref() {rt.P("fixture.go:144:6 flow_struct_first__ref")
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

func ctxCallC(ctxSrc int) {rt.P("fixture.go:161:6 ctxCallC")
	s := flowPt_ctrl_1__call{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:172:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type flowPt_ctrl_1__generic struct{ x, y int }

func ctrl_1__generic() {rt.P("fixture.go:179:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:184:6 ctxGenC")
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

type flowPt_ctrl_1__file struct{ x, y int }

func ctrl_1__file() {rt.P("fixture.go:198:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:203:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

type flowPt_ctrl_1__closure struct{ x, y int }

func ctrl_1__closure() {rt.P("fixture.go:210:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:212:11 func-lit")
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

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:231:17 ctxImplC.Run")
	s := flowPt_ctrl_1__iface{x: 10, y: 20}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:242:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type flowPt_ctrl_1__field struct{ x, y int }

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:252:6 ctrl_1__field")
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

func ctrl_1__elem() {rt.P("fixture.go:269:6 ctrl_1__elem")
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

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:285:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:289:6 ctrl_1__ref")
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

type flowPt_flow_struct_first_string__call struct{ x, y string }

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:306:6 ctxCallSE")
	s := flowPt_flow_struct_first_string__call{x: ctxSrc, y: "c20"}
	u := "c30"
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

func flow_struct_first_string__call() {rt.P("fixture.go:317:6 flow_struct_first_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

type flowPt_flow_struct_first_string__generic struct{ x, y string }

func flow_struct_first_string__generic() {rt.P("fixture.go:324:6 flow_struct_first_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:329:6 ctxGenSE")
	ctxSrc := string(ctxP)
	s := flowPt_flow_struct_first_string__generic{x: ctxSrc, y: "c20"}
	u := "c30"
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

type flowPt_flow_struct_first_string__file struct{ x, y string }

func flow_struct_first_string__file() {rt.P("fixture.go:343:6 flow_struct_first_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_struct_first_string__pkg() {rt.P("fixture.go:348:6 flow_struct_first_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

type flowPt_flow_struct_first_string__closure struct{ x, y string }

func flow_struct_first_string__closure() {rt.P("fixture.go:355:6 flow_struct_first_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:357:11 func-lit")
		s := flowPt_flow_struct_first_string__closure{x: ctxSrc, y: "c20"}
		u := "c30"
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		sinkString(r)
	}
	ctxCl()
}

type flowPt_flow_struct_first_string__iface struct{ x, y string }

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:376:18 ctxImplSE.Run")
	s := flowPt_flow_struct_first_string__iface{x: ctxSrc, y: "c20"}
	u := "c30"
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

func flow_struct_first_string__iface() {rt.P("fixture.go:387:6 flow_struct_first_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type flowPt_flow_struct_first_string__field struct{ x, y string }

type ctxBoxSE struct{ f string }

func flow_struct_first_string__field() {rt.P("fixture.go:397:6 flow_struct_first_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	s := flowPt_flow_struct_first_string__field{x: ctxSrc, y: "c20"}
	u := "c30"
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

type flowPt_flow_struct_first_string__elem struct{ x, y string }

func flow_struct_first_string__elem() {rt.P("fixture.go:414:6 flow_struct_first_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	s := flowPt_flow_struct_first_string__elem{x: ctxSrc, y: "c20"}
	u := "c30"
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

type flowPt_flow_struct_first_string__ref struct{ x, y string }

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:430:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_struct_first_string__ref() {rt.P("fixture.go:434:6 flow_struct_first_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	s := flowPt_flow_struct_first_string__ref{x: ctxSrc, y: "c20"}
	u := "c30"
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

type flowPt_ctrl_2__call struct{ x, y string }

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:451:6 ctxCallSC")
	s := flowPt_ctrl_2__call{x: "c10", y: "c20"}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:462:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

type flowPt_ctrl_2__generic struct{ x, y string }

func ctrl_2__generic() {rt.P("fixture.go:469:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:474:6 ctxGenSC")
	ctxSrc := string(ctxP)
	s := flowPt_ctrl_2__generic{x: "c10", y: "c20"}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

type flowPt_ctrl_2__file struct{ x, y string }

func ctrl_2__file() {rt.P("fixture.go:488:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:493:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

type flowPt_ctrl_2__closure struct{ x, y string }

func ctrl_2__closure() {rt.P("fixture.go:500:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:502:11 func-lit")
		s := flowPt_ctrl_2__closure{x: "c10", y: "c20"}
		u := ctxSrc
		_ = u
		r := s.x
		if rt.D() {
			r = s.y
		}
		sinkString(r)
	}
	ctxCl()
}

type flowPt_ctrl_2__iface struct{ x, y string }

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:521:18 ctxImplSC.Run")
	s := flowPt_ctrl_2__iface{x: "c10", y: "c20"}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:532:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type flowPt_ctrl_2__field struct{ x, y string }

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:542:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	s := flowPt_ctrl_2__field{x: "c10", y: "c20"}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

type flowPt_ctrl_2__elem struct{ x, y string }

func ctrl_2__elem() {rt.P("fixture.go:559:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	s := flowPt_ctrl_2__elem{x: "c10", y: "c20"}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
}

type flowPt_ctrl_2__ref struct{ x, y string }

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:575:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:579:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	s := flowPt_ctrl_2__ref{x: "c10", y: "c20"}
	u := ctxSrc
	_ = u
	r := s.x
	if rt.D() {
		r = s.y
	}
	sinkString(r)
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
	"flow_struct_first_string__call": flow_struct_first_string__call,
	"flow_struct_first_string__generic": flow_struct_first_string__generic,
	"flow_struct_first_string__file": flow_struct_first_string__file,
	"flow_struct_first_string__pkg": flow_struct_first_string__pkg,
	"flow_struct_first_string__closure": flow_struct_first_string__closure,
	"flow_struct_first_string__iface": flow_struct_first_string__iface,
	"flow_struct_first_string__field": flow_struct_first_string__field,
	"flow_struct_first_string__elem": flow_struct_first_string__elem,
	"flow_struct_first_string__ref": flow_struct_first_string__ref,
	"ctrl_2__call": ctrl_2__call,
	"ctrl_2__generic": ctrl_2__generic,
	"ctrl_2__file": ctrl_2__file,
	"ctrl_2__pkg": ctrl_2__pkg,
	"ctrl_2__closure": ctrl_2__closure,
	"ctrl_2__iface": ctrl_2__iface,
	"ctrl_2__field": ctrl_2__field,
	"ctrl_2__elem": ctrl_2__elem,
	"ctrl_2__ref": ctrl_2__ref,
}
