package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/deferstmt--named-result/carrier"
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

func ctxCallE(ctxSrc int) {rt.P("fixture.go:21:6 ctxCallE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__call_named(a)
	sink(r)
}

func flow_defer_result__call() {rt.P("fixture.go:29:6 flow_defer_result__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_defer_result__generic_named(a int) (r int) {rt.P("fixture.go:34:6 flow_defer_result__generic_named")
	defer func() {rt.P("fixture.go:35:8 func-lit")
		r += a
	}()
	return 0
}

func flow_defer_result__generic() {rt.P("fixture.go:41:6 flow_defer_result__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:46:6 ctxGenE")
	ctxSrc := int(ctxP)
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__generic_named(a)
	sink(r)
}

func flow_defer_result__file_named(a int) (r int) {rt.P("fixture.go:55:6 flow_defer_result__file_named")
	defer func() {rt.P("fixture.go:56:8 func-lit")
		r += a
	}()
	return 0
}

func flow_defer_result__file() {rt.P("fixture.go:62:6 flow_defer_result__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_defer_result__pkg() {rt.P("fixture.go:67:6 flow_defer_result__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_defer_result__closure_named(a int) (r int) {rt.P("fixture.go:72:6 flow_defer_result__closure_named")
	defer func() {rt.P("fixture.go:73:8 func-lit")
		r += a
	}()
	return 0
}

func flow_defer_result__closure() {rt.P("fixture.go:79:6 flow_defer_result__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:81:11 func-lit")
		a := ctxSrc
		u := 20
		_ = u
		r := flow_defer_result__closure_named(a)
		sink(r)
	}
	ctxCl()
}

func flow_defer_result__iface_named(a int) (r int) {rt.P("fixture.go:91:6 flow_defer_result__iface_named")
	defer func() {rt.P("fixture.go:92:8 func-lit")
		r += a
	}()
	return 0
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:102:17 ctxImplE.Run")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__iface_named(a)
	sink(r)
}

func flow_defer_result__iface() {rt.P("fixture.go:110:6 flow_defer_result__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flow_defer_result__field_named(a int) (r int) {rt.P("fixture.go:116:6 flow_defer_result__field_named")
	defer func() {rt.P("fixture.go:117:8 func-lit")
		r += a
	}()
	return 0
}

type ctxBoxE struct{ f int }

func flow_defer_result__field() {rt.P("fixture.go:125:6 flow_defer_result__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__field_named(a)
	sink(r)
}

func flow_defer_result__elem_named(a int) (r int) {rt.P("fixture.go:137:6 flow_defer_result__elem_named")
	defer func() {rt.P("fixture.go:138:8 func-lit")
		r += a
	}()
	return 0
}

func flow_defer_result__elem() {rt.P("fixture.go:144:6 flow_defer_result__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__elem_named(a)
	sink(r)
}

func flow_defer_result__ref_named(a int) (r int) {rt.P("fixture.go:155:6 flow_defer_result__ref_named")
	defer func() {rt.P("fixture.go:156:8 func-lit")
		r += a
	}()
	return 0
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:162:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_defer_result__ref() {rt.P("fixture.go:166:6 flow_defer_result__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__ref_named(a)
	sink(r)
}

func ctrl_1__call_named(a int) (r int) {rt.P("fixture.go:178:6 ctrl_1__call_named")
	defer func() {rt.P("fixture.go:179:8 func-lit")
		r += a
	}()
	return 0
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:185:6 ctxCallC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__call_named(a)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:193:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic_named(a int) (r int) {rt.P("fixture.go:198:6 ctrl_1__generic_named")
	defer func() {rt.P("fixture.go:199:8 func-lit")
		r += a
	}()
	return 0
}

func ctrl_1__generic() {rt.P("fixture.go:205:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:210:6 ctxGenC")
	ctxSrc := int(ctxP)
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__generic_named(a)
	sink(r)
}

func ctrl_1__file_named(a int) (r int) {rt.P("fixture.go:219:6 ctrl_1__file_named")
	defer func() {rt.P("fixture.go:220:8 func-lit")
		r += a
	}()
	return 0
}

func ctrl_1__file() {rt.P("fixture.go:226:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:231:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure_named(a int) (r int) {rt.P("fixture.go:236:6 ctrl_1__closure_named")
	defer func() {rt.P("fixture.go:237:8 func-lit")
		r += a
	}()
	return 0
}

func ctrl_1__closure() {rt.P("fixture.go:243:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:245:11 func-lit")
		a := 10
		u := ctxSrc
		_ = u
		r := ctrl_1__closure_named(a)
		sink(r)
	}
	ctxCl()
}

func ctrl_1__iface_named(a int) (r int) {rt.P("fixture.go:255:6 ctrl_1__iface_named")
	defer func() {rt.P("fixture.go:256:8 func-lit")
		r += a
	}()
	return 0
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:266:17 ctxImplC.Run")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__iface_named(a)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:274:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func ctrl_1__field_named(a int) (r int) {rt.P("fixture.go:280:6 ctrl_1__field_named")
	defer func() {rt.P("fixture.go:281:8 func-lit")
		r += a
	}()
	return 0
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:289:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__field_named(a)
	sink(r)
}

func ctrl_1__elem_named(a int) (r int) {rt.P("fixture.go:301:6 ctrl_1__elem_named")
	defer func() {rt.P("fixture.go:302:8 func-lit")
		r += a
	}()
	return 0
}

func ctrl_1__elem() {rt.P("fixture.go:308:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__elem_named(a)
	sink(r)
}

func ctrl_1__ref_named(a int) (r int) {rt.P("fixture.go:319:6 ctrl_1__ref_named")
	defer func() {rt.P("fixture.go:320:8 func-lit")
		r += a
	}()
	return 0
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:326:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:330:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__ref_named(a)
	sink(r)
}

func flow_defer_result_string__call_named(a string) (r string) {rt.P("fixture.go:342:6 flow_defer_result_string__call_named")
	defer func() {rt.P("fixture.go:343:8 func-lit")
		r += a
	}()
	return ""
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:349:6 ctxCallSE")
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_defer_result_string__call_named(a)
	sinkString(r)
}

func flow_defer_result_string__call() {rt.P("fixture.go:357:6 flow_defer_result_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flow_defer_result_string__generic_named(a string) (r string) {rt.P("fixture.go:362:6 flow_defer_result_string__generic_named")
	defer func() {rt.P("fixture.go:363:8 func-lit")
		r += a
	}()
	return ""
}

func flow_defer_result_string__generic() {rt.P("fixture.go:369:6 flow_defer_result_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:374:6 ctxGenSE")
	ctxSrc := string(ctxP)
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_defer_result_string__generic_named(a)
	sinkString(r)
}

func flow_defer_result_string__file_named(a string) (r string) {rt.P("fixture.go:383:6 flow_defer_result_string__file_named")
	defer func() {rt.P("fixture.go:384:8 func-lit")
		r += a
	}()
	return ""
}

func flow_defer_result_string__file() {rt.P("fixture.go:390:6 flow_defer_result_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_defer_result_string__pkg() {rt.P("fixture.go:395:6 flow_defer_result_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flow_defer_result_string__closure_named(a string) (r string) {rt.P("fixture.go:400:6 flow_defer_result_string__closure_named")
	defer func() {rt.P("fixture.go:401:8 func-lit")
		r += a
	}()
	return ""
}

func flow_defer_result_string__closure() {rt.P("fixture.go:407:6 flow_defer_result_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:409:11 func-lit")
		a := ctxSrc
		u := "c20"
		_ = u
		r := flow_defer_result_string__closure_named(a)
		sinkString(r)
	}
	ctxCl()
}

func flow_defer_result_string__iface_named(a string) (r string) {rt.P("fixture.go:419:6 flow_defer_result_string__iface_named")
	defer func() {rt.P("fixture.go:420:8 func-lit")
		r += a
	}()
	return ""
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:430:18 ctxImplSE.Run")
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_defer_result_string__iface_named(a)
	sinkString(r)
}

func flow_defer_result_string__iface() {rt.P("fixture.go:438:6 flow_defer_result_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

func flow_defer_result_string__field_named(a string) (r string) {rt.P("fixture.go:444:6 flow_defer_result_string__field_named")
	defer func() {rt.P("fixture.go:445:8 func-lit")
		r += a
	}()
	return ""
}

type ctxBoxSE struct{ f string }

func flow_defer_result_string__field() {rt.P("fixture.go:453:6 flow_defer_result_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_defer_result_string__field_named(a)
	sinkString(r)
}

func flow_defer_result_string__elem_named(a string) (r string) {rt.P("fixture.go:465:6 flow_defer_result_string__elem_named")
	defer func() {rt.P("fixture.go:466:8 func-lit")
		r += a
	}()
	return ""
}

func flow_defer_result_string__elem() {rt.P("fixture.go:472:6 flow_defer_result_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_defer_result_string__elem_named(a)
	sinkString(r)
}

func flow_defer_result_string__ref_named(a string) (r string) {rt.P("fixture.go:483:6 flow_defer_result_string__ref_named")
	defer func() {rt.P("fixture.go:484:8 func-lit")
		r += a
	}()
	return ""
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:490:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_defer_result_string__ref() {rt.P("fixture.go:494:6 flow_defer_result_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := ctxSrc
	u := "c20"
	_ = u
	r := flow_defer_result_string__ref_named(a)
	sinkString(r)
}

func ctrl_2__call_named(a string) (r string) {rt.P("fixture.go:506:6 ctrl_2__call_named")
	defer func() {rt.P("fixture.go:507:8 func-lit")
		r += a
	}()
	return ""
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:513:6 ctxCallSC")
	a := "c10"
	u := ctxSrc
	_ = u
	r := ctrl_2__call_named(a)
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:521:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic_named(a string) (r string) {rt.P("fixture.go:526:6 ctrl_2__generic_named")
	defer func() {rt.P("fixture.go:527:8 func-lit")
		r += a
	}()
	return ""
}

func ctrl_2__generic() {rt.P("fixture.go:533:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:538:6 ctxGenSC")
	ctxSrc := string(ctxP)
	a := "c10"
	u := ctxSrc
	_ = u
	r := ctrl_2__generic_named(a)
	sinkString(r)
}

func ctrl_2__file_named(a string) (r string) {rt.P("fixture.go:547:6 ctrl_2__file_named")
	defer func() {rt.P("fixture.go:548:8 func-lit")
		r += a
	}()
	return ""
}

func ctrl_2__file() {rt.P("fixture.go:554:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:559:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure_named(a string) (r string) {rt.P("fixture.go:564:6 ctrl_2__closure_named")
	defer func() {rt.P("fixture.go:565:8 func-lit")
		r += a
	}()
	return ""
}

func ctrl_2__closure() {rt.P("fixture.go:571:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:573:11 func-lit")
		a := "c10"
		u := ctxSrc
		_ = u
		r := ctrl_2__closure_named(a)
		sinkString(r)
	}
	ctxCl()
}

func ctrl_2__iface_named(a string) (r string) {rt.P("fixture.go:583:6 ctrl_2__iface_named")
	defer func() {rt.P("fixture.go:584:8 func-lit")
		r += a
	}()
	return ""
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:594:18 ctxImplSC.Run")
	a := "c10"
	u := ctxSrc
	_ = u
	r := ctrl_2__iface_named(a)
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:602:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

func ctrl_2__field_named(a string) (r string) {rt.P("fixture.go:608:6 ctrl_2__field_named")
	defer func() {rt.P("fixture.go:609:8 func-lit")
		r += a
	}()
	return ""
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:617:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := "c10"
	u := ctxSrc
	_ = u
	r := ctrl_2__field_named(a)
	sinkString(r)
}

func ctrl_2__elem_named(a string) (r string) {rt.P("fixture.go:629:6 ctrl_2__elem_named")
	defer func() {rt.P("fixture.go:630:8 func-lit")
		r += a
	}()
	return ""
}

func ctrl_2__elem() {rt.P("fixture.go:636:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	a := "c10"
	u := ctxSrc
	_ = u
	r := ctrl_2__elem_named(a)
	sinkString(r)
}

func ctrl_2__ref_named(a string) (r string) {rt.P("fixture.go:647:6 ctrl_2__ref_named")
	defer func() {rt.P("fixture.go:648:8 func-lit")
		r += a
	}()
	return ""
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:654:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:658:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := "c10"
	u := ctxSrc
	_ = u
	r := ctrl_2__ref_named(a)
	sinkString(r)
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
	"flow_defer_result_string__call": flow_defer_result_string__call,
	"flow_defer_result_string__generic": flow_defer_result_string__generic,
	"flow_defer_result_string__file": flow_defer_result_string__file,
	"flow_defer_result_string__pkg": flow_defer_result_string__pkg,
	"flow_defer_result_string__closure": flow_defer_result_string__closure,
	"flow_defer_result_string__iface": flow_defer_result_string__iface,
	"flow_defer_result_string__field": flow_defer_result_string__field,
	"flow_defer_result_string__elem": flow_defer_result_string__elem,
	"flow_defer_result_string__ref": flow_defer_result_string__ref,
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
