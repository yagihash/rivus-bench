package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/assignstmt--tuple-call/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_tuple_second__call_pair(p, q int) (int, int) {rt.P("fixture.go:14:6 flow_tuple_second__call_pair")
	return q, p
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:18:6 ctxCallE")
	p := 10
	q := ctxSrc
	u := 30
	_ = u
	a, b := flow_tuple_second__call_pair(p, q)
	_ = b
	return a
}

func flow_tuple_second__call() {rt.P("fixture.go:28:6 flow_tuple_second__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_tuple_second__generic_pair(p, q int) (int, int) {rt.P("fixture.go:34:6 flow_tuple_second__generic_pair")
	return q, p
}

func flow_tuple_second__generic() {rt.P("fixture.go:38:6 flow_tuple_second__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:44:6 ctxGenE")
	ctxSrc := int(ctxP)
	p := 10
	q := ctxSrc
	u := 30
	_ = u
	a, b := flow_tuple_second__generic_pair(p, q)
	_ = b
	return a
}

func flow_tuple_second__file_pair(p, q int) (int, int) {rt.P("fixture.go:55:6 flow_tuple_second__file_pair")
	return q, p
}

func flow_tuple_second__file() {rt.P("fixture.go:59:6 flow_tuple_second__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_tuple_second__pkg() {rt.P("fixture.go:65:6 flow_tuple_second__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_tuple_second__closure_pair(p, q int) (int, int) {rt.P("fixture.go:71:6 flow_tuple_second__closure_pair")
	return q, p
}

func flow_tuple_second__closure() {rt.P("fixture.go:75:6 flow_tuple_second__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:77:11 func-lit")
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

func flow_tuple_second__iface_pair(p, q int) (int, int) {rt.P("fixture.go:90:6 flow_tuple_second__iface_pair")
	return q, p
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:98:17 ctxImplE.Run")
	p := 10
	q := ctxSrc
	u := 30
	_ = u
	a, b := flow_tuple_second__iface_pair(p, q)
	_ = b
	return a
}

func flow_tuple_second__iface() {rt.P("fixture.go:108:6 flow_tuple_second__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flow_tuple_second__field_pair(p, q int) (int, int) {rt.P("fixture.go:115:6 flow_tuple_second__field_pair")
	return q, p
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:121:22 ctxBoxE.Run")
	p := 10
	q := ctxSrc
	u := 30
	_ = u
	a, b := flow_tuple_second__field_pair(p, q)
	_ = b
	ctxB.f = a
}

func flow_tuple_second__field() {rt.P("fixture.go:131:6 flow_tuple_second__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flow_tuple_second__elem_pair(p, q int) (int, int) {rt.P("fixture.go:139:6 flow_tuple_second__elem_pair")
	return q, p
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:143:6 ctxElemE")
	p := 10
	q := ctxSrc
	u := 30
	_ = u
	a, b := flow_tuple_second__elem_pair(p, q)
	_ = b
	return []int{a}
}

func flow_tuple_second__elem() {rt.P("fixture.go:153:6 flow_tuple_second__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flow_tuple_second__ref_pair(p, q int) (int, int) {rt.P("fixture.go:160:6 flow_tuple_second__ref_pair")
	return q, p
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:164:6 ctxOutE")
	p := 10
	q := ctxSrc
	u := 30
	_ = u
	a, b := flow_tuple_second__ref_pair(p, q)
	_ = b
	*ctxO = a
}

func flow_tuple_second__ref() {rt.P("fixture.go:174:6 flow_tuple_second__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctrl_1__call_pair(p, q int) (int, int) {rt.P("fixture.go:182:6 ctrl_1__call_pair")
	return q, p
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:186:6 ctxCallC")
	p := ctxSrc
	q := 20
	u := 30
	_ = u
	a, b := ctrl_1__call_pair(p, q)
	_ = b
	return a
}

func ctrl_1__call() {rt.P("fixture.go:196:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic_pair(p, q int) (int, int) {rt.P("fixture.go:202:6 ctrl_1__generic_pair")
	return q, p
}

func ctrl_1__generic() {rt.P("fixture.go:206:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:212:6 ctxGenC")
	ctxSrc := int(ctxP)
	p := ctxSrc
	q := 20
	u := 30
	_ = u
	a, b := ctrl_1__generic_pair(p, q)
	_ = b
	return a
}

func ctrl_1__file_pair(p, q int) (int, int) {rt.P("fixture.go:223:6 ctrl_1__file_pair")
	return q, p
}

func ctrl_1__file() {rt.P("fixture.go:227:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:233:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure_pair(p, q int) (int, int) {rt.P("fixture.go:239:6 ctrl_1__closure_pair")
	return q, p
}

func ctrl_1__closure() {rt.P("fixture.go:243:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:245:11 func-lit")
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

func ctrl_1__iface_pair(p, q int) (int, int) {rt.P("fixture.go:258:6 ctrl_1__iface_pair")
	return q, p
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:266:17 ctxImplC.Run")
	p := ctxSrc
	q := 20
	u := 30
	_ = u
	a, b := ctrl_1__iface_pair(p, q)
	_ = b
	return a
}

func ctrl_1__iface() {rt.P("fixture.go:276:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctrl_1__field_pair(p, q int) (int, int) {rt.P("fixture.go:283:6 ctrl_1__field_pair")
	return q, p
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:289:22 ctxBoxC.Run")
	p := ctxSrc
	q := 20
	u := 30
	_ = u
	a, b := ctrl_1__field_pair(p, q)
	_ = b
	ctxB.f = a
}

func ctrl_1__field() {rt.P("fixture.go:299:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctrl_1__elem_pair(p, q int) (int, int) {rt.P("fixture.go:307:6 ctrl_1__elem_pair")
	return q, p
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:311:6 ctxElemC")
	p := ctxSrc
	q := 20
	u := 30
	_ = u
	a, b := ctrl_1__elem_pair(p, q)
	_ = b
	return []int{a}
}

func ctrl_1__elem() {rt.P("fixture.go:321:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctrl_1__ref_pair(p, q int) (int, int) {rt.P("fixture.go:328:6 ctrl_1__ref_pair")
	return q, p
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:332:6 ctxOutC")
	p := ctxSrc
	q := 20
	u := 30
	_ = u
	a, b := ctrl_1__ref_pair(p, q)
	_ = b
	*ctxO = a
}

func ctrl_1__ref() {rt.P("fixture.go:342:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_tuple_second__call": flow_tuple_second__call,
	"flow_tuple_second__generic": flow_tuple_second__generic,
	"flow_tuple_second__file": flow_tuple_second__file,
	"flow_tuple_second__pkg": flow_tuple_second__pkg,
	"flow_tuple_second__closure": flow_tuple_second__closure,
	"flow_tuple_second__iface": flow_tuple_second__iface,
	"flow_tuple_second__field": flow_tuple_second__field,
	"flow_tuple_second__elem": flow_tuple_second__elem,
	"flow_tuple_second__ref": flow_tuple_second__ref,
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
