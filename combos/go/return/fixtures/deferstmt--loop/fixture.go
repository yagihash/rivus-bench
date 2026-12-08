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

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:23:6 ctxCallE")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__call_loop(&x, [2]int{a, b})
	return x
}

func flow_defer_lifo__call() {rt.P("fixture.go:31:6 flow_defer_lifo__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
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
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:53:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__generic_loop(&x, [2]int{a, b})
	return x
}

func flow_defer_lifo__closure_store(p *int, v int) {rt.P("fixture.go:62:6 flow_defer_lifo__closure_store")
	*p = v
}

func flow_defer_lifo__closure_loop(p *int, xs [2]int) {rt.P("fixture.go:66:6 flow_defer_lifo__closure_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__closure_store(p, xs[i])
	}
}

func flow_defer_lifo__closure() {rt.P("fixture.go:72:6 flow_defer_lifo__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:74:11 func-lit")
		x := 0
		a := ctxSrc
		b := 20
		flow_defer_lifo__closure_loop(&x, [2]int{a, b})
		return x
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flow_defer_lifo__iface_store(p *int, v int) {rt.P("fixture.go:85:6 flow_defer_lifo__iface_store")
	*p = v
}

func flow_defer_lifo__iface_loop(p *int, xs [2]int) {rt.P("fixture.go:89:6 flow_defer_lifo__iface_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__iface_store(p, xs[i])
	}
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:99:17 ctxImplE.Run")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__iface_loop(&x, [2]int{a, b})
	return x
}

func flow_defer_lifo__iface() {rt.P("fixture.go:107:6 flow_defer_lifo__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flow_defer_lifo__field_store(p *int, v int) {rt.P("fixture.go:114:6 flow_defer_lifo__field_store")
	*p = v
}

func flow_defer_lifo__field_loop(p *int, xs [2]int) {rt.P("fixture.go:118:6 flow_defer_lifo__field_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__field_store(p, xs[i])
	}
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:126:22 ctxBoxE.Run")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__field_loop(&x, [2]int{a, b})
	ctxB.f = x
}

func flow_defer_lifo__field() {rt.P("fixture.go:134:6 flow_defer_lifo__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flow_defer_lifo__elem_store(p *int, v int) {rt.P("fixture.go:142:6 flow_defer_lifo__elem_store")
	*p = v
}

func flow_defer_lifo__elem_loop(p *int, xs [2]int) {rt.P("fixture.go:146:6 flow_defer_lifo__elem_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__elem_store(p, xs[i])
	}
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:152:6 ctxElemE")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__elem_loop(&x, [2]int{a, b})
	return []int{x}
}

func flow_defer_lifo__elem() {rt.P("fixture.go:160:6 flow_defer_lifo__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flow_defer_lifo__ref_store(p *int, v int) {rt.P("fixture.go:167:6 flow_defer_lifo__ref_store")
	*p = v
}

func flow_defer_lifo__ref_loop(p *int, xs [2]int) {rt.P("fixture.go:171:6 flow_defer_lifo__ref_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__ref_store(p, xs[i])
	}
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:177:6 ctxOutE")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__ref_loop(&x, [2]int{a, b})
	*ctxO = x
}

func flow_defer_lifo__ref() {rt.P("fixture.go:185:6 flow_defer_lifo__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctrl_1__call_store(p *int, v int) {rt.P("fixture.go:193:6 ctrl_1__call_store")
	*p = v
}

func ctrl_1__call_loop(p *int, xs [2]int) {rt.P("fixture.go:197:6 ctrl_1__call_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__call_store(p, xs[i])
	}
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:203:6 ctxCallC")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__call_loop(&x, [2]int{a, b})
	return x
}

func ctrl_1__call() {rt.P("fixture.go:211:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic_store(p *int, v int) {rt.P("fixture.go:217:6 ctrl_1__generic_store")
	*p = v
}

func ctrl_1__generic_loop(p *int, xs [2]int) {rt.P("fixture.go:221:6 ctrl_1__generic_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__generic_store(p, xs[i])
	}
}

func ctrl_1__generic() {rt.P("fixture.go:227:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:233:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__generic_loop(&x, [2]int{a, b})
	return x
}

func ctrl_1__closure_store(p *int, v int) {rt.P("fixture.go:242:6 ctrl_1__closure_store")
	*p = v
}

func ctrl_1__closure_loop(p *int, xs [2]int) {rt.P("fixture.go:246:6 ctrl_1__closure_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__closure_store(p, xs[i])
	}
}

func ctrl_1__closure() {rt.P("fixture.go:252:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:254:11 func-lit")
		x := 0
		a := 10
		b := ctxSrc
		ctrl_1__closure_loop(&x, [2]int{a, b})
		return x
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func ctrl_1__iface_store(p *int, v int) {rt.P("fixture.go:265:6 ctrl_1__iface_store")
	*p = v
}

func ctrl_1__iface_loop(p *int, xs [2]int) {rt.P("fixture.go:269:6 ctrl_1__iface_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__iface_store(p, xs[i])
	}
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:279:17 ctxImplC.Run")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__iface_loop(&x, [2]int{a, b})
	return x
}

func ctrl_1__iface() {rt.P("fixture.go:287:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctrl_1__field_store(p *int, v int) {rt.P("fixture.go:294:6 ctrl_1__field_store")
	*p = v
}

func ctrl_1__field_loop(p *int, xs [2]int) {rt.P("fixture.go:298:6 ctrl_1__field_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__field_store(p, xs[i])
	}
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:306:22 ctxBoxC.Run")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__field_loop(&x, [2]int{a, b})
	ctxB.f = x
}

func ctrl_1__field() {rt.P("fixture.go:314:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctrl_1__elem_store(p *int, v int) {rt.P("fixture.go:322:6 ctrl_1__elem_store")
	*p = v
}

func ctrl_1__elem_loop(p *int, xs [2]int) {rt.P("fixture.go:326:6 ctrl_1__elem_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__elem_store(p, xs[i])
	}
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:332:6 ctxElemC")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__elem_loop(&x, [2]int{a, b})
	return []int{x}
}

func ctrl_1__elem() {rt.P("fixture.go:340:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctrl_1__ref_store(p *int, v int) {rt.P("fixture.go:347:6 ctrl_1__ref_store")
	*p = v
}

func ctrl_1__ref_loop(p *int, xs [2]int) {rt.P("fixture.go:351:6 ctrl_1__ref_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__ref_store(p, xs[i])
	}
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:357:6 ctxOutC")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__ref_loop(&x, [2]int{a, b})
	*ctxO = x
}

func ctrl_1__ref() {rt.P("fixture.go:365:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
