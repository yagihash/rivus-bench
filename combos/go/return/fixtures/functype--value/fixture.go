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

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:17:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__call_keep
	r := f(x)
	return r
}

func flow_value_call__call() {rt.P("fixture.go:26:6 flow_value_call__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_value_call__generic_keep(n int) int {rt.P("fixture.go:32:6 flow_value_call__generic_keep")
	return n
}

func flow_value_call__generic() {rt.P("fixture.go:36:6 flow_value_call__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:42:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__generic_keep
	r := f(x)
	return r
}

func flow_value_call__closure_keep(n int) int {rt.P("fixture.go:52:6 flow_value_call__closure_keep")
	return n
}

func flow_value_call__closure() {rt.P("fixture.go:56:6 flow_value_call__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:58:11 func-lit")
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

func flow_value_call__iface_keep(n int) int {rt.P("fixture.go:70:6 flow_value_call__iface_keep")
	return n
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:78:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__iface_keep
	r := f(x)
	return r
}

func flow_value_call__iface() {rt.P("fixture.go:87:6 flow_value_call__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flow_value_call__field_keep(n int) int {rt.P("fixture.go:94:6 flow_value_call__field_keep")
	return n
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:100:22 ctxBoxE.Run")
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__field_keep
	r := f(x)
	ctxB.f = r
}

func flow_value_call__field() {rt.P("fixture.go:109:6 flow_value_call__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flow_value_call__elem_keep(n int) int {rt.P("fixture.go:117:6 flow_value_call__elem_keep")
	return n
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:121:6 ctxElemE")
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__elem_keep
	r := f(x)
	return []int{r}
}

func flow_value_call__elem() {rt.P("fixture.go:130:6 flow_value_call__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flow_value_call__ref_keep(n int) int {rt.P("fixture.go:137:6 flow_value_call__ref_keep")
	return n
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:141:6 ctxOutE")
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__ref_keep
	r := f(x)
	*ctxO = r
}

func flow_value_call__ref() {rt.P("fixture.go:150:6 flow_value_call__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctrl_1__call_keep(n int) int {rt.P("fixture.go:158:6 ctrl_1__call_keep")
	return n
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:162:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__call_keep
	r := f(x)
	return r
}

func ctrl_1__call() {rt.P("fixture.go:171:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic_keep(n int) int {rt.P("fixture.go:177:6 ctrl_1__generic_keep")
	return n
}

func ctrl_1__generic() {rt.P("fixture.go:181:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:187:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__generic_keep
	r := f(x)
	return r
}

func ctrl_1__closure_keep(n int) int {rt.P("fixture.go:197:6 ctrl_1__closure_keep")
	return n
}

func ctrl_1__closure() {rt.P("fixture.go:201:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:203:11 func-lit")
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

func ctrl_1__iface_keep(n int) int {rt.P("fixture.go:215:6 ctrl_1__iface_keep")
	return n
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:223:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__iface_keep
	r := f(x)
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:232:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctrl_1__field_keep(n int) int {rt.P("fixture.go:239:6 ctrl_1__field_keep")
	return n
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:245:22 ctxBoxC.Run")
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__field_keep
	r := f(x)
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:254:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctrl_1__elem_keep(n int) int {rt.P("fixture.go:262:6 ctrl_1__elem_keep")
	return n
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:266:6 ctxElemC")
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__elem_keep
	r := f(x)
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:275:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctrl_1__ref_keep(n int) int {rt.P("fixture.go:282:6 ctrl_1__ref_keep")
	return n
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:286:6 ctxOutC")
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__ref_keep
	r := f(x)
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:295:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
