package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/deferstmt--basic/carrier"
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

func ctxCallE(ctxSrc int) {rt.P("fixture.go:22:6 ctxCallE")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__call_run(&x, a)
	sink(x)
}

func flow_defer_call__call() {rt.P("fixture.go:31:6 flow_defer_call__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_defer_call__generic_store(p *int, v int) {rt.P("fixture.go:36:6 flow_defer_call__generic_store")
	*p = v
}

func flow_defer_call__generic_run(p *int, v int) {rt.P("fixture.go:40:6 flow_defer_call__generic_run")
	defer flow_defer_call__generic_store(p, v)
}

func flow_defer_call__generic() {rt.P("fixture.go:44:6 flow_defer_call__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:49:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__generic_run(&x, a)
	sink(x)
}

func flow_defer_call__file_store(p *int, v int) {rt.P("fixture.go:59:6 flow_defer_call__file_store")
	*p = v
}

func flow_defer_call__file_run(p *int, v int) {rt.P("fixture.go:63:6 flow_defer_call__file_run")
	defer flow_defer_call__file_store(p, v)
}

func flow_defer_call__file() {rt.P("fixture.go:67:6 flow_defer_call__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_defer_call__pkg() {rt.P("fixture.go:72:6 flow_defer_call__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_defer_call__closure_store(p *int, v int) {rt.P("fixture.go:77:6 flow_defer_call__closure_store")
	*p = v
}

func flow_defer_call__closure_run(p *int, v int) {rt.P("fixture.go:81:6 flow_defer_call__closure_run")
	defer flow_defer_call__closure_store(p, v)
}

func flow_defer_call__closure() {rt.P("fixture.go:85:6 flow_defer_call__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:87:11 func-lit")
		x := 0
		a := ctxSrc
		u := 20
		_ = u
		flow_defer_call__closure_run(&x, a)
		sink(x)
	}
	ctxCl()
}

func flow_defer_call__iface_store(p *int, v int) {rt.P("fixture.go:98:6 flow_defer_call__iface_store")
	*p = v
}

func flow_defer_call__iface_run(p *int, v int) {rt.P("fixture.go:102:6 flow_defer_call__iface_run")
	defer flow_defer_call__iface_store(p, v)
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:110:17 ctxImplE.Run")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_defer_call__iface_run(&x, a)
	sink(x)
}

func flow_defer_call__iface() {rt.P("fixture.go:119:6 flow_defer_call__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flow_defer_call__field_store(p *int, v int) {rt.P("fixture.go:125:6 flow_defer_call__field_store")
	*p = v
}

func flow_defer_call__field_run(p *int, v int) {rt.P("fixture.go:129:6 flow_defer_call__field_run")
	defer flow_defer_call__field_store(p, v)
}

type ctxBoxE struct{ f int }

func flow_defer_call__field() {rt.P("fixture.go:135:6 flow_defer_call__field")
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

func flow_defer_call__elem_store(p *int, v int) {rt.P("fixture.go:148:6 flow_defer_call__elem_store")
	*p = v
}

func flow_defer_call__elem_run(p *int, v int) {rt.P("fixture.go:152:6 flow_defer_call__elem_run")
	defer flow_defer_call__elem_store(p, v)
}

func flow_defer_call__elem() {rt.P("fixture.go:156:6 flow_defer_call__elem")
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

func flow_defer_call__ref_store(p *int, v int) {rt.P("fixture.go:168:6 flow_defer_call__ref_store")
	*p = v
}

func flow_defer_call__ref_run(p *int, v int) {rt.P("fixture.go:172:6 flow_defer_call__ref_run")
	defer flow_defer_call__ref_store(p, v)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:176:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_defer_call__ref() {rt.P("fixture.go:180:6 flow_defer_call__ref")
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

func ctrl_1__call_store(p *int, v int) {rt.P("fixture.go:193:6 ctrl_1__call_store")
	*p = v
}

func ctrl_1__call_run(p *int, v int) {rt.P("fixture.go:197:6 ctrl_1__call_run")
	defer ctrl_1__call_store(p, v)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:201:6 ctxCallC")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__call_run(&x, a)
	sink(x)
}

func ctrl_1__call() {rt.P("fixture.go:210:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic_store(p *int, v int) {rt.P("fixture.go:215:6 ctrl_1__generic_store")
	*p = v
}

func ctrl_1__generic_run(p *int, v int) {rt.P("fixture.go:219:6 ctrl_1__generic_run")
	defer ctrl_1__generic_store(p, v)
}

func ctrl_1__generic() {rt.P("fixture.go:223:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:228:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__generic_run(&x, a)
	sink(x)
}

func ctrl_1__file_store(p *int, v int) {rt.P("fixture.go:238:6 ctrl_1__file_store")
	*p = v
}

func ctrl_1__file_run(p *int, v int) {rt.P("fixture.go:242:6 ctrl_1__file_run")
	defer ctrl_1__file_store(p, v)
}

func ctrl_1__file() {rt.P("fixture.go:246:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:251:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure_store(p *int, v int) {rt.P("fixture.go:256:6 ctrl_1__closure_store")
	*p = v
}

func ctrl_1__closure_run(p *int, v int) {rt.P("fixture.go:260:6 ctrl_1__closure_run")
	defer ctrl_1__closure_store(p, v)
}

func ctrl_1__closure() {rt.P("fixture.go:264:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:266:11 func-lit")
		x := 0
		a := 10
		u := ctxSrc
		_ = u
		ctrl_1__closure_run(&x, a)
		sink(x)
	}
	ctxCl()
}

func ctrl_1__iface_store(p *int, v int) {rt.P("fixture.go:277:6 ctrl_1__iface_store")
	*p = v
}

func ctrl_1__iface_run(p *int, v int) {rt.P("fixture.go:281:6 ctrl_1__iface_run")
	defer ctrl_1__iface_store(p, v)
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:289:17 ctxImplC.Run")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__iface_run(&x, a)
	sink(x)
}

func ctrl_1__iface() {rt.P("fixture.go:298:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func ctrl_1__field_store(p *int, v int) {rt.P("fixture.go:304:6 ctrl_1__field_store")
	*p = v
}

func ctrl_1__field_run(p *int, v int) {rt.P("fixture.go:308:6 ctrl_1__field_run")
	defer ctrl_1__field_store(p, v)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:314:6 ctrl_1__field")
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

func ctrl_1__elem_store(p *int, v int) {rt.P("fixture.go:327:6 ctrl_1__elem_store")
	*p = v
}

func ctrl_1__elem_run(p *int, v int) {rt.P("fixture.go:331:6 ctrl_1__elem_run")
	defer ctrl_1__elem_store(p, v)
}

func ctrl_1__elem() {rt.P("fixture.go:335:6 ctrl_1__elem")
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

func ctrl_1__ref_store(p *int, v int) {rt.P("fixture.go:347:6 ctrl_1__ref_store")
	*p = v
}

func ctrl_1__ref_run(p *int, v int) {rt.P("fixture.go:351:6 ctrl_1__ref_run")
	defer ctrl_1__ref_store(p, v)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:355:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:359:6 ctrl_1__ref")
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
