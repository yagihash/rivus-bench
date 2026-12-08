package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/selectorexpr--field/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowPt_flow_field_keep__call struct{ x, y int }

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:16:6 ctxCallE")
	s := flowPt_flow_field_keep__call{x: ctxSrc, y: 20}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	return r
}

func flow_field_keep__call() {rt.P("fixture.go:28:6 flow_field_keep__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

type flowPt_flow_field_keep__generic struct{ x, y int }

func flow_field_keep__generic() {rt.P("fixture.go:36:6 flow_field_keep__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:42:6 ctxGenE")
	ctxSrc := int(ctxP)
	s := flowPt_flow_field_keep__generic{x: ctxSrc, y: 20}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	return r
}

type flowPt_flow_field_keep__file struct{ x, y int }

func flow_field_keep__file() {rt.P("fixture.go:57:6 flow_field_keep__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_field_keep__pkg() {rt.P("fixture.go:63:6 flow_field_keep__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

type flowPt_flow_field_keep__closure struct{ x, y int }

func flow_field_keep__closure() {rt.P("fixture.go:71:6 flow_field_keep__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:73:11 func-lit")
		s := flowPt_flow_field_keep__closure{x: ctxSrc, y: 20}
		c := 30
		p := &s
		q := p
		if rt.D() {
			q.x = c
		}
		r := p.x
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowPt_flow_field_keep__iface struct{ x, y int }

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:94:17 ctxImplE.Run")
	s := flowPt_flow_field_keep__iface{x: ctxSrc, y: 20}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	return r
}

func flow_field_keep__iface() {rt.P("fixture.go:106:6 flow_field_keep__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowPt_flow_field_keep__field struct{ x, y int }

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:117:22 ctxBoxE.Run")
	s := flowPt_flow_field_keep__field{x: ctxSrc, y: 20}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	ctxB.f = r
}

func flow_field_keep__field() {rt.P("fixture.go:129:6 flow_field_keep__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowPt_flow_field_keep__elem struct{ x, y int }

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:139:6 ctxElemE")
	s := flowPt_flow_field_keep__elem{x: ctxSrc, y: 20}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	return []int{r}
}

func flow_field_keep__elem() {rt.P("fixture.go:151:6 flow_field_keep__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowPt_flow_field_keep__ref struct{ x, y int }

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:160:6 ctxOutE")
	s := flowPt_flow_field_keep__ref{x: ctxSrc, y: 20}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	*ctxO = r
}

func flow_field_keep__ref() {rt.P("fixture.go:172:6 flow_field_keep__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowPt_ctrl_1__call struct{ x, y int }

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:182:6 ctxCallC")
	s := flowPt_ctrl_1__call{x: 10, y: ctxSrc}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	return r
}

func ctrl_1__call() {rt.P("fixture.go:194:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type flowPt_ctrl_1__generic struct{ x, y int }

func ctrl_1__generic() {rt.P("fixture.go:202:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:208:6 ctxGenC")
	ctxSrc := int(ctxP)
	s := flowPt_ctrl_1__generic{x: 10, y: ctxSrc}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	return r
}

type flowPt_ctrl_1__file struct{ x, y int }

func ctrl_1__file() {rt.P("fixture.go:223:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:229:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

type flowPt_ctrl_1__closure struct{ x, y int }

func ctrl_1__closure() {rt.P("fixture.go:237:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:239:11 func-lit")
		s := flowPt_ctrl_1__closure{x: 10, y: ctxSrc}
		c := 30
		p := &s
		q := p
		if rt.D() {
			q.x = c
		}
		r := p.x
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowPt_ctrl_1__iface struct{ x, y int }

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:260:17 ctxImplC.Run")
	s := flowPt_ctrl_1__iface{x: 10, y: ctxSrc}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:272:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowPt_ctrl_1__field struct{ x, y int }

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:283:22 ctxBoxC.Run")
	s := flowPt_ctrl_1__field{x: 10, y: ctxSrc}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:295:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowPt_ctrl_1__elem struct{ x, y int }

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:305:6 ctxElemC")
	s := flowPt_ctrl_1__elem{x: 10, y: ctxSrc}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:317:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowPt_ctrl_1__ref struct{ x, y int }

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:326:6 ctxOutC")
	s := flowPt_ctrl_1__ref{x: 10, y: ctxSrc}
	c := 30
	p := &s
	q := p
	if rt.D() {
		q.x = c
	}
	r := p.x
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:338:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
}
