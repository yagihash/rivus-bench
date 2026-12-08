package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/exprstmt--call/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_call_effect__call_work(p *int, v int) int {rt.P("fixture.go:14:6 flow_call_effect__call_work")
	*p = v
	return v
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:19:6 ctxCallE")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__call_work(&x, a)
	return x
}

func flow_call_effect__call() {rt.P("fixture.go:28:6 flow_call_effect__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_call_effect__generic_work(p *int, v int) int {rt.P("fixture.go:34:6 flow_call_effect__generic_work")
	*p = v
	return v
}

func flow_call_effect__generic() {rt.P("fixture.go:39:6 flow_call_effect__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:45:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__generic_work(&x, a)
	return x
}

func flow_call_effect__file_work(p *int, v int) int {rt.P("fixture.go:55:6 flow_call_effect__file_work")
	*p = v
	return v
}

func flow_call_effect__file() {rt.P("fixture.go:60:6 flow_call_effect__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_call_effect__pkg() {rt.P("fixture.go:66:6 flow_call_effect__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_call_effect__closure_work(p *int, v int) int {rt.P("fixture.go:72:6 flow_call_effect__closure_work")
	*p = v
	return v
}

func flow_call_effect__closure() {rt.P("fixture.go:77:6 flow_call_effect__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:79:11 func-lit")
		x := 0
		a := ctxSrc
		u := 20
		_ = u
		flow_call_effect__closure_work(&x, a)
		return x
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flow_call_effect__iface_work(p *int, v int) int {rt.P("fixture.go:91:6 flow_call_effect__iface_work")
	*p = v
	return v
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:100:17 ctxImplE.Run")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__iface_work(&x, a)
	return x
}

func flow_call_effect__iface() {rt.P("fixture.go:109:6 flow_call_effect__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flow_call_effect__field_work(p *int, v int) int {rt.P("fixture.go:116:6 flow_call_effect__field_work")
	*p = v
	return v
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:123:22 ctxBoxE.Run")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__field_work(&x, a)
	ctxB.f = x
}

func flow_call_effect__field() {rt.P("fixture.go:132:6 flow_call_effect__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flow_call_effect__elem_work(p *int, v int) int {rt.P("fixture.go:140:6 flow_call_effect__elem_work")
	*p = v
	return v
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:145:6 ctxElemE")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__elem_work(&x, a)
	return []int{x}
}

func flow_call_effect__elem() {rt.P("fixture.go:154:6 flow_call_effect__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flow_call_effect__ref_work(p *int, v int) int {rt.P("fixture.go:161:6 flow_call_effect__ref_work")
	*p = v
	return v
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:166:6 ctxOutE")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__ref_work(&x, a)
	*ctxO = x
}

func flow_call_effect__ref() {rt.P("fixture.go:175:6 flow_call_effect__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctrl_1__call_work(p *int, v int) int {rt.P("fixture.go:183:6 ctrl_1__call_work")
	*p = v
	return v
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:188:6 ctxCallC")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__call_work(&x, a)
	return x
}

func ctrl_1__call() {rt.P("fixture.go:197:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic_work(p *int, v int) int {rt.P("fixture.go:203:6 ctrl_1__generic_work")
	*p = v
	return v
}

func ctrl_1__generic() {rt.P("fixture.go:208:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:214:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__generic_work(&x, a)
	return x
}

func ctrl_1__file_work(p *int, v int) int {rt.P("fixture.go:224:6 ctrl_1__file_work")
	*p = v
	return v
}

func ctrl_1__file() {rt.P("fixture.go:229:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:235:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure_work(p *int, v int) int {rt.P("fixture.go:241:6 ctrl_1__closure_work")
	*p = v
	return v
}

func ctrl_1__closure() {rt.P("fixture.go:246:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:248:11 func-lit")
		x := 0
		a := 10
		u := ctxSrc
		_ = u
		ctrl_1__closure_work(&x, a)
		return x
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func ctrl_1__iface_work(p *int, v int) int {rt.P("fixture.go:260:6 ctrl_1__iface_work")
	*p = v
	return v
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:269:17 ctxImplC.Run")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__iface_work(&x, a)
	return x
}

func ctrl_1__iface() {rt.P("fixture.go:278:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctrl_1__field_work(p *int, v int) int {rt.P("fixture.go:285:6 ctrl_1__field_work")
	*p = v
	return v
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:292:22 ctxBoxC.Run")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__field_work(&x, a)
	ctxB.f = x
}

func ctrl_1__field() {rt.P("fixture.go:301:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctrl_1__elem_work(p *int, v int) int {rt.P("fixture.go:309:6 ctrl_1__elem_work")
	*p = v
	return v
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:314:6 ctxElemC")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__elem_work(&x, a)
	return []int{x}
}

func ctrl_1__elem() {rt.P("fixture.go:323:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctrl_1__ref_work(p *int, v int) int {rt.P("fixture.go:330:6 ctrl_1__ref_work")
	*p = v
	return v
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:335:6 ctxOutC")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__ref_work(&x, a)
	*ctxO = x
}

func ctrl_1__ref() {rt.P("fixture.go:344:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
