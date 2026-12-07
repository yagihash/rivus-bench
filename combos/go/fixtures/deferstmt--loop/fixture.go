package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_defer_lifo__call_store(p *int, v int) {rt.P("fixture.go:13:6 flow_defer_lifo__call_store")
	*p = v
}

func flow_defer_lifo__call_loop(p *int, xs [2]int) {rt.P("fixture.go:17:6 flow_defer_lifo__call_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__call_store(p, xs[i])
	}
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:23:6 ctxCallE")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__call_loop(&x, [2]int{a, b})
	sink(x)
}

func flow_defer_lifo__call() {rt.P("fixture.go:31:6 flow_defer_lifo__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_defer_lifo__generic_store(p *int, v int) {rt.P("fixture.go:36:6 flow_defer_lifo__generic_store")
	*p = v
}

func flow_defer_lifo__generic_loop(p *int, xs [2]int) {rt.P("fixture.go:40:6 flow_defer_lifo__generic_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__generic_store(p, xs[i])
	}
}

func flow_defer_lifo__generic() {rt.P("fixture.go:46:6 flow_defer_lifo__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:51:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__generic_loop(&x, [2]int{a, b})
	sink(x)
}

func flow_defer_lifo__closure_store(p *int, v int) {rt.P("fixture.go:60:6 flow_defer_lifo__closure_store")
	*p = v
}

func flow_defer_lifo__closure_loop(p *int, xs [2]int) {rt.P("fixture.go:64:6 flow_defer_lifo__closure_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__closure_store(p, xs[i])
	}
}

func flow_defer_lifo__closure() {rt.P("fixture.go:70:6 flow_defer_lifo__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:72:11 func-lit")
		x := 0
		a := ctxSrc
		b := 20
		flow_defer_lifo__closure_loop(&x, [2]int{a, b})
		sink(x)
	}
	ctxCl()
}

func flow_defer_lifo__iface_store(p *int, v int) {rt.P("fixture.go:82:6 flow_defer_lifo__iface_store")
	*p = v
}

func flow_defer_lifo__iface_loop(p *int, xs [2]int) {rt.P("fixture.go:86:6 flow_defer_lifo__iface_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__iface_store(p, xs[i])
	}
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:96:17 ctxImplE.Run")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__iface_loop(&x, [2]int{a, b})
	sink(x)
}

func flow_defer_lifo__iface() {rt.P("fixture.go:104:6 flow_defer_lifo__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flow_defer_lifo__field_store(p *int, v int) {rt.P("fixture.go:110:6 flow_defer_lifo__field_store")
	*p = v
}

func flow_defer_lifo__field_loop(p *int, xs [2]int) {rt.P("fixture.go:114:6 flow_defer_lifo__field_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__field_store(p, xs[i])
	}
}

type ctxBoxE struct{ f int }

func flow_defer_lifo__field() {rt.P("fixture.go:122:6 flow_defer_lifo__field")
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

func flow_defer_lifo__elem_store(p *int, v int) {rt.P("fixture.go:134:6 flow_defer_lifo__elem_store")
	*p = v
}

func flow_defer_lifo__elem_loop(p *int, xs [2]int) {rt.P("fixture.go:138:6 flow_defer_lifo__elem_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__elem_store(p, xs[i])
	}
}

func flow_defer_lifo__elem() {rt.P("fixture.go:144:6 flow_defer_lifo__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__elem_loop(&x, [2]int{a, b})
	sink(x)
}

func flow_defer_lifo__ref_store(p *int, v int) {rt.P("fixture.go:155:6 flow_defer_lifo__ref_store")
	*p = v
}

func flow_defer_lifo__ref_loop(p *int, xs [2]int) {rt.P("fixture.go:159:6 flow_defer_lifo__ref_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__ref_store(p, xs[i])
	}
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:165:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_defer_lifo__ref() {rt.P("fixture.go:169:6 flow_defer_lifo__ref")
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

func ctrl_1__call_store(p *int, v int) {rt.P("fixture.go:181:6 ctrl_1__call_store")
	*p = v
}

func ctrl_1__call_loop(p *int, xs [2]int) {rt.P("fixture.go:185:6 ctrl_1__call_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__call_store(p, xs[i])
	}
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:191:6 ctxCallC")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__call_loop(&x, [2]int{a, b})
	sink(x)
}

func ctrl_1__call() {rt.P("fixture.go:199:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic_store(p *int, v int) {rt.P("fixture.go:204:6 ctrl_1__generic_store")
	*p = v
}

func ctrl_1__generic_loop(p *int, xs [2]int) {rt.P("fixture.go:208:6 ctrl_1__generic_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__generic_store(p, xs[i])
	}
}

func ctrl_1__generic() {rt.P("fixture.go:214:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:219:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__generic_loop(&x, [2]int{a, b})
	sink(x)
}

func ctrl_1__closure_store(p *int, v int) {rt.P("fixture.go:228:6 ctrl_1__closure_store")
	*p = v
}

func ctrl_1__closure_loop(p *int, xs [2]int) {rt.P("fixture.go:232:6 ctrl_1__closure_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__closure_store(p, xs[i])
	}
}

func ctrl_1__closure() {rt.P("fixture.go:238:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:240:11 func-lit")
		x := 0
		a := 10
		b := ctxSrc
		ctrl_1__closure_loop(&x, [2]int{a, b})
		sink(x)
	}
	ctxCl()
}

func ctrl_1__iface_store(p *int, v int) {rt.P("fixture.go:250:6 ctrl_1__iface_store")
	*p = v
}

func ctrl_1__iface_loop(p *int, xs [2]int) {rt.P("fixture.go:254:6 ctrl_1__iface_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__iface_store(p, xs[i])
	}
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:264:17 ctxImplC.Run")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__iface_loop(&x, [2]int{a, b})
	sink(x)
}

func ctrl_1__iface() {rt.P("fixture.go:272:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func ctrl_1__field_store(p *int, v int) {rt.P("fixture.go:278:6 ctrl_1__field_store")
	*p = v
}

func ctrl_1__field_loop(p *int, xs [2]int) {rt.P("fixture.go:282:6 ctrl_1__field_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__field_store(p, xs[i])
	}
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:290:6 ctrl_1__field")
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

func ctrl_1__elem_store(p *int, v int) {rt.P("fixture.go:302:6 ctrl_1__elem_store")
	*p = v
}

func ctrl_1__elem_loop(p *int, xs [2]int) {rt.P("fixture.go:306:6 ctrl_1__elem_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__elem_store(p, xs[i])
	}
}

func ctrl_1__elem() {rt.P("fixture.go:312:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__elem_loop(&x, [2]int{a, b})
	sink(x)
}

func ctrl_1__ref_store(p *int, v int) {rt.P("fixture.go:323:6 ctrl_1__ref_store")
	*p = v
}

func ctrl_1__ref_loop(p *int, xs [2]int) {rt.P("fixture.go:327:6 ctrl_1__ref_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__ref_store(p, xs[i])
	}
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:333:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:337:6 ctrl_1__ref")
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
	"flow_defer_lifo__closure": flow_defer_lifo__closure,
	"flow_defer_lifo__iface": flow_defer_lifo__iface,
	"flow_defer_lifo__field": flow_defer_lifo__field,
	"flow_defer_lifo__elem": flow_defer_lifo__elem,
	"flow_defer_lifo__ref": flow_defer_lifo__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
