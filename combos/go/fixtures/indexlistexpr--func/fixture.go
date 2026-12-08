package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/indexlistexpr--func/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowApply[A, B any](a A, f func(A) B) B {rt.P("fixture.go:14:6 flowApply")
	return f(a)
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:18:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	f := func(v int) int {rt.P("fixture.go:22:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
}

func flow_generic_call__call() {rt.P("fixture.go:29:6 flow_generic_call__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_generic_call__generic() {rt.P("fixture.go:34:6 flow_generic_call__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:39:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	f := func(v int) int {rt.P("fixture.go:44:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
}

func flow_generic_call__file() {rt.P("fixture.go:51:6 flow_generic_call__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_generic_call__pkg() {rt.P("fixture.go:56:6 flow_generic_call__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_generic_call__closure() {rt.P("fixture.go:61:6 flow_generic_call__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:63:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		f := func(v int) int {rt.P("fixture.go:67:8 func-lit")
			return v
		}
		r := flowApply[int, int](x, f)
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:80:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	f := func(v int) int {rt.P("fixture.go:84:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
}

func flow_generic_call__iface() {rt.P("fixture.go:91:6 flow_generic_call__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_generic_call__field() {rt.P("fixture.go:99:6 flow_generic_call__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	f := func(v int) int {rt.P("fixture.go:107:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
}

func flow_generic_call__elem() {rt.P("fixture.go:114:6 flow_generic_call__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	f := func(v int) int {rt.P("fixture.go:121:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:128:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_generic_call__ref() {rt.P("fixture.go:132:6 flow_generic_call__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	f := func(v int) int {rt.P("fixture.go:140:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:147:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	f := func(v int) int {rt.P("fixture.go:151:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:158:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:163:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:168:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	f := func(v int) int {rt.P("fixture.go:173:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
}

func ctrl_1__file() {rt.P("fixture.go:180:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:185:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:190:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:192:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		f := func(v int) int {rt.P("fixture.go:196:8 func-lit")
			return v
		}
		r := flowApply[int, int](x, f)
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:209:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	f := func(v int) int {rt.P("fixture.go:213:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:220:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:228:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	f := func(v int) int {rt.P("fixture.go:236:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:243:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	f := func(v int) int {rt.P("fixture.go:250:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:257:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:261:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	f := func(v int) int {rt.P("fixture.go:269:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:276:6 ctxCallSE")
	x := ctxSrc
	u := "c20"
	_ = u
	f := func(v string) string {rt.P("fixture.go:280:7 func-lit")
		return v
	}
	r := flowApply[string, string](x, f)
	sinkString(r)
}

func flow_generic_call_string__call() {rt.P("fixture.go:287:6 flow_generic_call_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flow_generic_call_string__generic() {rt.P("fixture.go:292:6 flow_generic_call_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:297:6 ctxGenSE")
	ctxSrc := string(ctxP)
	x := ctxSrc
	u := "c20"
	_ = u
	f := func(v string) string {rt.P("fixture.go:302:7 func-lit")
		return v
	}
	r := flowApply[string, string](x, f)
	sinkString(r)
}

func flow_generic_call_string__file() {rt.P("fixture.go:309:6 flow_generic_call_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_generic_call_string__pkg() {rt.P("fixture.go:314:6 flow_generic_call_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flow_generic_call_string__closure() {rt.P("fixture.go:319:6 flow_generic_call_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:321:11 func-lit")
		x := ctxSrc
		u := "c20"
		_ = u
		f := func(v string) string {rt.P("fixture.go:325:8 func-lit")
			return v
		}
		r := flowApply[string, string](x, f)
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:338:18 ctxImplSE.Run")
	x := ctxSrc
	u := "c20"
	_ = u
	f := func(v string) string {rt.P("fixture.go:342:7 func-lit")
		return v
	}
	r := flowApply[string, string](x, f)
	sinkString(r)
}

func flow_generic_call_string__iface() {rt.P("fixture.go:349:6 flow_generic_call_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type ctxBoxSE struct{ f string }

func flow_generic_call_string__field() {rt.P("fixture.go:357:6 flow_generic_call_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := "c20"
	_ = u
	f := func(v string) string {rt.P("fixture.go:365:7 func-lit")
		return v
	}
	r := flowApply[string, string](x, f)
	sinkString(r)
}

func flow_generic_call_string__elem() {rt.P("fixture.go:372:6 flow_generic_call_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := "c20"
	_ = u
	f := func(v string) string {rt.P("fixture.go:379:7 func-lit")
		return v
	}
	r := flowApply[string, string](x, f)
	sinkString(r)
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:386:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_generic_call_string__ref() {rt.P("fixture.go:390:6 flow_generic_call_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := "c20"
	_ = u
	f := func(v string) string {rt.P("fixture.go:398:7 func-lit")
		return v
	}
	r := flowApply[string, string](x, f)
	sinkString(r)
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:405:6 ctxCallSC")
	x := "c10"
	u := ctxSrc
	_ = u
	f := func(v string) string {rt.P("fixture.go:409:7 func-lit")
		return v
	}
	r := flowApply[string, string](x, f)
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:416:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic() {rt.P("fixture.go:421:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:426:6 ctxGenSC")
	ctxSrc := string(ctxP)
	x := "c10"
	u := ctxSrc
	_ = u
	f := func(v string) string {rt.P("fixture.go:431:7 func-lit")
		return v
	}
	r := flowApply[string, string](x, f)
	sinkString(r)
}

func ctrl_2__file() {rt.P("fixture.go:438:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:443:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure() {rt.P("fixture.go:448:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:450:11 func-lit")
		x := "c10"
		u := ctxSrc
		_ = u
		f := func(v string) string {rt.P("fixture.go:454:8 func-lit")
			return v
		}
		r := flowApply[string, string](x, f)
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:467:18 ctxImplSC.Run")
	x := "c10"
	u := ctxSrc
	_ = u
	f := func(v string) string {rt.P("fixture.go:471:7 func-lit")
		return v
	}
	r := flowApply[string, string](x, f)
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:478:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:486:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := "c10"
	u := ctxSrc
	_ = u
	f := func(v string) string {rt.P("fixture.go:494:7 func-lit")
		return v
	}
	r := flowApply[string, string](x, f)
	sinkString(r)
}

func ctrl_2__elem() {rt.P("fixture.go:501:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := "c10"
	u := ctxSrc
	_ = u
	f := func(v string) string {rt.P("fixture.go:508:7 func-lit")
		return v
	}
	r := flowApply[string, string](x, f)
	sinkString(r)
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:515:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:519:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := "c10"
	u := ctxSrc
	_ = u
	f := func(v string) string {rt.P("fixture.go:527:7 func-lit")
		return v
	}
	r := flowApply[string, string](x, f)
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_generic_call__call": flow_generic_call__call,
	"flow_generic_call__generic": flow_generic_call__generic,
	"flow_generic_call__file": flow_generic_call__file,
	"flow_generic_call__pkg": flow_generic_call__pkg,
	"flow_generic_call__closure": flow_generic_call__closure,
	"flow_generic_call__iface": flow_generic_call__iface,
	"flow_generic_call__field": flow_generic_call__field,
	"flow_generic_call__elem": flow_generic_call__elem,
	"flow_generic_call__ref": flow_generic_call__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_generic_call_string__call": flow_generic_call_string__call,
	"flow_generic_call_string__generic": flow_generic_call_string__generic,
	"flow_generic_call_string__file": flow_generic_call_string__file,
	"flow_generic_call_string__pkg": flow_generic_call_string__pkg,
	"flow_generic_call_string__closure": flow_generic_call_string__closure,
	"flow_generic_call_string__iface": flow_generic_call_string__iface,
	"flow_generic_call_string__field": flow_generic_call_string__field,
	"flow_generic_call_string__elem": flow_generic_call_string__elem,
	"flow_generic_call_string__ref": flow_generic_call_string__ref,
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
