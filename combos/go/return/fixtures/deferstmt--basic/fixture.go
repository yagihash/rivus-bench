package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/deferstmt--basic/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_defer_call__call_store(p *int, v int) {rt.P("fixture.go:14:6 flow_defer_call__call_store")
	*p = v
}

func flow_defer_call__call_run(p *int, v int) {rt.P("fixture.go:18:6 flow_defer_call__call_run")
	defer flow_defer_call__call_store(p, v)
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:22:6 ctxCallE")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__call_run(&x, a)
	return x
}

func flow_defer_call__call() {rt.P("fixture.go:31:6 flow_defer_call__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_defer_call__generic_store(p *int, v int) {rt.P("fixture.go:37:6 flow_defer_call__generic_store")
	*p = v
}

func flow_defer_call__generic_run(p *int, v int) {rt.P("fixture.go:41:6 flow_defer_call__generic_run")
	defer flow_defer_call__generic_store(p, v)
}

func flow_defer_call__generic() {rt.P("fixture.go:45:6 flow_defer_call__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:51:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__generic_run(&x, a)
	return x
}

func flow_defer_call__file_store(p *int, v int) {rt.P("fixture.go:61:6 flow_defer_call__file_store")
	*p = v
}

func flow_defer_call__file_run(p *int, v int) {rt.P("fixture.go:65:6 flow_defer_call__file_run")
	defer flow_defer_call__file_store(p, v)
}

func flow_defer_call__file() {rt.P("fixture.go:69:6 flow_defer_call__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_defer_call__pkg() {rt.P("fixture.go:75:6 flow_defer_call__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_defer_call__closure_store(p *int, v int) {rt.P("fixture.go:81:6 flow_defer_call__closure_store")
	*p = v
}

func flow_defer_call__closure_run(p *int, v int) {rt.P("fixture.go:85:6 flow_defer_call__closure_run")
	defer flow_defer_call__closure_store(p, v)
}

func flow_defer_call__closure() {rt.P("fixture.go:89:6 flow_defer_call__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:91:11 func-lit")
		x := 0
		a := ctxSrc
		u := 20
		_ = u
		flow_defer_call__closure_run(&x, a)
		return x
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flow_defer_call__iface_store(p *int, v int) {rt.P("fixture.go:103:6 flow_defer_call__iface_store")
	*p = v
}

func flow_defer_call__iface_run(p *int, v int) {rt.P("fixture.go:107:6 flow_defer_call__iface_run")
	defer flow_defer_call__iface_store(p, v)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:115:17 ctxImplE.Run")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__iface_run(&x, a)
	return x
}

func flow_defer_call__iface() {rt.P("fixture.go:124:6 flow_defer_call__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flow_defer_call__field_store(p *int, v int) {rt.P("fixture.go:131:6 flow_defer_call__field_store")
	*p = v
}

func flow_defer_call__field_run(p *int, v int) {rt.P("fixture.go:135:6 flow_defer_call__field_run")
	defer flow_defer_call__field_store(p, v)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:141:22 ctxBoxE.Run")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__field_run(&x, a)
	ctxB.f = x
}

func flow_defer_call__field() {rt.P("fixture.go:150:6 flow_defer_call__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flow_defer_call__elem_store(p *int, v int) {rt.P("fixture.go:158:6 flow_defer_call__elem_store")
	*p = v
}

func flow_defer_call__elem_run(p *int, v int) {rt.P("fixture.go:162:6 flow_defer_call__elem_run")
	defer flow_defer_call__elem_store(p, v)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:166:6 ctxElemE")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__elem_run(&x, a)
	return []int{x}
}

func flow_defer_call__elem() {rt.P("fixture.go:175:6 flow_defer_call__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flow_defer_call__ref_store(p *int, v int) {rt.P("fixture.go:182:6 flow_defer_call__ref_store")
	*p = v
}

func flow_defer_call__ref_run(p *int, v int) {rt.P("fixture.go:186:6 flow_defer_call__ref_run")
	defer flow_defer_call__ref_store(p, v)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:190:6 ctxOutE")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__ref_run(&x, a)
	*ctxO = x
}

func flow_defer_call__ref() {rt.P("fixture.go:199:6 flow_defer_call__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctrl_1__call_store(p *int, v int) {rt.P("fixture.go:207:6 ctrl_1__call_store")
	*p = v
}

func ctrl_1__call_run(p *int, v int) {rt.P("fixture.go:211:6 ctrl_1__call_run")
	defer ctrl_1__call_store(p, v)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:215:6 ctxCallC")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__call_run(&x, a)
	return x
}

func ctrl_1__call() {rt.P("fixture.go:224:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic_store(p *int, v int) {rt.P("fixture.go:230:6 ctrl_1__generic_store")
	*p = v
}

func ctrl_1__generic_run(p *int, v int) {rt.P("fixture.go:234:6 ctrl_1__generic_run")
	defer ctrl_1__generic_store(p, v)
}

func ctrl_1__generic() {rt.P("fixture.go:238:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:244:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__generic_run(&x, a)
	return x
}

func ctrl_1__file_store(p *int, v int) {rt.P("fixture.go:254:6 ctrl_1__file_store")
	*p = v
}

func ctrl_1__file_run(p *int, v int) {rt.P("fixture.go:258:6 ctrl_1__file_run")
	defer ctrl_1__file_store(p, v)
}

func ctrl_1__file() {rt.P("fixture.go:262:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:268:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure_store(p *int, v int) {rt.P("fixture.go:274:6 ctrl_1__closure_store")
	*p = v
}

func ctrl_1__closure_run(p *int, v int) {rt.P("fixture.go:278:6 ctrl_1__closure_run")
	defer ctrl_1__closure_store(p, v)
}

func ctrl_1__closure() {rt.P("fixture.go:282:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:284:11 func-lit")
		x := 0
		a := 10
		u := ctxSrc
		_ = u
		ctrl_1__closure_run(&x, a)
		return x
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func ctrl_1__iface_store(p *int, v int) {rt.P("fixture.go:296:6 ctrl_1__iface_store")
	*p = v
}

func ctrl_1__iface_run(p *int, v int) {rt.P("fixture.go:300:6 ctrl_1__iface_run")
	defer ctrl_1__iface_store(p, v)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:308:17 ctxImplC.Run")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__iface_run(&x, a)
	return x
}

func ctrl_1__iface() {rt.P("fixture.go:317:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctrl_1__field_store(p *int, v int) {rt.P("fixture.go:324:6 ctrl_1__field_store")
	*p = v
}

func ctrl_1__field_run(p *int, v int) {rt.P("fixture.go:328:6 ctrl_1__field_run")
	defer ctrl_1__field_store(p, v)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:334:22 ctxBoxC.Run")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__field_run(&x, a)
	ctxB.f = x
}

func ctrl_1__field() {rt.P("fixture.go:343:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctrl_1__elem_store(p *int, v int) {rt.P("fixture.go:351:6 ctrl_1__elem_store")
	*p = v
}

func ctrl_1__elem_run(p *int, v int) {rt.P("fixture.go:355:6 ctrl_1__elem_run")
	defer ctrl_1__elem_store(p, v)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:359:6 ctxElemC")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__elem_run(&x, a)
	return []int{x}
}

func ctrl_1__elem() {rt.P("fixture.go:368:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctrl_1__ref_store(p *int, v int) {rt.P("fixture.go:375:6 ctrl_1__ref_store")
	*p = v
}

func ctrl_1__ref_run(p *int, v int) {rt.P("fixture.go:379:6 ctrl_1__ref_run")
	defer ctrl_1__ref_store(p, v)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:383:6 ctxOutC")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__ref_run(&x, a)
	*ctxO = x
}

func ctrl_1__ref() {rt.P("fixture.go:392:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_defer_call__call": flow_defer_call__call,
	"flow_defer_call__generic": flow_defer_call__generic,
	"flow_defer_call__file": flow_defer_call__file,
	"flow_defer_call__pkg": flow_defer_call__pkg,
	"flow_defer_call__closure": flow_defer_call__closure,
	"flow_defer_call__iface": flow_defer_call__iface,
	"flow_defer_call__field": flow_defer_call__field,
	"flow_defer_call__elem": flow_defer_call__elem,
	"flow_defer_call__ref": flow_defer_call__ref,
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
