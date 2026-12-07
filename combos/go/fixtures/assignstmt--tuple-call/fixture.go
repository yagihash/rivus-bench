package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/assignstmt--tuple-call/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_tuple_second__call_pair(p, q int) (int, int) {rt.P("fixture.go:14:6 flow_tuple_second__call_pair")
	return q, p
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:18:6 ctxCallE")
	p := 10
	q := ctxSrc
	u := 30
	_ = u
	a, b := flow_tuple_second__call_pair(p, q)
	_ = b
	sink(a)
}

func flow_tuple_second__call() {rt.P("fixture.go:28:6 flow_tuple_second__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_tuple_second__generic_pair(p, q int) (int, int) {rt.P("fixture.go:33:6 flow_tuple_second__generic_pair")
	return q, p
}

func flow_tuple_second__generic() {rt.P("fixture.go:37:6 flow_tuple_second__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:42:6 ctxGenE")
	ctxSrc := int(ctxP)
	p := 10
	q := ctxSrc
	u := 30
	_ = u
	a, b := flow_tuple_second__generic_pair(p, q)
	_ = b
	sink(a)
}

func flow_tuple_second__file_pair(p, q int) (int, int) {rt.P("fixture.go:53:6 flow_tuple_second__file_pair")
	return q, p
}

func flow_tuple_second__file() {rt.P("fixture.go:57:6 flow_tuple_second__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_tuple_second__pkg() {rt.P("fixture.go:62:6 flow_tuple_second__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_tuple_second__closure_pair(p, q int) (int, int) {rt.P("fixture.go:67:6 flow_tuple_second__closure_pair")
	return q, p
}

func flow_tuple_second__closure() {rt.P("fixture.go:71:6 flow_tuple_second__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:73:11 func-lit")
		p := 10
		q := ctxSrc
		u := 30
		_ = u
		a, b := flow_tuple_second__closure_pair(p, q)
		_ = b
		sink(a)
	}
	ctxCl()
}

func flow_tuple_second__iface_pair(p, q int) (int, int) {rt.P("fixture.go:85:6 flow_tuple_second__iface_pair")
	return q, p
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:93:17 ctxImplE.Run")
	p := 10
	q := ctxSrc
	u := 30
	_ = u
	a, b := flow_tuple_second__iface_pair(p, q)
	_ = b
	sink(a)
}

func flow_tuple_second__iface() {rt.P("fixture.go:103:6 flow_tuple_second__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flow_tuple_second__field_pair(p, q int) (int, int) {rt.P("fixture.go:109:6 flow_tuple_second__field_pair")
	return q, p
}

type ctxBoxE struct{ f int }

func flow_tuple_second__field() {rt.P("fixture.go:115:6 flow_tuple_second__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	p := 10
	q := ctxSrc
	u := 30
	_ = u
	a, b := flow_tuple_second__field_pair(p, q)
	_ = b
	sink(a)
}

func flow_tuple_second__elem_pair(p, q int) (int, int) {rt.P("fixture.go:129:6 flow_tuple_second__elem_pair")
	return q, p
}

func flow_tuple_second__elem() {rt.P("fixture.go:133:6 flow_tuple_second__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	p := 10
	q := ctxSrc
	u := 30
	_ = u
	a, b := flow_tuple_second__elem_pair(p, q)
	_ = b
	sink(a)
}

func flow_tuple_second__ref_pair(p, q int) (int, int) {rt.P("fixture.go:146:6 flow_tuple_second__ref_pair")
	return q, p
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:150:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_tuple_second__ref() {rt.P("fixture.go:154:6 flow_tuple_second__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	p := 10
	q := ctxSrc
	u := 30
	_ = u
	a, b := flow_tuple_second__ref_pair(p, q)
	_ = b
	sink(a)
}

func ctrl_1__call_pair(p, q int) (int, int) {rt.P("fixture.go:168:6 ctrl_1__call_pair")
	return q, p
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:172:6 ctxCallC")
	p := ctxSrc
	q := 20
	u := 30
	_ = u
	a, b := ctrl_1__call_pair(p, q)
	_ = b
	sink(a)
}

func ctrl_1__call() {rt.P("fixture.go:182:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic_pair(p, q int) (int, int) {rt.P("fixture.go:187:6 ctrl_1__generic_pair")
	return q, p
}

func ctrl_1__generic() {rt.P("fixture.go:191:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:196:6 ctxGenC")
	ctxSrc := int(ctxP)
	p := ctxSrc
	q := 20
	u := 30
	_ = u
	a, b := ctrl_1__generic_pair(p, q)
	_ = b
	sink(a)
}

func ctrl_1__file_pair(p, q int) (int, int) {rt.P("fixture.go:207:6 ctrl_1__file_pair")
	return q, p
}

func ctrl_1__file() {rt.P("fixture.go:211:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:216:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure_pair(p, q int) (int, int) {rt.P("fixture.go:221:6 ctrl_1__closure_pair")
	return q, p
}

func ctrl_1__closure() {rt.P("fixture.go:225:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:227:11 func-lit")
		p := ctxSrc
		q := 20
		u := 30
		_ = u
		a, b := ctrl_1__closure_pair(p, q)
		_ = b
		sink(a)
	}
	ctxCl()
}

func ctrl_1__iface_pair(p, q int) (int, int) {rt.P("fixture.go:239:6 ctrl_1__iface_pair")
	return q, p
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:247:17 ctxImplC.Run")
	p := ctxSrc
	q := 20
	u := 30
	_ = u
	a, b := ctrl_1__iface_pair(p, q)
	_ = b
	sink(a)
}

func ctrl_1__iface() {rt.P("fixture.go:257:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func ctrl_1__field_pair(p, q int) (int, int) {rt.P("fixture.go:263:6 ctrl_1__field_pair")
	return q, p
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:269:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	p := ctxSrc
	q := 20
	u := 30
	_ = u
	a, b := ctrl_1__field_pair(p, q)
	_ = b
	sink(a)
}

func ctrl_1__elem_pair(p, q int) (int, int) {rt.P("fixture.go:283:6 ctrl_1__elem_pair")
	return q, p
}

func ctrl_1__elem() {rt.P("fixture.go:287:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	p := ctxSrc
	q := 20
	u := 30
	_ = u
	a, b := ctrl_1__elem_pair(p, q)
	_ = b
	sink(a)
}

func ctrl_1__ref_pair(p, q int) (int, int) {rt.P("fixture.go:300:6 ctrl_1__ref_pair")
	return q, p
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:304:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:308:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	p := ctxSrc
	q := 20
	u := 30
	_ = u
	a, b := ctrl_1__ref_pair(p, q)
	_ = b
	sink(a)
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
