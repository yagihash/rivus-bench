package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_defer_call__call_store(p *int, v int) {rt.P("fixture.go:13:6 flow_defer_call__call_store")
	*p = v
}

func flow_defer_call__call_run(p *int, v int) {rt.P("fixture.go:17:6 flow_defer_call__call_run")
	defer flow_defer_call__call_store(p, v)
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:21:6 ctxCallE")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__call_run(&x, a)
	return x
}

func flow_defer_call__call() {rt.P("fixture.go:30:6 flow_defer_call__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_defer_call__generic_store(p *int, v int) {rt.P("fixture.go:36:6 flow_defer_call__generic_store")
	*p = v
}

func flow_defer_call__generic_run(p *int, v int) {rt.P("fixture.go:40:6 flow_defer_call__generic_run")
	defer flow_defer_call__generic_store(p, v)
}

func flow_defer_call__generic() {rt.P("fixture.go:44:6 flow_defer_call__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:50:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__generic_run(&x, a)
	return x
}

func flow_defer_call__closure_store(p *int, v int) {rt.P("fixture.go:60:6 flow_defer_call__closure_store")
	*p = v
}

func flow_defer_call__closure_run(p *int, v int) {rt.P("fixture.go:64:6 flow_defer_call__closure_run")
	defer flow_defer_call__closure_store(p, v)
}

func flow_defer_call__closure() {rt.P("fixture.go:68:6 flow_defer_call__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:70:11 func-lit")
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

func flow_defer_call__iface_store(p *int, v int) {rt.P("fixture.go:82:6 flow_defer_call__iface_store")
	*p = v
}

func flow_defer_call__iface_run(p *int, v int) {rt.P("fixture.go:86:6 flow_defer_call__iface_run")
	defer flow_defer_call__iface_store(p, v)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:94:17 ctxImplE.Run")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__iface_run(&x, a)
	return x
}

func flow_defer_call__iface() {rt.P("fixture.go:103:6 flow_defer_call__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flow_defer_call__field_store(p *int, v int) {rt.P("fixture.go:110:6 flow_defer_call__field_store")
	*p = v
}

func flow_defer_call__field_run(p *int, v int) {rt.P("fixture.go:114:6 flow_defer_call__field_run")
	defer flow_defer_call__field_store(p, v)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:120:22 ctxBoxE.Run")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__field_run(&x, a)
	ctxB.f = x
}

func flow_defer_call__field() {rt.P("fixture.go:129:6 flow_defer_call__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flow_defer_call__elem_store(p *int, v int) {rt.P("fixture.go:137:6 flow_defer_call__elem_store")
	*p = v
}

func flow_defer_call__elem_run(p *int, v int) {rt.P("fixture.go:141:6 flow_defer_call__elem_run")
	defer flow_defer_call__elem_store(p, v)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:145:6 ctxElemE")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__elem_run(&x, a)
	return []int{x}
}

func flow_defer_call__elem() {rt.P("fixture.go:154:6 flow_defer_call__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flow_defer_call__ref_store(p *int, v int) {rt.P("fixture.go:161:6 flow_defer_call__ref_store")
	*p = v
}

func flow_defer_call__ref_run(p *int, v int) {rt.P("fixture.go:165:6 flow_defer_call__ref_run")
	defer flow_defer_call__ref_store(p, v)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:169:6 ctxOutE")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__ref_run(&x, a)
	*ctxO = x
}

func flow_defer_call__ref() {rt.P("fixture.go:178:6 flow_defer_call__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctrl_1__call_store(p *int, v int) {rt.P("fixture.go:186:6 ctrl_1__call_store")
	*p = v
}

func ctrl_1__call_run(p *int, v int) {rt.P("fixture.go:190:6 ctrl_1__call_run")
	defer ctrl_1__call_store(p, v)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:194:6 ctxCallC")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__call_run(&x, a)
	return x
}

func ctrl_1__call() {rt.P("fixture.go:203:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic_store(p *int, v int) {rt.P("fixture.go:209:6 ctrl_1__generic_store")
	*p = v
}

func ctrl_1__generic_run(p *int, v int) {rt.P("fixture.go:213:6 ctrl_1__generic_run")
	defer ctrl_1__generic_store(p, v)
}

func ctrl_1__generic() {rt.P("fixture.go:217:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:223:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__generic_run(&x, a)
	return x
}

func ctrl_1__closure_store(p *int, v int) {rt.P("fixture.go:233:6 ctrl_1__closure_store")
	*p = v
}

func ctrl_1__closure_run(p *int, v int) {rt.P("fixture.go:237:6 ctrl_1__closure_run")
	defer ctrl_1__closure_store(p, v)
}

func ctrl_1__closure() {rt.P("fixture.go:241:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:243:11 func-lit")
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

func ctrl_1__iface_store(p *int, v int) {rt.P("fixture.go:255:6 ctrl_1__iface_store")
	*p = v
}

func ctrl_1__iface_run(p *int, v int) {rt.P("fixture.go:259:6 ctrl_1__iface_run")
	defer ctrl_1__iface_store(p, v)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:267:17 ctxImplC.Run")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__iface_run(&x, a)
	return x
}

func ctrl_1__iface() {rt.P("fixture.go:276:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctrl_1__field_store(p *int, v int) {rt.P("fixture.go:283:6 ctrl_1__field_store")
	*p = v
}

func ctrl_1__field_run(p *int, v int) {rt.P("fixture.go:287:6 ctrl_1__field_run")
	defer ctrl_1__field_store(p, v)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:293:22 ctxBoxC.Run")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__field_run(&x, a)
	ctxB.f = x
}

func ctrl_1__field() {rt.P("fixture.go:302:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctrl_1__elem_store(p *int, v int) {rt.P("fixture.go:310:6 ctrl_1__elem_store")
	*p = v
}

func ctrl_1__elem_run(p *int, v int) {rt.P("fixture.go:314:6 ctrl_1__elem_run")
	defer ctrl_1__elem_store(p, v)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:318:6 ctxElemC")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__elem_run(&x, a)
	return []int{x}
}

func ctrl_1__elem() {rt.P("fixture.go:327:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctrl_1__ref_store(p *int, v int) {rt.P("fixture.go:334:6 ctrl_1__ref_store")
	*p = v
}

func ctrl_1__ref_run(p *int, v int) {rt.P("fixture.go:338:6 ctrl_1__ref_run")
	defer ctrl_1__ref_store(p, v)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:342:6 ctxOutC")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__ref_run(&x, a)
	*ctxO = x
}

func ctrl_1__ref() {rt.P("fixture.go:351:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_defer_call__call": flow_defer_call__call,
	"flow_defer_call__generic": flow_defer_call__generic,
	"flow_defer_call__closure": flow_defer_call__closure,
	"flow_defer_call__iface": flow_defer_call__iface,
	"flow_defer_call__field": flow_defer_call__field,
	"flow_defer_call__elem": flow_defer_call__elem,
	"flow_defer_call__ref": flow_defer_call__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
