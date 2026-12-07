package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowPt_flow_field_keep__call struct{ x, y int }

func ctxCallE(ctxSrc int) {rt.P("fixture.go:15:6 ctxCallE")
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

func flow_field_keep__call() {rt.P("fixture.go:27:6 flow_field_keep__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flowPt_flow_field_keep__generic struct{ x, y int }

func flow_field_keep__generic() {rt.P("fixture.go:34:6 flow_field_keep__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:39:6 ctxGenE")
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

type flowPt_flow_field_keep__closure struct{ x, y int }

func flow_field_keep__closure() {rt.P("fixture.go:54:6 flow_field_keep__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:56:11 func-lit")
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

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:76:17 ctxImplE.Run")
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

func flow_field_keep__iface() {rt.P("fixture.go:88:6 flow_field_keep__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flowPt_flow_field_keep__field struct{ x, y int }

type ctxBoxE struct{ f int }

func flow_field_keep__field() {rt.P("fixture.go:98:6 flow_field_keep__field")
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

func flow_field_keep__elem() {rt.P("fixture.go:116:6 flow_field_keep__elem")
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

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:133:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_field_keep__ref() {rt.P("fixture.go:137:6 flow_field_keep__ref")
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

func ctxCallC(ctxSrc int) {rt.P("fixture.go:155:6 ctxCallC")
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

func ctrl_1__call() {rt.P("fixture.go:167:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type flowPt_ctrl_1__generic struct{ x, y int }

func ctrl_1__generic() {rt.P("fixture.go:174:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:179:6 ctxGenC")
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

type flowPt_ctrl_1__closure struct{ x, y int }

func ctrl_1__closure() {rt.P("fixture.go:194:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:196:11 func-lit")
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

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:216:17 ctxImplC.Run")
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

func ctrl_1__iface() {rt.P("fixture.go:228:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type flowPt_ctrl_1__field struct{ x, y int }

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:238:6 ctrl_1__field")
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

func ctrl_1__elem() {rt.P("fixture.go:256:6 ctrl_1__elem")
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

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:273:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:277:6 ctrl_1__ref")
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

var flowVariants = map[string]func(){
	"flow_field_keep__call": flow_field_keep__call,
	"flow_field_keep__generic": flow_field_keep__generic,
	"flow_field_keep__closure": flow_field_keep__closure,
	"flow_field_keep__iface": flow_field_keep__iface,
	"flow_field_keep__field": flow_field_keep__field,
	"flow_field_keep__elem": flow_field_keep__elem,
	"flow_field_keep__ref": flow_field_keep__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
