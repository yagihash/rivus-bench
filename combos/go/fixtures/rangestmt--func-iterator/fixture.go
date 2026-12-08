package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/rangestmt--func-iterator/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowSeqflow_iterator_yield__call(n int) func(func(int) bool) {rt.P("fixture.go:14:6 flowSeqflow_iterator_yield__call")
	return func(yield func(int) bool) {rt.P("fixture.go:15:9 func-lit")
		yield(n)
	}
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:20:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__call(x) {rt.PB("fixture.go:25:2 range-body")
		r = v
	}
	sink(r)
}

func flow_iterator_yield__call() {rt.P("fixture.go:31:6 flow_iterator_yield__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flowSeqflow_iterator_yield__generic(n int) func(func(int) bool) {rt.P("fixture.go:36:6 flowSeqflow_iterator_yield__generic")
	return func(yield func(int) bool) {rt.P("fixture.go:37:9 func-lit")
		yield(n)
	}
}

func flow_iterator_yield__generic() {rt.P("fixture.go:42:6 flow_iterator_yield__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:47:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__generic(x) {rt.PB("fixture.go:53:2 range-body")
		r = v
	}
	sink(r)
}

func flowSeqflow_iterator_yield__file(n int) func(func(int) bool) {rt.P("fixture.go:59:6 flowSeqflow_iterator_yield__file")
	return func(yield func(int) bool) {rt.P("fixture.go:60:9 func-lit")
		yield(n)
	}
}

func flow_iterator_yield__file() {rt.P("fixture.go:65:6 flow_iterator_yield__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_iterator_yield__pkg() {rt.P("fixture.go:70:6 flow_iterator_yield__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flowSeqflow_iterator_yield__closure(n int) func(func(int) bool) {rt.P("fixture.go:75:6 flowSeqflow_iterator_yield__closure")
	return func(yield func(int) bool) {rt.P("fixture.go:76:9 func-lit")
		yield(n)
	}
}

func flow_iterator_yield__closure() {rt.P("fixture.go:81:6 flow_iterator_yield__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:83:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		r := 0
		for v := range flowSeqflow_iterator_yield__closure(x) {rt.PB("fixture.go:88:3 range-body")
			r = v
		}
		sink(r)
	}
	ctxCl()
}

func flowSeqflow_iterator_yield__iface(n int) func(func(int) bool) {rt.P("fixture.go:96:6 flowSeqflow_iterator_yield__iface")
	return func(yield func(int) bool) {rt.P("fixture.go:97:9 func-lit")
		yield(n)
	}
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:106:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__iface(x) {rt.PB("fixture.go:111:2 range-body")
		r = v
	}
	sink(r)
}

func flow_iterator_yield__iface() {rt.P("fixture.go:117:6 flow_iterator_yield__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flowSeqflow_iterator_yield__field(n int) func(func(int) bool) {rt.P("fixture.go:123:6 flowSeqflow_iterator_yield__field")
	return func(yield func(int) bool) {rt.P("fixture.go:124:9 func-lit")
		yield(n)
	}
}

type ctxBoxE struct{ f int }

func flow_iterator_yield__field() {rt.P("fixture.go:131:6 flow_iterator_yield__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__field(x) {rt.PB("fixture.go:140:2 range-body")
		r = v
	}
	sink(r)
}

func flowSeqflow_iterator_yield__elem(n int) func(func(int) bool) {rt.P("fixture.go:146:6 flowSeqflow_iterator_yield__elem")
	return func(yield func(int) bool) {rt.P("fixture.go:147:9 func-lit")
		yield(n)
	}
}

func flow_iterator_yield__elem() {rt.P("fixture.go:152:6 flow_iterator_yield__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__elem(x) {rt.PB("fixture.go:160:2 range-body")
		r = v
	}
	sink(r)
}

func flowSeqflow_iterator_yield__ref(n int) func(func(int) bool) {rt.P("fixture.go:166:6 flowSeqflow_iterator_yield__ref")
	return func(yield func(int) bool) {rt.P("fixture.go:167:9 func-lit")
		yield(n)
	}
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:172:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_iterator_yield__ref() {rt.P("fixture.go:176:6 flow_iterator_yield__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	r := 0
	for v := range flowSeqflow_iterator_yield__ref(x) {rt.PB("fixture.go:185:2 range-body")
		r = v
	}
	sink(r)
}

func flowSeqctrl_1__call(n int) func(func(int) bool) {rt.P("fixture.go:191:6 flowSeqctrl_1__call")
	return func(yield func(int) bool) {rt.P("fixture.go:192:9 func-lit")
		yield(n)
	}
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:197:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__call(x) {rt.PB("fixture.go:202:2 range-body")
		r = v
	}
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:208:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func flowSeqctrl_1__generic(n int) func(func(int) bool) {rt.P("fixture.go:213:6 flowSeqctrl_1__generic")
	return func(yield func(int) bool) {rt.P("fixture.go:214:9 func-lit")
		yield(n)
	}
}

func ctrl_1__generic() {rt.P("fixture.go:219:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:224:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__generic(x) {rt.PB("fixture.go:230:2 range-body")
		r = v
	}
	sink(r)
}

func flowSeqctrl_1__file(n int) func(func(int) bool) {rt.P("fixture.go:236:6 flowSeqctrl_1__file")
	return func(yield func(int) bool) {rt.P("fixture.go:237:9 func-lit")
		yield(n)
	}
}

func ctrl_1__file() {rt.P("fixture.go:242:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:247:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func flowSeqctrl_1__closure(n int) func(func(int) bool) {rt.P("fixture.go:252:6 flowSeqctrl_1__closure")
	return func(yield func(int) bool) {rt.P("fixture.go:253:9 func-lit")
		yield(n)
	}
}

func ctrl_1__closure() {rt.P("fixture.go:258:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:260:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		r := 0
		for v := range flowSeqctrl_1__closure(x) {rt.PB("fixture.go:265:3 range-body")
			r = v
		}
		sink(r)
	}
	ctxCl()
}

func flowSeqctrl_1__iface(n int) func(func(int) bool) {rt.P("fixture.go:273:6 flowSeqctrl_1__iface")
	return func(yield func(int) bool) {rt.P("fixture.go:274:9 func-lit")
		yield(n)
	}
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:283:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__iface(x) {rt.PB("fixture.go:288:2 range-body")
		r = v
	}
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:294:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func flowSeqctrl_1__field(n int) func(func(int) bool) {rt.P("fixture.go:300:6 flowSeqctrl_1__field")
	return func(yield func(int) bool) {rt.P("fixture.go:301:9 func-lit")
		yield(n)
	}
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:308:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__field(x) {rt.PB("fixture.go:317:2 range-body")
		r = v
	}
	sink(r)
}

func flowSeqctrl_1__elem(n int) func(func(int) bool) {rt.P("fixture.go:323:6 flowSeqctrl_1__elem")
	return func(yield func(int) bool) {rt.P("fixture.go:324:9 func-lit")
		yield(n)
	}
}

func ctrl_1__elem() {rt.P("fixture.go:329:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__elem(x) {rt.PB("fixture.go:337:2 range-body")
		r = v
	}
	sink(r)
}

func flowSeqctrl_1__ref(n int) func(func(int) bool) {rt.P("fixture.go:343:6 flowSeqctrl_1__ref")
	return func(yield func(int) bool) {rt.P("fixture.go:344:9 func-lit")
		yield(n)
	}
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:349:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:353:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	r := 0
	for v := range flowSeqctrl_1__ref(x) {rt.PB("fixture.go:362:2 range-body")
		r = v
	}
	sink(r)
}

func flowSeqflow_iterator_yield_string__call(n string) func(func(string) bool) {rt.P("fixture.go:368:6 flowSeqflow_iterator_yield_string__call")
	return func(yield func(string) bool) {rt.P("fixture.go:369:9 func-lit")
		yield(n)
	}
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:374:6 ctxCallSE")
	x := ctxSrc
	u := "c20"
	_ = u
	r := ""
	for v := range flowSeqflow_iterator_yield_string__call(x) {rt.PB("fixture.go:379:2 range-body")
		r = v
	}
	sinkString(r)
}

func flow_iterator_yield_string__call() {rt.P("fixture.go:385:6 flow_iterator_yield_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flowSeqflow_iterator_yield_string__generic(n string) func(func(string) bool) {rt.P("fixture.go:390:6 flowSeqflow_iterator_yield_string__generic")
	return func(yield func(string) bool) {rt.P("fixture.go:391:9 func-lit")
		yield(n)
	}
}

func flow_iterator_yield_string__generic() {rt.P("fixture.go:396:6 flow_iterator_yield_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:401:6 ctxGenSE")
	ctxSrc := string(ctxP)
	x := ctxSrc
	u := "c20"
	_ = u
	r := ""
	for v := range flowSeqflow_iterator_yield_string__generic(x) {rt.PB("fixture.go:407:2 range-body")
		r = v
	}
	sinkString(r)
}

func flowSeqflow_iterator_yield_string__file(n string) func(func(string) bool) {rt.P("fixture.go:413:6 flowSeqflow_iterator_yield_string__file")
	return func(yield func(string) bool) {rt.P("fixture.go:414:9 func-lit")
		yield(n)
	}
}

func flow_iterator_yield_string__file() {rt.P("fixture.go:419:6 flow_iterator_yield_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_iterator_yield_string__pkg() {rt.P("fixture.go:424:6 flow_iterator_yield_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flowSeqflow_iterator_yield_string__closure(n string) func(func(string) bool) {rt.P("fixture.go:429:6 flowSeqflow_iterator_yield_string__closure")
	return func(yield func(string) bool) {rt.P("fixture.go:430:9 func-lit")
		yield(n)
	}
}

func flow_iterator_yield_string__closure() {rt.P("fixture.go:435:6 flow_iterator_yield_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:437:11 func-lit")
		x := ctxSrc
		u := "c20"
		_ = u
		r := ""
		for v := range flowSeqflow_iterator_yield_string__closure(x) {rt.PB("fixture.go:442:3 range-body")
			r = v
		}
		sinkString(r)
	}
	ctxCl()
}

func flowSeqflow_iterator_yield_string__iface(n string) func(func(string) bool) {rt.P("fixture.go:450:6 flowSeqflow_iterator_yield_string__iface")
	return func(yield func(string) bool) {rt.P("fixture.go:451:9 func-lit")
		yield(n)
	}
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:460:18 ctxImplSE.Run")
	x := ctxSrc
	u := "c20"
	_ = u
	r := ""
	for v := range flowSeqflow_iterator_yield_string__iface(x) {rt.PB("fixture.go:465:2 range-body")
		r = v
	}
	sinkString(r)
}

func flow_iterator_yield_string__iface() {rt.P("fixture.go:471:6 flow_iterator_yield_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

func flowSeqflow_iterator_yield_string__field(n string) func(func(string) bool) {rt.P("fixture.go:477:6 flowSeqflow_iterator_yield_string__field")
	return func(yield func(string) bool) {rt.P("fixture.go:478:9 func-lit")
		yield(n)
	}
}

type ctxBoxSE struct{ f string }

func flow_iterator_yield_string__field() {rt.P("fixture.go:485:6 flow_iterator_yield_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := "c20"
	_ = u
	r := ""
	for v := range flowSeqflow_iterator_yield_string__field(x) {rt.PB("fixture.go:494:2 range-body")
		r = v
	}
	sinkString(r)
}

func flowSeqflow_iterator_yield_string__elem(n string) func(func(string) bool) {rt.P("fixture.go:500:6 flowSeqflow_iterator_yield_string__elem")
	return func(yield func(string) bool) {rt.P("fixture.go:501:9 func-lit")
		yield(n)
	}
}

func flow_iterator_yield_string__elem() {rt.P("fixture.go:506:6 flow_iterator_yield_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := "c20"
	_ = u
	r := ""
	for v := range flowSeqflow_iterator_yield_string__elem(x) {rt.PB("fixture.go:514:2 range-body")
		r = v
	}
	sinkString(r)
}

func flowSeqflow_iterator_yield_string__ref(n string) func(func(string) bool) {rt.P("fixture.go:520:6 flowSeqflow_iterator_yield_string__ref")
	return func(yield func(string) bool) {rt.P("fixture.go:521:9 func-lit")
		yield(n)
	}
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:526:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_iterator_yield_string__ref() {rt.P("fixture.go:530:6 flow_iterator_yield_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := "c20"
	_ = u
	r := ""
	for v := range flowSeqflow_iterator_yield_string__ref(x) {rt.PB("fixture.go:539:2 range-body")
		r = v
	}
	sinkString(r)
}

func flowSeqctrl_2__call(n string) func(func(string) bool) {rt.P("fixture.go:545:6 flowSeqctrl_2__call")
	return func(yield func(string) bool) {rt.P("fixture.go:546:9 func-lit")
		yield(n)
	}
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:551:6 ctxCallSC")
	x := "c10"
	u := ctxSrc
	_ = u
	r := ""
	for v := range flowSeqctrl_2__call(x) {rt.PB("fixture.go:556:2 range-body")
		r = v
	}
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:562:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func flowSeqctrl_2__generic(n string) func(func(string) bool) {rt.P("fixture.go:567:6 flowSeqctrl_2__generic")
	return func(yield func(string) bool) {rt.P("fixture.go:568:9 func-lit")
		yield(n)
	}
}

func ctrl_2__generic() {rt.P("fixture.go:573:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:578:6 ctxGenSC")
	ctxSrc := string(ctxP)
	x := "c10"
	u := ctxSrc
	_ = u
	r := ""
	for v := range flowSeqctrl_2__generic(x) {rt.PB("fixture.go:584:2 range-body")
		r = v
	}
	sinkString(r)
}

func flowSeqctrl_2__file(n string) func(func(string) bool) {rt.P("fixture.go:590:6 flowSeqctrl_2__file")
	return func(yield func(string) bool) {rt.P("fixture.go:591:9 func-lit")
		yield(n)
	}
}

func ctrl_2__file() {rt.P("fixture.go:596:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:601:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func flowSeqctrl_2__closure(n string) func(func(string) bool) {rt.P("fixture.go:606:6 flowSeqctrl_2__closure")
	return func(yield func(string) bool) {rt.P("fixture.go:607:9 func-lit")
		yield(n)
	}
}

func ctrl_2__closure() {rt.P("fixture.go:612:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:614:11 func-lit")
		x := "c10"
		u := ctxSrc
		_ = u
		r := ""
		for v := range flowSeqctrl_2__closure(x) {rt.PB("fixture.go:619:3 range-body")
			r = v
		}
		sinkString(r)
	}
	ctxCl()
}

func flowSeqctrl_2__iface(n string) func(func(string) bool) {rt.P("fixture.go:627:6 flowSeqctrl_2__iface")
	return func(yield func(string) bool) {rt.P("fixture.go:628:9 func-lit")
		yield(n)
	}
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:637:18 ctxImplSC.Run")
	x := "c10"
	u := ctxSrc
	_ = u
	r := ""
	for v := range flowSeqctrl_2__iface(x) {rt.PB("fixture.go:642:2 range-body")
		r = v
	}
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:648:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

func flowSeqctrl_2__field(n string) func(func(string) bool) {rt.P("fixture.go:654:6 flowSeqctrl_2__field")
	return func(yield func(string) bool) {rt.P("fixture.go:655:9 func-lit")
		yield(n)
	}
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:662:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := "c10"
	u := ctxSrc
	_ = u
	r := ""
	for v := range flowSeqctrl_2__field(x) {rt.PB("fixture.go:671:2 range-body")
		r = v
	}
	sinkString(r)
}

func flowSeqctrl_2__elem(n string) func(func(string) bool) {rt.P("fixture.go:677:6 flowSeqctrl_2__elem")
	return func(yield func(string) bool) {rt.P("fixture.go:678:9 func-lit")
		yield(n)
	}
}

func ctrl_2__elem() {rt.P("fixture.go:683:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := "c10"
	u := ctxSrc
	_ = u
	r := ""
	for v := range flowSeqctrl_2__elem(x) {rt.PB("fixture.go:691:2 range-body")
		r = v
	}
	sinkString(r)
}

func flowSeqctrl_2__ref(n string) func(func(string) bool) {rt.P("fixture.go:697:6 flowSeqctrl_2__ref")
	return func(yield func(string) bool) {rt.P("fixture.go:698:9 func-lit")
		yield(n)
	}
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:703:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:707:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := "c10"
	u := ctxSrc
	_ = u
	r := ""
	for v := range flowSeqctrl_2__ref(x) {rt.PB("fixture.go:716:2 range-body")
		r = v
	}
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_iterator_yield__call": flow_iterator_yield__call,
	"flow_iterator_yield__generic": flow_iterator_yield__generic,
	"flow_iterator_yield__file": flow_iterator_yield__file,
	"flow_iterator_yield__pkg": flow_iterator_yield__pkg,
	"flow_iterator_yield__closure": flow_iterator_yield__closure,
	"flow_iterator_yield__iface": flow_iterator_yield__iface,
	"flow_iterator_yield__field": flow_iterator_yield__field,
	"flow_iterator_yield__elem": flow_iterator_yield__elem,
	"flow_iterator_yield__ref": flow_iterator_yield__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_iterator_yield_string__call": flow_iterator_yield_string__call,
	"flow_iterator_yield_string__generic": flow_iterator_yield_string__generic,
	"flow_iterator_yield_string__file": flow_iterator_yield_string__file,
	"flow_iterator_yield_string__pkg": flow_iterator_yield_string__pkg,
	"flow_iterator_yield_string__closure": flow_iterator_yield_string__closure,
	"flow_iterator_yield_string__iface": flow_iterator_yield_string__iface,
	"flow_iterator_yield_string__field": flow_iterator_yield_string__field,
	"flow_iterator_yield_string__elem": flow_iterator_yield_string__elem,
	"flow_iterator_yield_string__ref": flow_iterator_yield_string__ref,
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
