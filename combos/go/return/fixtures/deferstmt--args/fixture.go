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

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:22:6 ctxCallE")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_args_at_statement__call_args(&x, a, b)
	return x
}

func flow_defer_args_at_statement__call() {rt.P("fixture.go:30:6 flow_defer_args_at_statement__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_defer_args_at_statement__generic_store(p *int, v int) {rt.P("fixture.go:36:6 flow_defer_args_at_statement__generic_store")
	*p = v
}

func flow_defer_args_at_statement__generic_args(p *int, x, y int) {rt.P("fixture.go:40:6 flow_defer_args_at_statement__generic_args")
	defer flow_defer_args_at_statement__generic_store(p, x)
	x = y
}

func flow_defer_args_at_statement__generic() {rt.P("fixture.go:45:6 flow_defer_args_at_statement__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:51:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_args_at_statement__generic_args(&x, a, b)
	return x
}

func flow_defer_args_at_statement__closure_store(p *int, v int) {rt.P("fixture.go:60:6 flow_defer_args_at_statement__closure_store")
	*p = v
}

func flow_defer_args_at_statement__closure_args(p *int, x, y int) {rt.P("fixture.go:64:6 flow_defer_args_at_statement__closure_args")
	defer flow_defer_args_at_statement__closure_store(p, x)
	x = y
}

func flow_defer_args_at_statement__closure() {rt.P("fixture.go:69:6 flow_defer_args_at_statement__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:71:11 func-lit")
		x := 0
		a := ctxSrc
		b := 20
		flow_defer_args_at_statement__closure_args(&x, a, b)
		return x
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flow_defer_args_at_statement__iface_store(p *int, v int) {rt.P("fixture.go:82:6 flow_defer_args_at_statement__iface_store")
	*p = v
}

func flow_defer_args_at_statement__iface_args(p *int, x, y int) {rt.P("fixture.go:86:6 flow_defer_args_at_statement__iface_args")
	defer flow_defer_args_at_statement__iface_store(p, x)
	x = y
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:95:17 ctxImplE.Run")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_args_at_statement__iface_args(&x, a, b)
	return x
}

func flow_defer_args_at_statement__iface() {rt.P("fixture.go:103:6 flow_defer_args_at_statement__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flow_defer_args_at_statement__field_store(p *int, v int) {rt.P("fixture.go:110:6 flow_defer_args_at_statement__field_store")
	*p = v
}

func flow_defer_args_at_statement__field_args(p *int, x, y int) {rt.P("fixture.go:114:6 flow_defer_args_at_statement__field_args")
	defer flow_defer_args_at_statement__field_store(p, x)
	x = y
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:121:22 ctxBoxE.Run")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_args_at_statement__field_args(&x, a, b)
	ctxB.f = x
}

func flow_defer_args_at_statement__field() {rt.P("fixture.go:129:6 flow_defer_args_at_statement__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flow_defer_args_at_statement__elem_store(p *int, v int) {rt.P("fixture.go:137:6 flow_defer_args_at_statement__elem_store")
	*p = v
}

func flow_defer_args_at_statement__elem_args(p *int, x, y int) {rt.P("fixture.go:141:6 flow_defer_args_at_statement__elem_args")
	defer flow_defer_args_at_statement__elem_store(p, x)
	x = y
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:146:6 ctxElemE")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_args_at_statement__elem_args(&x, a, b)
	return []int{x}
}

func flow_defer_args_at_statement__elem() {rt.P("fixture.go:154:6 flow_defer_args_at_statement__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flow_defer_args_at_statement__ref_store(p *int, v int) {rt.P("fixture.go:161:6 flow_defer_args_at_statement__ref_store")
	*p = v
}

func flow_defer_args_at_statement__ref_args(p *int, x, y int) {rt.P("fixture.go:165:6 flow_defer_args_at_statement__ref_args")
	defer flow_defer_args_at_statement__ref_store(p, x)
	x = y
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:170:6 ctxOutE")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_args_at_statement__ref_args(&x, a, b)
	*ctxO = x
}

func flow_defer_args_at_statement__ref() {rt.P("fixture.go:178:6 flow_defer_args_at_statement__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctrl_1__call_store(p *int, v int) {rt.P("fixture.go:186:6 ctrl_1__call_store")
	*p = v
}

func ctrl_1__call_args(p *int, x, y int) {rt.P("fixture.go:190:6 ctrl_1__call_args")
	defer ctrl_1__call_store(p, x)
	x = y
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:195:6 ctxCallC")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__call_args(&x, a, b)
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

func ctrl_1__generic_args(p *int, x, y int) {rt.P("fixture.go:213:6 ctrl_1__generic_args")
	defer ctrl_1__generic_store(p, x)
	x = y
}

func ctrl_1__generic() {rt.P("fixture.go:218:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:224:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__generic_args(&x, a, b)
	return x
}

func ctrl_1__closure_store(p *int, v int) {rt.P("fixture.go:233:6 ctrl_1__closure_store")
	*p = v
}

func ctrl_1__closure_args(p *int, x, y int) {rt.P("fixture.go:237:6 ctrl_1__closure_args")
	defer ctrl_1__closure_store(p, x)
	x = y
}

func ctrl_1__closure() {rt.P("fixture.go:242:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:244:11 func-lit")
		x := 0
		a := 10
		b := ctxSrc
		ctrl_1__closure_args(&x, a, b)
		return x
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func ctrl_1__iface_store(p *int, v int) {rt.P("fixture.go:255:6 ctrl_1__iface_store")
	*p = v
}

func ctrl_1__iface_args(p *int, x, y int) {rt.P("fixture.go:259:6 ctrl_1__iface_args")
	defer ctrl_1__iface_store(p, x)
	x = y
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:268:17 ctxImplC.Run")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__iface_args(&x, a, b)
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

func ctrl_1__field_args(p *int, x, y int) {rt.P("fixture.go:287:6 ctrl_1__field_args")
	defer ctrl_1__field_store(p, x)
	x = y
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:294:22 ctxBoxC.Run")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__field_args(&x, a, b)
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

func ctrl_1__elem_args(p *int, x, y int) {rt.P("fixture.go:314:6 ctrl_1__elem_args")
	defer ctrl_1__elem_store(p, x)
	x = y
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:319:6 ctxElemC")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__elem_args(&x, a, b)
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

func ctrl_1__ref_args(p *int, x, y int) {rt.P("fixture.go:338:6 ctrl_1__ref_args")
	defer ctrl_1__ref_store(p, x)
	x = y
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:343:6 ctxOutC")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__ref_args(&x, a, b)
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
