package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/functype--param/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_param_call__call_apply(f func(int) int, n int) int {rt.P("fixture.go:14:6 flow_param_call__call_apply")
	return f(n)
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:18:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:22:7 func-lit")
		return n
	}
	r := flow_param_call__call_apply(f, x)
	sink(r)
}

func flow_param_call__call() {rt.P("fixture.go:29:6 flow_param_call__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_param_call__generic_apply(f func(int) int, n int) int {rt.P("fixture.go:34:6 flow_param_call__generic_apply")
	return f(n)
}

func flow_param_call__generic() {rt.P("fixture.go:38:6 flow_param_call__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:43:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:48:7 func-lit")
		return n
	}
	r := flow_param_call__generic_apply(f, x)
	sink(r)
}

func flow_param_call__file_apply(f func(int) int, n int) int {rt.P("fixture.go:55:6 flow_param_call__file_apply")
	return f(n)
}

func flow_param_call__file() {rt.P("fixture.go:59:6 flow_param_call__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_param_call__pkg() {rt.P("fixture.go:64:6 flow_param_call__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_param_call__closure_apply(f func(int) int, n int) int {rt.P("fixture.go:69:6 flow_param_call__closure_apply")
	return f(n)
}

func flow_param_call__closure() {rt.P("fixture.go:73:6 flow_param_call__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:75:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		f := func(n int) int {rt.P("fixture.go:79:8 func-lit")
			return n
		}
		r := flow_param_call__closure_apply(f, x)
		sink(r)
	}
	ctxCl()
}

func flow_param_call__iface_apply(f func(int) int, n int) int {rt.P("fixture.go:88:6 flow_param_call__iface_apply")
	return f(n)
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:96:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:100:7 func-lit")
		return n
	}
	r := flow_param_call__iface_apply(f, x)
	sink(r)
}

func flow_param_call__iface() {rt.P("fixture.go:107:6 flow_param_call__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flow_param_call__field_apply(f func(int) int, n int) int {rt.P("fixture.go:113:6 flow_param_call__field_apply")
	return f(n)
}

type ctxBoxE struct{ f int }

func flow_param_call__field() {rt.P("fixture.go:119:6 flow_param_call__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:127:7 func-lit")
		return n
	}
	r := flow_param_call__field_apply(f, x)
	sink(r)
}

func flow_param_call__elem_apply(f func(int) int, n int) int {rt.P("fixture.go:134:6 flow_param_call__elem_apply")
	return f(n)
}

func flow_param_call__elem() {rt.P("fixture.go:138:6 flow_param_call__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:145:7 func-lit")
		return n
	}
	r := flow_param_call__elem_apply(f, x)
	sink(r)
}

func flow_param_call__ref_apply(f func(int) int, n int) int {rt.P("fixture.go:152:6 flow_param_call__ref_apply")
	return f(n)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:156:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_param_call__ref() {rt.P("fixture.go:160:6 flow_param_call__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	f := func(n int) int {rt.P("fixture.go:168:7 func-lit")
		return n
	}
	r := flow_param_call__ref_apply(f, x)
	sink(r)
}

func ctrl_1__call_apply(f func(int) int, n int) int {rt.P("fixture.go:175:6 ctrl_1__call_apply")
	return f(n)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:179:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("fixture.go:183:7 func-lit")
		return n
	}
	r := ctrl_1__call_apply(f, x)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:190:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic_apply(f func(int) int, n int) int {rt.P("fixture.go:195:6 ctrl_1__generic_apply")
	return f(n)
}

func ctrl_1__generic() {rt.P("fixture.go:199:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:204:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("fixture.go:209:7 func-lit")
		return n
	}
	r := ctrl_1__generic_apply(f, x)
	sink(r)
}

func ctrl_1__file_apply(f func(int) int, n int) int {rt.P("fixture.go:216:6 ctrl_1__file_apply")
	return f(n)
}

func ctrl_1__file() {rt.P("fixture.go:220:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:225:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure_apply(f func(int) int, n int) int {rt.P("fixture.go:230:6 ctrl_1__closure_apply")
	return f(n)
}

func ctrl_1__closure() {rt.P("fixture.go:234:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:236:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		f := func(n int) int {rt.P("fixture.go:240:8 func-lit")
			return n
		}
		r := ctrl_1__closure_apply(f, x)
		sink(r)
	}
	ctxCl()
}

func ctrl_1__iface_apply(f func(int) int, n int) int {rt.P("fixture.go:249:6 ctrl_1__iface_apply")
	return f(n)
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:257:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("fixture.go:261:7 func-lit")
		return n
	}
	r := ctrl_1__iface_apply(f, x)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:268:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func ctrl_1__field_apply(f func(int) int, n int) int {rt.P("fixture.go:274:6 ctrl_1__field_apply")
	return f(n)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:280:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("fixture.go:288:7 func-lit")
		return n
	}
	r := ctrl_1__field_apply(f, x)
	sink(r)
}

