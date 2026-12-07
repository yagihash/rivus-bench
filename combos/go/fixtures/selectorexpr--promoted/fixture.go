package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/selectorexpr--promoted/carrier"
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

func ctxCallE(ctxSrc int) {rt.P("fixture.go:25:6 ctxCallE")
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
	sink(r)
}

func flow_promoted_keep__call() {rt.P("fixture.go:40:6 flow_promoted_keep__call")
	ctxS := source()
	ctxCallE(ctxS)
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
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:61:6 ctxGenE")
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
	sink(r)
}

type flowInner_flow_promoted_keep__file struct{ v int }

func (i *flowInner_flow_promoted_keep__file) put(n int) {rt.P("fixture.go:79:46 flowInner_flow_promoted_keep__file.put")
	i.v = n
}

type flowOuter_flow_promoted_keep__file struct {
	flowInner_flow_promoted_keep__file
	w int
}

func flow_promoted_keep__file() {rt.P("fixture.go:88:6 flow_promoted_keep__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_promoted_keep__pkg() {rt.P("fixture.go:93:6 flow_promoted_keep__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

type flowInner_flow_promoted_keep__closure struct{ v int }

func (i *flowInner_flow_promoted_keep__closure) put(n int) {rt.P("fixture.go:100:49 flowInner_flow_promoted_keep__closure.put")
	i.v = n
}

type flowOuter_flow_promoted_keep__closure struct {
	flowInner_flow_promoted_keep__closure
	w int
}

func flow_promoted_keep__closure() {rt.P("fixture.go:109:6 flow_promoted_keep__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:111:11 func-lit")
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
		sink(r)
	}
	ctxCl()
}

type flowInner_flow_promoted_keep__iface struct{ v int }

func (i *flowInner_flow_promoted_keep__iface) put(n int) {rt.P("fixture.go:130:47 flowInner_flow_promoted_keep__iface.put")
	i.v = n
}

type flowOuter_flow_promoted_keep__iface struct {
	flowInner_flow_promoted_keep__iface
	w int
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:143:17 ctxImplE.Run")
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
	sink(r)
}

func flow_promoted_keep__iface() {rt.P("fixture.go:158:6 flow_promoted_keep__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flowInner_flow_promoted_keep__field struct{ v int }

func (i *flowInner_flow_promoted_keep__field) put(n int) {rt.P("fixture.go:166:47 flowInner_flow_promoted_keep__field.put")
	i.v = n
}

type flowOuter_flow_promoted_keep__field struct {
	flowInner_flow_promoted_keep__field
	w int
}

type ctxBoxE struct{ f int }

func flow_promoted_keep__field() {rt.P("fixture.go:177:6 flow_promoted_keep__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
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
	sink(r)
}

type flowInner_flow_promoted_keep__elem struct{ v int }

func (i *flowInner_flow_promoted_keep__elem) put(n int) {rt.P("fixture.go:198:46 flowInner_flow_promoted_keep__elem.put")
	i.v = n
}

type flowOuter_flow_promoted_keep__elem struct {
	flowInner_flow_promoted_keep__elem
	w int
}

func flow_promoted_keep__elem() {rt.P("fixture.go:207:6 flow_promoted_keep__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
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
	sink(r)
}

type flowInner_flow_promoted_keep__ref struct{ v int }

func (i *flowInner_flow_promoted_keep__ref) put(n int) {rt.P("fixture.go:227:45 flowInner_flow_promoted_keep__ref.put")
	i.v = n
}

type flowOuter_flow_promoted_keep__ref struct {
	flowInner_flow_promoted_keep__ref
	w int
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:236:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_promoted_keep__ref() {rt.P("fixture.go:240:6 flow_promoted_keep__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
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
	sink(r)
}

type flowInner_ctrl_1__call struct{ v int }

func (i *flowInner_ctrl_1__call) put(n int) {rt.P("fixture.go:261:34 flowInner_ctrl_1__call.put")
	i.v = n
}

type flowOuter_ctrl_1__call struct {
	flowInner_ctrl_1__call
	w int
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:270:6 ctxCallC")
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
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:285:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type flowInner_ctrl_1__generic struct{ v int }

func (i *flowInner_ctrl_1__generic) put(n int) {rt.P("fixture.go:292:37 flowInner_ctrl_1__generic.put")
	i.v = n
}

type flowOuter_ctrl_1__generic struct {
	flowInner_ctrl_1__generic
	w int
}

func ctrl_1__generic() {rt.P("fixture.go:301:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:306:6 ctxGenC")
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
	sink(r)
}

type flowInner_ctrl_1__file struct{ v int }

func (i *flowInner_ctrl_1__file) put(n int) {rt.P("fixture.go:324:34 flowInner_ctrl_1__file.put")
	i.v = n
}

type flowOuter_ctrl_1__file struct {
	flowInner_ctrl_1__file
	w int
}

func ctrl_1__file() {rt.P("fixture.go:333:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:338:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

type flowInner_ctrl_1__closure struct{ v int }

func (i *flowInner_ctrl_1__closure) put(n int) {rt.P("fixture.go:345:37 flowInner_ctrl_1__closure.put")
	i.v = n
}

type flowOuter_ctrl_1__closure struct {
	flowInner_ctrl_1__closure
	w int
}

func ctrl_1__closure() {rt.P("fixture.go:354:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:356:11 func-lit")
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
		sink(r)
	}
	ctxCl()
}

type flowInner_ctrl_1__iface struct{ v int }

func (i *flowInner_ctrl_1__iface) put(n int) {rt.P("fixture.go:375:35 flowInner_ctrl_1__iface.put")
	i.v = n
}

type flowOuter_ctrl_1__iface struct {
	flowInner_ctrl_1__iface
	w int
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:388:17 ctxImplC.Run")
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
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:403:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type flowInner_ctrl_1__field struct{ v int }

func (i *flowInner_ctrl_1__field) put(n int) {rt.P("fixture.go:411:35 flowInner_ctrl_1__field.put")
	i.v = n
}

type flowOuter_ctrl_1__field struct {
	flowInner_ctrl_1__field
	w int
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:422:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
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
	sink(r)
}

type flowInner_ctrl_1__elem struct{ v int }

func (i *flowInner_ctrl_1__elem) put(n int) {rt.P("fixture.go:443:34 flowInner_ctrl_1__elem.put")
	i.v = n
}

type flowOuter_ctrl_1__elem struct {
	flowInner_ctrl_1__elem
	w int
}

func ctrl_1__elem() {rt.P("fixture.go:452:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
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
	sink(r)
}

type flowInner_ctrl_1__ref struct{ v int }

func (i *flowInner_ctrl_1__ref) put(n int) {rt.P("fixture.go:472:33 flowInner_ctrl_1__ref.put")
	i.v = n
}

type flowOuter_ctrl_1__ref struct {
	flowInner_ctrl_1__ref
	w int
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:481:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:485:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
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
	sink(r)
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
