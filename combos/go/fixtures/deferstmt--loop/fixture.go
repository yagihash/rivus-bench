package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/deferstmt--loop/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_defer_lifo__call_store(p *int, v int) {rt.P("fixture.go:14:6 flow_defer_lifo__call_store")
	*p = v
}

func flow_defer_lifo__call_loop(p *int, xs [2]int) {rt.P("fixture.go:18:6 flow_defer_lifo__call_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__call_store(p, xs[i])
	}
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:24:6 ctxCallE")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__call_loop(&x, [2]int{a, b})
	sink(x)
}

func flow_defer_lifo__call() {rt.P("fixture.go:32:6 flow_defer_lifo__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_defer_lifo__generic_store(p *int, v int) {rt.P("fixture.go:37:6 flow_defer_lifo__generic_store")
	*p = v
}

func flow_defer_lifo__generic_loop(p *int, xs [2]int) {rt.P("fixture.go:41:6 flow_defer_lifo__generic_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__generic_store(p, xs[i])
	}
}

func flow_defer_lifo__generic() {rt.P("fixture.go:47:6 flow_defer_lifo__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:52:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__generic_loop(&x, [2]int{a, b})
	sink(x)
}

func flow_defer_lifo__file_store(p *int, v int) {rt.P("fixture.go:61:6 flow_defer_lifo__file_store")
	*p = v
}

func flow_defer_lifo__file_loop(p *int, xs [2]int) {rt.P("fixture.go:65:6 flow_defer_lifo__file_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__file_store(p, xs[i])
	}
}

func flow_defer_lifo__file() {rt.P("fixture.go:71:6 flow_defer_lifo__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_defer_lifo__pkg() {rt.P("fixture.go:76:6 flow_defer_lifo__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_defer_lifo__closure_store(p *int, v int) {rt.P("fixture.go:81:6 flow_defer_lifo__closure_store")
	*p = v
}

func flow_defer_lifo__closure_loop(p *int, xs [2]int) {rt.P("fixture.go:85:6 flow_defer_lifo__closure_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__closure_store(p, xs[i])
	}
}

func flow_defer_lifo__closure() {rt.P("fixture.go:91:6 flow_defer_lifo__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:93:11 func-lit")
		x := 0
		a := ctxSrc
		b := 20
		flow_defer_lifo__closure_loop(&x, [2]int{a, b})
		sink(x)
	}
	ctxCl()
}

func flow_defer_lifo__iface_store(p *int, v int) {rt.P("fixture.go:103:6 flow_defer_lifo__iface_store")
	*p = v
}

func flow_defer_lifo__iface_loop(p *int, xs [2]int) {rt.P("fixture.go:107:6 flow_defer_lifo__iface_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__iface_store(p, xs[i])
	}
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:117:17 ctxImplE.Run")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__iface_loop(&x, [2]int{a, b})
	sink(x)
}

func flow_defer_lifo__iface() {rt.P("fixture.go:125:6 flow_defer_lifo__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flow_defer_lifo__field_store(p *int, v int) {rt.P("fixture.go:131:6 flow_defer_lifo__field_store")
	*p = v
}

func flow_defer_lifo__field_loop(p *int, xs [2]int) {rt.P("fixture.go:135:6 flow_defer_lifo__field_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__field_store(p, xs[i])
	}
}

type ctxBoxE struct{ f int }

func flow_defer_lifo__field() {rt.P("fixture.go:143:6 flow_defer_lifo__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__field_loop(&x, [2]int{a, b})
	sink(x)
}

func flow_defer_lifo__elem_store(p *int, v int) {rt.P("fixture.go:155:6 flow_defer_lifo__elem_store")
	*p = v
}

func flow_defer_lifo__elem_loop(p *int, xs [2]int) {rt.P("fixture.go:159:6 flow_defer_lifo__elem_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__elem_store(p, xs[i])
	}
}

func flow_defer_lifo__elem() {rt.P("fixture.go:165:6 flow_defer_lifo__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__elem_loop(&x, [2]int{a, b})
	sink(x)
}

func flow_defer_lifo__ref_store(p *int, v int) {rt.P("fixture.go:176:6 flow_defer_lifo__ref_store")
	*p = v
}

func flow_defer_lifo__ref_loop(p *int, xs [2]int) {rt.P("fixture.go:180:6 flow_defer_lifo__ref_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__ref_store(p, xs[i])
	}
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:186:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_defer_lifo__ref() {rt.P("fixture.go:190:6 flow_defer_lifo__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__ref_loop(&x, [2]int{a, b})
	sink(x)
}

func ctrl_1__call_store(p *int, v int) {rt.P("fixture.go:202:6 ctrl_1__call_store")
	*p = v
}

func ctrl_1__call_loop(p *int, xs [2]int) {rt.P("fixture.go:206:6 ctrl_1__call_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__call_store(p, xs[i])
	}
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:212:6 ctxCallC")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__call_loop(&x, [2]int{a, b})
	sink(x)
}

func ctrl_1__call() {rt.P("fixture.go:220:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic_store(p *int, v int) {rt.P("fixture.go:225:6 ctrl_1__generic_store")
	*p = v
}

func ctrl_1__generic_loop(p *int, xs [2]int) {rt.P("fixture.go:229:6 ctrl_1__generic_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__generic_store(p, xs[i])
	}
}

func ctrl_1__generic() {rt.P("fixture.go:235:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:240:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__generic_loop(&x, [2]int{a, b})
	sink(x)
}

func ctrl_1__file_store(p *int, v int) {rt.P("fixture.go:249:6 ctrl_1__file_store")
	*p = v
}

func ctrl_1__file_loop(p *int, xs [2]int) {rt.P("fixture.go:253:6 ctrl_1__file_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__file_store(p, xs[i])
	}
}

func ctrl_1__file() {rt.P("fixture.go:259:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:264:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure_store(p *int, v int) {rt.P("fixture.go:269:6 ctrl_1__closure_store")
	*p = v
}

func ctrl_1__closure_loop(p *int, xs [2]int) {rt.P("fixture.go:273:6 ctrl_1__closure_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__closure_store(p, xs[i])
	}
}

func ctrl_1__closure() {rt.P("fixture.go:279:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:281:11 func-lit")
		x := 0
		a := 10
		b := ctxSrc
		ctrl_1__closure_loop(&x, [2]int{a, b})
		sink(x)
	}
	ctxCl()
}

func ctrl_1__iface_store(p *int, v int) {rt.P("fixture.go:291:6 ctrl_1__iface_store")
	*p = v
}

func ctrl_1__iface_loop(p *int, xs [2]int) {rt.P("fixture.go:295:6 ctrl_1__iface_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__iface_store(p, xs[i])
	}
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:305:17 ctxImplC.Run")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__iface_loop(&x, [2]int{a, b})
	sink(x)
}

func ctrl_1__iface() {rt.P("fixture.go:313:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func ctrl_1__field_store(p *int, v int) {rt.P("fixture.go:319:6 ctrl_1__field_store")
	*p = v
}

func ctrl_1__field_loop(p *int, xs [2]int) {rt.P("fixture.go:323:6 ctrl_1__field_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__field_store(p, xs[i])
	}
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:331:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__field_loop(&x, [2]int{a, b})
	sink(x)
}

func ctrl_1__elem_store(p *int, v int) {rt.P("fixture.go:343:6 ctrl_1__elem_store")
	*p = v
}

func ctrl_1__elem_loop(p *int, xs [2]int) {rt.P("fixture.go:347:6 ctrl_1__elem_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__elem_store(p, xs[i])
	}
}

func ctrl_1__elem() {rt.P("fixture.go:353:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__elem_loop(&x, [2]int{a, b})
	sink(x)
}

func ctrl_1__ref_store(p *int, v int) {rt.P("fixture.go:364:6 ctrl_1__ref_store")
	*p = v
}

func ctrl_1__ref_loop(p *int, xs [2]int) {rt.P("fixture.go:368:6 ctrl_1__ref_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__ref_store(p, xs[i])
	}
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:374:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:378:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__ref_loop(&x, [2]int{a, b})
	sink(x)
}

var flowVariants = map[string]func(){
	"flow_defer_lifo__call": flow_defer_lifo__call,
	"flow_defer_lifo__generic": flow_defer_lifo__generic,
	"flow_defer_lifo__file": flow_defer_lifo__file,
	"flow_defer_lifo__pkg": flow_defer_lifo__pkg,
	"flow_defer_lifo__closure": flow_defer_lifo__closure,
	"flow_defer_lifo__iface": flow_defer_lifo__iface,
	"flow_defer_lifo__field": flow_defer_lifo__field,
	"flow_defer_lifo__elem": flow_defer_lifo__elem,
	"flow_defer_lifo__ref": flow_defer_lifo__ref,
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
