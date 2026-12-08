package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/deferstmt--recover-indirect/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_indirect_recover__call_try() any {rt.P("fixture.go:14:6 flow_indirect_recover__call_try")
	return recover()
}

func flow_indirect_recover__call_indirect(a int) (r int) {rt.P("fixture.go:18:6 flow_indirect_recover__call_indirect")
	defer func() {rt.P("fixture.go:19:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:23:8 func-lit")
		x := flow_indirect_recover__call_try()
		_ = x
	}()
	panic(a)
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:30:6 ctxCallE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__call_indirect(a)
	return r
}

func flow_indirect_recover__call() {rt.P("fixture.go:38:6 flow_indirect_recover__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_indirect_recover__generic_try() any {rt.P("fixture.go:44:6 flow_indirect_recover__generic_try")
	return recover()
}

func flow_indirect_recover__generic_indirect(a int) (r int) {rt.P("fixture.go:48:6 flow_indirect_recover__generic_indirect")
	defer func() {rt.P("fixture.go:49:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:53:8 func-lit")
		x := flow_indirect_recover__generic_try()
		_ = x
	}()
	panic(a)
}

func flow_indirect_recover__generic() {rt.P("fixture.go:60:6 flow_indirect_recover__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:66:6 ctxGenE")
	ctxSrc := int(ctxP)
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__generic_indirect(a)
	return r
}

func flow_indirect_recover__file_try() any {rt.P("fixture.go:75:6 flow_indirect_recover__file_try")
	return recover()
}

func flow_indirect_recover__file_indirect(a int) (r int) {rt.P("fixture.go:79:6 flow_indirect_recover__file_indirect")
	defer func() {rt.P("fixture.go:80:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:84:8 func-lit")
		x := flow_indirect_recover__file_try()
		_ = x
	}()
	panic(a)
}

func flow_indirect_recover__file() {rt.P("fixture.go:91:6 flow_indirect_recover__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_indirect_recover__pkg() {rt.P("fixture.go:97:6 flow_indirect_recover__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_indirect_recover__closure_try() any {rt.P("fixture.go:103:6 flow_indirect_recover__closure_try")
	return recover()
}

func flow_indirect_recover__closure_indirect(a int) (r int) {rt.P("fixture.go:107:6 flow_indirect_recover__closure_indirect")
	defer func() {rt.P("fixture.go:108:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:112:8 func-lit")
		x := flow_indirect_recover__closure_try()
		_ = x
	}()
	panic(a)
}

func flow_indirect_recover__closure() {rt.P("fixture.go:119:6 flow_indirect_recover__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:121:11 func-lit")
		a := ctxSrc
		u := 20
		_ = u
		r := flow_indirect_recover__closure_indirect(a)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flow_indirect_recover__iface_try() any {rt.P("fixture.go:132:6 flow_indirect_recover__iface_try")
	return recover()
}

func flow_indirect_recover__iface_indirect(a int) (r int) {rt.P("fixture.go:136:6 flow_indirect_recover__iface_indirect")
	defer func() {rt.P("fixture.go:137:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:141:8 func-lit")
		x := flow_indirect_recover__iface_try()
		_ = x
	}()
	panic(a)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:152:17 ctxImplE.Run")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__iface_indirect(a)
	return r
}

func flow_indirect_recover__iface() {rt.P("fixture.go:160:6 flow_indirect_recover__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flow_indirect_recover__field_try() any {rt.P("fixture.go:167:6 flow_indirect_recover__field_try")
	return recover()
}

func flow_indirect_recover__field_indirect(a int) (r int) {rt.P("fixture.go:171:6 flow_indirect_recover__field_indirect")
	defer func() {rt.P("fixture.go:172:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:176:8 func-lit")
		x := flow_indirect_recover__field_try()
		_ = x
	}()
	panic(a)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:185:22 ctxBoxE.Run")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__field_indirect(a)
	ctxB.f = r
}

func flow_indirect_recover__field() {rt.P("fixture.go:193:6 flow_indirect_recover__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flow_indirect_recover__elem_try() any {rt.P("fixture.go:201:6 flow_indirect_recover__elem_try")
	return recover()
}

func flow_indirect_recover__elem_indirect(a int) (r int) {rt.P("fixture.go:205:6 flow_indirect_recover__elem_indirect")
	defer func() {rt.P("fixture.go:206:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:210:8 func-lit")
		x := flow_indirect_recover__elem_try()
		_ = x
	}()
	panic(a)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:217:6 ctxElemE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__elem_indirect(a)
	return []int{r}
}

func flow_indirect_recover__elem() {rt.P("fixture.go:225:6 flow_indirect_recover__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flow_indirect_recover__ref_try() any {rt.P("fixture.go:232:6 flow_indirect_recover__ref_try")
	return recover()
}

func flow_indirect_recover__ref_indirect(a int) (r int) {rt.P("fixture.go:236:6 flow_indirect_recover__ref_indirect")
	defer func() {rt.P("fixture.go:237:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:241:8 func-lit")
		x := flow_indirect_recover__ref_try()
		_ = x
	}()
	panic(a)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:248:6 ctxOutE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__ref_indirect(a)
	*ctxO = r
}

func flow_indirect_recover__ref() {rt.P("fixture.go:256:6 flow_indirect_recover__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctrl_1__call_try() any {rt.P("fixture.go:264:6 ctrl_1__call_try")
	return recover()
}

func ctrl_1__call_indirect(a int) (r int) {rt.P("fixture.go:268:6 ctrl_1__call_indirect")
	defer func() {rt.P("fixture.go:269:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:273:8 func-lit")
		x := ctrl_1__call_try()
		_ = x
	}()
	panic(a)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:280:6 ctxCallC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__call_indirect(a)
	return r
}

func ctrl_1__call() {rt.P("fixture.go:288:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic_try() any {rt.P("fixture.go:294:6 ctrl_1__generic_try")
	return recover()
}

func ctrl_1__generic_indirect(a int) (r int) {rt.P("fixture.go:298:6 ctrl_1__generic_indirect")
	defer func() {rt.P("fixture.go:299:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:303:8 func-lit")
		x := ctrl_1__generic_try()
		_ = x
	}()
	panic(a)
}

func ctrl_1__generic() {rt.P("fixture.go:310:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:316:6 ctxGenC")
	ctxSrc := int(ctxP)
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__generic_indirect(a)
	return r
}

func ctrl_1__file_try() any {rt.P("fixture.go:325:6 ctrl_1__file_try")
	return recover()
}

func ctrl_1__file_indirect(a int) (r int) {rt.P("fixture.go:329:6 ctrl_1__file_indirect")
	defer func() {rt.P("fixture.go:330:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:334:8 func-lit")
		x := ctrl_1__file_try()
		_ = x
	}()
	panic(a)
}

func ctrl_1__file() {rt.P("fixture.go:341:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:347:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure_try() any {rt.P("fixture.go:353:6 ctrl_1__closure_try")
	return recover()
}

func ctrl_1__closure_indirect(a int) (r int) {rt.P("fixture.go:357:6 ctrl_1__closure_indirect")
	defer func() {rt.P("fixture.go:358:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:362:8 func-lit")
		x := ctrl_1__closure_try()
		_ = x
	}()
	panic(a)
}

func ctrl_1__closure() {rt.P("fixture.go:369:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:371:11 func-lit")
		a := 10
		u := ctxSrc
		_ = u
		r := ctrl_1__closure_indirect(a)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func ctrl_1__iface_try() any {rt.P("fixture.go:382:6 ctrl_1__iface_try")
	return recover()
}

func ctrl_1__iface_indirect(a int) (r int) {rt.P("fixture.go:386:6 ctrl_1__iface_indirect")
	defer func() {rt.P("fixture.go:387:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:391:8 func-lit")
		x := ctrl_1__iface_try()
		_ = x
	}()
	panic(a)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:402:17 ctxImplC.Run")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__iface_indirect(a)
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:410:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctrl_1__field_try() any {rt.P("fixture.go:417:6 ctrl_1__field_try")
	return recover()
}

func ctrl_1__field_indirect(a int) (r int) {rt.P("fixture.go:421:6 ctrl_1__field_indirect")
	defer func() {rt.P("fixture.go:422:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:426:8 func-lit")
		x := ctrl_1__field_try()
		_ = x
	}()
	panic(a)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:435:22 ctxBoxC.Run")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__field_indirect(a)
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:443:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctrl_1__elem_try() any {rt.P("fixture.go:451:6 ctrl_1__elem_try")
	return recover()
}

func ctrl_1__elem_indirect(a int) (r int) {rt.P("fixture.go:455:6 ctrl_1__elem_indirect")
	defer func() {rt.P("fixture.go:456:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:460:8 func-lit")
		x := ctrl_1__elem_try()
		_ = x
	}()
	panic(a)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:467:6 ctxElemC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__elem_indirect(a)
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:475:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctrl_1__ref_try() any {rt.P("fixture.go:482:6 ctrl_1__ref_try")
	return recover()
}

func ctrl_1__ref_indirect(a int) (r int) {rt.P("fixture.go:486:6 ctrl_1__ref_indirect")
	defer func() {rt.P("fixture.go:487:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:491:8 func-lit")
		x := ctrl_1__ref_try()
		_ = x
	}()
	panic(a)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:498:6 ctxOutC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__ref_indirect(a)
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:506:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_indirect_recover__call": flow_indirect_recover__call,
	"flow_indirect_recover__generic": flow_indirect_recover__generic,
	"flow_indirect_recover__file": flow_indirect_recover__file,
	"flow_indirect_recover__pkg": flow_indirect_recover__pkg,
	"flow_indirect_recover__closure": flow_indirect_recover__closure,
	"flow_indirect_recover__iface": flow_indirect_recover__iface,
	"flow_indirect_recover__field": flow_indirect_recover__field,
	"flow_indirect_recover__elem": flow_indirect_recover__elem,
	"flow_indirect_recover__ref": flow_indirect_recover__ref,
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
