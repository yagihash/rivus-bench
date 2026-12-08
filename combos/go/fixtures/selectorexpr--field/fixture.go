package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/selectorexpr--field/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowPt_flow_field_keep__call struct{ x, y int }

func ctxCallE(ctxSrc int) {rt.P("fixture.go:16:6 ctxCallE")
	s := flowPt_flow_field_keep__call{x: ctxSrc, y: 20}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sink(r)
}

func flow_field_keep__call() {rt.P("fixture.go:28:6 flow_field_keep__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flowPt_flow_field_keep__generic struct{ x, y int }

func flow_field_keep__generic() {rt.P("fixture.go:35:6 flow_field_keep__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:40:6 ctxGenE")
	ctxSrc := int(ctxP)
	s := flowPt_flow_field_keep__generic{x: ctxSrc, y: 20}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sink(r)
}

type flowPt_flow_field_keep__file struct{ x, y int }

func flow_field_keep__file() {rt.P("fixture.go:55:6 flow_field_keep__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_field_keep__pkg() {rt.P("fixture.go:60:6 flow_field_keep__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

type flowPt_flow_field_keep__closure struct{ x, y int }

func flow_field_keep__closure() {rt.P("fixture.go:67:6 flow_field_keep__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:69:11 func-lit")
		s := flowPt_flow_field_keep__closure{x: ctxSrc, y: 20}
		c := 30
		p := &s
		q := p
		if rt.D() {
			q.x = c
		}
		r := p.x
		sink(r)
	}
	ctxCl()
}

type flowPt_flow_field_keep__iface struct{ x, y int }

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:89:17 ctxImplE.Run")
	s := flowPt_flow_field_keep__iface{x: ctxSrc, y: 20}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sink(r)
}

func flow_field_keep__iface() {rt.P("fixture.go:101:6 flow_field_keep__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flowPt_flow_field_keep__field struct{ x, y int }

type ctxBoxE struct{ f int }

func flow_field_keep__field() {rt.P("fixture.go:111:6 flow_field_keep__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	s := flowPt_flow_field_keep__field{x: ctxSrc, y: 20}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sink(r)
}

type flowPt_flow_field_keep__elem struct{ x, y int }

func flow_field_keep__elem() {rt.P("fixture.go:129:6 flow_field_keep__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	s := flowPt_flow_field_keep__elem{x: ctxSrc, y: 20}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sink(r)
}

type flowPt_flow_field_keep__ref struct{ x, y int }

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:146:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_field_keep__ref() {rt.P("fixture.go:150:6 flow_field_keep__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	s := flowPt_flow_field_keep__ref{x: ctxSrc, y: 20}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sink(r)
}

type flowPt_ctrl_1__call struct{ x, y int }

func ctxCallC(ctxSrc int) {rt.P("fixture.go:168:6 ctxCallC")
	s := flowPt_ctrl_1__call{x: 10, y: ctxSrc}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:180:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type flowPt_ctrl_1__generic struct{ x, y int }

func ctrl_1__generic() {rt.P("fixture.go:187:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:192:6 ctxGenC")
	ctxSrc := int(ctxP)
	s := flowPt_ctrl_1__generic{x: 10, y: ctxSrc}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sink(r)
}

type flowPt_ctrl_1__file struct{ x, y int }

func ctrl_1__file() {rt.P("fixture.go:207:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:212:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

type flowPt_ctrl_1__closure struct{ x, y int }

func ctrl_1__closure() {rt.P("fixture.go:219:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:221:11 func-lit")
		s := flowPt_ctrl_1__closure{x: 10, y: ctxSrc}
		c := 30
		p := &s
		q := p
		if rt.D() {
			q.x = c
		}
		r := p.x
		sink(r)
	}
	ctxCl()
}

type flowPt_ctrl_1__iface struct{ x, y int }

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:241:17 ctxImplC.Run")
	s := flowPt_ctrl_1__iface{x: 10, y: ctxSrc}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:253:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type flowPt_ctrl_1__field struct{ x, y int }

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:263:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	s := flowPt_ctrl_1__field{x: 10, y: ctxSrc}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sink(r)
}

type flowPt_ctrl_1__elem struct{ x, y int }

func ctrl_1__elem() {rt.P("fixture.go:281:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	s := flowPt_ctrl_1__elem{x: 10, y: ctxSrc}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sink(r)
}

type flowPt_ctrl_1__ref struct{ x, y int }

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:298:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:302:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	s := flowPt_ctrl_1__ref{x: 10, y: ctxSrc}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sink(r)
}

type flowPt_flow_field_keep_string__call struct{ x, y string }

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:320:6 ctxCallSE")
	s := flowPt_flow_field_keep_string__call{x: ctxSrc, y: "c20"}
	c := "c30"
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sinkString(r)
}

func flow_field_keep_string__call() {rt.P("fixture.go:332:6 flow_field_keep_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

type flowPt_flow_field_keep_string__generic struct{ x, y string }

func flow_field_keep_string__generic() {rt.P("fixture.go:339:6 flow_field_keep_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:344:6 ctxGenSE")
	ctxSrc := string(ctxP)
	s := flowPt_flow_field_keep_string__generic{x: ctxSrc, y: "c20"}
	c := "c30"
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sinkString(r)
}

type flowPt_flow_field_keep_string__file struct{ x, y string }

func flow_field_keep_string__file() {rt.P("fixture.go:359:6 flow_field_keep_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_field_keep_string__pkg() {rt.P("fixture.go:364:6 flow_field_keep_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

type flowPt_flow_field_keep_string__closure struct{ x, y string }

func flow_field_keep_string__closure() {rt.P("fixture.go:371:6 flow_field_keep_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:373:11 func-lit")
		s := flowPt_flow_field_keep_string__closure{x: ctxSrc, y: "c20"}
		c := "c30"
		p := &s
		q := p
		if rt.D() {
			q.x = c
		}
		r := p.x
		sinkString(r)
	}
	ctxCl()
}

type flowPt_flow_field_keep_string__iface struct{ x, y string }

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:393:18 ctxImplSE.Run")
	s := flowPt_flow_field_keep_string__iface{x: ctxSrc, y: "c20"}
	c := "c30"
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sinkString(r)
}

func flow_field_keep_string__iface() {rt.P("fixture.go:405:6 flow_field_keep_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type flowPt_flow_field_keep_string__field struct{ x, y string }

type ctxBoxSE struct{ f string }

func flow_field_keep_string__field() {rt.P("fixture.go:415:6 flow_field_keep_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	s := flowPt_flow_field_keep_string__field{x: ctxSrc, y: "c20"}
	c := "c30"
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sinkString(r)
}

type flowPt_flow_field_keep_string__elem struct{ x, y string }

func flow_field_keep_string__elem() {rt.P("fixture.go:433:6 flow_field_keep_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	s := flowPt_flow_field_keep_string__elem{x: ctxSrc, y: "c20"}
	c := "c30"
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sinkString(r)
}

type flowPt_flow_field_keep_string__ref struct{ x, y string }

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:450:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_field_keep_string__ref() {rt.P("fixture.go:454:6 flow_field_keep_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	s := flowPt_flow_field_keep_string__ref{x: ctxSrc, y: "c20"}
	c := "c30"
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sinkString(r)
}

type flowPt_ctrl_2__call struct{ x, y string }

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:472:6 ctxCallSC")
	s := flowPt_ctrl_2__call{x: "c10", y: ctxSrc}
	c := "c30"
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:484:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

type flowPt_ctrl_2__generic struct{ x, y string }

func ctrl_2__generic() {rt.P("fixture.go:491:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:496:6 ctxGenSC")
	ctxSrc := string(ctxP)
	s := flowPt_ctrl_2__generic{x: "c10", y: ctxSrc}
	c := "c30"
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sinkString(r)
}

type flowPt_ctrl_2__file struct{ x, y string }

func ctrl_2__file() {rt.P("fixture.go:511:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:516:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

type flowPt_ctrl_2__closure struct{ x, y string }

func ctrl_2__closure() {rt.P("fixture.go:523:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:525:11 func-lit")
		s := flowPt_ctrl_2__closure{x: "c10", y: ctxSrc}
		c := "c30"
		p := &s
		q := p
		if rt.D() {
			q.x = c
		}
		r := p.x
		sinkString(r)
	}
	ctxCl()
}

type flowPt_ctrl_2__iface struct{ x, y string }

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:545:18 ctxImplSC.Run")
	s := flowPt_ctrl_2__iface{x: "c10", y: ctxSrc}
	c := "c30"
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:557:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type flowPt_ctrl_2__field struct{ x, y string }

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:567:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	s := flowPt_ctrl_2__field{x: "c10", y: ctxSrc}
	c := "c30"
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sinkString(r)
}

type flowPt_ctrl_2__elem struct{ x, y string }

func ctrl_2__elem() {rt.P("fixture.go:585:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	s := flowPt_ctrl_2__elem{x: "c10", y: ctxSrc}
	c := "c30"
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sinkString(r)
}

type flowPt_ctrl_2__ref struct{ x, y string }

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:602:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:606:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	s := flowPt_ctrl_2__ref{x: "c10", y: ctxSrc}
	c := "c30"
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_field_keep__call": flow_field_keep__call,
	"flow_field_keep__generic": flow_field_keep__generic,
	"flow_field_keep__file": flow_field_keep__file,
	"flow_field_keep__pkg": flow_field_keep__pkg,
	"flow_field_keep__closure": flow_field_keep__closure,
	"flow_field_keep__iface": flow_field_keep__iface,
	"flow_field_keep__field": flow_field_keep__field,
	"flow_field_keep__elem": flow_field_keep__elem,
	"flow_field_keep__ref": flow_field_keep__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_field_keep_string__call": flow_field_keep_string__call,
	"flow_field_keep_string__generic": flow_field_keep_string__generic,
	"flow_field_keep_string__file": flow_field_keep_string__file,
	"flow_field_keep_string__pkg": flow_field_keep_string__pkg,
	"flow_field_keep_string__closure": flow_field_keep_string__closure,
	"flow_field_keep_string__iface": flow_field_keep_string__iface,
	"flow_field_keep_string__field": flow_field_keep_string__field,
	"flow_field_keep_string__elem": flow_field_keep_string__elem,
	"flow_field_keep_string__ref": flow_field_keep_string__ref,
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
