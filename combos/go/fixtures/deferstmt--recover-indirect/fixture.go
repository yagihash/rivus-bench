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

func flow_indirect_recover_string__call_try() any {rt.P("fixture.go:486:6 flow_indirect_recover_string__call_try")
	return recover()
}

func flow_indirect_recover_string__call_indirect(a string) (r string) {rt.P("fixture.go:490:6 flow_indirect_recover_string__call_indirect")
	defer func() {rt.P("fixture.go:491:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	defer func() {rt.P("fixture.go:495:8 func-lit")
		x := flow_indirect_recover_string__call_try()
		_ = x
	}()
	panic(a)
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:502:6 ctxCallSE")
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_indirect_recover_string__call_indirect(a)
	sinkString(r)
}

func flow_indirect_recover_string__call() {rt.P("fixture.go:510:6 flow_indirect_recover_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flow_indirect_recover_string__generic_try() any {rt.P("fixture.go:515:6 flow_indirect_recover_string__generic_try")
	return recover()
}

func flow_indirect_recover_string__generic_indirect(a string) (r string) {rt.P("fixture.go:519:6 flow_indirect_recover_string__generic_indirect")
	defer func() {rt.P("fixture.go:520:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	defer func() {rt.P("fixture.go:524:8 func-lit")
		x := flow_indirect_recover_string__generic_try()
		_ = x
	}()
	panic(a)
}

func flow_indirect_recover_string__generic() {rt.P("fixture.go:531:6 flow_indirect_recover_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:536:6 ctxGenSE")
	ctxSrc := string(ctxP)
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_indirect_recover_string__generic_indirect(a)
	sinkString(r)
}

func flow_indirect_recover_string__file_try() any {rt.P("fixture.go:545:6 flow_indirect_recover_string__file_try")
	return recover()
}

func flow_indirect_recover_string__file_indirect(a string) (r string) {rt.P("fixture.go:549:6 flow_indirect_recover_string__file_indirect")
	defer func() {rt.P("fixture.go:550:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	defer func() {rt.P("fixture.go:554:8 func-lit")
		x := flow_indirect_recover_string__file_try()
		_ = x
	}()
	panic(a)
}

func flow_indirect_recover_string__file() {rt.P("fixture.go:561:6 flow_indirect_recover_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_indirect_recover_string__pkg() {rt.P("fixture.go:566:6 flow_indirect_recover_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flow_indirect_recover_string__closure_try() any {rt.P("fixture.go:571:6 flow_indirect_recover_string__closure_try")
	return recover()
}

func flow_indirect_recover_string__closure_indirect(a string) (r string) {rt.P("fixture.go:575:6 flow_indirect_recover_string__closure_indirect")
	defer func() {rt.P("fixture.go:576:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	defer func() {rt.P("fixture.go:580:8 func-lit")
		x := flow_indirect_recover_string__closure_try()
		_ = x
	}()
	panic(a)
}

func flow_indirect_recover_string__closure() {rt.P("fixture.go:587:6 flow_indirect_recover_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:589:11 func-lit")
		a := ctxSrc
		u := "c20"
		_ = u
		r := flow_indirect_recover_string__closure_indirect(a)
		sinkString(r)
	}
	ctxCl()
}

func flow_indirect_recover_string__iface_try() any {rt.P("fixture.go:599:6 flow_indirect_recover_string__iface_try")
	return recover()
}

func flow_indirect_recover_string__iface_indirect(a string) (r string) {rt.P("fixture.go:603:6 flow_indirect_recover_string__iface_indirect")
	defer func() {rt.P("fixture.go:604:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	defer func() {rt.P("fixture.go:608:8 func-lit")
		x := flow_indirect_recover_string__iface_try()
		_ = x
	}()
	panic(a)
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:619:18 ctxImplSE.Run")
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_indirect_recover_string__iface_indirect(a)
	sinkString(r)
}

func flow_indirect_recover_string__iface() {rt.P("fixture.go:627:6 flow_indirect_recover_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

func flow_indirect_recover_string__field_try() any {rt.P("fixture.go:633:6 flow_indirect_recover_string__field_try")
	return recover()
}

func flow_indirect_recover_string__field_indirect(a string) (r string) {rt.P("fixture.go:637:6 flow_indirect_recover_string__field_indirect")
	defer func() {rt.P("fixture.go:638:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	defer func() {rt.P("fixture.go:642:8 func-lit")
		x := flow_indirect_recover_string__field_try()
		_ = x
	}()
	panic(a)
}

type ctxBoxSE struct{ f string }

func flow_indirect_recover_string__field() {rt.P("fixture.go:651:6 flow_indirect_recover_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_indirect_recover_string__field_indirect(a)
	sinkString(r)
}

func flow_indirect_recover_string__elem_try() any {rt.P("fixture.go:663:6 flow_indirect_recover_string__elem_try")
	return recover()
}

func flow_indirect_recover_string__elem_indirect(a string) (r string) {rt.P("fixture.go:667:6 flow_indirect_recover_string__elem_indirect")
	defer func() {rt.P("fixture.go:668:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	defer func() {rt.P("fixture.go:672:8 func-lit")
		x := flow_indirect_recover_string__elem_try()
		_ = x
	}()
	panic(a)
}

func flow_indirect_recover_string__elem() {rt.P("fixture.go:679:6 flow_indirect_recover_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_indirect_recover_string__elem_indirect(a)
	sinkString(r)
}

func flow_indirect_recover_string__ref_try() any {rt.P("fixture.go:690:6 flow_indirect_recover_string__ref_try")
	return recover()
}

func flow_indirect_recover_string__ref_indirect(a string) (r string) {rt.P("fixture.go:694:6 flow_indirect_recover_string__ref_indirect")
	defer func() {rt.P("fixture.go:695:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	defer func() {rt.P("fixture.go:699:8 func-lit")
		x := flow_indirect_recover_string__ref_try()
		_ = x
	}()
	panic(a)
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:706:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_indirect_recover_string__ref() {rt.P("fixture.go:710:6 flow_indirect_recover_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_indirect_recover_string__ref_indirect(a)
	sinkString(r)
}

func ctrl_2__call_try() any {rt.P("fixture.go:722:6 ctrl_2__call_try")
	return recover()
}

func ctrl_2__call_indirect(a string) (r string) {rt.P("fixture.go:726:6 ctrl_2__call_indirect")
	defer func() {rt.P("fixture.go:727:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	defer func() {rt.P("fixture.go:731:8 func-lit")
		x := ctrl_2__call_try()
		_ = x
	}()
	panic(a)
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:738:6 ctxCallSC")
	a := "c10"
	u := ctxSrc
	_ = u
	r := ctrl_2__call_indirect(a)
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:746:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic_try() any {rt.P("fixture.go:751:6 ctrl_2__generic_try")
	return recover()
}

func ctrl_2__generic_indirect(a string) (r string) {rt.P("fixture.go:755:6 ctrl_2__generic_indirect")
	defer func() {rt.P("fixture.go:756:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	defer func() {rt.P("fixture.go:760:8 func-lit")
		x := ctrl_2__generic_try()
		_ = x
	}()
	panic(a)
}

func ctrl_2__generic() {rt.P("fixture.go:767:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:772:6 ctxGenSC")
	ctxSrc := string(ctxP)
	a := "c10"
	u := ctxSrc
	_ = u
	r := ctrl_2__generic_indirect(a)
	sinkString(r)
}

func ctrl_2__file_try() any {rt.P("fixture.go:781:6 ctrl_2__file_try")
	return recover()
}

func ctrl_2__file_indirect(a string) (r string) {rt.P("fixture.go:785:6 ctrl_2__file_indirect")
	defer func() {rt.P("fixture.go:786:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	defer func() {rt.P("fixture.go:790:8 func-lit")
		x := ctrl_2__file_try()
		_ = x
	}()
	panic(a)
}

func ctrl_2__file() {rt.P("fixture.go:797:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:802:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure_try() any {rt.P("fixture.go:807:6 ctrl_2__closure_try")
	return recover()
}

func ctrl_2__closure_indirect(a string) (r string) {rt.P("fixture.go:811:6 ctrl_2__closure_indirect")
	defer func() {rt.P("fixture.go:812:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	defer func() {rt.P("fixture.go:816:8 func-lit")
		x := ctrl_2__closure_try()
		_ = x
	}()
	panic(a)
}

func ctrl_2__closure() {rt.P("fixture.go:823:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:825:11 func-lit")
		a := "c10"
		u := ctxSrc
		_ = u
		r := ctrl_2__closure_indirect(a)
		sinkString(r)
	}
	ctxCl()
}

func ctrl_2__iface_try() any {rt.P("fixture.go:835:6 ctrl_2__iface_try")
	return recover()
}

func ctrl_2__iface_indirect(a string) (r string) {rt.P("fixture.go:839:6 ctrl_2__iface_indirect")
	defer func() {rt.P("fixture.go:840:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	defer func() {rt.P("fixture.go:844:8 func-lit")
		x := ctrl_2__iface_try()
		_ = x
	}()
	panic(a)
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:855:18 ctxImplSC.Run")
	a := "c10"
	u := ctxSrc
	_ = u
	r := ctrl_2__iface_indirect(a)
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:863:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

func ctrl_2__field_try() any {rt.P("fixture.go:869:6 ctrl_2__field_try")
	return recover()
}

func ctrl_2__field_indirect(a string) (r string) {rt.P("fixture.go:873:6 ctrl_2__field_indirect")
	defer func() {rt.P("fixture.go:874:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	defer func() {rt.P("fixture.go:878:8 func-lit")
		x := ctrl_2__field_try()
		_ = x
	}()
	panic(a)
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:887:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := "c10"
	u := ctxSrc
	_ = u
	r := ctrl_2__field_indirect(a)
	sinkString(r)
}

func ctrl_2__elem_try() any {rt.P("fixture.go:899:6 ctrl_2__elem_try")
	return recover()
}

func ctrl_2__elem_indirect(a string) (r string) {rt.P("fixture.go:903:6 ctrl_2__elem_indirect")
	defer func() {rt.P("fixture.go:904:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	defer func() {rt.P("fixture.go:908:8 func-lit")
		x := ctrl_2__elem_try()
		_ = x
	}()
	panic(a)
}

func ctrl_2__elem() {rt.P("fixture.go:915:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	a := "c10"
	u := ctxSrc
	_ = u
	r := ctrl_2__elem_indirect(a)
	sinkString(r)
}

func ctrl_2__ref_try() any {rt.P("fixture.go:926:6 ctrl_2__ref_try")
	return recover()
}

func ctrl_2__ref_indirect(a string) (r string) {rt.P("fixture.go:930:6 ctrl_2__ref_indirect")
	defer func() {rt.P("fixture.go:931:8 func-lit")
		v := recover()
		r = v.(string)
	}()
	defer func() {rt.P("fixture.go:935:8 func-lit")
		x := ctrl_2__ref_try()
		_ = x
	}()
	panic(a)
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:942:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:946:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := "c10"
	u := ctxSrc
	_ = u
	r := ctrl_2__ref_indirect(a)
	sinkString(r)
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
	"flow_indirect_recover_string__call": flow_indirect_recover_string__call,
	"flow_indirect_recover_string__generic": flow_indirect_recover_string__generic,
	"flow_indirect_recover_string__file": flow_indirect_recover_string__file,
	"flow_indirect_recover_string__pkg": flow_indirect_recover_string__pkg,
	"flow_indirect_recover_string__closure": flow_indirect_recover_string__closure,
	"flow_indirect_recover_string__iface": flow_indirect_recover_string__iface,
	"flow_indirect_recover_string__field": flow_indirect_recover_string__field,
	"flow_indirect_recover_string__elem": flow_indirect_recover_string__elem,
	"flow_indirect_recover_string__ref": flow_indirect_recover_string__ref,
	"ctrl_2__call": ctrl_2__call,
	"ctrl_2__generic": ctrl_2__generic,
	"ctrl_2__file": ctrl_2__file,
	"ctrl_2__pkg": ctrl_2__pkg,
	"ctrl_2__closure": ctrl_2__closure,
	"ctrl_2__iface": ctrl_2__iface,
	"ctrl_2__field": ctrl_2__field,
	"ctrl_2__elem": ctrl_2__elem,
	"ctrl_2__ref": ctrl_2__ref,
}
