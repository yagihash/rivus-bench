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

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:18:6 ctxCallE")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__call_work(&x, a)
	return x
}

func flow_call_effect__call() {rt.P("fixture.go:27:6 flow_call_effect__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_call_effect__generic_work(p *int, v int) int {rt.P("fixture.go:33:6 flow_call_effect__generic_work")
	*p = v
	return v
}

func flow_call_effect__generic() {rt.P("fixture.go:38:6 flow_call_effect__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:44:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__generic_work(&x, a)
	return x
}

func flow_call_effect__closure_work(p *int, v int) int {rt.P("fixture.go:54:6 flow_call_effect__closure_work")
	*p = v
	return v
}

func flow_call_effect__closure() {rt.P("fixture.go:59:6 flow_call_effect__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:61:11 func-lit")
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

func flow_call_effect__iface_work(p *int, v int) int {rt.P("fixture.go:73:6 flow_call_effect__iface_work")
	*p = v
	return v
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:82:17 ctxImplE.Run")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__iface_work(&x, a)
	return x
}

func flow_call_effect__iface() {rt.P("fixture.go:91:6 flow_call_effect__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flow_call_effect__field_work(p *int, v int) int {rt.P("fixture.go:98:6 flow_call_effect__field_work")
	*p = v
	return v
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:105:22 ctxBoxE.Run")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__field_work(&x, a)
	ctxB.f = x
}

func flow_call_effect__field() {rt.P("fixture.go:114:6 flow_call_effect__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flow_call_effect__elem_work(p *int, v int) int {rt.P("fixture.go:122:6 flow_call_effect__elem_work")
	*p = v
	return v
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:127:6 ctxElemE")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__elem_work(&x, a)
	return []int{x}
}

func flow_call_effect__elem() {rt.P("fixture.go:136:6 flow_call_effect__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flow_call_effect__ref_work(p *int, v int) int {rt.P("fixture.go:143:6 flow_call_effect__ref_work")
	*p = v
	return v
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:148:6 ctxOutE")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__ref_work(&x, a)
	*ctxO = x
}

func flow_call_effect__ref() {rt.P("fixture.go:157:6 flow_call_effect__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctrl_1__call_work(p *int, v int) int {rt.P("fixture.go:165:6 ctrl_1__call_work")
	*p = v
	return v
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:170:6 ctxCallC")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__call_work(&x, a)
	return x
}

func ctrl_1__call() {rt.P("fixture.go:179:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic_work(p *int, v int) int {rt.P("fixture.go:185:6 ctrl_1__generic_work")
	*p = v
	return v
}

func ctrl_1__generic() {rt.P("fixture.go:190:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:196:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__generic_work(&x, a)
	return x
}

func ctrl_1__closure_work(p *int, v int) int {rt.P("fixture.go:206:6 ctrl_1__closure_work")
	*p = v
	return v
}

func ctrl_1__closure() {rt.P("fixture.go:211:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:213:11 func-lit")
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

func ctrl_1__iface_work(p *int, v int) int {rt.P("fixture.go:225:6 ctrl_1__iface_work")
	*p = v
	return v
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:234:17 ctxImplC.Run")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__iface_work(&x, a)
	return x
}

func ctrl_1__iface() {rt.P("fixture.go:243:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctrl_1__field_work(p *int, v int) int {rt.P("fixture.go:250:6 ctrl_1__field_work")
	*p = v
	return v
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:257:22 ctxBoxC.Run")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__field_work(&x, a)
	ctxB.f = x
}

func ctrl_1__field() {rt.P("fixture.go:266:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctrl_1__elem_work(p *int, v int) int {rt.P("fixture.go:274:6 ctrl_1__elem_work")
	*p = v
	return v
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:279:6 ctxElemC")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__elem_work(&x, a)
	return []int{x}
}

func ctrl_1__elem() {rt.P("fixture.go:288:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctrl_1__ref_work(p *int, v int) int {rt.P("fixture.go:295:6 ctrl_1__ref_work")
	*p = v
	return v
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:300:6 ctxOutC")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__ref_work(&x, a)
	*ctxO = x
}

func ctrl_1__ref() {rt.P("fixture.go:309:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
