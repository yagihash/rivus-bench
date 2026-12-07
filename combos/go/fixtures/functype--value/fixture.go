package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/functype--value/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_value_call__call_keep(n int) int {rt.P("fixture.go:14:6 flow_value_call__call_keep")
	return n
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:18:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__call_keep
	r := f(x)
	sink(r)
}

func flow_value_call__call() {rt.P("fixture.go:27:6 flow_value_call__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_value_call__generic_keep(n int) int {rt.P("fixture.go:32:6 flow_value_call__generic_keep")
	return n
}

func flow_value_call__generic() {rt.P("fixture.go:36:6 flow_value_call__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:41:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__generic_keep
	r := f(x)
	sink(r)
}

func flow_value_call__file_keep(n int) int {rt.P("fixture.go:51:6 flow_value_call__file_keep")
	return n
}

func flow_value_call__file() {rt.P("fixture.go:55:6 flow_value_call__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_value_call__pkg() {rt.P("fixture.go:60:6 flow_value_call__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_value_call__closure_keep(n int) int {rt.P("fixture.go:65:6 flow_value_call__closure_keep")
	return n
}

func flow_value_call__closure() {rt.P("fixture.go:69:6 flow_value_call__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:71:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		f := flow_value_call__closure_keep
		r := f(x)
		sink(r)
	}
	ctxCl()
}

func flow_value_call__iface_keep(n int) int {rt.P("fixture.go:82:6 flow_value_call__iface_keep")
	return n
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:90:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__iface_keep
	r := f(x)
	sink(r)
}

func flow_value_call__iface() {rt.P("fixture.go:99:6 flow_value_call__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flow_value_call__field_keep(n int) int {rt.P("fixture.go:105:6 flow_value_call__field_keep")
	return n
}

type ctxBoxE struct{ f int }

func flow_value_call__field() {rt.P("fixture.go:111:6 flow_value_call__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__field_keep
	r := f(x)
	sink(r)
}

func flow_value_call__elem_keep(n int) int {rt.P("fixture.go:124:6 flow_value_call__elem_keep")
	return n
}

func flow_value_call__elem() {rt.P("fixture.go:128:6 flow_value_call__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__elem_keep
	r := f(x)
	sink(r)
}

func flow_value_call__ref_keep(n int) int {rt.P("fixture.go:140:6 flow_value_call__ref_keep")
	return n
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:144:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_value_call__ref() {rt.P("fixture.go:148:6 flow_value_call__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__ref_keep
	r := f(x)
	sink(r)
}

func ctrl_1__call_keep(n int) int {rt.P("fixture.go:161:6 ctrl_1__call_keep")
	return n
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:165:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__call_keep
	r := f(x)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:174:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic_keep(n int) int {rt.P("fixture.go:179:6 ctrl_1__generic_keep")
	return n
}

func ctrl_1__generic() {rt.P("fixture.go:183:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:188:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__generic_keep
	r := f(x)
	sink(r)
}

func ctrl_1__file_keep(n int) int {rt.P("fixture.go:198:6 ctrl_1__file_keep")
	return n
}

func ctrl_1__file() {rt.P("fixture.go:202:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:207:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure_keep(n int) int {rt.P("fixture.go:212:6 ctrl_1__closure_keep")
	return n
}

func ctrl_1__closure() {rt.P("fixture.go:216:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:218:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		f := ctrl_1__closure_keep
		r := f(x)
		sink(r)
	}
	ctxCl()
}

func ctrl_1__iface_keep(n int) int {rt.P("fixture.go:229:6 ctrl_1__iface_keep")
	return n
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:237:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__iface_keep
	r := f(x)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:246:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func ctrl_1__field_keep(n int) int {rt.P("fixture.go:252:6 ctrl_1__field_keep")
	return n
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:258:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__field_keep
	r := f(x)
	sink(r)
}

func ctrl_1__elem_keep(n int) int {rt.P("fixture.go:271:6 ctrl_1__elem_keep")
	return n
}

func ctrl_1__elem() {rt.P("fixture.go:275:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__elem_keep
	r := f(x)
	sink(r)
}

func ctrl_1__ref_keep(n int) int {rt.P("fixture.go:287:6 ctrl_1__ref_keep")
	return n
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:291:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:295:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__ref_keep
	r := f(x)
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_value_call__call": flow_value_call__call,
	"flow_value_call__generic": flow_value_call__generic,
	"flow_value_call__file": flow_value_call__file,
	"flow_value_call__pkg": flow_value_call__pkg,
	"flow_value_call__closure": flow_value_call__closure,
	"flow_value_call__iface": flow_value_call__iface,
	"flow_value_call__field": flow_value_call__field,
	"flow_value_call__elem": flow_value_call__elem,
	"flow_value_call__ref": flow_value_call__ref,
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
