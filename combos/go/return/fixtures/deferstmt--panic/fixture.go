package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/deferstmt--panic/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_panic_value__call_recover(a int) (r int) {rt.P("fixture.go:14:6 flow_panic_value__call_recover")
	defer func() {rt.P("fixture.go:15:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:22:6 ctxCallE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__call_recover(a)
	return r
}

func flow_panic_value__call() {rt.P("fixture.go:30:6 flow_panic_value__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_panic_value__generic_recover(a int) (r int) {rt.P("fixture.go:36:6 flow_panic_value__generic_recover")
	defer func() {rt.P("fixture.go:37:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func flow_panic_value__generic() {rt.P("fixture.go:44:6 flow_panic_value__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:50:6 ctxGenE")
	ctxSrc := int(ctxP)
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__generic_recover(a)
	return r
}

func flow_panic_value__file_recover(a int) (r int) {rt.P("fixture.go:59:6 flow_panic_value__file_recover")
	defer func() {rt.P("fixture.go:60:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func flow_panic_value__file() {rt.P("fixture.go:67:6 flow_panic_value__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_panic_value__pkg() {rt.P("fixture.go:73:6 flow_panic_value__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_panic_value__closure_recover(a int) (r int) {rt.P("fixture.go:79:6 flow_panic_value__closure_recover")
	defer func() {rt.P("fixture.go:80:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func flow_panic_value__closure() {rt.P("fixture.go:87:6 flow_panic_value__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:89:11 func-lit")
		a := ctxSrc
		u := 20
		_ = u
		r := flow_panic_value__closure_recover(a)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flow_panic_value__iface_recover(a int) (r int) {rt.P("fixture.go:100:6 flow_panic_value__iface_recover")
	defer func() {rt.P("fixture.go:101:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:112:17 ctxImplE.Run")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__iface_recover(a)
	return r
}

func flow_panic_value__iface() {rt.P("fixture.go:120:6 flow_panic_value__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flow_panic_value__field_recover(a int) (r int) {rt.P("fixture.go:127:6 flow_panic_value__field_recover")
	defer func() {rt.P("fixture.go:128:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:137:22 ctxBoxE.Run")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__field_recover(a)
	ctxB.f = r
}

func flow_panic_value__field() {rt.P("fixture.go:145:6 flow_panic_value__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flow_panic_value__elem_recover(a int) (r int) {rt.P("fixture.go:153:6 flow_panic_value__elem_recover")
	defer func() {rt.P("fixture.go:154:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:161:6 ctxElemE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__elem_recover(a)
	return []int{r}
}

func flow_panic_value__elem() {rt.P("fixture.go:169:6 flow_panic_value__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flow_panic_value__ref_recover(a int) (r int) {rt.P("fixture.go:176:6 flow_panic_value__ref_recover")
	defer func() {rt.P("fixture.go:177:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:184:6 ctxOutE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__ref_recover(a)
	*ctxO = r
}

func flow_panic_value__ref() {rt.P("fixture.go:192:6 flow_panic_value__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctrl_1__call_recover(a int) (r int) {rt.P("fixture.go:200:6 ctrl_1__call_recover")
	defer func() {rt.P("fixture.go:201:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:208:6 ctxCallC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__call_recover(a)
	return r
}

func ctrl_1__call() {rt.P("fixture.go:216:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic_recover(a int) (r int) {rt.P("fixture.go:222:6 ctrl_1__generic_recover")
	defer func() {rt.P("fixture.go:223:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctrl_1__generic() {rt.P("fixture.go:230:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:236:6 ctxGenC")
	ctxSrc := int(ctxP)
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__generic_recover(a)
	return r
}

func ctrl_1__file_recover(a int) (r int) {rt.P("fixture.go:245:6 ctrl_1__file_recover")
	defer func() {rt.P("fixture.go:246:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctrl_1__file() {rt.P("fixture.go:253:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:259:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure_recover(a int) (r int) {rt.P("fixture.go:265:6 ctrl_1__closure_recover")
	defer func() {rt.P("fixture.go:266:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctrl_1__closure() {rt.P("fixture.go:273:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:275:11 func-lit")
		a := 10
		u := ctxSrc
		_ = u
		r := ctrl_1__closure_recover(a)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func ctrl_1__iface_recover(a int) (r int) {rt.P("fixture.go:286:6 ctrl_1__iface_recover")
	defer func() {rt.P("fixture.go:287:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:298:17 ctxImplC.Run")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__iface_recover(a)
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:306:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctrl_1__field_recover(a int) (r int) {rt.P("fixture.go:313:6 ctrl_1__field_recover")
	defer func() {rt.P("fixture.go:314:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:323:22 ctxBoxC.Run")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__field_recover(a)
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:331:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctrl_1__elem_recover(a int) (r int) {rt.P("fixture.go:339:6 ctrl_1__elem_recover")
	defer func() {rt.P("fixture.go:340:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:347:6 ctxElemC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__elem_recover(a)
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:355:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctrl_1__ref_recover(a int) (r int) {rt.P("fixture.go:362:6 ctrl_1__ref_recover")
	defer func() {rt.P("fixture.go:363:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:370:6 ctxOutC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__ref_recover(a)
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:378:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_panic_value__call": flow_panic_value__call,
	"flow_panic_value__generic": flow_panic_value__generic,
	"flow_panic_value__file": flow_panic_value__file,
	"flow_panic_value__pkg": flow_panic_value__pkg,
	"flow_panic_value__closure": flow_panic_value__closure,
	"flow_panic_value__iface": flow_panic_value__iface,
	"flow_panic_value__field": flow_panic_value__field,
	"flow_panic_value__elem": flow_panic_value__elem,
	"flow_panic_value__ref": flow_panic_value__ref,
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
