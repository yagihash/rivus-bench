package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/deferstmt--recover-indirect/carrier"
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

func ctxCallE(ctxSrc int) {rt.P("fixture.go:30:6 ctxCallE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__call_indirect(a)
	sink(r)
}

func flow_indirect_recover__call() {rt.P("fixture.go:38:6 flow_indirect_recover__call")
	ctxS := source()
	ctxCallE(ctxS)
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
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:64:6 ctxGenE")
	ctxSrc := int(ctxP)
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__generic_indirect(a)
	sink(r)
}

func flow_indirect_recover__file_try() any {rt.P("fixture.go:73:6 flow_indirect_recover__file_try")
	return recover()
}

func flow_indirect_recover__file_indirect(a int) (r int) {rt.P("fixture.go:77:6 flow_indirect_recover__file_indirect")
	defer func() {rt.P("fixture.go:78:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:82:8 func-lit")
		x := flow_indirect_recover__file_try()
		_ = x
	}()
	panic(a)
}

func flow_indirect_recover__file() {rt.P("fixture.go:89:6 flow_indirect_recover__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_indirect_recover__pkg() {rt.P("fixture.go:94:6 flow_indirect_recover__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_indirect_recover__closure_try() any {rt.P("fixture.go:99:6 flow_indirect_recover__closure_try")
	return recover()
}

func flow_indirect_recover__closure_indirect(a int) (r int) {rt.P("fixture.go:103:6 flow_indirect_recover__closure_indirect")
	defer func() {rt.P("fixture.go:104:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:108:8 func-lit")
		x := flow_indirect_recover__closure_try()
		_ = x
	}()
	panic(a)
}

func flow_indirect_recover__closure() {rt.P("fixture.go:115:6 flow_indirect_recover__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:117:11 func-lit")
		a := ctxSrc
		u := 20
		_ = u
		r := flow_indirect_recover__closure_indirect(a)
		sink(r)
	}
	ctxCl()
}

func flow_indirect_recover__iface_try() any {rt.P("fixture.go:127:6 flow_indirect_recover__iface_try")
	return recover()
}

func flow_indirect_recover__iface_indirect(a int) (r int) {rt.P("fixture.go:131:6 flow_indirect_recover__iface_indirect")
	defer func() {rt.P("fixture.go:132:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:136:8 func-lit")
		x := flow_indirect_recover__iface_try()
		_ = x
	}()
	panic(a)
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:147:17 ctxImplE.Run")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__iface_indirect(a)
	sink(r)
}

func flow_indirect_recover__iface() {rt.P("fixture.go:155:6 flow_indirect_recover__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flow_indirect_recover__field_try() any {rt.P("fixture.go:161:6 flow_indirect_recover__field_try")
	return recover()
}

func flow_indirect_recover__field_indirect(a int) (r int) {rt.P("fixture.go:165:6 flow_indirect_recover__field_indirect")
	defer func() {rt.P("fixture.go:166:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:170:8 func-lit")
		x := flow_indirect_recover__field_try()
		_ = x
	}()
	panic(a)
}

type ctxBoxE struct{ f int }

func flow_indirect_recover__field() {rt.P("fixture.go:179:6 flow_indirect_recover__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__field_indirect(a)
	sink(r)
}

func flow_indirect_recover__elem_try() any {rt.P("fixture.go:191:6 flow_indirect_recover__elem_try")
	return recover()
}

func flow_indirect_recover__elem_indirect(a int) (r int) {rt.P("fixture.go:195:6 flow_indirect_recover__elem_indirect")
	defer func() {rt.P("fixture.go:196:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:200:8 func-lit")
		x := flow_indirect_recover__elem_try()
		_ = x
	}()
	panic(a)
}

func flow_indirect_recover__elem() {rt.P("fixture.go:207:6 flow_indirect_recover__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__elem_indirect(a)
	sink(r)
}

func flow_indirect_recover__ref_try() any {rt.P("fixture.go:218:6 flow_indirect_recover__ref_try")
	return recover()
}

func flow_indirect_recover__ref_indirect(a int) (r int) {rt.P("fixture.go:222:6 flow_indirect_recover__ref_indirect")
	defer func() {rt.P("fixture.go:223:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:227:8 func-lit")
		x := flow_indirect_recover__ref_try()
		_ = x
	}()
	panic(a)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:234:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_indirect_recover__ref() {rt.P("fixture.go:238:6 flow_indirect_recover__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__ref_indirect(a)
	sink(r)
}

func ctrl_1__call_try() any {rt.P("fixture.go:250:6 ctrl_1__call_try")
	return recover()
}

func ctrl_1__call_indirect(a int) (r int) {rt.P("fixture.go:254:6 ctrl_1__call_indirect")
	defer func() {rt.P("fixture.go:255:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:259:8 func-lit")
		x := ctrl_1__call_try()
		_ = x
	}()
	panic(a)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:266:6 ctxCallC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__call_indirect(a)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:274:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic_try() any {rt.P("fixture.go:279:6 ctrl_1__generic_try")
	return recover()
}

func ctrl_1__generic_indirect(a int) (r int) {rt.P("fixture.go:283:6 ctrl_1__generic_indirect")
	defer func() {rt.P("fixture.go:284:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:288:8 func-lit")
		x := ctrl_1__generic_try()
		_ = x
	}()
	panic(a)
}

func ctrl_1__generic() {rt.P("fixture.go:295:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:300:6 ctxGenC")
	ctxSrc := int(ctxP)
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__generic_indirect(a)
	sink(r)
}

func ctrl_1__file_try() any {rt.P("fixture.go:309:6 ctrl_1__file_try")
	return recover()
}

func ctrl_1__file_indirect(a int) (r int) {rt.P("fixture.go:313:6 ctrl_1__file_indirect")
	defer func() {rt.P("fixture.go:314:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:318:8 func-lit")
		x := ctrl_1__file_try()
		_ = x
	}()
	panic(a)
}

func ctrl_1__file() {rt.P("fixture.go:325:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:330:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure_try() any {rt.P("fixture.go:335:6 ctrl_1__closure_try")
	return recover()
}

func ctrl_1__closure_indirect(a int) (r int) {rt.P("fixture.go:339:6 ctrl_1__closure_indirect")
	defer func() {rt.P("fixture.go:340:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:344:8 func-lit")
		x := ctrl_1__closure_try()
		_ = x
	}()
	panic(a)
}

func ctrl_1__closure() {rt.P("fixture.go:351:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:353:11 func-lit")
		a := 10
		u := ctxSrc
		_ = u
		r := ctrl_1__closure_indirect(a)
		sink(r)
	}
	ctxCl()
}

func ctrl_1__iface_try() any {rt.P("fixture.go:363:6 ctrl_1__iface_try")
	return recover()
}

func ctrl_1__iface_indirect(a int) (r int) {rt.P("fixture.go:367:6 ctrl_1__iface_indirect")
	defer func() {rt.P("fixture.go:368:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:372:8 func-lit")
		x := ctrl_1__iface_try()
		_ = x
	}()
	panic(a)
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:383:17 ctxImplC.Run")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__iface_indirect(a)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:391:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func ctrl_1__field_try() any {rt.P("fixture.go:397:6 ctrl_1__field_try")
	return recover()
}

func ctrl_1__field_indirect(a int) (r int) {rt.P("fixture.go:401:6 ctrl_1__field_indirect")
	defer func() {rt.P("fixture.go:402:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:406:8 func-lit")
		x := ctrl_1__field_try()
		_ = x
	}()
	panic(a)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:415:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__field_indirect(a)
	sink(r)
}

func ctrl_1__elem_try() any {rt.P("fixture.go:427:6 ctrl_1__elem_try")
	return recover()
}

func ctrl_1__elem_indirect(a int) (r int) {rt.P("fixture.go:431:6 ctrl_1__elem_indirect")
	defer func() {rt.P("fixture.go:432:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:436:8 func-lit")
		x := ctrl_1__elem_try()
		_ = x
	}()
	panic(a)
}

func ctrl_1__elem() {rt.P("fixture.go:443:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__elem_indirect(a)
	sink(r)
}

func ctrl_1__ref_try() any {rt.P("fixture.go:454:6 ctrl_1__ref_try")
	return recover()
}

func ctrl_1__ref_indirect(a int) (r int) {rt.P("fixture.go:458:6 ctrl_1__ref_indirect")
	defer func() {rt.P("fixture.go:459:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:463:8 func-lit")
		x := ctrl_1__ref_try()
		_ = x
	}()
	panic(a)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:470:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:474:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__ref_indirect(a)
	sink(r)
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
