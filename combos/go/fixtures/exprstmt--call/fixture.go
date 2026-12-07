package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/exprstmt--call/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_call_effect__call_work(p *int, v int) int {rt.P("fixture.go:14:6 flow_call_effect__call_work")
	*p = v
	return v
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:19:6 ctxCallE")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__call_work(&x, a)
	sink(x)
}

func flow_call_effect__call() {rt.P("fixture.go:28:6 flow_call_effect__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_call_effect__generic_work(p *int, v int) int {rt.P("fixture.go:33:6 flow_call_effect__generic_work")
	*p = v
	return v
}

func flow_call_effect__generic() {rt.P("fixture.go:38:6 flow_call_effect__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:43:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__generic_work(&x, a)
	sink(x)
}

func flow_call_effect__file_work(p *int, v int) int {rt.P("fixture.go:53:6 flow_call_effect__file_work")
	*p = v
	return v
}

func flow_call_effect__file() {rt.P("fixture.go:58:6 flow_call_effect__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_call_effect__pkg() {rt.P("fixture.go:63:6 flow_call_effect__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_call_effect__closure_work(p *int, v int) int {rt.P("fixture.go:68:6 flow_call_effect__closure_work")
	*p = v
	return v
}

func flow_call_effect__closure() {rt.P("fixture.go:73:6 flow_call_effect__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:75:11 func-lit")
		x := 0
		a := ctxSrc
		u := 20
		_ = u
		flow_call_effect__closure_work(&x, a)
		sink(x)
	}
	ctxCl()
}

func flow_call_effect__iface_work(p *int, v int) int {rt.P("fixture.go:86:6 flow_call_effect__iface_work")
	*p = v
	return v
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:95:17 ctxImplE.Run")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__iface_work(&x, a)
	sink(x)
}

func flow_call_effect__iface() {rt.P("fixture.go:104:6 flow_call_effect__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flow_call_effect__field_work(p *int, v int) int {rt.P("fixture.go:110:6 flow_call_effect__field_work")
	*p = v
	return v
}

type ctxBoxE struct{ f int }

func flow_call_effect__field() {rt.P("fixture.go:117:6 flow_call_effect__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__field_work(&x, a)
	sink(x)
}

func flow_call_effect__elem_work(p *int, v int) int {rt.P("fixture.go:130:6 flow_call_effect__elem_work")
	*p = v
	return v
}

func flow_call_effect__elem() {rt.P("fixture.go:135:6 flow_call_effect__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__elem_work(&x, a)
	sink(x)
}

func flow_call_effect__ref_work(p *int, v int) int {rt.P("fixture.go:147:6 flow_call_effect__ref_work")
	*p = v
	return v
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:152:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_call_effect__ref() {rt.P("fixture.go:156:6 flow_call_effect__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__ref_work(&x, a)
	sink(x)
}

func ctrl_1__call_work(p *int, v int) int {rt.P("fixture.go:169:6 ctrl_1__call_work")
	*p = v
	return v
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:174:6 ctxCallC")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__call_work(&x, a)
	sink(x)
}

func ctrl_1__call() {rt.P("fixture.go:183:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic_work(p *int, v int) int {rt.P("fixture.go:188:6 ctrl_1__generic_work")
	*p = v
	return v
}

func ctrl_1__generic() {rt.P("fixture.go:193:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:198:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__generic_work(&x, a)
	sink(x)
}

func ctrl_1__file_work(p *int, v int) int {rt.P("fixture.go:208:6 ctrl_1__file_work")
	*p = v
	return v
}

func ctrl_1__file() {rt.P("fixture.go:213:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:218:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure_work(p *int, v int) int {rt.P("fixture.go:223:6 ctrl_1__closure_work")
	*p = v
	return v
}

func ctrl_1__closure() {rt.P("fixture.go:228:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:230:11 func-lit")
		x := 0
		a := 10
		u := ctxSrc
		_ = u
		ctrl_1__closure_work(&x, a)
		sink(x)
	}
	ctxCl()
}

func ctrl_1__iface_work(p *int, v int) int {rt.P("fixture.go:241:6 ctrl_1__iface_work")
	*p = v
	return v
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:250:17 ctxImplC.Run")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__iface_work(&x, a)
	sink(x)
}

func ctrl_1__iface() {rt.P("fixture.go:259:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func ctrl_1__field_work(p *int, v int) int {rt.P("fixture.go:265:6 ctrl_1__field_work")
	*p = v
	return v
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:272:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__field_work(&x, a)
	sink(x)
}

func ctrl_1__elem_work(p *int, v int) int {rt.P("fixture.go:285:6 ctrl_1__elem_work")
	*p = v
	return v
}

func ctrl_1__elem() {rt.P("fixture.go:290:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__elem_work(&x, a)
	sink(x)
}

func ctrl_1__ref_work(p *int, v int) int {rt.P("fixture.go:302:6 ctrl_1__ref_work")
	*p = v
	return v
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:307:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:311:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__ref_work(&x, a)
	sink(x)
}

var flowVariants = map[string]func(){
	"flow_call_effect__call": flow_call_effect__call,
	"flow_call_effect__generic": flow_call_effect__generic,
	"flow_call_effect__file": flow_call_effect__file,
	"flow_call_effect__pkg": flow_call_effect__pkg,
	"flow_call_effect__closure": flow_call_effect__closure,
	"flow_call_effect__iface": flow_call_effect__iface,
	"flow_call_effect__field": flow_call_effect__field,
	"flow_call_effect__elem": flow_call_effect__elem,
	"flow_call_effect__ref": flow_call_effect__ref,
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
