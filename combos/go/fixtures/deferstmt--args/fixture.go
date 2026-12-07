package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/deferstmt--args/carrier"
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

func ctxCallE(ctxSrc int) {rt.P("fixture.go:23:6 ctxCallE")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_args_at_statement__call_args(&x, a, b)
	sink(x)
}

func flow_defer_args_at_statement__call() {rt.P("fixture.go:31:6 flow_defer_args_at_statement__call")
	ctxS := source()
	ctxCallE(ctxS)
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
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:50:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_args_at_statement__generic_args(&x, a, b)
	sink(x)
}

func flow_defer_args_at_statement__file_store(p *int, v int) {rt.P("fixture.go:59:6 flow_defer_args_at_statement__file_store")
	*p = v
}

func flow_defer_args_at_statement__file_args(p *int, x, y int) {rt.P("fixture.go:63:6 flow_defer_args_at_statement__file_args")
	defer flow_defer_args_at_statement__file_store(p, x)
	x = y
}

func flow_defer_args_at_statement__file() {rt.P("fixture.go:68:6 flow_defer_args_at_statement__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_defer_args_at_statement__pkg() {rt.P("fixture.go:73:6 flow_defer_args_at_statement__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_defer_args_at_statement__closure_store(p *int, v int) {rt.P("fixture.go:78:6 flow_defer_args_at_statement__closure_store")
	*p = v
}

func flow_defer_args_at_statement__closure_args(p *int, x, y int) {rt.P("fixture.go:82:6 flow_defer_args_at_statement__closure_args")
	defer flow_defer_args_at_statement__closure_store(p, x)
	x = y
}

func flow_defer_args_at_statement__closure() {rt.P("fixture.go:87:6 flow_defer_args_at_statement__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:89:11 func-lit")
		x := 0
		a := ctxSrc
		b := 20
		flow_defer_args_at_statement__closure_args(&x, a, b)
		sink(x)
	}
	ctxCl()
}

func flow_defer_args_at_statement__iface_store(p *int, v int) {rt.P("fixture.go:99:6 flow_defer_args_at_statement__iface_store")
	*p = v
}

func flow_defer_args_at_statement__iface_args(p *int, x, y int) {rt.P("fixture.go:103:6 flow_defer_args_at_statement__iface_args")
	defer flow_defer_args_at_statement__iface_store(p, x)
	x = y
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:112:17 ctxImplE.Run")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_args_at_statement__iface_args(&x, a, b)
	sink(x)
}

func flow_defer_args_at_statement__iface() {rt.P("fixture.go:120:6 flow_defer_args_at_statement__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flow_defer_args_at_statement__field_store(p *int, v int) {rt.P("fixture.go:126:6 flow_defer_args_at_statement__field_store")
	*p = v
}

func flow_defer_args_at_statement__field_args(p *int, x, y int) {rt.P("fixture.go:130:6 flow_defer_args_at_statement__field_args")
	defer flow_defer_args_at_statement__field_store(p, x)
	x = y
}

type ctxBoxE struct{ f int }

func flow_defer_args_at_statement__field() {rt.P("fixture.go:137:6 flow_defer_args_at_statement__field")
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

func flow_defer_args_at_statement__elem_store(p *int, v int) {rt.P("fixture.go:149:6 flow_defer_args_at_statement__elem_store")
	*p = v
}

func flow_defer_args_at_statement__elem_args(p *int, x, y int) {rt.P("fixture.go:153:6 flow_defer_args_at_statement__elem_args")
	defer flow_defer_args_at_statement__elem_store(p, x)
	x = y
}

func flow_defer_args_at_statement__elem() {rt.P("fixture.go:158:6 flow_defer_args_at_statement__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_args_at_statement__elem_args(&x, a, b)
	sink(x)
}

func flow_defer_args_at_statement__ref_store(p *int, v int) {rt.P("fixture.go:169:6 flow_defer_args_at_statement__ref_store")
	*p = v
}

func flow_defer_args_at_statement__ref_args(p *int, x, y int) {rt.P("fixture.go:173:6 flow_defer_args_at_statement__ref_args")
	defer flow_defer_args_at_statement__ref_store(p, x)
	x = y
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:178:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_defer_args_at_statement__ref() {rt.P("fixture.go:182:6 flow_defer_args_at_statement__ref")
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

func ctrl_1__call_store(p *int, v int) {rt.P("fixture.go:194:6 ctrl_1__call_store")
	*p = v
}

func ctrl_1__call_args(p *int, x, y int) {rt.P("fixture.go:198:6 ctrl_1__call_args")
	defer ctrl_1__call_store(p, x)
	x = y
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:203:6 ctxCallC")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__call_args(&x, a, b)
	sink(x)
}

func ctrl_1__call() {rt.P("fixture.go:211:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic_store(p *int, v int) {rt.P("fixture.go:216:6 ctrl_1__generic_store")
	*p = v
}

func ctrl_1__generic_args(p *int, x, y int) {rt.P("fixture.go:220:6 ctrl_1__generic_args")
	defer ctrl_1__generic_store(p, x)
	x = y
}

func ctrl_1__generic() {rt.P("fixture.go:225:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:230:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__generic_args(&x, a, b)
	sink(x)
}

func ctrl_1__file_store(p *int, v int) {rt.P("fixture.go:239:6 ctrl_1__file_store")
	*p = v
}

func ctrl_1__file_args(p *int, x, y int) {rt.P("fixture.go:243:6 ctrl_1__file_args")
	defer ctrl_1__file_store(p, x)
	x = y
}

func ctrl_1__file() {rt.P("fixture.go:248:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:253:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure_store(p *int, v int) {rt.P("fixture.go:258:6 ctrl_1__closure_store")
	*p = v
}

func ctrl_1__closure_args(p *int, x, y int) {rt.P("fixture.go:262:6 ctrl_1__closure_args")
	defer ctrl_1__closure_store(p, x)
	x = y
}

func ctrl_1__closure() {rt.P("fixture.go:267:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:269:11 func-lit")
		x := 0
		a := 10
		b := ctxSrc
		ctrl_1__closure_args(&x, a, b)
		sink(x)
	}
	ctxCl()
}

func ctrl_1__iface_store(p *int, v int) {rt.P("fixture.go:279:6 ctrl_1__iface_store")
	*p = v
}

func ctrl_1__iface_args(p *int, x, y int) {rt.P("fixture.go:283:6 ctrl_1__iface_args")
	defer ctrl_1__iface_store(p, x)
	x = y
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:292:17 ctxImplC.Run")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__iface_args(&x, a, b)
	sink(x)
}

func ctrl_1__iface() {rt.P("fixture.go:300:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func ctrl_1__field_store(p *int, v int) {rt.P("fixture.go:306:6 ctrl_1__field_store")
	*p = v
}

func ctrl_1__field_args(p *int, x, y int) {rt.P("fixture.go:310:6 ctrl_1__field_args")
	defer ctrl_1__field_store(p, x)
	x = y
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:317:6 ctrl_1__field")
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

func ctrl_1__elem_store(p *int, v int) {rt.P("fixture.go:329:6 ctrl_1__elem_store")
	*p = v
}

func ctrl_1__elem_args(p *int, x, y int) {rt.P("fixture.go:333:6 ctrl_1__elem_args")
	defer ctrl_1__elem_store(p, x)
	x = y
}

func ctrl_1__elem() {rt.P("fixture.go:338:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__elem_args(&x, a, b)
	sink(x)
}

func ctrl_1__ref_store(p *int, v int) {rt.P("fixture.go:349:6 ctrl_1__ref_store")
	*p = v
}

func ctrl_1__ref_args(p *int, x, y int) {rt.P("fixture.go:353:6 ctrl_1__ref_args")
	defer ctrl_1__ref_store(p, x)
	x = y
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:358:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:362:6 ctrl_1__ref")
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
