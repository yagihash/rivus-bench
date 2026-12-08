package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/selectorexpr--promoted/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowInner_flow_promoted_keep__call struct{ v int }

func (i *flowInner_flow_promoted_keep__call) put(n int) {rt.P("fixture.go:16:46 flowInner_flow_promoted_keep__call.put")
	i.v = n
}

type flowOuter_flow_promoted_keep__call struct {
	flowInner_flow_promoted_keep__call
	w int
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:25:6 ctxCallE")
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

func flow_promoted_keep__call() {rt.P("fixture.go:40:6 flow_promoted_keep__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

type flowInner_flow_promoted_keep__generic struct{ v int }

func (i *flowInner_flow_promoted_keep__generic) put(n int) {rt.P("fixture.go:48:49 flowInner_flow_promoted_keep__generic.put")
	i.v = n
}

type flowOuter_flow_promoted_keep__generic struct {
	flowInner_flow_promoted_keep__generic
	w int
}

func flow_promoted_keep__generic() {rt.P("fixture.go:57:6 flow_promoted_keep__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:63:6 ctxGenE")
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

type flowInner_flow_promoted_keep__file struct{ v int }

func (i *flowInner_flow_promoted_keep__file) put(n int) {rt.P("fixture.go:81:46 flowInner_flow_promoted_keep__file.put")
	i.v = n
}

type flowOuter_flow_promoted_keep__file struct {
	flowInner_flow_promoted_keep__file
	w int
}

func flow_promoted_keep__file() {rt.P("fixture.go:90:6 flow_promoted_keep__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_promoted_keep__pkg() {rt.P("fixture.go:96:6 flow_promoted_keep__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

type flowInner_flow_promoted_keep__closure struct{ v int }

func (i *flowInner_flow_promoted_keep__closure) put(n int) {rt.P("fixture.go:104:49 flowInner_flow_promoted_keep__closure.put")
	i.v = n
}

type flowOuter_flow_promoted_keep__closure struct {
	flowInner_flow_promoted_keep__closure
	w int
}

func flow_promoted_keep__closure() {rt.P("fixture.go:113:6 flow_promoted_keep__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:115:11 func-lit")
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

func (i *flowInner_flow_promoted_keep__iface) put(n int) {rt.P("fixture.go:135:47 flowInner_flow_promoted_keep__iface.put")
	i.v = n
}

type flowOuter_flow_promoted_keep__iface struct {
	flowInner_flow_promoted_keep__iface
	w int
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:148:17 ctxImplE.Run")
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

func flow_promoted_keep__iface() {rt.P("fixture.go:163:6 flow_promoted_keep__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowInner_flow_promoted_keep__field struct{ v int }

func (i *flowInner_flow_promoted_keep__field) put(n int) {rt.P("fixture.go:172:47 flowInner_flow_promoted_keep__field.put")
	i.v = n
}

type flowOuter_flow_promoted_keep__field struct {
	flowInner_flow_promoted_keep__field
	w int
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:183:22 ctxBoxE.Run")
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

func flow_promoted_keep__field() {rt.P("fixture.go:198:6 flow_promoted_keep__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowInner_flow_promoted_keep__elem struct{ v int }

func (i *flowInner_flow_promoted_keep__elem) put(n int) {rt.P("fixture.go:208:46 flowInner_flow_promoted_keep__elem.put")
	i.v = n
}

type flowOuter_flow_promoted_keep__elem struct {
	flowInner_flow_promoted_keep__elem
	w int
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:217:6 ctxElemE")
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

func flow_promoted_keep__elem() {rt.P("fixture.go:232:6 flow_promoted_keep__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowInner_flow_promoted_keep__ref struct{ v int }

func (i *flowInner_flow_promoted_keep__ref) put(n int) {rt.P("fixture.go:241:45 flowInner_flow_promoted_keep__ref.put")
	i.v = n
}

type flowOuter_flow_promoted_keep__ref struct {
	flowInner_flow_promoted_keep__ref
	w int
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:250:6 ctxOutE")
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

func flow_promoted_keep__ref() {rt.P("fixture.go:265:6 flow_promoted_keep__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowInner_ctrl_1__call struct{ v int }

func (i *flowInner_ctrl_1__call) put(n int) {rt.P("fixture.go:275:34 flowInner_ctrl_1__call.put")
	i.v = n
}

type flowOuter_ctrl_1__call struct {
	flowInner_ctrl_1__call
	w int
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:284:6 ctxCallC")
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

func ctrl_1__call() {rt.P("fixture.go:299:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type flowInner_ctrl_1__generic struct{ v int }

func (i *flowInner_ctrl_1__generic) put(n int) {rt.P("fixture.go:307:37 flowInner_ctrl_1__generic.put")
	i.v = n
}

type flowOuter_ctrl_1__generic struct {
	flowInner_ctrl_1__generic
	w int
}

func ctrl_1__generic() {rt.P("fixture.go:316:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:322:6 ctxGenC")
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

type flowInner_ctrl_1__file struct{ v int }

func (i *flowInner_ctrl_1__file) put(n int) {rt.P("fixture.go:340:34 flowInner_ctrl_1__file.put")
	i.v = n
}

type flowOuter_ctrl_1__file struct {
	flowInner_ctrl_1__file
	w int
}

func ctrl_1__file() {rt.P("fixture.go:349:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:355:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

type flowInner_ctrl_1__closure struct{ v int }

func (i *flowInner_ctrl_1__closure) put(n int) {rt.P("fixture.go:363:37 flowInner_ctrl_1__closure.put")
	i.v = n
}

type flowOuter_ctrl_1__closure struct {
	flowInner_ctrl_1__closure
	w int
}

func ctrl_1__closure() {rt.P("fixture.go:372:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:374:11 func-lit")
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

func (i *flowInner_ctrl_1__iface) put(n int) {rt.P("fixture.go:394:35 flowInner_ctrl_1__iface.put")
	i.v = n
}

type flowOuter_ctrl_1__iface struct {
	flowInner_ctrl_1__iface
	w int
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:407:17 ctxImplC.Run")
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

func ctrl_1__iface() {rt.P("fixture.go:422:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowInner_ctrl_1__field struct{ v int }

func (i *flowInner_ctrl_1__field) put(n int) {rt.P("fixture.go:431:35 flowInner_ctrl_1__field.put")
	i.v = n
}

type flowOuter_ctrl_1__field struct {
	flowInner_ctrl_1__field
	w int
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:442:22 ctxBoxC.Run")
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

func ctrl_1__field() {rt.P("fixture.go:457:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowInner_ctrl_1__elem struct{ v int }

func (i *flowInner_ctrl_1__elem) put(n int) {rt.P("fixture.go:467:34 flowInner_ctrl_1__elem.put")
	i.v = n
}

type flowOuter_ctrl_1__elem struct {
	flowInner_ctrl_1__elem
	w int
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:476:6 ctxElemC")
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

func ctrl_1__elem() {rt.P("fixture.go:491:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowInner_ctrl_1__ref struct{ v int }

func (i *flowInner_ctrl_1__ref) put(n int) {rt.P("fixture.go:500:33 flowInner_ctrl_1__ref.put")
	i.v = n
}

type flowOuter_ctrl_1__ref struct {
	flowInner_ctrl_1__ref
	w int
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:509:6 ctxOutC")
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

func ctrl_1__ref() {rt.P("fixture.go:524:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_promoted_keep__call": flow_promoted_keep__call,
	"flow_promoted_keep__generic": flow_promoted_keep__generic,
	"flow_promoted_keep__file": flow_promoted_keep__file,
	"flow_promoted_keep__pkg": flow_promoted_keep__pkg,
	"flow_promoted_keep__closure": flow_promoted_keep__closure,
	"flow_promoted_keep__iface": flow_promoted_keep__iface,
	"flow_promoted_keep__field": flow_promoted_keep__field,
	"flow_promoted_keep__elem": flow_promoted_keep__elem,
	"flow_promoted_keep__ref": flow_promoted_keep__ref,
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
