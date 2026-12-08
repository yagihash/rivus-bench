package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_defer_result__call_named(a int) (r int) {rt.P("fixture.go:13:6 flow_defer_result__call_named")
	defer func() {rt.P("fixture.go:14:8 func-lit")
		r += a
	}()
	return 0
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:20:6 ctxCallE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__call_named(a)
	return r
}

func flow_defer_result__call() {rt.P("fixture.go:28:6 flow_defer_result__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_defer_result__generic_named(a int) (r int) {rt.P("fixture.go:34:6 flow_defer_result__generic_named")
	defer func() {rt.P("fixture.go:35:8 func-lit")
		r += a
	}()
	return 0
}

func flow_defer_result__generic() {rt.P("fixture.go:41:6 flow_defer_result__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:47:6 ctxGenE")
	ctxSrc := int(ctxP)
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__generic_named(a)
	return r
}

func flow_defer_result__closure_named(a int) (r int) {rt.P("fixture.go:56:6 flow_defer_result__closure_named")
	defer func() {rt.P("fixture.go:57:8 func-lit")
		r += a
	}()
	return 0
}

func flow_defer_result__closure() {rt.P("fixture.go:63:6 flow_defer_result__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:65:11 func-lit")
		a := ctxSrc
		u := 20
		_ = u
		r := flow_defer_result__closure_named(a)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flow_defer_result__iface_named(a int) (r int) {rt.P("fixture.go:76:6 flow_defer_result__iface_named")
	defer func() {rt.P("fixture.go:77:8 func-lit")
		r += a
	}()
	return 0
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:87:17 ctxImplE.Run")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__iface_named(a)
	return r
}

func flow_defer_result__iface() {rt.P("fixture.go:95:6 flow_defer_result__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flow_defer_result__field_named(a int) (r int) {rt.P("fixture.go:102:6 flow_defer_result__field_named")
	defer func() {rt.P("fixture.go:103:8 func-lit")
		r += a
	}()
	return 0
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:111:22 ctxBoxE.Run")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__field_named(a)
	ctxB.f = r
}

func flow_defer_result__field() {rt.P("fixture.go:119:6 flow_defer_result__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flow_defer_result__elem_named(a int) (r int) {rt.P("fixture.go:127:6 flow_defer_result__elem_named")
	defer func() {rt.P("fixture.go:128:8 func-lit")
		r += a
	}()
	return 0
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:134:6 ctxElemE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__elem_named(a)
	return []int{r}
}

func flow_defer_result__elem() {rt.P("fixture.go:142:6 flow_defer_result__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flow_defer_result__ref_named(a int) (r int) {rt.P("fixture.go:149:6 flow_defer_result__ref_named")
	defer func() {rt.P("fixture.go:150:8 func-lit")
		r += a
	}()
	return 0
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:156:6 ctxOutE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__ref_named(a)
	*ctxO = r
}

func flow_defer_result__ref() {rt.P("fixture.go:164:6 flow_defer_result__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctrl_1__call_named(a int) (r int) {rt.P("fixture.go:172:6 ctrl_1__call_named")
	defer func() {rt.P("fixture.go:173:8 func-lit")
		r += a
	}()
	return 0
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:179:6 ctxCallC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__call_named(a)
	return r
}

func ctrl_1__call() {rt.P("fixture.go:187:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic_named(a int) (r int) {rt.P("fixture.go:193:6 ctrl_1__generic_named")
	defer func() {rt.P("fixture.go:194:8 func-lit")
		r += a
	}()
	return 0
}

func ctrl_1__generic() {rt.P("fixture.go:200:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:206:6 ctxGenC")
	ctxSrc := int(ctxP)
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__generic_named(a)
	return r
}

func ctrl_1__closure_named(a int) (r int) {rt.P("fixture.go:215:6 ctrl_1__closure_named")
	defer func() {rt.P("fixture.go:216:8 func-lit")
		r += a
	}()
	return 0
}

func ctrl_1__closure() {rt.P("fixture.go:222:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:224:11 func-lit")
		a := 10
		u := ctxSrc
		_ = u
		r := ctrl_1__closure_named(a)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func ctrl_1__iface_named(a int) (r int) {rt.P("fixture.go:235:6 ctrl_1__iface_named")
	defer func() {rt.P("fixture.go:236:8 func-lit")
		r += a
	}()
	return 0
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:246:17 ctxImplC.Run")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__iface_named(a)
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:254:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctrl_1__field_named(a int) (r int) {rt.P("fixture.go:261:6 ctrl_1__field_named")
	defer func() {rt.P("fixture.go:262:8 func-lit")
		r += a
	}()
	return 0
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:270:22 ctxBoxC.Run")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__field_named(a)
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:278:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctrl_1__elem_named(a int) (r int) {rt.P("fixture.go:286:6 ctrl_1__elem_named")
	defer func() {rt.P("fixture.go:287:8 func-lit")
		r += a
	}()
	return 0
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:293:6 ctxElemC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__elem_named(a)
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:301:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctrl_1__ref_named(a int) (r int) {rt.P("fixture.go:308:6 ctrl_1__ref_named")
	defer func() {rt.P("fixture.go:309:8 func-lit")
		r += a
	}()
	return 0
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:315:6 ctxOutC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__ref_named(a)
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:323:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_defer_result__call": flow_defer_result__call,
	"flow_defer_result__generic": flow_defer_result__generic,
	"flow_defer_result__closure": flow_defer_result__closure,
	"flow_defer_result__iface": flow_defer_result__iface,
	"flow_defer_result__field": flow_defer_result__field,
	"flow_defer_result__elem": flow_defer_result__elem,
	"flow_defer_result__ref": flow_defer_result__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