func ctrl_1__elem_apply(f func(int) int, n int) int {rt.P("fixture.go:295:6 ctrl_1__elem_apply")
	return f(n)
}

func ctrl_1__elem() {rt.P("fixture.go:299:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("fixture.go:306:7 func-lit")
		return n
	}
	r := ctrl_1__elem_apply(f, x)
	sink(r)
}

func ctrl_1__ref_apply(f func(int) int, n int) int {rt.P("fixture.go:313:6 ctrl_1__ref_apply")
	return f(n)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:317:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:321:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	f := func(n int) int {rt.P("fixture.go:329:7 func-lit")
		return n
	}
	r := ctrl_1__ref_apply(f, x)
	sink(r)
}

func flow_param_call_string__call_apply(f func(string) string, n string) string {rt.P("fixture.go:336:6 flow_param_call_string__call_apply")
	return f(n)
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:340:6 ctxCallSE")
	x := ctxSrc
	u := "c20"
	_ = u
	f := func(n string) string {rt.P("fixture.go:344:7 func-lit")
		return n
	}
	r := flow_param_call_string__call_apply(f, x)
	sinkString(r)
}

func flow_param_call_string__call() {rt.P("fixture.go:351:6 flow_param_call_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flow_param_call_string__generic_apply(f func(string) string, n string) string {rt.P("fixture.go:356:6 flow_param_call_string__generic_apply")
	return f(n)
}

func flow_param_call_string__generic() {rt.P("fixture.go:360:6 flow_param_call_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:365:6 ctxGenSE")
	ctxSrc := string(ctxP)
	x := ctxSrc
	u := "c20"
	_ = u
	f := func(n string) string {rt.P("fixture.go:370:7 func-lit")
		return n
	}
	r := flow_param_call_string__generic_apply(f, x)
	sinkString(r)
}

func flow_param_call_string__file_apply(f func(string) string, n string) string {rt.P("fixture.go:377:6 flow_param_call_string__file_apply")
	return f(n)
}

func flow_param_call_string__file() {rt.P("fixture.go:381:6 flow_param_call_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_param_call_string__pkg() {rt.P("fixture.go:386:6 flow_param_call_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flow_param_call_string__closure_apply(f func(string) string, n string) string {rt.P("fixture.go:391:6 flow_param_call_string__closure_apply")
	return f(n)
}

func flow_param_call_string__closure() {rt.P("fixture.go:395:6 flow_param_call_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:397:11 func-lit")
		x := ctxSrc
		u := "c20"
		_ = u
		f := func(n string) string {rt.P("fixture.go:401:8 func-lit")
			return n
		}
		r := flow_param_call_string__closure_apply(f, x)
		sinkString(r)
	}
	ctxCl()
}

func flow_param_call_string__iface_apply(f func(string) string, n string) string {rt.P("fixture.go:410:6 flow_param_call_string__iface_apply")
	return f(n)
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:418:18 ctxImplSE.Run")
	x := ctxSrc
	u := "c20"
	_ = u
	f := func(n string) string {rt.P("fixture.go:422:7 func-lit")
		return n
	}
	r := flow_param_call_string__iface_apply(f, x)
	sinkString(r)
}

func flow_param_call_string__iface() {rt.P("fixture.go:429:6 flow_param_call_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

func flow_param_call_string__field_apply(f func(string) string, n string) string {rt.P("fixture.go:435:6 flow_param_call_string__field_apply")
	return f(n)
}

type ctxBoxSE struct{ f string }

func flow_param_call_string__field() {rt.P("fixture.go:441:6 flow_param_call_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := "c20"
	_ = u
	f := func(n string) string {rt.P("fixture.go:449:7 func-lit")
		return n
	}
	r := flow_param_call_string__field_apply(f, x)
	sinkString(r)
}

func flow_param_call_string__elem_apply(f func(string) string, n string) string {rt.P("fixture.go:456:6 flow_param_call_string__elem_apply")
	return f(n)
}

func flow_param_call_string__elem() {rt.P("fixture.go:460:6 flow_param_call_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := "c20"
	_ = u
	f := func(n string) string {rt.P("fixture.go:467:7 func-lit")
		return n
	}
	r := flow_param_call_string__elem_apply(f, x)
	sinkString(r)
}

func flow_param_call_string__ref_apply(f func(string) string, n string) string {rt.P("fixture.go:474:6 flow_param_call_string__ref_apply")
	return f(n)
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:478:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_param_call_string__ref() {rt.P("fixture.go:482:6 flow_param_call_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := "c20"
	_ = u
	f := func(n string) string {rt.P("fixture.go:490:7 func-lit")
		return n
	}
	r := flow_param_call_string__ref_apply(f, x)
	sinkString(r)
}

func ctrl_2__call_apply(f func(string) string, n string) string {rt.P("fixture.go:497:6 ctrl_2__call_apply")
	return f(n)
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:501:6 ctxCallSC")
	x := "c10"
	u := ctxSrc
	_ = u
	f := func(n string) string {rt.P("fixture.go:505:7 func-lit")
		return n
	}
	r := ctrl_2__call_apply(f, x)
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:512:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic_apply(f func(string) string, n string) string {rt.P("fixture.go:517:6 ctrl_2__generic_apply")
	return f(n)
}

func ctrl_2__generic() {rt.P("fixture.go:521:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:526:6 ctxGenSC")
	ctxSrc := string(ctxP)
	x := "c10"
	u := ctxSrc
	_ = u
	f := func(n string) string {rt.P("fixture.go:531:7 func-lit")
		return n
	}
	r := ctrl_2__generic_apply(f, x)
	sinkString(r)
}

func ctrl_2__file_apply(f func(string) string, n string) string {rt.P("fixture.go:538:6 ctrl_2__file_apply")
	return f(n)
}

func ctrl_2__file() {rt.P("fixture.go:542:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:547:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure_apply(f func(string) string, n string) string {rt.P("fixture.go:552:6 ctrl_2__closure_apply")
	return f(n)
}

func ctrl_2__closure() {rt.P("fixture.go:556:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:558:11 func-lit")
		x := "c10"
		u := ctxSrc
		_ = u
		f := func(n string) string {rt.P("fixture.go:562:8 func-lit")
			return n
		}
		r := ctrl_2__closure_apply(f, x)
		sinkString(r)
	}
	ctxCl()
}

func ctrl_2__iface_apply(f func(string) string, n string) string {rt.P("fixture.go:571:6 ctrl_2__iface_apply")
	return f(n)
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:579:18 ctxImplSC.Run")
	x := "c10"
	u := ctxSrc
	_ = u
	f := func(n string) string {rt.P("fixture.go:583:7 func-lit")
		return n
	}
	r := ctrl_2__iface_apply(f, x)
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:590:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

func ctrl_2__field_apply(f func(string) string, n string) string {rt.P("fixture.go:596:6 ctrl_2__field_apply")
	return f(n)
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:602:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := "c10"
	u := ctxSrc
	_ = u
	f := func(n string) string {rt.P("fixture.go:610:7 func-lit")
		return n
	}
	r := ctrl_2__field_apply(f, x)
	sinkString(r)
}

func ctrl_2__elem_apply(f func(string) string, n string) string {rt.P("fixture.go:617:6 ctrl_2__elem_apply")
	return f(n)
}

func ctrl_2__elem() {rt.P("fixture.go:621:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := "c10"
	u := ctxSrc
	_ = u
	f := func(n string) string {rt.P("fixture.go:628:7 func-lit")
		return n
	}
	r := ctrl_2__elem_apply(f, x)
	sinkString(r)
}

func ctrl_2__ref_apply(f func(string) string, n string) string {rt.P("fixture.go:635:6 ctrl_2__ref_apply")
	return f(n)
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:639:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:643:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := "c10"
	u := ctxSrc
	_ = u
	f := func(n string) string {rt.P("fixture.go:651:7 func-lit")
		return n
	}
	r := ctrl_2__ref_apply(f, x)
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_param_call__call": flow_param_call__call,
	"flow_param_call__generic": flow_param_call__generic,
	"flow_param_call__file": flow_param_call__file,
	"flow_param_call__pkg": flow_param_call__pkg,
	"flow_param_call__closure": flow_param_call__closure,
	"flow_param_call__iface": flow_param_call__iface,
	"flow_param_call__field": flow_param_call__field,
	"flow_param_call__elem": flow_param_call__elem,
	"flow_param_call__ref": flow_param_call__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_param_call_string__call": flow_param_call_string__call,
	"flow_param_call_string__generic": flow_param_call_string__generic,
	"flow_param_call_string__file": flow_param_call_string__file,
	"flow_param_call_string__pkg": flow_param_call_string__pkg,
	"flow_param_call_string__closure": flow_param_call_string__closure,
	"flow_param_call_string__iface": flow_param_call_string__iface,
	"flow_param_call_string__field": flow_param_call_string__field,
	"flow_param_call_string__elem": flow_param_call_string__elem,
	"flow_param_call_string__ref": flow_param_call_string__ref,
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
