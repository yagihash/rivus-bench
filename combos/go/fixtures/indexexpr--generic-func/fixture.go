package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/indexexpr--generic-func/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowIdent[T any](v T) T {rt.P("fixture.go:14:6 flowIdent")
	return v
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:18:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func flow_generic_call__call() {rt.P("fixture.go:26:6 flow_generic_call__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_generic_call__generic() {rt.P("fixture.go:31:6 flow_generic_call__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:36:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func flow_generic_call__file() {rt.P("fixture.go:45:6 flow_generic_call__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_generic_call__pkg() {rt.P("fixture.go:50:6 flow_generic_call__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_generic_call__closure() {rt.P("fixture.go:55:6 flow_generic_call__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:57:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		r := flowIdent[int](x)
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:71:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func flow_generic_call__iface() {rt.P("fixture.go:79:6 flow_generic_call__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_generic_call__field() {rt.P("fixture.go:87:6 flow_generic_call__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func flow_generic_call__elem() {rt.P("fixture.go:99:6 flow_generic_call__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:110:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_generic_call__ref() {rt.P("fixture.go:114:6 flow_generic_call__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:126:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:134:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:139:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:144:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func ctrl_1__file() {rt.P("fixture.go:153:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:158:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:163:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:165:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		r := flowIdent[int](x)
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:179:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:187:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:195:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:207:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:218:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:222:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	r := flowIdent[int](x)
	sink(r)
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:234:6 ctxCallSE")
	x := ctxSrc
	u := "c20"
	_ = u
	r := flowIdent[string](x)
	sinkString(r)
}

func flow_generic_call_string__call() {rt.P("fixture.go:242:6 flow_generic_call_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flow_generic_call_string__generic() {rt.P("fixture.go:247:6 flow_generic_call_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:252:6 ctxGenSE")
	ctxSrc := string(ctxP)
	x := ctxSrc
	u := "c20"
	_ = u
	r := flowIdent[string](x)
	sinkString(r)
}

func flow_generic_call_string__file() {rt.P("fixture.go:261:6 flow_generic_call_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_generic_call_string__pkg() {rt.P("fixture.go:266:6 flow_generic_call_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flow_generic_call_string__closure() {rt.P("fixture.go:271:6 flow_generic_call_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:273:11 func-lit")
		x := ctxSrc
		u := "c20"
		_ = u
		r := flowIdent[string](x)
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:287:18 ctxImplSE.Run")
	x := ctxSrc
	u := "c20"
	_ = u
	r := flowIdent[string](x)
	sinkString(r)
}

func flow_generic_call_string__iface() {rt.P("fixture.go:295:6 flow_generic_call_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type ctxBoxSE struct{ f string }

func flow_generic_call_string__field() {rt.P("fixture.go:303:6 flow_generic_call_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := "c20"
	_ = u
	r := flowIdent[string](x)
	sinkString(r)
}

func flow_generic_call_string__elem() {rt.P("fixture.go:315:6 flow_generic_call_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := "c20"
	_ = u
	r := flowIdent[string](x)
	sinkString(r)
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:326:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_generic_call_string__ref() {rt.P("fixture.go:330:6 flow_generic_call_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := "c20"
	_ = u
	r := flowIdent[string](x)
	sinkString(r)
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:342:6 ctxCallSC")
	x := "c10"
	u := ctxSrc
	_ = u
	r := flowIdent[string](x)
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:350:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic() {rt.P("fixture.go:355:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:360:6 ctxGenSC")
	ctxSrc := string(ctxP)
	x := "c10"
	u := ctxSrc
	_ = u
	r := flowIdent[string](x)
	sinkString(r)
}

func ctrl_2__file() {rt.P("fixture.go:369:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:374:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure() {rt.P("fixture.go:379:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:381:11 func-lit")
		x := "c10"
		u := ctxSrc
		_ = u
		r := flowIdent[string](x)
		sinkString(r)
	}
	ctxCl()
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:395:18 ctxImplSC.Run")
	x := "c10"
	u := ctxSrc
	_ = u
	r := flowIdent[string](x)
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:403:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:411:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := "c10"
	u := ctxSrc
	_ = u
	r := flowIdent[string](x)
	sinkString(r)
}

func ctrl_2__elem() {rt.P("fixture.go:423:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := "c10"
	u := ctxSrc
	_ = u
	r := flowIdent[string](x)
	sinkString(r)
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:434:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:438:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := "c10"
	u := ctxSrc
	_ = u
	r := flowIdent[string](x)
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
