package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/deferstmt--args/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_defer_args_at_statement__call_store(p *int, v int) {rt.P("fixture.go:14:6 flow_defer_args_at_statement__call_store")
	*p = v
}

func flow_defer_args_at_statement__call_args(p *int, x, y int) {rt.P("fixture.go:18:6 flow_defer_args_at_statement__call_args")
	defer flow_defer_args_at_statement__call_store(p, x)
	x = y
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:23:6 ctxCallE")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_args_at_statement__call_args(&x, a, b)
	return x
}

func flow_defer_args_at_statement__call() {rt.P("fixture.go:31:6 flow_defer_args_at_statement__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_defer_args_at_statement__generic_store(p *int, v int) {rt.P("fixture.go:37:6 flow_defer_args_at_statement__generic_store")
	*p = v
}

func flow_defer_args_at_statement__generic_args(p *int, x, y int) {rt.P("fixture.go:41:6 flow_defer_args_at_statement__generic_args")
	defer flow_defer_args_at_statement__generic_store(p, x)
	x = y
}

func flow_defer_args_at_statement__generic() {rt.P("fixture.go:46:6 flow_defer_args_at_statement__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:52:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_args_at_statement__generic_args(&x, a, b)
	return x
}

func flow_defer_args_at_statement__file_store(p *int, v int) {rt.P("fixture.go:61:6 flow_defer_args_at_statement__file_store")
	*p = v
}

func flow_defer_args_at_statement__file_args(p *int, x, y int) {rt.P("fixture.go:65:6 flow_defer_args_at_statement__file_args")
	defer flow_defer_args_at_statement__file_store(p, x)
	x = y
}

func flow_defer_args_at_statement__file() {rt.P("fixture.go:70:6 flow_defer_args_at_statement__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_defer_args_at_statement__pkg() {rt.P("fixture.go:76:6 flow_defer_args_at_statement__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_defer_args_at_statement__closure_store(p *int, v int) {rt.P("fixture.go:82:6 flow_defer_args_at_statement__closure_store")
	*p = v
}

func flow_defer_args_at_statement__closure_args(p *int, x, y int) {rt.P("fixture.go:86:6 flow_defer_args_at_statement__closure_args")
	defer flow_defer_args_at_statement__closure_store(p, x)
	x = y
}

func flow_defer_args_at_statement__closure() {rt.P("fixture.go:91:6 flow_defer_args_at_statement__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:93:11 func-lit")
		x := 0
		a := ctxSrc
		b := 20
		flow_defer_args_at_statement__closure_args(&x, a, b)
		return x
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flow_defer_args_at_statement__iface_store(p *int, v int) {rt.P("fixture.go:104:6 flow_defer_args_at_statement__iface_store")
	*p = v
}

func flow_defer_args_at_statement__iface_args(p *int, x, y int) {rt.P("fixture.go:108:6 flow_defer_args_at_statement__iface_args")
	defer flow_defer_args_at_statement__iface_store(p, x)
	x = y
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:117:17 ctxImplE.Run")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_args_at_statement__iface_args(&x, a, b)
	return x
}

func flow_defer_args_at_statement__iface() {rt.P("fixture.go:125:6 flow_defer_args_at_statement__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flow_defer_args_at_statement__field_store(p *int, v int) {rt.P("fixture.go:132:6 flow_defer_args_at_statement__field_store")
	*p = v
}

func flow_defer_args_at_statement__field_args(p *int, x, y int) {rt.P("fixture.go:136:6 flow_defer_args_at_statement__field_args")
	defer flow_defer_args_at_statement__field_store(p, x)
	x = y
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:143:22 ctxBoxE.Run")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_args_at_statement__field_args(&x, a, b)
	ctxB.f = x
}

func flow_defer_args_at_statement__field() {rt.P("fixture.go:151:6 flow_defer_args_at_statement__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flow_defer_args_at_statement__elem_store(p *int, v int) {rt.P("fixture.go:159:6 flow_defer_args_at_statement__elem_store")
	*p = v
}

func flow_defer_args_at_statement__elem_args(p *int, x, y int) {rt.P("fixture.go:163:6 flow_defer_args_at_statement__elem_args")
	defer flow_defer_args_at_statement__elem_store(p, x)
	x = y
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:168:6 ctxElemE")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_args_at_statement__elem_args(&x, a, b)
	return []int{x}
}

func flow_defer_args_at_statement__elem() {rt.P("fixture.go:176:6 flow_defer_args_at_statement__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flow_defer_args_at_statement__ref_store(p *int, v int) {rt.P("fixture.go:183:6 flow_defer_args_at_statement__ref_store")
	*p = v
}

func flow_defer_args_at_statement__ref_args(p *int, x, y int) {rt.P("fixture.go:187:6 flow_defer_args_at_statement__ref_args")
	defer flow_defer_args_at_statement__ref_store(p, x)
	x = y
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:192:6 ctxOutE")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_args_at_statement__ref_args(&x, a, b)
	*ctxO = x
}

func flow_defer_args_at_statement__ref() {rt.P("fixture.go:200:6 flow_defer_args_at_statement__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctrl_1__call_store(p *int, v int) {rt.P("fixture.go:208:6 ctrl_1__call_store")
	*p = v
}

func ctrl_1__call_args(p *int, x, y int) {rt.P("fixture.go:212:6 ctrl_1__call_args")
	defer ctrl_1__call_store(p, x)
	x = y
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:217:6 ctxCallC")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__call_args(&x, a, b)
	return x
}

func ctrl_1__call() {rt.P("fixture.go:225:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic_store(p *int, v int) {rt.P("fixture.go:231:6 ctrl_1__generic_store")
	*p = v
}

func ctrl_1__generic_args(p *int, x, y int) {rt.P("fixture.go:235:6 ctrl_1__generic_args")
	defer ctrl_1__generic_store(p, x)
	x = y
}

func ctrl_1__generic() {rt.P("fixture.go:240:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:246:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__generic_args(&x, a, b)
	return x
}

func ctrl_1__file_store(p *int, v int) {rt.P("fixture.go:255:6 ctrl_1__file_store")
	*p = v
}

func ctrl_1__file_args(p *int, x, y int) {rt.P("fixture.go:259:6 ctrl_1__file_args")
	defer ctrl_1__file_store(p, x)
	x = y
}

func ctrl_1__file() {rt.P("fixture.go:264:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:270:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure_store(p *int, v int) {rt.P("fixture.go:276:6 ctrl_1__closure_store")
	*p = v
}

func ctrl_1__closure_args(p *int, x, y int) {rt.P("fixture.go:280:6 ctrl_1__closure_args")
	defer ctrl_1__closure_store(p, x)
	x = y
}

func ctrl_1__closure() {rt.P("fixture.go:285:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:287:11 func-lit")
		x := 0
		a := 10
		b := ctxSrc
		ctrl_1__closure_args(&x, a, b)
		return x
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func ctrl_1__iface_store(p *int, v int) {rt.P("fixture.go:298:6 ctrl_1__iface_store")
	*p = v
}

func ctrl_1__iface_args(p *int, x, y int) {rt.P("fixture.go:302:6 ctrl_1__iface_args")
	defer ctrl_1__iface_store(p, x)
	x = y
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:311:17 ctxImplC.Run")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__iface_args(&x, a, b)
	return x
}

func ctrl_1__iface() {rt.P("fixture.go:319:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctrl_1__field_store(p *int, v int) {rt.P("fixture.go:326:6 ctrl_1__field_store")
	*p = v
}

func ctrl_1__field_args(p *int, x, y int) {rt.P("fixture.go:330:6 ctrl_1__field_args")
	defer ctrl_1__field_store(p, x)
	x = y
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:337:22 ctxBoxC.Run")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__field_args(&x, a, b)
	ctxB.f = x
}

func ctrl_1__field() {rt.P("fixture.go:345:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctrl_1__elem_store(p *int, v int) {rt.P("fixture.go:353:6 ctrl_1__elem_store")
	*p = v
}

func ctrl_1__elem_args(p *int, x, y int) {rt.P("fixture.go:357:6 ctrl_1__elem_args")
	defer ctrl_1__elem_store(p, x)
	x = y
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:362:6 ctxElemC")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__elem_args(&x, a, b)
	return []int{x}
}

func ctrl_1__elem() {rt.P("fixture.go:370:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctrl_1__ref_store(p *int, v int) {rt.P("fixture.go:377:6 ctrl_1__ref_store")
	*p = v
}

func ctrl_1__ref_args(p *int, x, y int) {rt.P("fixture.go:381:6 ctrl_1__ref_args")
	defer ctrl_1__ref_store(p, x)
	x = y
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:386:6 ctxOutC")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__ref_args(&x, a, b)
	*ctxO = x
}

func ctrl_1__ref() {rt.P("fixture.go:394:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_defer_args_at_statement__call": flow_defer_args_at_statement__call,
	"flow_defer_args_at_statement__generic": flow_defer_args_at_statement__generic,
	"flow_defer_args_at_statement__file": flow_defer_args_at_statement__file,
	"flow_defer_args_at_statement__pkg": flow_defer_args_at_statement__pkg,
	"flow_defer_args_at_statement__closure": flow_defer_args_at_statement__closure,
	"flow_defer_args_at_statement__iface": flow_defer_args_at_statement__iface,
	"flow_defer_args_at_statement__field": flow_defer_args_at_statement__field,
	"flow_defer_args_at_statement__elem": flow_defer_args_at_statement__elem,
	"flow_defer_args_at_statement__ref": flow_defer_args_at_statement__ref,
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
