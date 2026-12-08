package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/deferstmt--named-result/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_defer_result__call_named(a int) (r int) {rt.P("fixture.go:14:6 flow_defer_result__call_named")
	defer func() {rt.P("fixture.go:15:8 func-lit")
		r += a
	}()
	return 0
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:21:6 ctxCallE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__call_named(a)
	return r
}

func flow_defer_result__call() {rt.P("fixture.go:29:6 flow_defer_result__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_defer_result__generic_named(a int) (r int) {rt.P("fixture.go:35:6 flow_defer_result__generic_named")
	defer func() {rt.P("fixture.go:36:8 func-lit")
		r += a
	}()
	return 0
}

func flow_defer_result__generic() {rt.P("fixture.go:42:6 flow_defer_result__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:48:6 ctxGenE")
	ctxSrc := int(ctxP)
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__generic_named(a)
	return r
}

func flow_defer_result__file_named(a int) (r int) {rt.P("fixture.go:57:6 flow_defer_result__file_named")
	defer func() {rt.P("fixture.go:58:8 func-lit")
		r += a
	}()
	return 0
}

func flow_defer_result__file() {rt.P("fixture.go:64:6 flow_defer_result__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_defer_result__pkg() {rt.P("fixture.go:70:6 flow_defer_result__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_defer_result__closure_named(a int) (r int) {rt.P("fixture.go:76:6 flow_defer_result__closure_named")
	defer func() {rt.P("fixture.go:77:8 func-lit")
		r += a
	}()
	return 0
}

func flow_defer_result__closure() {rt.P("fixture.go:83:6 flow_defer_result__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:85:11 func-lit")
		a := ctxSrc
		u := 20
		_ = u
		r := flow_defer_result__closure_named(a)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flow_defer_result__iface_named(a int) (r int) {rt.P("fixture.go:96:6 flow_defer_result__iface_named")
	defer func() {rt.P("fixture.go:97:8 func-lit")
		r += a
	}()
	return 0
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:107:17 ctxImplE.Run")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__iface_named(a)
	return r
}

func flow_defer_result__iface() {rt.P("fixture.go:115:6 flow_defer_result__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flow_defer_result__field_named(a int) (r int) {rt.P("fixture.go:122:6 flow_defer_result__field_named")
	defer func() {rt.P("fixture.go:123:8 func-lit")
		r += a
	}()
	return 0
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:131:22 ctxBoxE.Run")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__field_named(a)
	ctxB.f = r
}

func flow_defer_result__field() {rt.P("fixture.go:139:6 flow_defer_result__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flow_defer_result__elem_named(a int) (r int) {rt.P("fixture.go:147:6 flow_defer_result__elem_named")
	defer func() {rt.P("fixture.go:148:8 func-lit")
		r += a
	}()
	return 0
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:154:6 ctxElemE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__elem_named(a)
	return []int{r}
}

func flow_defer_result__elem() {rt.P("fixture.go:162:6 flow_defer_result__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flow_defer_result__ref_named(a int) (r int) {rt.P("fixture.go:169:6 flow_defer_result__ref_named")
	defer func() {rt.P("fixture.go:170:8 func-lit")
		r += a
	}()
	return 0
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:176:6 ctxOutE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__ref_named(a)
	*ctxO = r
}

func flow_defer_result__ref() {rt.P("fixture.go:184:6 flow_defer_result__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctrl_1__call_named(a int) (r int) {rt.P("fixture.go:192:6 ctrl_1__call_named")
	defer func() {rt.P("fixture.go:193:8 func-lit")
		r += a
	}()
	return 0
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:199:6 ctxCallC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__call_named(a)
	return r
}

func ctrl_1__call() {rt.P("fixture.go:207:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic_named(a int) (r int) {rt.P("fixture.go:213:6 ctrl_1__generic_named")
	defer func() {rt.P("fixture.go:214:8 func-lit")
		r += a
	}()
	return 0
}

func ctrl_1__generic() {rt.P("fixture.go:220:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:226:6 ctxGenC")
	ctxSrc := int(ctxP)
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__generic_named(a)
	return r
}

func ctrl_1__file_named(a int) (r int) {rt.P("fixture.go:235:6 ctrl_1__file_named")
	defer func() {rt.P("fixture.go:236:8 func-lit")
		r += a
	}()
	return 0
}

func ctrl_1__file() {rt.P("fixture.go:242:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:248:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure_named(a int) (r int) {rt.P("fixture.go:254:6 ctrl_1__closure_named")
	defer func() {rt.P("fixture.go:255:8 func-lit")
		r += a
	}()
	return 0
}

func ctrl_1__closure() {rt.P("fixture.go:261:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:263:11 func-lit")
		a := 10
		u := ctxSrc
		_ = u
		r := ctrl_1__closure_named(a)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func ctrl_1__iface_named(a int) (r int) {rt.P("fixture.go:274:6 ctrl_1__iface_named")
	defer func() {rt.P("fixture.go:275:8 func-lit")
		r += a
	}()
	return 0
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:285:17 ctxImplC.Run")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__iface_named(a)
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:293:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctrl_1__field_named(a int) (r int) {rt.P("fixture.go:300:6 ctrl_1__field_named")
	defer func() {rt.P("fixture.go:301:8 func-lit")
		r += a
	}()
	return 0
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:309:22 ctxBoxC.Run")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__field_named(a)
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:317:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctrl_1__elem_named(a int) (r int) {rt.P("fixture.go:325:6 ctrl_1__elem_named")
	defer func() {rt.P("fixture.go:326:8 func-lit")
		r += a
	}()
	return 0
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:332:6 ctxElemC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__elem_named(a)
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:340:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctrl_1__ref_named(a int) (r int) {rt.P("fixture.go:347:6 ctrl_1__ref_named")
	defer func() {rt.P("fixture.go:348:8 func-lit")
		r += a
	}()
	return 0
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:354:6 ctxOutC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__ref_named(a)
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:362:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_defer_result__call": flow_defer_result__call,
	"flow_defer_result__generic": flow_defer_result__generic,
	"flow_defer_result__file": flow_defer_result__file,
	"flow_defer_result__pkg": flow_defer_result__pkg,
	"flow_defer_result__closure": flow_defer_result__closure,
	"flow_defer_result__iface": flow_defer_result__iface,
	"flow_defer_result__field": flow_defer_result__field,
	"flow_defer_result__elem": flow_defer_result__elem,
	"flow_defer_result__ref": flow_defer_result__ref,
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
