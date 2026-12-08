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

type flowInner_flow_promoted_keep_string__call struct{ v string }

func (i *flowInner_flow_promoted_keep_string__call) put(n string) {rt.P("fixture.go:506:53 flowInner_flow_promoted_keep_string__call.put")
	i.v = n
}

type flowOuter_flow_promoted_keep_string__call struct {
	flowInner_flow_promoted_keep_string__call
	w string
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:515:6 ctxCallSE")
	o := flowOuter_flow_promoted_keep_string__call{flowInner_flow_promoted_keep_string__call: flowInner_flow_promoted_keep_string__call{v: ctxSrc}, w: "c20"}
	c := "c30"
	dv := "c40"
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sinkString(r)
}

func flow_promoted_keep_string__call() {rt.P("fixture.go:530:6 flow_promoted_keep_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

type flowInner_flow_promoted_keep_string__generic struct{ v string }

func (i *flowInner_flow_promoted_keep_string__generic) put(n string) {rt.P("fixture.go:537:56 flowInner_flow_promoted_keep_string__generic.put")
	i.v = n
}

type flowOuter_flow_promoted_keep_string__generic struct {
	flowInner_flow_promoted_keep_string__generic
	w string
}

func flow_promoted_keep_string__generic() {rt.P("fixture.go:546:6 flow_promoted_keep_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:551:6 ctxGenSE")
	ctxSrc := string(ctxP)
	o := flowOuter_flow_promoted_keep_string__generic{flowInner_flow_promoted_keep_string__generic: flowInner_flow_promoted_keep_string__generic{v: ctxSrc}, w: "c20"}
	c := "c30"
	dv := "c40"
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sinkString(r)
}

type flowInner_flow_promoted_keep_string__file struct{ v string }

func (i *flowInner_flow_promoted_keep_string__file) put(n string) {rt.P("fixture.go:569:53 flowInner_flow_promoted_keep_string__file.put")
	i.v = n
}

type flowOuter_flow_promoted_keep_string__file struct {
	flowInner_flow_promoted_keep_string__file
	w string
}

func flow_promoted_keep_string__file() {rt.P("fixture.go:578:6 flow_promoted_keep_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_promoted_keep_string__pkg() {rt.P("fixture.go:583:6 flow_promoted_keep_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

type flowInner_flow_promoted_keep_string__closure struct{ v string }

func (i *flowInner_flow_promoted_keep_string__closure) put(n string) {rt.P("fixture.go:590:56 flowInner_flow_promoted_keep_string__closure.put")
	i.v = n
}

type flowOuter_flow_promoted_keep_string__closure struct {
	flowInner_flow_promoted_keep_string__closure
	w string
}

func flow_promoted_keep_string__closure() {rt.P("fixture.go:599:6 flow_promoted_keep_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:601:11 func-lit")
		o := flowOuter_flow_promoted_keep_string__closure{flowInner_flow_promoted_keep_string__closure: flowInner_flow_promoted_keep_string__closure{v: ctxSrc}, w: "c20"}
		c := "c30"
		dv := "c40"
		p := &o
		if rt.D() {
			p.v = c
		}
		if rt.D() {
			o.put(dv)
		}
		r := o.v
		sinkString(r)
	}
	ctxCl()
}

type flowInner_flow_promoted_keep_string__iface struct{ v string }

func (i *flowInner_flow_promoted_keep_string__iface) put(n string) {rt.P("fixture.go:620:54 flowInner_flow_promoted_keep_string__iface.put")
	i.v = n
}

type flowOuter_flow_promoted_keep_string__iface struct {
	flowInner_flow_promoted_keep_string__iface
	w string
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:633:18 ctxImplSE.Run")
	o := flowOuter_flow_promoted_keep_string__iface{flowInner_flow_promoted_keep_string__iface: flowInner_flow_promoted_keep_string__iface{v: ctxSrc}, w: "c20"}
	c := "c30"
	dv := "c40"
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sinkString(r)
}

func flow_promoted_keep_string__iface() {rt.P("fixture.go:648:6 flow_promoted_keep_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type flowInner_flow_promoted_keep_string__field struct{ v string }

func (i *flowInner_flow_promoted_keep_string__field) put(n string) {rt.P("fixture.go:656:54 flowInner_flow_promoted_keep_string__field.put")
	i.v = n
}

type flowOuter_flow_promoted_keep_string__field struct {
	flowInner_flow_promoted_keep_string__field
	w string
}

type ctxBoxSE struct{ f string }

func flow_promoted_keep_string__field() {rt.P("fixture.go:667:6 flow_promoted_keep_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	o := flowOuter_flow_promoted_keep_string__field{flowInner_flow_promoted_keep_string__field: flowInner_flow_promoted_keep_string__field{v: ctxSrc}, w: "c20"}
	c := "c30"
	dv := "c40"
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sinkString(r)
}

type flowInner_flow_promoted_keep_string__elem struct{ v string }

func (i *flowInner_flow_promoted_keep_string__elem) put(n string) {rt.P("fixture.go:688:53 flowInner_flow_promoted_keep_string__elem.put")
	i.v = n
}

type flowOuter_flow_promoted_keep_string__elem struct {
	flowInner_flow_promoted_keep_string__elem
	w string
}

func flow_promoted_keep_string__elem() {rt.P("fixture.go:697:6 flow_promoted_keep_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	o := flowOuter_flow_promoted_keep_string__elem{flowInner_flow_promoted_keep_string__elem: flowInner_flow_promoted_keep_string__elem{v: ctxSrc}, w: "c20"}
	c := "c30"
	dv := "c40"
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sinkString(r)
}

type flowInner_flow_promoted_keep_string__ref struct{ v string }

func (i *flowInner_flow_promoted_keep_string__ref) put(n string) {rt.P("fixture.go:717:52 flowInner_flow_promoted_keep_string__ref.put")
	i.v = n
}

type flowOuter_flow_promoted_keep_string__ref struct {
	flowInner_flow_promoted_keep_string__ref
	w string
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:726:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_promoted_keep_string__ref() {rt.P("fixture.go:730:6 flow_promoted_keep_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	o := flowOuter_flow_promoted_keep_string__ref{flowInner_flow_promoted_keep_string__ref: flowInner_flow_promoted_keep_string__ref{v: ctxSrc}, w: "c20"}
	c := "c30"
	dv := "c40"
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sinkString(r)
}

type flowInner_ctrl_2__call struct{ v string }

func (i *flowInner_ctrl_2__call) put(n string) {rt.P("fixture.go:751:34 flowInner_ctrl_2__call.put")
	i.v = n
}

type flowOuter_ctrl_2__call struct {
	flowInner_ctrl_2__call
	w string
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:760:6 ctxCallSC")
	o := flowOuter_ctrl_2__call{flowInner_ctrl_2__call: flowInner_ctrl_2__call{v: "c10"}, w: ctxSrc}
	c := "c30"
	dv := "c40"
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:775:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

type flowInner_ctrl_2__generic struct{ v string }

func (i *flowInner_ctrl_2__generic) put(n string) {rt.P("fixture.go:782:37 flowInner_ctrl_2__generic.put")
	i.v = n
}

type flowOuter_ctrl_2__generic struct {
	flowInner_ctrl_2__generic
	w string
}

func ctrl_2__generic() {rt.P("fixture.go:791:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:796:6 ctxGenSC")
	ctxSrc := string(ctxP)
	o := flowOuter_ctrl_2__generic{flowInner_ctrl_2__generic: flowInner_ctrl_2__generic{v: "c10"}, w: ctxSrc}
	c := "c30"
	dv := "c40"
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sinkString(r)
}

type flowInner_ctrl_2__file struct{ v string }

func (i *flowInner_ctrl_2__file) put(n string) {rt.P("fixture.go:814:34 flowInner_ctrl_2__file.put")
	i.v = n
}

type flowOuter_ctrl_2__file struct {
	flowInner_ctrl_2__file
	w string
}

func ctrl_2__file() {rt.P("fixture.go:823:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:828:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

type flowInner_ctrl_2__closure struct{ v string }

func (i *flowInner_ctrl_2__closure) put(n string) {rt.P("fixture.go:835:37 flowInner_ctrl_2__closure.put")
	i.v = n
}

type flowOuter_ctrl_2__closure struct {
	flowInner_ctrl_2__closure
	w string
}

func ctrl_2__closure() {rt.P("fixture.go:844:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:846:11 func-lit")
		o := flowOuter_ctrl_2__closure{flowInner_ctrl_2__closure: flowInner_ctrl_2__closure{v: "c10"}, w: ctxSrc}
		c := "c30"
		dv := "c40"
		p := &o
		if rt.D() {
			p.v = c
		}
		if rt.D() {
			o.put(dv)
		}
		r := o.v
		sinkString(r)
	}
	ctxCl()
}

type flowInner_ctrl_2__iface struct{ v string }

func (i *flowInner_ctrl_2__iface) put(n string) {rt.P("fixture.go:865:35 flowInner_ctrl_2__iface.put")
	i.v = n
}

type flowOuter_ctrl_2__iface struct {
	flowInner_ctrl_2__iface
	w string
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:878:18 ctxImplSC.Run")
	o := flowOuter_ctrl_2__iface{flowInner_ctrl_2__iface: flowInner_ctrl_2__iface{v: "c10"}, w: ctxSrc}
	c := "c30"
	dv := "c40"
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:893:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type flowInner_ctrl_2__field struct{ v string }

func (i *flowInner_ctrl_2__field) put(n string) {rt.P("fixture.go:901:35 flowInner_ctrl_2__field.put")
	i.v = n
}

type flowOuter_ctrl_2__field struct {
	flowInner_ctrl_2__field
	w string
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:912:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	o := flowOuter_ctrl_2__field{flowInner_ctrl_2__field: flowInner_ctrl_2__field{v: "c10"}, w: ctxSrc}
	c := "c30"
	dv := "c40"
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sinkString(r)
}

type flowInner_ctrl_2__elem struct{ v string }

func (i *flowInner_ctrl_2__elem) put(n string) {rt.P("fixture.go:933:34 flowInner_ctrl_2__elem.put")
	i.v = n
}

type flowOuter_ctrl_2__elem struct {
	flowInner_ctrl_2__elem
	w string
}

func ctrl_2__elem() {rt.P("fixture.go:942:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	o := flowOuter_ctrl_2__elem{flowInner_ctrl_2__elem: flowInner_ctrl_2__elem{v: "c10"}, w: ctxSrc}
	c := "c30"
	dv := "c40"
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sinkString(r)
}

type flowInner_ctrl_2__ref struct{ v string }

func (i *flowInner_ctrl_2__ref) put(n string) {rt.P("fixture.go:962:33 flowInner_ctrl_2__ref.put")
	i.v = n
}

type flowOuter_ctrl_2__ref struct {
	flowInner_ctrl_2__ref
	w string
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:971:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:975:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	o := flowOuter_ctrl_2__ref{flowInner_ctrl_2__ref: flowInner_ctrl_2__ref{v: "c10"}, w: ctxSrc}
	c := "c30"
	dv := "c40"
	p := &o
	if rt.D() {
		p.v = c
	}
	if rt.D() {
		o.put(dv)
	}
	r := o.v
	sinkString(r)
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
	"flow_promoted_keep_string__call": flow_promoted_keep_string__call,
	"flow_promoted_keep_string__generic": flow_promoted_keep_string__generic,
	"flow_promoted_keep_string__file": flow_promoted_keep_string__file,
	"flow_promoted_keep_string__pkg": flow_promoted_keep_string__pkg,
	"flow_promoted_keep_string__closure": flow_promoted_keep_string__closure,
	"flow_promoted_keep_string__iface": flow_promoted_keep_string__iface,
	"flow_promoted_keep_string__field": flow_promoted_keep_string__field,
	"flow_promoted_keep_string__elem": flow_promoted_keep_string__elem,
	"flow_promoted_keep_string__ref": flow_promoted_keep_string__ref,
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
