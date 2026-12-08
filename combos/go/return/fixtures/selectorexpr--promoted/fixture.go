package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowInner_flow_promoted_keep__call struct{ v int }

func (i *flowInner_flow_promoted_keep__call) put(n int) {rt.P("fixture.go:15:46 flowInner_flow_promoted_keep__call.put")
	i.v = n
}

type flowOuter_flow_promoted_keep__call struct {
	flowInner_flow_promoted_keep__call
	w int
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:24:6 ctxCallE")
	o := flowOuter_flow_promoted_keep__call{flowInner_flow_promoted_keep__call: flowInner_flow_promoted_keep__call{v: ctxSrc}, w: 20}
	c := 30
	dv := 40
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	return r
}

func flow_promoted_keep__call() {rt.P("fixture.go:39:6 flow_promoted_keep__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

type flowInner_flow_promoted_keep__generic struct{ v int }

func (i *flowInner_flow_promoted_keep__generic) put(n int) {rt.P("fixture.go:47:49 flowInner_flow_promoted_keep__generic.put")
	i.v = n
}

type flowOuter_flow_promoted_keep__generic struct {
	flowInner_flow_promoted_keep__generic
	w int
}

func flow_promoted_keep__generic() {rt.P("fixture.go:56:6 flow_promoted_keep__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:62:6 ctxGenE")
	ctxSrc := int(ctxP)
	o := flowOuter_flow_promoted_keep__generic{flowInner_flow_promoted_keep__generic: flowInner_flow_promoted_keep__generic{v: ctxSrc}, w: 20}
	c := 30
	dv := 40
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	return r
}

type flowInner_flow_promoted_keep__closure struct{ v int }

func (i *flowInner_flow_promoted_keep__closure) put(n int) {rt.P("fixture.go:80:49 flowInner_flow_promoted_keep__closure.put")
	i.v = n
}

type flowOuter_flow_promoted_keep__closure struct {
	flowInner_flow_promoted_keep__closure
	w int
}

func flow_promoted_keep__closure() {rt.P("fixture.go:89:6 flow_promoted_keep__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:91:11 func-lit")
		o := flowOuter_flow_promoted_keep__closure{flowInner_flow_promoted_keep__closure: flowInner_flow_promoted_keep__closure{v: ctxSrc}, w: 20}
		c := 30
		dv := 40
		p := &o
		if rt.D() {
			p.v = c
		}
		if rt.D() {
			o.put(dv)
		}
		r := o.v
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowInner_flow_promoted_keep__iface struct{ v int }

func (i *flowInner_flow_promoted_keep__iface) put(n int) {rt.P("fixture.go:111:47 flowInner_flow_promoted_keep__iface.put")
	i.v = n
}

type flowOuter_flow_promoted_keep__iface struct {
	flowInner_flow_promoted_keep__iface
	w int
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:124:17 ctxImplE.Run")
	o := flowOuter_flow_promoted_keep__iface{flowInner_flow_promoted_keep__iface: flowInner_flow_promoted_keep__iface{v: ctxSrc}, w: 20}
	c := 30
	dv := 40
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	return r
}

func flow_promoted_keep__iface() {rt.P("fixture.go:139:6 flow_promoted_keep__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowInner_flow_promoted_keep__field struct{ v int }

func (i *flowInner_flow_promoted_keep__field) put(n int) {rt.P("fixture.go:148:47 flowInner_flow_promoted_keep__field.put")
	i.v = n
}

type flowOuter_flow_promoted_keep__field struct {
	flowInner_flow_promoted_keep__field
	w int
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:159:22 ctxBoxE.Run")
	o := flowOuter_flow_promoted_keep__field{flowInner_flow_promoted_keep__field: flowInner_flow_promoted_keep__field{v: ctxSrc}, w: 20}
	c := 30
	dv := 40
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	ctxB.f = r
}

func flow_promoted_keep__field() {rt.P("fixture.go:174:6 flow_promoted_keep__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowInner_flow_promoted_keep__elem struct{ v int }

func (i *flowInner_flow_promoted_keep__elem) put(n int) {rt.P("fixture.go:184:46 flowInner_flow_promoted_keep__elem.put")
	i.v = n
}

type flowOuter_flow_promoted_keep__elem struct {
	flowInner_flow_promoted_keep__elem
	w int
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:193:6 ctxElemE")
	o := flowOuter_flow_promoted_keep__elem{flowInner_flow_promoted_keep__elem: flowInner_flow_promoted_keep__elem{v: ctxSrc}, w: 20}
	c := 30
	dv := 40
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	return []int{r}
}

func flow_promoted_keep__elem() {rt.P("fixture.go:208:6 flow_promoted_keep__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowInner_flow_promoted_keep__ref struct{ v int }

func (i *flowInner_flow_promoted_keep__ref) put(n int) {rt.P("fixture.go:217:45 flowInner_flow_promoted_keep__ref.put")
	i.v = n
}

type flowOuter_flow_promoted_keep__ref struct {
	flowInner_flow_promoted_keep__ref
	w int
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:226:6 ctxOutE")
	o := flowOuter_flow_promoted_keep__ref{flowInner_flow_promoted_keep__ref: flowInner_flow_promoted_keep__ref{v: ctxSrc}, w: 20}
	c := 30
	dv := 40
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	*ctxO = r
}

func flow_promoted_keep__ref() {rt.P("fixture.go:241:6 flow_promoted_keep__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowInner_ctrl_1__call struct{ v int }

func (i *flowInner_ctrl_1__call) put(n int) {rt.P("fixture.go:251:34 flowInner_ctrl_1__call.put")
	i.v = n
}

type flowOuter_ctrl_1__call struct {
	flowInner_ctrl_1__call
	w int
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:260:6 ctxCallC")
	o := flowOuter_ctrl_1__call{flowInner_ctrl_1__call: flowInner_ctrl_1__call{v: 10}, w: ctxSrc}
	c := 30
	dv := 40
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	return r
}

func ctrl_1__call() {rt.P("fixture.go:275:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type flowInner_ctrl_1__generic struct{ v int }

func (i *flowInner_ctrl_1__generic) put(n int) {rt.P("fixture.go:283:37 flowInner_ctrl_1__generic.put")
	i.v = n
}

type flowOuter_ctrl_1__generic struct {
	flowInner_ctrl_1__generic
	w int
}

func ctrl_1__generic() {rt.P("fixture.go:292:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:298:6 ctxGenC")
	ctxSrc := int(ctxP)
	o := flowOuter_ctrl_1__generic{flowInner_ctrl_1__generic: flowInner_ctrl_1__generic{v: 10}, w: ctxSrc}
	c := 30
	dv := 40
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	return r
}

type flowInner_ctrl_1__closure struct{ v int }

func (i *flowInner_ctrl_1__closure) put(n int) {rt.P("fixture.go:316:37 flowInner_ctrl_1__closure.put")
	i.v = n
}

type flowOuter_ctrl_1__closure struct {
	flowInner_ctrl_1__closure
	w int
}

func ctrl_1__closure() {rt.P("fixture.go:325:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:327:11 func-lit")
		o := flowOuter_ctrl_1__closure{flowInner_ctrl_1__closure: flowInner_ctrl_1__closure{v: 10}, w: ctxSrc}
		c := 30
		dv := 40
		p := &o
		if rt.D() {
			p.v = c
		}
		if rt.D() {
			o.put(dv)
		}
		r := o.v
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowInner_ctrl_1__iface struct{ v int }

func (i *flowInner_ctrl_1__iface) put(n int) {rt.P("fixture.go:347:35 flowInner_ctrl_1__iface.put")
	i.v = n
}

type flowOuter_ctrl_1__iface struct {
	flowInner_ctrl_1__iface
	w int
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:360:17 ctxImplC.Run")
	o := flowOuter_ctrl_1__iface{flowInner_ctrl_1__iface: flowInner_ctrl_1__iface{v: 10}, w: ctxSrc}
	c := 30
	dv := 40
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:375:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowInner_ctrl_1__field struct{ v int }

func (i *flowInner_ctrl_1__field) put(n int) {rt.P("fixture.go:384:35 flowInner_ctrl_1__field.put")
	i.v = n
}

type flowOuter_ctrl_1__field struct {
	flowInner_ctrl_1__field
	w int
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:395:22 ctxBoxC.Run")
	o := flowOuter_ctrl_1__field{flowInner_ctrl_1__field: flowInner_ctrl_1__field{v: 10}, w: ctxSrc}
	c := 30
	dv := 40
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:410:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowInner_ctrl_1__elem struct{ v int }

func (i *flowInner_ctrl_1__elem) put(n int) {rt.P("fixture.go:420:34 flowInner_ctrl_1__elem.put")
	i.v = n
}

type flowOuter_ctrl_1__elem struct {
	flowInner_ctrl_1__elem
	w int
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:429:6 ctxElemC")
	o := flowOuter_ctrl_1__elem{flowInner_ctrl_1__elem: flowInner_ctrl_1__elem{v: 10}, w: ctxSrc}
	c := 30
	dv := 40
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:444:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowInner_ctrl_1__ref struct{ v int }

func (i *flowInner_ctrl_1__ref) put(n int) {rt.P("fixture.go:453:33 flowInner_ctrl_1__ref.put")
	i.v = n
}

type flowOuter_ctrl_1__ref struct {
	flowInner_ctrl_1__ref
	w int
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:462:6 ctxOutC")
	o := flowOuter_ctrl_1__ref{flowInner_ctrl_1__ref: flowInner_ctrl_1__ref{v: 10}, w: ctxSrc}
	c := 30
	dv := 40
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:477:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_promoted_keep__call": flow_promoted_keep__call,
	"flow_promoted_keep__generic": flow_promoted_keep__generic,
	"flow_promoted_keep__closure": flow_promoted_keep__closure,
	"flow_promoted_keep__iface": flow_promoted_keep__iface,
	"flow_promoted_keep__field": flow_promoted_keep__field,
	"flow_promoted_keep__elem": flow_promoted_keep__elem,
	"flow_promoted_keep__ref": flow_promoted_keep__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
