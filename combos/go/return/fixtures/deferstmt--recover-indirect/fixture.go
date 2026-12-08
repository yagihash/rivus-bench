package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_indirect_recover__call_try() any {rt.P("fixture.go:13:6 flow_indirect_recover__call_try")
	return recover()
}

func flow_indirect_recover__call_indirect(a int) (r int) {rt.P("fixture.go:17:6 flow_indirect_recover__call_indirect")
	defer func() {rt.P("fixture.go:18:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:22:8 func-lit")
		x := flow_indirect_recover__call_try()
		_ = x
	}()
	panic(a)
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:29:6 ctxCallE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__call_indirect(a)
	return r
}

func flow_indirect_recover__call() {rt.P("fixture.go:37:6 flow_indirect_recover__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_indirect_recover__generic_try() any {rt.P("fixture.go:43:6 flow_indirect_recover__generic_try")
	return recover()
}

func flow_indirect_recover__generic_indirect(a int) (r int) {rt.P("fixture.go:47:6 flow_indirect_recover__generic_indirect")
	defer func() {rt.P("fixture.go:48:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:52:8 func-lit")
		x := flow_indirect_recover__generic_try()
		_ = x
	}()
	panic(a)
}

func flow_indirect_recover__generic() {rt.P("fixture.go:59:6 flow_indirect_recover__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:65:6 ctxGenE")
	ctxSrc := int(ctxP)
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__generic_indirect(a)
	return r
}

func flow_indirect_recover__closure_try() any {rt.P("fixture.go:74:6 flow_indirect_recover__closure_try")
	return recover()
}

func flow_indirect_recover__closure_indirect(a int) (r int) {rt.P("fixture.go:78:6 flow_indirect_recover__closure_indirect")
	defer func() {rt.P("fixture.go:79:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:83:8 func-lit")
		x := flow_indirect_recover__closure_try()
		_ = x
	}()
	panic(a)
}

func flow_indirect_recover__closure() {rt.P("fixture.go:90:6 flow_indirect_recover__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:92:11 func-lit")
		a := ctxSrc
		u := 20
		_ = u
		r := flow_indirect_recover__closure_indirect(a)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flow_indirect_recover__iface_try() any {rt.P("fixture.go:103:6 flow_indirect_recover__iface_try")
	return recover()
}

func flow_indirect_recover__iface_indirect(a int) (r int) {rt.P("fixture.go:107:6 flow_indirect_recover__iface_indirect")
	defer func() {rt.P("fixture.go:108:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:112:8 func-lit")
		x := flow_indirect_recover__iface_try()
		_ = x
	}()
	panic(a)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:123:17 ctxImplE.Run")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__iface_indirect(a)
	return r
}

func flow_indirect_recover__iface() {rt.P("fixture.go:131:6 flow_indirect_recover__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flow_indirect_recover__field_try() any {rt.P("fixture.go:138:6 flow_indirect_recover__field_try")
	return recover()
}

func flow_indirect_recover__field_indirect(a int) (r int) {rt.P("fixture.go:142:6 flow_indirect_recover__field_indirect")
	defer func() {rt.P("fixture.go:143:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:147:8 func-lit")
		x := flow_indirect_recover__field_try()
		_ = x
	}()
	panic(a)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:156:22 ctxBoxE.Run")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__field_indirect(a)
	ctxB.f = r
}

func flow_indirect_recover__field() {rt.P("fixture.go:164:6 flow_indirect_recover__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flow_indirect_recover__elem_try() any {rt.P("fixture.go:172:6 flow_indirect_recover__elem_try")
	return recover()
}

func flow_indirect_recover__elem_indirect(a int) (r int) {rt.P("fixture.go:176:6 flow_indirect_recover__elem_indirect")
	defer func() {rt.P("fixture.go:177:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:181:8 func-lit")
		x := flow_indirect_recover__elem_try()
		_ = x
	}()
	panic(a)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:188:6 ctxElemE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__elem_indirect(a)
	return []int{r}
}

func flow_indirect_recover__elem() {rt.P("fixture.go:196:6 flow_indirect_recover__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flow_indirect_recover__ref_try() any {rt.P("fixture.go:203:6 flow_indirect_recover__ref_try")
	return recover()
}

func flow_indirect_recover__ref_indirect(a int) (r int) {rt.P("fixture.go:207:6 flow_indirect_recover__ref_indirect")
	defer func() {rt.P("fixture.go:208:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:212:8 func-lit")
		x := flow_indirect_recover__ref_try()
		_ = x
	}()
	panic(a)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:219:6 ctxOutE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__ref_indirect(a)
	*ctxO = r
}

func flow_indirect_recover__ref() {rt.P("fixture.go:227:6 flow_indirect_recover__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctrl_1__call_try() any {rt.P("fixture.go:235:6 ctrl_1__call_try")
	return recover()
}

func ctrl_1__call_indirect(a int) (r int) {rt.P("fixture.go:239:6 ctrl_1__call_indirect")
	defer func() {rt.P("fixture.go:240:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:244:8 func-lit")
		x := ctrl_1__call_try()
		_ = x
	}()
	panic(a)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:251:6 ctxCallC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__call_indirect(a)
	return r
}

func ctrl_1__call() {rt.P("fixture.go:259:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic_try() any {rt.P("fixture.go:265:6 ctrl_1__generic_try")
	return recover()
}

func ctrl_1__generic_indirect(a int) (r int) {rt.P("fixture.go:269:6 ctrl_1__generic_indirect")
	defer func() {rt.P("fixture.go:270:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:274:8 func-lit")
		x := ctrl_1__generic_try()
		_ = x
	}()
	panic(a)
}

func ctrl_1__generic() {rt.P("fixture.go:281:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:287:6 ctxGenC")
	ctxSrc := int(ctxP)
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__generic_indirect(a)
	return r
}

func ctrl_1__closure_try() any {rt.P("fixture.go:296:6 ctrl_1__closure_try")
	return recover()
}

func ctrl_1__closure_indirect(a int) (r int) {rt.P("fixture.go:300:6 ctrl_1__closure_indirect")
	defer func() {rt.P("fixture.go:301:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:305:8 func-lit")
		x := ctrl_1__closure_try()
		_ = x
	}()
	panic(a)
}

func ctrl_1__closure() {rt.P("fixture.go:312:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:314:11 func-lit")
		a := 10
		u := ctxSrc
		_ = u
		r := ctrl_1__closure_indirect(a)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func ctrl_1__iface_try() any {rt.P("fixture.go:325:6 ctrl_1__iface_try")
	return recover()
}

func ctrl_1__iface_indirect(a int) (r int) {rt.P("fixture.go:329:6 ctrl_1__iface_indirect")
	defer func() {rt.P("fixture.go:330:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:334:8 func-lit")
		x := ctrl_1__iface_try()
		_ = x
	}()
	panic(a)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:345:17 ctxImplC.Run")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__iface_indirect(a)
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:353:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func ctrl_1__field_try() any {rt.P("fixture.go:360:6 ctrl_1__field_try")
	return recover()
}

func ctrl_1__field_indirect(a int) (r int) {rt.P("fixture.go:364:6 ctrl_1__field_indirect")
	defer func() {rt.P("fixture.go:365:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:369:8 func-lit")
		x := ctrl_1__field_try()
		_ = x
	}()
	panic(a)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:378:22 ctxBoxC.Run")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__field_indirect(a)
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:386:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctrl_1__elem_try() any {rt.P("fixture.go:394:6 ctrl_1__elem_try")
	return recover()
}

func ctrl_1__elem_indirect(a int) (r int) {rt.P("fixture.go:398:6 ctrl_1__elem_indirect")
	defer func() {rt.P("fixture.go:399:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:403:8 func-lit")
		x := ctrl_1__elem_try()
		_ = x
	}()
	panic(a)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:410:6 ctxElemC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__elem_indirect(a)
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:418:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctrl_1__ref_try() any {rt.P("fixture.go:425:6 ctrl_1__ref_try")
	return recover()
}

func ctrl_1__ref_indirect(a int) (r int) {rt.P("fixture.go:429:6 ctrl_1__ref_indirect")
	defer func() {rt.P("fixture.go:430:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:434:8 func-lit")
		x := ctrl_1__ref_try()
		_ = x
	}()
	panic(a)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:441:6 ctxOutC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__ref_indirect(a)
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:449:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_indirect_recover__call": flow_indirect_recover__call,
	"flow_indirect_recover__generic": flow_indirect_recover__generic,
	"flow_indirect_recover__closure": flow_indirect_recover__closure,
	"flow_indirect_recover__iface": flow_indirect_recover__iface,
	"flow_indirect_recover__field": flow_indirect_recover__field,
	"flow_indirect_recover__elem": flow_indirect_recover__elem,
	"flow_indirect_recover__ref": flow_indirect_recover__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
