package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_value_call__call_keep(n int) int {rt.P("fixture.go:13:6 flow_value_call__call_keep")
	return n
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:17:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__call_keep
	r := f(x)
	sink(r)
}

func flow_value_call__call() {rt.P("fixture.go:26:6 flow_value_call__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_value_call__generic_keep(n int) int {rt.P("fixture.go:31:6 flow_value_call__generic_keep")
	return n
}

func flow_value_call__generic() {rt.P("fixture.go:35:6 flow_value_call__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:40:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__generic_keep
	r := f(x)
	sink(r)
}

func flow_value_call__closure_keep(n int) int {rt.P("fixture.go:50:6 flow_value_call__closure_keep")
	return n
}

func flow_value_call__closure() {rt.P("fixture.go:54:6 flow_value_call__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:56:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		f := flow_value_call__closure_keep
		r := f(x)
		sink(r)
	}
	ctxCl()
}

func flow_value_call__iface_keep(n int) int {rt.P("fixture.go:67:6 flow_value_call__iface_keep")
	return n
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:75:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__iface_keep
	r := f(x)
	sink(r)
}

func flow_value_call__iface() {rt.P("fixture.go:84:6 flow_value_call__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flow_value_call__field_keep(n int) int {rt.P("fixture.go:90:6 flow_value_call__field_keep")
	return n
}

type ctxBoxE struct{ f int }

func flow_value_call__field() {rt.P("fixture.go:96:6 flow_value_call__field")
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

func flow_value_call__elem_keep(n int) int {rt.P("fixture.go:109:6 flow_value_call__elem_keep")
	return n
}

func flow_value_call__elem() {rt.P("fixture.go:113:6 flow_value_call__elem")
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

func flow_value_call__ref_keep(n int) int {rt.P("fixture.go:125:6 flow_value_call__ref_keep")
	return n
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:129:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_value_call__ref() {rt.P("fixture.go:133:6 flow_value_call__ref")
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

func ctrl_1__call_keep(n int) int {rt.P("fixture.go:146:6 ctrl_1__call_keep")
	return n
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:150:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__call_keep
	r := f(x)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:159:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic_keep(n int) int {rt.P("fixture.go:164:6 ctrl_1__generic_keep")
	return n
}

func ctrl_1__generic() {rt.P("fixture.go:168:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:173:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__generic_keep
	r := f(x)
	sink(r)
}

func ctrl_1__closure_keep(n int) int {rt.P("fixture.go:183:6 ctrl_1__closure_keep")
	return n
}

func ctrl_1__closure() {rt.P("fixture.go:187:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:189:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		f := ctrl_1__closure_keep
		r := f(x)
		sink(r)
	}
	ctxCl()
}

func ctrl_1__iface_keep(n int) int {rt.P("fixture.go:200:6 ctrl_1__iface_keep")
	return n
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:208:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__iface_keep
	r := f(x)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:217:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func ctrl_1__field_keep(n int) int {rt.P("fixture.go:223:6 ctrl_1__field_keep")
	return n
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:229:6 ctrl_1__field")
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

func ctrl_1__elem_keep(n int) int {rt.P("fixture.go:242:6 ctrl_1__elem_keep")
	return n
}

func ctrl_1__elem() {rt.P("fixture.go:246:6 ctrl_1__elem")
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

func ctrl_1__ref_keep(n int) int {rt.P("fixture.go:258:6 ctrl_1__ref_keep")
	return n
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:262:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:266:6 ctrl_1__ref")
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
	"flow_value_call__closure": flow_value_call__closure,
	"flow_value_call__iface": flow_value_call__iface,
	"flow_value_call__field": flow_value_call__field,
	"flow_value_call__elem": flow_value_call__elem,
	"flow_value_call__ref": flow_value_call__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
