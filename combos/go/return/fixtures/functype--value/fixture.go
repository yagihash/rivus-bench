package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/functype--value/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_value_call__call_keep(n int) int {rt.P("fixture.go:14:6 flow_value_call__call_keep")
	return n
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:18:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__call_keep
	r := f(x)
	return r
}

func flow_value_call__call() {rt.P("fixture.go:27:6 flow_value_call__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_value_call__generic_keep(n int) int {rt.P("fixture.go:33:6 flow_value_call__generic_keep")
	return n
}

func flow_value_call__generic() {rt.P("fixture.go:37:6 flow_value_call__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:43:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__generic_keep
	r := f(x)
	return r
}

func flow_value_call__file_keep(n int) int {rt.P("fixture.go:53:6 flow_value_call__file_keep")
	return n
}

func flow_value_call__file() {rt.P("fixture.go:57:6 flow_value_call__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_value_call__pkg() {rt.P("fixture.go:63:6 flow_value_call__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_value_call__closure_keep(n int) int {rt.P("fixture.go:69:6 flow_value_call__closure_keep")
	return n
}

func flow_value_call__closure() {rt.P("fixture.go:73:6 flow_value_call__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:75:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		f := flow_value_call__closure_keep
		r := f(x)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flow_value_call__iface_keep(n int) int {rt.P("fixture.go:87:6 flow_value_call__iface_keep")
	return n
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:95:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__iface_keep
	r := f(x)
	return r
}

func flow_value_call__iface() {rt.P("fixture.go:104:6 flow_value_call__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flow_value_call__field_keep(n int) int {rt.P("fixture.go:111:6 flow_value_call__field_keep")
	return n
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:117:22 ctxBoxE.Run")
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__field_keep
	r := f(x)
	ctxB.f = r
}

func flow_value_call__field() {rt.P("fixture.go:126:6 flow_value_call__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flow_value_call__elem_keep(n int) int {rt.P("fixture.go:134:6 flow_value_call__elem_keep")
	return n
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:138:6 ctxElemE")
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__elem_keep
	r := f(x)
	return []int{r}
}

func flow_value_call__elem() {rt.P("fixture.go:147:6 flow_value_call__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flow_value_call__ref_keep(n int) int {rt.P("fixture.go:154:6 flow_value_call__ref_keep")
	return n
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:158:6 ctxOutE")
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__ref_keep
	r := f(x)
	*ctxO = r
}

func flow_value_call__ref() {rt.P("fixture.go:167:6 flow_value_call__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctrl_1__call_keep(n int) int {rt.P("fixture.go:175:6 ctrl_1__call_keep")
	return n
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:179:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__call_keep
	r := f(x)
	return r
}

func ctrl_1__call() {rt.P("fixture.go:188:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic_keep(n int) int {rt.P("fixture.go:194:6 ctrl_1__generic_keep")
	return n
}

func ctrl_1__generic() {rt.P("fixture.go:198:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:204:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__generic_keep
	r := f(x)
	return r
}

func ctrl_1__file_keep(n int) int {rt.P("fixture.go:214:6 ctrl_1__file_keep")
	return n
}

func ctrl_1__file() {rt.P("fixture.go:218:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:224:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure_keep(n int) int {rt.P("fixture.go:230:6 ctrl_1__closure_keep")
	return n
}

func ctrl_1__closure() {rt.P("fixture.go:234:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:236:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		f := ctrl_1__closure_keep
		r := f(x)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func ctrl_1__iface_keep(n int) int {rt.P("fixture.go:248:6 ctrl_1__iface_keep")
	return n
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:256:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__iface_keep
	r := f(x)
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:265:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctrl_1__field_keep(n int) int {rt.P("fixture.go:272:6 ctrl_1__field_keep")
	return n
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:278:22 ctxBoxC.Run")
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__field_keep
	r := f(x)
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:287:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctrl_1__elem_keep(n int) int {rt.P("fixture.go:295:6 ctrl_1__elem_keep")
	return n
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:299:6 ctxElemC")
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__elem_keep
	r := f(x)
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:308:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctrl_1__ref_keep(n int) int {rt.P("fixture.go:315:6 ctrl_1__ref_keep")
	return n
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:319:6 ctxOutC")
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__ref_keep
	r := f(x)
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:328:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
