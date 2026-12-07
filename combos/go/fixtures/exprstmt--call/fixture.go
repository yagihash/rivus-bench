package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_call_effect__call_work(p *int, v int) int {rt.P("fixture.go:13:6 flow_call_effect__call_work")
	*p = v
	return v
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:18:6 ctxCallE")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__call_work(&x, a)
	sink(x)
}

func flow_call_effect__call() {rt.P("fixture.go:27:6 flow_call_effect__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_call_effect__generic_work(p *int, v int) int {rt.P("fixture.go:32:6 flow_call_effect__generic_work")
	*p = v
	return v
}

func flow_call_effect__generic() {rt.P("fixture.go:37:6 flow_call_effect__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:42:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__generic_work(&x, a)
	sink(x)
}

func flow_call_effect__closure_work(p *int, v int) int {rt.P("fixture.go:52:6 flow_call_effect__closure_work")
	*p = v
	return v
}

func flow_call_effect__closure() {rt.P("fixture.go:57:6 flow_call_effect__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:59:11 func-lit")
		x := 0
		a := ctxSrc
		u := 20
		_ = u
		flow_call_effect__closure_work(&x, a)
		sink(x)
	}
	ctxCl()
}

func flow_call_effect__iface_work(p *int, v int) int {rt.P("fixture.go:70:6 flow_call_effect__iface_work")
	*p = v
	return v
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:79:17 ctxImplE.Run")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__iface_work(&x, a)
	sink(x)
}

func flow_call_effect__iface() {rt.P("fixture.go:88:6 flow_call_effect__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flow_call_effect__field_work(p *int, v int) int {rt.P("fixture.go:94:6 flow_call_effect__field_work")
	*p = v
	return v
}

type ctxBoxE struct{ f int }

func flow_call_effect__field() {rt.P("fixture.go:101:6 flow_call_effect__field")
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

func flow_call_effect__elem_work(p *int, v int) int {rt.P("fixture.go:114:6 flow_call_effect__elem_work")
	*p = v
	return v
}

func flow_call_effect__elem() {rt.P("fixture.go:119:6 flow_call_effect__elem")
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

func flow_call_effect__ref_work(p *int, v int) int {rt.P("fixture.go:131:6 flow_call_effect__ref_work")
	*p = v
	return v
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:136:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_call_effect__ref() {rt.P("fixture.go:140:6 flow_call_effect__ref")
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

func ctrl_1__call_work(p *int, v int) int {rt.P("fixture.go:153:6 ctrl_1__call_work")
	*p = v
	return v
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:158:6 ctxCallC")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__call_work(&x, a)
	sink(x)
}

func ctrl_1__call() {rt.P("fixture.go:167:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic_work(p *int, v int) int {rt.P("fixture.go:172:6 ctrl_1__generic_work")
	*p = v
	return v
}

func ctrl_1__generic() {rt.P("fixture.go:177:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:182:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__generic_work(&x, a)
	sink(x)
}

func ctrl_1__closure_work(p *int, v int) int {rt.P("fixture.go:192:6 ctrl_1__closure_work")
	*p = v
	return v
}

func ctrl_1__closure() {rt.P("fixture.go:197:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:199:11 func-lit")
		x := 0
		a := 10
		u := ctxSrc
		_ = u
		ctrl_1__closure_work(&x, a)
		sink(x)
	}
	ctxCl()
}

func ctrl_1__iface_work(p *int, v int) int {rt.P("fixture.go:210:6 ctrl_1__iface_work")
	*p = v
	return v
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:219:17 ctxImplC.Run")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__iface_work(&x, a)
	sink(x)
}

func ctrl_1__iface() {rt.P("fixture.go:228:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func ctrl_1__field_work(p *int, v int) int {rt.P("fixture.go:234:6 ctrl_1__field_work")
	*p = v
	return v
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:241:6 ctrl_1__field")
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

func ctrl_1__elem_work(p *int, v int) int {rt.P("fixture.go:254:6 ctrl_1__elem_work")
	*p = v
	return v
}

func ctrl_1__elem() {rt.P("fixture.go:259:6 ctrl_1__elem")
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

func ctrl_1__ref_work(p *int, v int) int {rt.P("fixture.go:271:6 ctrl_1__ref_work")
	*p = v
	return v
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:276:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:280:6 ctrl_1__ref")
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
	"flow_call_effect__closure": flow_call_effect__closure,
	"flow_call_effect__iface": flow_call_effect__iface,
	"flow_call_effect__field": flow_call_effect__field,
	"flow_call_effect__elem": flow_call_effect__elem,
	"flow_call_effect__ref": flow_call_effect__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
