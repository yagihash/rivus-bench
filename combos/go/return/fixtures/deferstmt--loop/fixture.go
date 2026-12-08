package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/deferstmt--loop/carrier"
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

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:24:6 ctxCallE")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__call_loop(&x, [2]int{a, b})
	return x
}

func flow_defer_lifo__call() {rt.P("fixture.go:32:6 flow_defer_lifo__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_defer_lifo__generic_store(p *int, v int) {rt.P("fixture.go:38:6 flow_defer_lifo__generic_store")
	*p = v
}

func flow_defer_lifo__generic_loop(p *int, xs [2]int) {rt.P("fixture.go:42:6 flow_defer_lifo__generic_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__generic_store(p, xs[i])
	}
}

func flow_defer_lifo__generic() {rt.P("fixture.go:48:6 flow_defer_lifo__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:54:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__generic_loop(&x, [2]int{a, b})
	return x
}

func flow_defer_lifo__file_store(p *int, v int) {rt.P("fixture.go:63:6 flow_defer_lifo__file_store")
	*p = v
}

func flow_defer_lifo__file_loop(p *int, xs [2]int) {rt.P("fixture.go:67:6 flow_defer_lifo__file_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__file_store(p, xs[i])
	}
}

func flow_defer_lifo__file() {rt.P("fixture.go:73:6 flow_defer_lifo__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_defer_lifo__pkg() {rt.P("fixture.go:79:6 flow_defer_lifo__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_defer_lifo__closure_store(p *int, v int) {rt.P("fixture.go:85:6 flow_defer_lifo__closure_store")
	*p = v
}

func flow_defer_lifo__closure_loop(p *int, xs [2]int) {rt.P("fixture.go:89:6 flow_defer_lifo__closure_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__closure_store(p, xs[i])
	}
}

func flow_defer_lifo__closure() {rt.P("fixture.go:95:6 flow_defer_lifo__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:97:11 func-lit")
		x := 0
		a := ctxSrc
		b := 20
		flow_defer_lifo__closure_loop(&x, [2]int{a, b})
		return x
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flow_defer_lifo__iface_store(p *int, v int) {rt.P("fixture.go:108:6 flow_defer_lifo__iface_store")
	*p = v
}

func flow_defer_lifo__iface_loop(p *int, xs [2]int) {rt.P("fixture.go:112:6 flow_defer_lifo__iface_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__iface_store(p, xs[i])
	}
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:122:17 ctxImplE.Run")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__iface_loop(&x, [2]int{a, b})
	return x
}

func flow_defer_lifo__iface() {rt.P("fixture.go:130:6 flow_defer_lifo__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flow_defer_lifo__field_store(p *int, v int) {rt.P("fixture.go:137:6 flow_defer_lifo__field_store")
	*p = v
}

func flow_defer_lifo__field_loop(p *int, xs [2]int) {rt.P("fixture.go:141:6 flow_defer_lifo__field_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__field_store(p, xs[i])
	}
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:149:22 ctxBoxE.Run")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__field_loop(&x, [2]int{a, b})
	ctxB.f = x
}

func flow_defer_lifo__field() {rt.P("fixture.go:157:6 flow_defer_lifo__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flow_defer_lifo__elem_store(p *int, v int) {rt.P("fixture.go:165:6 flow_defer_lifo__elem_store")
	*p = v
}

func flow_defer_lifo__elem_loop(p *int, xs [2]int) {rt.P("fixture.go:169:6 flow_defer_lifo__elem_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__elem_store(p, xs[i])
	}
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:175:6 ctxElemE")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__elem_loop(&x, [2]int{a, b})
	return []int{x}
}

func flow_defer_lifo__elem() {rt.P("fixture.go:183:6 flow_defer_lifo__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flow_defer_lifo__ref_store(p *int, v int) {rt.P("fixture.go:190:6 flow_defer_lifo__ref_store")
	*p = v
}

func flow_defer_lifo__ref_loop(p *int, xs [2]int) {rt.P("fixture.go:194:6 flow_defer_lifo__ref_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__ref_store(p, xs[i])
	}
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:200:6 ctxOutE")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__ref_loop(&x, [2]int{a, b})
	*ctxO = x
}

func flow_defer_lifo__ref() {rt.P("fixture.go:208:6 flow_defer_lifo__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctrl_1__call_store(p *int, v int) {rt.P("fixture.go:216:6 ctrl_1__call_store")
	*p = v
}

func ctrl_1__call_loop(p *int, xs [2]int) {rt.P("fixture.go:220:6 ctrl_1__call_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__call_store(p, xs[i])
	}
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:226:6 ctxCallC")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__call_loop(&x, [2]int{a, b})
	return x
}

func ctrl_1__call() {rt.P("fixture.go:234:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic_store(p *int, v int) {rt.P("fixture.go:240:6 ctrl_1__generic_store")
	*p = v
}

func ctrl_1__generic_loop(p *int, xs [2]int) {rt.P("fixture.go:244:6 ctrl_1__generic_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__generic_store(p, xs[i])
	}
}

func ctrl_1__generic() {rt.P("fixture.go:250:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:256:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__generic_loop(&x, [2]int{a, b})
	return x
}

func ctrl_1__file_store(p *int, v int) {rt.P("fixture.go:265:6 ctrl_1__file_store")
	*p = v
}

func ctrl_1__file_loop(p *int, xs [2]int) {rt.P("fixture.go:269:6 ctrl_1__file_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__file_store(p, xs[i])
	}
}

func ctrl_1__file() {rt.P("fixture.go:275:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:281:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure_store(p *int, v int) {rt.P("fixture.go:287:6 ctrl_1__closure_store")
	*p = v
}

func ctrl_1__closure_loop(p *int, xs [2]int) {rt.P("fixture.go:291:6 ctrl_1__closure_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__closure_store(p, xs[i])
	}
}

func ctrl_1__closure() {rt.P("fixture.go:297:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:299:11 func-lit")
		x := 0
		a := 10
		b := ctxSrc
		ctrl_1__closure_loop(&x, [2]int{a, b})
		return x
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func ctrl_1__iface_store(p *int, v int) {rt.P("fixture.go:310:6 ctrl_1__iface_store")
	*p = v
}

func ctrl_1__iface_loop(p *int, xs [2]int) {rt.P("fixture.go:314:6 ctrl_1__iface_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__iface_store(p, xs[i])
	}
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:324:17 ctxImplC.Run")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__iface_loop(&x, [2]int{a, b})
	return x
}

func ctrl_1__iface() {rt.P("fixture.go:332:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctrl_1__field_store(p *int, v int) {rt.P("fixture.go:339:6 ctrl_1__field_store")
	*p = v
}

func ctrl_1__field_loop(p *int, xs [2]int) {rt.P("fixture.go:343:6 ctrl_1__field_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__field_store(p, xs[i])
	}
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:351:22 ctxBoxC.Run")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__field_loop(&x, [2]int{a, b})
	ctxB.f = x
}

func ctrl_1__field() {rt.P("fixture.go:359:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctrl_1__elem_store(p *int, v int) {rt.P("fixture.go:367:6 ctrl_1__elem_store")
	*p = v
}

func ctrl_1__elem_loop(p *int, xs [2]int) {rt.P("fixture.go:371:6 ctrl_1__elem_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__elem_store(p, xs[i])
	}
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:377:6 ctxElemC")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__elem_loop(&x, [2]int{a, b})
	return []int{x}
}

func ctrl_1__elem() {rt.P("fixture.go:385:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctrl_1__ref_store(p *int, v int) {rt.P("fixture.go:392:6 ctrl_1__ref_store")
	*p = v
}

func ctrl_1__ref_loop(p *int, xs [2]int) {rt.P("fixture.go:396:6 ctrl_1__ref_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__ref_store(p, xs[i])
	}
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:402:6 ctxOutC")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__ref_loop(&x, [2]int{a, b})
	*ctxO = x
}

func ctrl_1__ref() {rt.P("fixture.go:410:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
