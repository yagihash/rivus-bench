package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_tuple_second__call_pair(p, q int) (int, int) {rt.P("fixture.go:13:6 flow_tuple_second__call_pair")
	return q, p
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:17:6 ctxCallE")
	p := 10
	q := ctxSrc
	u := 30
	_ = u
	a, b := flow_tuple_second__call_pair(p, q)
	_ = b
	return a
}

func flow_tuple_second__call() {rt.P("fixture.go:27:6 flow_tuple_second__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_tuple_second__generic_pair(p, q int) (int, int) {rt.P("fixture.go:33:6 flow_tuple_second__generic_pair")
	return q, p
}

func flow_tuple_second__generic() {rt.P("fixture.go:37:6 flow_tuple_second__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:43:6 ctxGenE")
	ctxSrc := int(ctxP)
	p := 10
	q := ctxSrc
	u := 30
	_ = u
	a, b := flow_tuple_second__generic_pair(p, q)
	_ = b
	return a
}

func flow_tuple_second__closure_pair(p, q int) (int, int) {rt.P("fixture.go:54:6 flow_tuple_second__closure_pair")
	return q, p
}

func flow_tuple_second__closure() {rt.P("fixture.go:58:6 flow_tuple_second__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:60:11 func-lit")
		p := 10
		q := ctxSrc
		u := 30
		_ = u
		a, b := flow_tuple_second__closure_pair(p, q)
		_ = b
		return a
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flow_tuple_second__iface_pair(p, q int) (int, int) {rt.P("fixture.go:73:6 flow_tuple_second__iface_pair")
	return q, p
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:81:17 ctxImplE.Run")
	p := 10
	q := ctxSrc
	u := 30
	_ = u
	a, b := flow_tuple_second__iface_pair(p, q)
	_ = b
	return a
}

func flow_tuple_second__iface() {rt.P("fixture.go:91:6 flow_tuple_second__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flow_tuple_second__field_pair(p, q int) (int, int) {rt.P("fixture.go:98:6 flow_tuple_second__field_pair")
	return q, p
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:104:22 ctxBoxE.Run")
	p := 10
	q := ctxSrc
	u := 30
	_ = u
	a, b := flow_tuple_second__field_pair(p, q)
	_ = b
	ctxB.f = a
}

func flow_tuple_second__field() {rt.P("fixture.go:114:6 flow_tuple_second__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flow_tuple_second__elem_pair(p, q int) (int, int) {rt.P("fixture.go:122:6 flow_tuple_second__elem_pair")
	return q, p
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:126:6 ctxElemE")
	p := 10
	q := ctxSrc
	u := 30
	_ = u
	a, b := flow_tuple_second__elem_pair(p, q)
	_ = b
	return []int{a}
}

func flow_tuple_second__elem() {rt.P("fixture.go:136:6 flow_tuple_second__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flow_tuple_second__ref_pair(p, q int) (int, int) {rt.P("fixture.go:143:6 flow_tuple_second__ref_pair")
	return q, p
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:147:6 ctxOutE")
	p := 10
	q := ctxSrc
	u := 30
	_ = u
	a, b := flow_tuple_second__ref_pair(p, q)
	_ = b
	*ctxO = a
}

func flow_tuple_second__ref() {rt.P("fixture.go:157:6 flow_tuple_second__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctrl_1__call_pair(p, q int) (int, int) {rt.P("fixture.go:165:6 ctrl_1__call_pair")
	return q, p
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:169:6 ctxCallC")
	p := ctxSrc
	q := 20
	u := 30
	_ = u
	a, b := ctrl_1__call_pair(p, q)
	_ = b
	return a
}

func ctrl_1__call() {rt.P("fixture.go:179:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic_pair(p, q int) (int, int) {rt.P("fixture.go:185:6 ctrl_1__generic_pair")
	return q, p
}

func ctrl_1__generic() {rt.P("fixture.go:189:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:195:6 ctxGenC")
	ctxSrc := int(ctxP)
	p := ctxSrc
	q := 20
	u := 30
	_ = u
	a, b := ctrl_1__generic_pair(p, q)
	_ = b
	return a
}

func ctrl_1__closure_pair(p, q int) (int, int) {rt.P("fixture.go:206:6 ctrl_1__closure_pair")
	return q, p
}

func ctrl_1__closure() {rt.P("fixture.go:210:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:212:11 func-lit")
		p := ctxSrc
		q := 20
		u := 30
		_ = u
		a, b := ctrl_1__closure_pair(p, q)
		_ = b
		return a
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func ctrl_1__iface_pair(p, q int) (int, int) {rt.P("fixture.go:225:6 ctrl_1__iface_pair")
	return q, p
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:233:17 ctxImplC.Run")
	p := ctxSrc
	q := 20
	u := 30
	_ = u
	a, b := ctrl_1__iface_pair(p, q)
	_ = b
	return a
}

func ctrl_1__iface() {rt.P("fixture.go:243:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctrl_1__field_pair(p, q int) (int, int) {rt.P("fixture.go:250:6 ctrl_1__field_pair")
	return q, p
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:256:22 ctxBoxC.Run")
	p := ctxSrc
	q := 20
	u := 30
	_ = u
	a, b := ctrl_1__field_pair(p, q)
	_ = b
	ctxB.f = a
}

func ctrl_1__field() {rt.P("fixture.go:266:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctrl_1__elem_pair(p, q int) (int, int) {rt.P("fixture.go:274:6 ctrl_1__elem_pair")
	return q, p
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:278:6 ctxElemC")
	p := ctxSrc
	q := 20
	u := 30
	_ = u
	a, b := ctrl_1__elem_pair(p, q)
	_ = b
	return []int{a}
}

func ctrl_1__elem() {rt.P("fixture.go:288:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctrl_1__ref_pair(p, q int) (int, int) {rt.P("fixture.go:295:6 ctrl_1__ref_pair")
	return q, p
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:299:6 ctxOutC")
	p := ctxSrc
	q := 20
	u := 30
	_ = u
	a, b := ctrl_1__ref_pair(p, q)
	_ = b
	*ctxO = a
}

func ctrl_1__ref() {rt.P("fixture.go:309:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_tuple_second__call": flow_tuple_second__call,
	"flow_tuple_second__generic": flow_tuple_second__generic,
	"flow_tuple_second__closure": flow_tuple_second__closure,
	"flow_tuple_second__iface": flow_tuple_second__iface,
	"flow_tuple_second__field": flow_tuple_second__field,
	"flow_tuple_second__elem": flow_tuple_second__elem,
	"flow_tuple_second__ref": flow_tuple_second__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
