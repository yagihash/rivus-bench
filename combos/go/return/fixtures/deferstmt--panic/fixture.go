package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_panic_value__call_recover(a int) (r int) {rt.P("fixture.go:13:6 flow_panic_value__call_recover")
	defer func() {rt.P("fixture.go:14:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:21:6 ctxCallE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__call_recover(a)
	return r
}

func flow_panic_value__call() {rt.P("fixture.go:29:6 flow_panic_value__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_panic_value__generic_recover(a int) (r int) {rt.P("fixture.go:35:6 flow_panic_value__generic_recover")
	defer func() {rt.P("fixture.go:36:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func flow_panic_value__generic() {rt.P("fixture.go:43:6 flow_panic_value__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:49:6 ctxGenE")
	ctxSrc := int(ctxP)
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__generic_recover(a)
	return r
}

func flow_panic_value__closure_recover(a int) (r int) {rt.P("fixture.go:58:6 flow_panic_value__closure_recover")
	defer func() {rt.P("fixture.go:59:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func flow_panic_value__closure() {rt.P("fixture.go:66:6 flow_panic_value__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:68:11 func-lit")
		a := ctxSrc
		u := 20
		_ = u
		r := flow_panic_value__closure_recover(a)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flow_panic_value__iface_recover(a int) (r int) {rt.P("fixture.go:79:6 flow_panic_value__iface_recover")
	defer func() {rt.P("fixture.go:80:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:91:17 ctxImplE.Run")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__iface_recover(a)
	return r
}

func flow_panic_value__iface() {rt.P("fixture.go:99:6 flow_panic_value__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flow_panic_value__field_recover(a int) (r int) {rt.P("fixture.go:106:6 flow_panic_value__field_recover")
	defer func() {rt.P("fixture.go:107:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:116:22 ctxBoxE.Run")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__field_recover(a)
	ctxB.f = r
}

func flow_panic_value__field() {rt.P("fixture.go:124:6 flow_panic_value__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flow_panic_value__elem_recover(a int) (r int) {rt.P("fixture.go:132:6 flow_panic_value__elem_recover")
	defer func() {rt.P("fixture.go:133:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:140:6 ctxElemE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__elem_recover(a)
	return []int{r}
}

func flow_panic_value__elem() {rt.P("fixture.go:148:6 flow_panic_value__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flow_panic_value__ref_recover(a int) (r int) {rt.P("fixture.go:155:6 flow_panic_value__ref_recover")
	defer func() {rt.P("fixture.go:156:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:163:6 ctxOutE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__ref_recover(a)
	*ctxO = r
}

func flow_panic_value__ref() {rt.P("fixture.go:171:6 flow_panic_value__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctrl_1__call_recover(a int) (r int) {rt.P("fixture.go:179:6 ctrl_1__call_recover")
	defer func() {rt.P("fixture.go:180:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:187:6 ctxCallC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__call_recover(a)
	return r
}

func ctrl_1__call() {rt.P("fixture.go:195:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic_recover(a int) (r int) {rt.P("fixture.go:201:6 ctrl_1__generic_recover")
	defer func() {rt.P("fixture.go:202:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctrl_1__generic() {rt.P("fixture.go:209:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:215:6 ctxGenC")
	ctxSrc := int(ctxP)
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__generic_recover(a)
	return r
}

func ctrl_1__closure_recover(a int) (r int) {rt.P("fixture.go:224:6 ctrl_1__closure_recover")
	defer func() {rt.P("fixture.go:225:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctrl_1__closure() {rt.P("fixture.go:232:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:234:11 func-lit")
		a := 10
		u := ctxSrc
		_ = u
		r := ctrl_1__closure_recover(a)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func ctrl_1__iface_recover(a int) (r int) {rt.P("fixture.go:245:6 ctrl_1__iface_recover")
	defer func() {rt.P("fixture.go:246:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:257:17 ctxImplC.Run")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__iface_recover(a)
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:265:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctrl_1__field_recover(a int) (r int) {rt.P("fixture.go:272:6 ctrl_1__field_recover")
	defer func() {rt.P("fixture.go:273:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:282:22 ctxBoxC.Run")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__field_recover(a)
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:290:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctrl_1__elem_recover(a int) (r int) {rt.P("fixture.go:298:6 ctrl_1__elem_recover")
	defer func() {rt.P("fixture.go:299:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:306:6 ctxElemC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__elem_recover(a)
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:314:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctrl_1__ref_recover(a int) (r int) {rt.P("fixture.go:321:6 ctrl_1__ref_recover")
	defer func() {rt.P("fixture.go:322:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:329:6 ctxOutC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__ref_recover(a)
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:337:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_panic_value__call": flow_panic_value__call,
	"flow_panic_value__generic": flow_panic_value__generic,
	"flow_panic_value__closure": flow_panic_value__closure,
	"flow_panic_value__iface": flow_panic_value__iface,
	"flow_panic_value__field": flow_panic_value__field,
	"flow_panic_value__elem": flow_panic_value__elem,
	"flow_panic_value__ref": flow_panic_value__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
