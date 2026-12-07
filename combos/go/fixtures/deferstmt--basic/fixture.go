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

func ctxCallE(ctxSrc int) {rt.P("fixture.go:21:6 ctxCallE")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__call_run(&x, a)
	sink(x)
}

func flow_defer_call__call() {rt.P("fixture.go:30:6 flow_defer_call__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_defer_call__generic_store(p *int, v int) {rt.P("fixture.go:35:6 flow_defer_call__generic_store")
	*p = v
}

func flow_defer_call__generic_run(p *int, v int) {rt.P("fixture.go:39:6 flow_defer_call__generic_run")
	defer flow_defer_call__generic_store(p, v)
}

func flow_defer_call__generic() {rt.P("fixture.go:43:6 flow_defer_call__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:48:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__generic_run(&x, a)
	sink(x)
}

func flow_defer_call__closure_store(p *int, v int) {rt.P("fixture.go:58:6 flow_defer_call__closure_store")
	*p = v
}

func flow_defer_call__closure_run(p *int, v int) {rt.P("fixture.go:62:6 flow_defer_call__closure_run")
	defer flow_defer_call__closure_store(p, v)
}

func flow_defer_call__closure() {rt.P("fixture.go:66:6 flow_defer_call__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:68:11 func-lit")
		x := 0
		a := ctxSrc
		u := 20
		_ = u
		flow_defer_call__closure_run(&x, a)
		sink(x)
	}
	ctxCl()
}

func flow_defer_call__iface_store(p *int, v int) {rt.P("fixture.go:79:6 flow_defer_call__iface_store")
	*p = v
}

func flow_defer_call__iface_run(p *int, v int) {rt.P("fixture.go:83:6 flow_defer_call__iface_run")
	defer flow_defer_call__iface_store(p, v)
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:91:17 ctxImplE.Run")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__iface_run(&x, a)
	sink(x)
}

func flow_defer_call__iface() {rt.P("fixture.go:100:6 flow_defer_call__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flow_defer_call__field_store(p *int, v int) {rt.P("fixture.go:106:6 flow_defer_call__field_store")
	*p = v
}

func flow_defer_call__field_run(p *int, v int) {rt.P("fixture.go:110:6 flow_defer_call__field_run")
	defer flow_defer_call__field_store(p, v)
}

type ctxBoxE struct{ f int }

func flow_defer_call__field() {rt.P("fixture.go:116:6 flow_defer_call__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__field_run(&x, a)
	sink(x)
}

func flow_defer_call__elem_store(p *int, v int) {rt.P("fixture.go:129:6 flow_defer_call__elem_store")
	*p = v
}

func flow_defer_call__elem_run(p *int, v int) {rt.P("fixture.go:133:6 flow_defer_call__elem_run")
	defer flow_defer_call__elem_store(p, v)
}

func flow_defer_call__elem() {rt.P("fixture.go:137:6 flow_defer_call__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__elem_run(&x, a)
	sink(x)
}

func flow_defer_call__ref_store(p *int, v int) {rt.P("fixture.go:149:6 flow_defer_call__ref_store")
	*p = v
}

func flow_defer_call__ref_run(p *int, v int) {rt.P("fixture.go:153:6 flow_defer_call__ref_run")
	defer flow_defer_call__ref_store(p, v)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:157:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_defer_call__ref() {rt.P("fixture.go:161:6 flow_defer_call__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__ref_run(&x, a)
	sink(x)
}

func ctrl_1__call_store(p *int, v int) {rt.P("fixture.go:174:6 ctrl_1__call_store")
	*p = v
}

func ctrl_1__call_run(p *int, v int) {rt.P("fixture.go:178:6 ctrl_1__call_run")
	defer ctrl_1__call_store(p, v)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:182:6 ctxCallC")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__call_run(&x, a)
	sink(x)
}

func ctrl_1__call() {rt.P("fixture.go:191:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic_store(p *int, v int) {rt.P("fixture.go:196:6 ctrl_1__generic_store")
	*p = v
}

func ctrl_1__generic_run(p *int, v int) {rt.P("fixture.go:200:6 ctrl_1__generic_run")
	defer ctrl_1__generic_store(p, v)
}

func ctrl_1__generic() {rt.P("fixture.go:204:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:209:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__generic_run(&x, a)
	sink(x)
}

func ctrl_1__closure_store(p *int, v int) {rt.P("fixture.go:219:6 ctrl_1__closure_store")
	*p = v
}

func ctrl_1__closure_run(p *int, v int) {rt.P("fixture.go:223:6 ctrl_1__closure_run")
	defer ctrl_1__closure_store(p, v)
}

func ctrl_1__closure() {rt.P("fixture.go:227:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:229:11 func-lit")
		x := 0
		a := 10
		u := ctxSrc
		_ = u
		ctrl_1__closure_run(&x, a)
		sink(x)
	}
	ctxCl()
}

func ctrl_1__iface_store(p *int, v int) {rt.P("fixture.go:240:6 ctrl_1__iface_store")
	*p = v
}

func ctrl_1__iface_run(p *int, v int) {rt.P("fixture.go:244:6 ctrl_1__iface_run")
	defer ctrl_1__iface_store(p, v)
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:252:17 ctxImplC.Run")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__iface_run(&x, a)
	sink(x)
}

func ctrl_1__iface() {rt.P("fixture.go:261:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func ctrl_1__field_store(p *int, v int) {rt.P("fixture.go:267:6 ctrl_1__field_store")
	*p = v
}

func ctrl_1__field_run(p *int, v int) {rt.P("fixture.go:271:6 ctrl_1__field_run")
	defer ctrl_1__field_store(p, v)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:277:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__field_run(&x, a)
	sink(x)
}

func ctrl_1__elem_store(p *int, v int) {rt.P("fixture.go:290:6 ctrl_1__elem_store")
	*p = v
}

func ctrl_1__elem_run(p *int, v int) {rt.P("fixture.go:294:6 ctrl_1__elem_run")
	defer ctrl_1__elem_store(p, v)
}

func ctrl_1__elem() {rt.P("fixture.go:298:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__elem_run(&x, a)
	sink(x)
}

func ctrl_1__ref_store(p *int, v int) {rt.P("fixture.go:310:6 ctrl_1__ref_store")
	*p = v
}

func ctrl_1__ref_run(p *int, v int) {rt.P("fixture.go:314:6 ctrl_1__ref_run")
	defer ctrl_1__ref_store(p, v)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:318:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:322:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__ref_run(&x, a)
	sink(x)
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
