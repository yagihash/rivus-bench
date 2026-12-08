package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/deferstmt--loop/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_defer_lifo__call_store(p *int, v int) {rt.P("fixture.go:14:6 flow_defer_lifo__call_store")
	*p = v
}

func flow_defer_lifo__call_loop(p *int, xs [2]int) {rt.P("fixture.go:18:6 flow_defer_lifo__call_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__call_store(p, xs[i])
	}
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:24:6 ctxCallE")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__call_loop(&x, [2]int{a, b})
	sink(x)
}

func flow_defer_lifo__call() {rt.P("fixture.go:32:6 flow_defer_lifo__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_defer_lifo__generic_store(p *int, v int) {rt.P("fixture.go:37:6 flow_defer_lifo__generic_store")
	*p = v
}

func flow_defer_lifo__generic_loop(p *int, xs [2]int) {rt.P("fixture.go:41:6 flow_defer_lifo__generic_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__generic_store(p, xs[i])
	}
}

func flow_defer_lifo__generic() {rt.P("fixture.go:47:6 flow_defer_lifo__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:52:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__generic_loop(&x, [2]int{a, b})
	sink(x)
}

func flow_defer_lifo__file_store(p *int, v int) {rt.P("fixture.go:61:6 flow_defer_lifo__file_store")
	*p = v
}

func flow_defer_lifo__file_loop(p *int, xs [2]int) {rt.P("fixture.go:65:6 flow_defer_lifo__file_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__file_store(p, xs[i])
	}
}

func flow_defer_lifo__file() {rt.P("fixture.go:71:6 flow_defer_lifo__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_defer_lifo__pkg() {rt.P("fixture.go:76:6 flow_defer_lifo__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_defer_lifo__closure_store(p *int, v int) {rt.P("fixture.go:81:6 flow_defer_lifo__closure_store")
	*p = v
}

func flow_defer_lifo__closure_loop(p *int, xs [2]int) {rt.P("fixture.go:85:6 flow_defer_lifo__closure_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__closure_store(p, xs[i])
	}
}

func flow_defer_lifo__closure() {rt.P("fixture.go:91:6 flow_defer_lifo__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:93:11 func-lit")
		x := 0
		a := ctxSrc
		b := 20
		flow_defer_lifo__closure_loop(&x, [2]int{a, b})
		sink(x)
	}
	ctxCl()
}

func flow_defer_lifo__iface_store(p *int, v int) {rt.P("fixture.go:103:6 flow_defer_lifo__iface_store")
	*p = v
}

func flow_defer_lifo__iface_loop(p *int, xs [2]int) {rt.P("fixture.go:107:6 flow_defer_lifo__iface_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__iface_store(p, xs[i])
	}
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:117:17 ctxImplE.Run")
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__iface_loop(&x, [2]int{a, b})
	sink(x)
}

func flow_defer_lifo__iface() {rt.P("fixture.go:125:6 flow_defer_lifo__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flow_defer_lifo__field_store(p *int, v int) {rt.P("fixture.go:131:6 flow_defer_lifo__field_store")
	*p = v
}

func flow_defer_lifo__field_loop(p *int, xs [2]int) {rt.P("fixture.go:135:6 flow_defer_lifo__field_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__field_store(p, xs[i])
	}
}

type ctxBoxE struct{ f int }

func flow_defer_lifo__field() {rt.P("fixture.go:143:6 flow_defer_lifo__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__field_loop(&x, [2]int{a, b})
	sink(x)
}

func flow_defer_lifo__elem_store(p *int, v int) {rt.P("fixture.go:155:6 flow_defer_lifo__elem_store")
	*p = v
}

func flow_defer_lifo__elem_loop(p *int, xs [2]int) {rt.P("fixture.go:159:6 flow_defer_lifo__elem_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__elem_store(p, xs[i])
	}
}

func flow_defer_lifo__elem() {rt.P("fixture.go:165:6 flow_defer_lifo__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__elem_loop(&x, [2]int{a, b})
	sink(x)
}

func flow_defer_lifo__ref_store(p *int, v int) {rt.P("fixture.go:176:6 flow_defer_lifo__ref_store")
	*p = v
}

func flow_defer_lifo__ref_loop(p *int, xs [2]int) {rt.P("fixture.go:180:6 flow_defer_lifo__ref_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo__ref_store(p, xs[i])
	}
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:186:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_defer_lifo__ref() {rt.P("fixture.go:190:6 flow_defer_lifo__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 0
	a := ctxSrc
	b := 20
	flow_defer_lifo__ref_loop(&x, [2]int{a, b})
	sink(x)
}

func ctrl_1__call_store(p *int, v int) {rt.P("fixture.go:202:6 ctrl_1__call_store")
	*p = v
}

func ctrl_1__call_loop(p *int, xs [2]int) {rt.P("fixture.go:206:6 ctrl_1__call_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__call_store(p, xs[i])
	}
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:212:6 ctxCallC")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__call_loop(&x, [2]int{a, b})
	sink(x)
}

func ctrl_1__call() {rt.P("fixture.go:220:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic_store(p *int, v int) {rt.P("fixture.go:225:6 ctrl_1__generic_store")
	*p = v
}

func ctrl_1__generic_loop(p *int, xs [2]int) {rt.P("fixture.go:229:6 ctrl_1__generic_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__generic_store(p, xs[i])
	}
}

func ctrl_1__generic() {rt.P("fixture.go:235:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:240:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__generic_loop(&x, [2]int{a, b})
	sink(x)
}

func ctrl_1__file_store(p *int, v int) {rt.P("fixture.go:249:6 ctrl_1__file_store")
	*p = v
}

func ctrl_1__file_loop(p *int, xs [2]int) {rt.P("fixture.go:253:6 ctrl_1__file_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__file_store(p, xs[i])
	}
}

func ctrl_1__file() {rt.P("fixture.go:259:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:264:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure_store(p *int, v int) {rt.P("fixture.go:269:6 ctrl_1__closure_store")
	*p = v
}

func ctrl_1__closure_loop(p *int, xs [2]int) {rt.P("fixture.go:273:6 ctrl_1__closure_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__closure_store(p, xs[i])
	}
}

func ctrl_1__closure() {rt.P("fixture.go:279:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:281:11 func-lit")
		x := 0
		a := 10
		b := ctxSrc
		ctrl_1__closure_loop(&x, [2]int{a, b})
		sink(x)
	}
	ctxCl()
}

func ctrl_1__iface_store(p *int, v int) {rt.P("fixture.go:291:6 ctrl_1__iface_store")
	*p = v
}

func ctrl_1__iface_loop(p *int, xs [2]int) {rt.P("fixture.go:295:6 ctrl_1__iface_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__iface_store(p, xs[i])
	}
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:305:17 ctxImplC.Run")
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__iface_loop(&x, [2]int{a, b})
	sink(x)
}

func ctrl_1__iface() {rt.P("fixture.go:313:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func ctrl_1__field_store(p *int, v int) {rt.P("fixture.go:319:6 ctrl_1__field_store")
	*p = v
}

func ctrl_1__field_loop(p *int, xs [2]int) {rt.P("fixture.go:323:6 ctrl_1__field_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__field_store(p, xs[i])
	}
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:331:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__field_loop(&x, [2]int{a, b})
	sink(x)
}

func ctrl_1__elem_store(p *int, v int) {rt.P("fixture.go:343:6 ctrl_1__elem_store")
	*p = v
}

func ctrl_1__elem_loop(p *int, xs [2]int) {rt.P("fixture.go:347:6 ctrl_1__elem_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__elem_store(p, xs[i])
	}
}

func ctrl_1__elem() {rt.P("fixture.go:353:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__elem_loop(&x, [2]int{a, b})
	sink(x)
}

func ctrl_1__ref_store(p *int, v int) {rt.P("fixture.go:364:6 ctrl_1__ref_store")
	*p = v
}

func ctrl_1__ref_loop(p *int, xs [2]int) {rt.P("fixture.go:368:6 ctrl_1__ref_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_1__ref_store(p, xs[i])
	}
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:374:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:378:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 0
	a := 10
	b := ctxSrc
	ctrl_1__ref_loop(&x, [2]int{a, b})
	sink(x)
}

func flow_defer_lifo_string__call_store(p *string, v string) {rt.P("fixture.go:390:6 flow_defer_lifo_string__call_store")
	*p = v
}

func flow_defer_lifo_string__call_loop(p *string, xs [2]string) {rt.P("fixture.go:394:6 flow_defer_lifo_string__call_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo_string__call_store(p, xs[i])
	}
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:400:6 ctxCallSE")
	x := ""
	a := ctxSrc
	b := "c20"
	flow_defer_lifo_string__call_loop(&x, [2]string{a, b})
	sinkString(x)
}

func flow_defer_lifo_string__call() {rt.P("fixture.go:408:6 flow_defer_lifo_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flow_defer_lifo_string__generic_store(p *string, v string) {rt.P("fixture.go:413:6 flow_defer_lifo_string__generic_store")
	*p = v
}

func flow_defer_lifo_string__generic_loop(p *string, xs [2]string) {rt.P("fixture.go:417:6 flow_defer_lifo_string__generic_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo_string__generic_store(p, xs[i])
	}
}

func flow_defer_lifo_string__generic() {rt.P("fixture.go:423:6 flow_defer_lifo_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:428:6 ctxGenSE")
	ctxSrc := string(ctxP)
	x := ""
	a := ctxSrc
	b := "c20"
	flow_defer_lifo_string__generic_loop(&x, [2]string{a, b})
	sinkString(x)
}

func flow_defer_lifo_string__file_store(p *string, v string) {rt.P("fixture.go:437:6 flow_defer_lifo_string__file_store")
	*p = v
}

func flow_defer_lifo_string__file_loop(p *string, xs [2]string) {rt.P("fixture.go:441:6 flow_defer_lifo_string__file_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo_string__file_store(p, xs[i])
	}
}

func flow_defer_lifo_string__file() {rt.P("fixture.go:447:6 flow_defer_lifo_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_defer_lifo_string__pkg() {rt.P("fixture.go:452:6 flow_defer_lifo_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flow_defer_lifo_string__closure_store(p *string, v string) {rt.P("fixture.go:457:6 flow_defer_lifo_string__closure_store")
	*p = v
}

func flow_defer_lifo_string__closure_loop(p *string, xs [2]string) {rt.P("fixture.go:461:6 flow_defer_lifo_string__closure_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo_string__closure_store(p, xs[i])
	}
}

func flow_defer_lifo_string__closure() {rt.P("fixture.go:467:6 flow_defer_lifo_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:469:11 func-lit")
		x := ""
		a := ctxSrc
		b := "c20"
		flow_defer_lifo_string__closure_loop(&x, [2]string{a, b})
		sinkString(x)
	}
	ctxCl()
}

func flow_defer_lifo_string__iface_store(p *string, v string) {rt.P("fixture.go:479:6 flow_defer_lifo_string__iface_store")
	*p = v
}

func flow_defer_lifo_string__iface_loop(p *string, xs [2]string) {rt.P("fixture.go:483:6 flow_defer_lifo_string__iface_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo_string__iface_store(p, xs[i])
	}
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:493:18 ctxImplSE.Run")
	x := ""
	a := ctxSrc
	b := "c20"
	flow_defer_lifo_string__iface_loop(&x, [2]string{a, b})
	sinkString(x)
}

func flow_defer_lifo_string__iface() {rt.P("fixture.go:501:6 flow_defer_lifo_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

func flow_defer_lifo_string__field_store(p *string, v string) {rt.P("fixture.go:507:6 flow_defer_lifo_string__field_store")
	*p = v
}

func flow_defer_lifo_string__field_loop(p *string, xs [2]string) {rt.P("fixture.go:511:6 flow_defer_lifo_string__field_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo_string__field_store(p, xs[i])
	}
}

type ctxBoxSE struct{ f string }

func flow_defer_lifo_string__field() {rt.P("fixture.go:519:6 flow_defer_lifo_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ""
	a := ctxSrc
	b := "c20"
	flow_defer_lifo_string__field_loop(&x, [2]string{a, b})
	sinkString(x)
}

func flow_defer_lifo_string__elem_store(p *string, v string) {rt.P("fixture.go:531:6 flow_defer_lifo_string__elem_store")
	*p = v
}

func flow_defer_lifo_string__elem_loop(p *string, xs [2]string) {rt.P("fixture.go:535:6 flow_defer_lifo_string__elem_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo_string__elem_store(p, xs[i])
	}
}

func flow_defer_lifo_string__elem() {rt.P("fixture.go:541:6 flow_defer_lifo_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := ""
	a := ctxSrc
	b := "c20"
	flow_defer_lifo_string__elem_loop(&x, [2]string{a, b})
	sinkString(x)
}

func flow_defer_lifo_string__ref_store(p *string, v string) {rt.P("fixture.go:552:6 flow_defer_lifo_string__ref_store")
	*p = v
}

func flow_defer_lifo_string__ref_loop(p *string, xs [2]string) {rt.P("fixture.go:556:6 flow_defer_lifo_string__ref_loop")
	for i := 0; i < 2; i++ {
		defer flow_defer_lifo_string__ref_store(p, xs[i])
	}
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:562:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_defer_lifo_string__ref() {rt.P("fixture.go:566:6 flow_defer_lifo_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ""
	a := ctxSrc
	b := "c20"
	flow_defer_lifo_string__ref_loop(&x, [2]string{a, b})
	sinkString(x)
}

func ctrl_2__call_store(p *string, v string) {rt.P("fixture.go:578:6 ctrl_2__call_store")
	*p = v
}

func ctrl_2__call_loop(p *string, xs [2]string) {rt.P("fixture.go:582:6 ctrl_2__call_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_2__call_store(p, xs[i])
	}
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:588:6 ctxCallSC")
	x := ""
	a := "c10"
	b := ctxSrc
	ctrl_2__call_loop(&x, [2]string{a, b})
	sinkString(x)
}

func ctrl_2__call() {rt.P("fixture.go:596:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic_store(p *string, v string) {rt.P("fixture.go:601:6 ctrl_2__generic_store")
	*p = v
}

func ctrl_2__generic_loop(p *string, xs [2]string) {rt.P("fixture.go:605:6 ctrl_2__generic_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_2__generic_store(p, xs[i])
	}
}

func ctrl_2__generic() {rt.P("fixture.go:611:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:616:6 ctxGenSC")
	ctxSrc := string(ctxP)
	x := ""
	a := "c10"
	b := ctxSrc
	ctrl_2__generic_loop(&x, [2]string{a, b})
	sinkString(x)
}

func ctrl_2__file_store(p *string, v string) {rt.P("fixture.go:625:6 ctrl_2__file_store")
	*p = v
}

func ctrl_2__file_loop(p *string, xs [2]string) {rt.P("fixture.go:629:6 ctrl_2__file_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_2__file_store(p, xs[i])
	}
}

func ctrl_2__file() {rt.P("fixture.go:635:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:640:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure_store(p *string, v string) {rt.P("fixture.go:645:6 ctrl_2__closure_store")
	*p = v
}

func ctrl_2__closure_loop(p *string, xs [2]string) {rt.P("fixture.go:649:6 ctrl_2__closure_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_2__closure_store(p, xs[i])
	}
}

func ctrl_2__closure() {rt.P("fixture.go:655:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:657:11 func-lit")
		x := ""
		a := "c10"
		b := ctxSrc
		ctrl_2__closure_loop(&x, [2]string{a, b})
		sinkString(x)
	}
	ctxCl()
}

func ctrl_2__iface_store(p *string, v string) {rt.P("fixture.go:667:6 ctrl_2__iface_store")
	*p = v
}

func ctrl_2__iface_loop(p *string, xs [2]string) {rt.P("fixture.go:671:6 ctrl_2__iface_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_2__iface_store(p, xs[i])
	}
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:681:18 ctxImplSC.Run")
	x := ""
	a := "c10"
	b := ctxSrc
	ctrl_2__iface_loop(&x, [2]string{a, b})
	sinkString(x)
}

func ctrl_2__iface() {rt.P("fixture.go:689:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

func ctrl_2__field_store(p *string, v string) {rt.P("fixture.go:695:6 ctrl_2__field_store")
	*p = v
}

func ctrl_2__field_loop(p *string, xs [2]string) {rt.P("fixture.go:699:6 ctrl_2__field_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_2__field_store(p, xs[i])
	}
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:707:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ""
	a := "c10"
	b := ctxSrc
	ctrl_2__field_loop(&x, [2]string{a, b})
	sinkString(x)
}

func ctrl_2__elem_store(p *string, v string) {rt.P("fixture.go:719:6 ctrl_2__elem_store")
	*p = v
}

func ctrl_2__elem_loop(p *string, xs [2]string) {rt.P("fixture.go:723:6 ctrl_2__elem_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_2__elem_store(p, xs[i])
	}
}

func ctrl_2__elem() {rt.P("fixture.go:729:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := ""
	a := "c10"
	b := ctxSrc
	ctrl_2__elem_loop(&x, [2]string{a, b})
	sinkString(x)
}

func ctrl_2__ref_store(p *string, v string) {rt.P("fixture.go:740:6 ctrl_2__ref_store")
	*p = v
}

func ctrl_2__ref_loop(p *string, xs [2]string) {rt.P("fixture.go:744:6 ctrl_2__ref_loop")
	for i := 0; i < 2; i++ {
		defer ctrl_2__ref_store(p, xs[i])
	}
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:750:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:754:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ""
	a := "c10"
	b := ctxSrc
	ctrl_2__ref_loop(&x, [2]string{a, b})
	sinkString(x)
}

var flowVariants = map[string]func(){
	"flow_defer_lifo__call": flow_defer_lifo__call,
	"flow_defer_lifo__generic": flow_defer_lifo__generic,
	"flow_defer_lifo__file": flow_defer_lifo__file,
	"flow_defer_lifo__pkg": flow_defer_lifo__pkg,
	"flow_defer_lifo__closure": flow_defer_lifo__closure,
	"flow_defer_lifo__iface": flow_defer_lifo__iface,
	"flow_defer_lifo__field": flow_defer_lifo__field,
	"flow_defer_lifo__elem": flow_defer_lifo__elem,
	"flow_defer_lifo__ref": flow_defer_lifo__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_defer_lifo_string__call": flow_defer_lifo_string__call,
	"flow_defer_lifo_string__generic": flow_defer_lifo_string__generic,
	"flow_defer_lifo_string__file": flow_defer_lifo_string__file,
	"flow_defer_lifo_string__pkg": flow_defer_lifo_string__pkg,
	"flow_defer_lifo_string__closure": flow_defer_lifo_string__closure,
	"flow_defer_lifo_string__iface": flow_defer_lifo_string__iface,
	"flow_defer_lifo_string__field": flow_defer_lifo_string__field,
	"flow_defer_lifo_string__elem": flow_defer_lifo_string__elem,
	"flow_defer_lifo_string__ref": flow_defer_lifo_string__ref,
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
