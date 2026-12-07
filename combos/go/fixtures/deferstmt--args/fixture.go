package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_defer_args_at_statement__call_store(p *int, v int) {rt.P("fixture.go:13:6 flow_defer_args_at_statement__call_store")
	*p = v
}

func flow_defer_args_at_statement__call_args(p *int, x, y int) {rt.P("fixture.go:17:6 flow_defer_args_at_statement__call_args")
	defer flow_defer_args_at_statement__call_store(p, x)
	x = y
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:22:6 ctxCallE")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_args_at_statement__call_args(&x, a, b)
	sink(x)
}

func flow_defer_args_at_statement__call() {rt.P("fixture.go:30:6 flow_defer_args_at_statement__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_defer_args_at_statement__generic_store(p *int, v int) {rt.P("fixture.go:35:6 flow_defer_args_at_statement__generic_store")
	*p = v
}

func flow_defer_args_at_statement__generic_args(p *int, x, y int) {rt.P("fixture.go:39:6 flow_defer_args_at_statement__generic_args")
	defer flow_defer_args_at_statement__generic_store(p, x)
	x = y
}

func flow_defer_args_at_statement__generic() {rt.P("fixture.go:44:6 flow_defer_args_at_statement__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:49:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_args_at_statement__generic_args(&x, a, b)
	sink(x)
}

func flow_defer_args_at_statement__closure_store(p *int, v int) {rt.P("fixture.go:58:6 flow_defer_args_at_statement__closure_store")
	*p = v
}

func flow_defer_args_at_statement__closure_args(p *int, x, y int) {rt.P("fixture.go:62:6 flow_defer_args_at_statement__closure_args")
	defer flow_defer_args_at_statement__closure_store(p, x)
	x = y
}

func flow_defer_args_at_statement__closure() {rt.P("fixture.go:67:6 flow_defer_args_at_statement__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:69:11 func-lit")
		x := 0
		a := ctxSrc
		b := 20
		flow_defer_args_at_statement__closure_args(&x, a, b)
		sink(x)
	}
	ctxCl()
}

func flow_defer_args_at_statement__iface_store(p *int, v int) {rt.P("fixture.go:79:6 flow_defer_args_at_statement__iface_store")
	*p = v
}

func flow_defer_args_at_statement__iface_args(p *int, x, y int) {rt.P("fixture.go:83:6 flow_defer_args_at_statement__iface_args")
	defer flow_defer_args_at_statement__iface_store(p, x)
	x = y
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:92:17 ctxImplE.Run")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_args_at_statement__iface_args(&x, a, b)
	sink(x)
}

func flow_defer_args_at_statement__iface() {rt.P("fixture.go:100:6 flow_defer_args_at_statement__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flow_defer_args_at_statement__field_store(p *int, v int) {rt.P("fixture.go:106:6 flow_defer_args_at_statement__field_store")
	*p = v
}

func flow_defer_args_at_statement__field_args(p *int, x, y int) {rt.P("fixture.go:110:6 flow_defer_args_at_statement__field_args")
	defer flow_defer_args_at_statement__field_store(p, x)
	x = y
}

type ctxBoxE struct{ f int }

func flow_defer_args_at_statement__field() {rt.P("fixture.go:117:6 flow_defer_args_at_statement__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_args_at_statement__field_args(&x, a, b)
	sink(x)
}

func flow_defer_args_at_statement__elem_store(p *int, v int) {rt.P("fixture.go:129:6 flow_defer_args_at_statement__elem_store")
	*p = v
}

func flow_defer_args_at_statement__elem_args(p *int, x, y int) {rt.P("fixture.go:133:6 flow_defer_args_at_statement__elem_args")
	defer flow_defer_args_at_statement__elem_store(p, x)
	x = y
}

func flow_defer_args_at_statement__elem() {rt.P("fixture.go:138:6 flow_defer_args_at_statement__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_args_at_statement__elem_args(&x, a, b)
	sink(x)
}

func flow_defer_args_at_statement__ref_store(p *int, v int) {rt.P("fixture.go:149:6 flow_defer_args_at_statement__ref_store")
	*p = v
}

func flow_defer_args_at_statement__ref_args(p *int, x, y int) {rt.P("fixture.go:153:6 flow_defer_args_at_statement__ref_args")
	defer flow_defer_args_at_statement__ref_store(p, x)
	x = y
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:158:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_defer_args_at_statement__ref() {rt.P("fixture.go:162:6 flow_defer_args_at_statement__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_args_at_statement__ref_args(&x, a, b)
	sink(x)
}

func ctrl_1__call_store(p *int, v int) {rt.P("fixture.go:174:6 ctrl_1__call_store")
	*p = v
}

func ctrl_1__call_args(p *int, x, y int) {rt.P("fixture.go:178:6 ctrl_1__call_args")
	defer ctrl_1__call_store(p, x)
	x = y
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:183:6 ctxCallC")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__call_args(&x, a, b)
	sink(x)
}

func ctrl_1__call() {rt.P("fixture.go:191:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic_store(p *int, v int) {rt.P("fixture.go:196:6 ctrl_1__generic_store")
	*p = v
}

func ctrl_1__generic_args(p *int, x, y int) {rt.P("fixture.go:200:6 ctrl_1__generic_args")
	defer ctrl_1__generic_store(p, x)
	x = y
}

func ctrl_1__generic() {rt.P("fixture.go:205:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:210:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__generic_args(&x, a, b)
	sink(x)
}

func ctrl_1__closure_store(p *int, v int) {rt.P("fixture.go:219:6 ctrl_1__closure_store")
	*p = v
}

func ctrl_1__closure_args(p *int, x, y int) {rt.P("fixture.go:223:6 ctrl_1__closure_args")
	defer ctrl_1__closure_store(p, x)
	x = y
}

func ctrl_1__closure() {rt.P("fixture.go:228:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:230:11 func-lit")
		x := 0
		a := 10
		b := ctxSrc
		ctrl_1__closure_args(&x, a, b)
		sink(x)
	}
	ctxCl()
}

func ctrl_1__iface_store(p *int, v int) {rt.P("fixture.go:240:6 ctrl_1__iface_store")
	*p = v
}

func ctrl_1__iface_args(p *int, x, y int) {rt.P("fixture.go:244:6 ctrl_1__iface_args")
	defer ctrl_1__iface_store(p, x)
	x = y
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:253:17 ctxImplC.Run")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__iface_args(&x, a, b)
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

func ctrl_1__field_args(p *int, x, y int) {rt.P("fixture.go:271:6 ctrl_1__field_args")
	defer ctrl_1__field_store(p, x)
	x = y
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:278:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__field_args(&x, a, b)
	sink(x)
}

func ctrl_1__elem_store(p *int, v int) {rt.P("fixture.go:290:6 ctrl_1__elem_store")
	*p = v
}

func ctrl_1__elem_args(p *int, x, y int) {rt.P("fixture.go:294:6 ctrl_1__elem_args")
	defer ctrl_1__elem_store(p, x)
	x = y
}

func ctrl_1__elem() {rt.P("fixture.go:299:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__elem_args(&x, a, b)
	sink(x)
}

func ctrl_1__ref_store(p *int, v int) {rt.P("fixture.go:310:6 ctrl_1__ref_store")
	*p = v
}

func ctrl_1__ref_args(p *int, x, y int) {rt.P("fixture.go:314:6 ctrl_1__ref_args")
	defer ctrl_1__ref_store(p, x)
	x = y
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:319:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:323:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__ref_args(&x, a, b)
	sink(x)
}

var flowVariants = map[string]func(){
	"flow_defer_args_at_statement__call": flow_defer_args_at_statement__call,
	"flow_defer_args_at_statement__generic": flow_defer_args_at_statement__generic,
	"flow_defer_args_at_statement__closure": flow_defer_args_at_statement__closure,
	"flow_defer_args_at_statement__iface": flow_defer_args_at_statement__iface,
	"flow_defer_args_at_statement__field": flow_defer_args_at_statement__field,
	"flow_defer_args_at_statement__elem": flow_defer_args_at_statement__elem,
	"flow_defer_args_at_statement__ref": flow_defer_args_at_statement__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
