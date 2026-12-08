package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/functype--value/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_value_call__call_keep(n int) int {rt.P("fixture.go:14:6 flow_value_call__call_keep")
	return n
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:18:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__call_keep
	r := f(x)
	sink(r)
}

func flow_value_call__call() {rt.P("fixture.go:27:6 flow_value_call__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_value_call__generic_keep(n int) int {rt.P("fixture.go:32:6 flow_value_call__generic_keep")
	return n
}

func flow_value_call__generic() {rt.P("fixture.go:36:6 flow_value_call__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:41:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__generic_keep
	r := f(x)
	sink(r)
}

func flow_value_call__file_keep(n int) int {rt.P("fixture.go:51:6 flow_value_call__file_keep")
	return n
}

func flow_value_call__file() {rt.P("fixture.go:55:6 flow_value_call__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_value_call__pkg() {rt.P("fixture.go:60:6 flow_value_call__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_value_call__closure_keep(n int) int {rt.P("fixture.go:65:6 flow_value_call__closure_keep")
	return n
}

func flow_value_call__closure() {rt.P("fixture.go:69:6 flow_value_call__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:71:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		f := flow_value_call__closure_keep
		r := f(x)
		sink(r)
	}
	ctxCl()
}

func flow_value_call__iface_keep(n int) int {rt.P("fixture.go:82:6 flow_value_call__iface_keep")
	return n
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:90:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__iface_keep
	r := f(x)
	sink(r)
}

func flow_value_call__iface() {rt.P("fixture.go:99:6 flow_value_call__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flow_value_call__field_keep(n int) int {rt.P("fixture.go:105:6 flow_value_call__field_keep")
	return n
}

type ctxBoxE struct{ f int }

func flow_value_call__field() {rt.P("fixture.go:111:6 flow_value_call__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__field_keep
	r := f(x)
	sink(r)
}

func flow_value_call__elem_keep(n int) int {rt.P("fixture.go:124:6 flow_value_call__elem_keep")
	return n
}

func flow_value_call__elem() {rt.P("fixture.go:128:6 flow_value_call__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__elem_keep
	r := f(x)
	sink(r)
}

func flow_value_call__ref_keep(n int) int {rt.P("fixture.go:140:6 flow_value_call__ref_keep")
	return n
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:144:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_value_call__ref() {rt.P("fixture.go:148:6 flow_value_call__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	f := flow_value_call__ref_keep
	r := f(x)
	sink(r)
}

func ctrl_1__call_keep(n int) int {rt.P("fixture.go:161:6 ctrl_1__call_keep")
	return n
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:165:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__call_keep
	r := f(x)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:174:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic_keep(n int) int {rt.P("fixture.go:179:6 ctrl_1__generic_keep")
	return n
}

func ctrl_1__generic() {rt.P("fixture.go:183:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:188:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__generic_keep
	r := f(x)
	sink(r)
}

func ctrl_1__file_keep(n int) int {rt.P("fixture.go:198:6 ctrl_1__file_keep")
	return n
}

func ctrl_1__file() {rt.P("fixture.go:202:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:207:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure_keep(n int) int {rt.P("fixture.go:212:6 ctrl_1__closure_keep")
	return n
}

func ctrl_1__closure() {rt.P("fixture.go:216:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:218:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		f := ctrl_1__closure_keep
		r := f(x)
		sink(r)
	}
	ctxCl()
}

func ctrl_1__iface_keep(n int) int {rt.P("fixture.go:229:6 ctrl_1__iface_keep")
	return n
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:237:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__iface_keep
	r := f(x)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:246:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func ctrl_1__field_keep(n int) int {rt.P("fixture.go:252:6 ctrl_1__field_keep")
	return n
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:258:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__field_keep
	r := f(x)
	sink(r)
}

func ctrl_1__elem_keep(n int) int {rt.P("fixture.go:271:6 ctrl_1__elem_keep")
	return n
}

func ctrl_1__elem() {rt.P("fixture.go:275:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__elem_keep
	r := f(x)
	sink(r)
}

func ctrl_1__ref_keep(n int) int {rt.P("fixture.go:287:6 ctrl_1__ref_keep")
	return n
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:291:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:295:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	f := ctrl_1__ref_keep
	r := f(x)
	sink(r)
}

func flow_value_call_string__call_keep(n string) string {rt.P("fixture.go:308:6 flow_value_call_string__call_keep")
	return n
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:312:6 ctxCallSE")
	x := ctxSrc
	u := "c20"
	_ = u
	f := flow_value_call_string__call_keep
	r := f(x)
	sinkString(r)
}

func flow_value_call_string__call() {rt.P("fixture.go:321:6 flow_value_call_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flow_value_call_string__generic_keep(n string) string {rt.P("fixture.go:326:6 flow_value_call_string__generic_keep")
	return n
}

func flow_value_call_string__generic() {rt.P("fixture.go:330:6 flow_value_call_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:335:6 ctxGenSE")
	ctxSrc := string(ctxP)
	x := ctxSrc
	u := "c20"
	_ = u
	f := flow_value_call_string__generic_keep
	r := f(x)
	sinkString(r)
}

func flow_value_call_string__file_keep(n string) string {rt.P("fixture.go:345:6 flow_value_call_string__file_keep")
	return n
}

func flow_value_call_string__file() {rt.P("fixture.go:349:6 flow_value_call_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_value_call_string__pkg() {rt.P("fixture.go:354:6 flow_value_call_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flow_value_call_string__closure_keep(n string) string {rt.P("fixture.go:359:6 flow_value_call_string__closure_keep")
	return n
}

func flow_value_call_string__closure() {rt.P("fixture.go:363:6 flow_value_call_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:365:11 func-lit")
		x := ctxSrc
		u := "c20"
		_ = u
		f := flow_value_call_string__closure_keep
		r := f(x)
		sinkString(r)
	}
	ctxCl()
}

func flow_value_call_string__iface_keep(n string) string {rt.P("fixture.go:376:6 flow_value_call_string__iface_keep")
	return n
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:384:18 ctxImplSE.Run")
	x := ctxSrc
	u := "c20"
	_ = u
	f := flow_value_call_string__iface_keep
	r := f(x)
	sinkString(r)
}

func flow_value_call_string__iface() {rt.P("fixture.go:393:6 flow_value_call_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

func flow_value_call_string__field_keep(n string) string {rt.P("fixture.go:399:6 flow_value_call_string__field_keep")
	return n
}

type ctxBoxSE struct{ f string }

func flow_value_call_string__field() {rt.P("fixture.go:405:6 flow_value_call_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := "c20"
	_ = u
	f := flow_value_call_string__field_keep
	r := f(x)
	sinkString(r)
}

func flow_value_call_string__elem_keep(n string) string {rt.P("fixture.go:418:6 flow_value_call_string__elem_keep")
	return n
}

func flow_value_call_string__elem() {rt.P("fixture.go:422:6 flow_value_call_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := "c20"
	_ = u
	f := flow_value_call_string__elem_keep
	r := f(x)
	sinkString(r)
}

func flow_value_call_string__ref_keep(n string) string {rt.P("fixture.go:434:6 flow_value_call_string__ref_keep")
	return n
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:438:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_value_call_string__ref() {rt.P("fixture.go:442:6 flow_value_call_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := "c20"
	_ = u
	f := flow_value_call_string__ref_keep
	r := f(x)
	sinkString(r)
}

func ctrl_2__call_keep(n string) string {rt.P("fixture.go:455:6 ctrl_2__call_keep")
	return n
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:459:6 ctxCallSC")
	x := "c10"
	u := ctxSrc
	_ = u
	f := ctrl_2__call_keep
	r := f(x)
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:468:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic_keep(n string) string {rt.P("fixture.go:473:6 ctrl_2__generic_keep")
	return n
}

func ctrl_2__generic() {rt.P("fixture.go:477:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:482:6 ctxGenSC")
	ctxSrc := string(ctxP)
	x := "c10"
	u := ctxSrc
	_ = u
	f := ctrl_2__generic_keep
	r := f(x)
	sinkString(r)
}

func ctrl_2__file_keep(n string) string {rt.P("fixture.go:492:6 ctrl_2__file_keep")
	return n
}

func ctrl_2__file() {rt.P("fixture.go:496:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:501:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure_keep(n string) string {rt.P("fixture.go:506:6 ctrl_2__closure_keep")
	return n
}

func ctrl_2__closure() {rt.P("fixture.go:510:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:512:11 func-lit")
		x := "c10"
		u := ctxSrc
		_ = u
		f := ctrl_2__closure_keep
		r := f(x)
		sinkString(r)
	}
	ctxCl()
}

func ctrl_2__iface_keep(n string) string {rt.P("fixture.go:523:6 ctrl_2__iface_keep")
	return n
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:531:18 ctxImplSC.Run")
	x := "c10"
	u := ctxSrc
	_ = u
	f := ctrl_2__iface_keep
	r := f(x)
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:540:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

func ctrl_2__field_keep(n string) string {rt.P("fixture.go:546:6 ctrl_2__field_keep")
	return n
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:552:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := "c10"
	u := ctxSrc
	_ = u
	f := ctrl_2__field_keep
	r := f(x)
	sinkString(r)
}

func ctrl_2__elem_keep(n string) string {rt.P("fixture.go:565:6 ctrl_2__elem_keep")
	return n
}

func ctrl_2__elem() {rt.P("fixture.go:569:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := "c10"
	u := ctxSrc
	_ = u
	f := ctrl_2__elem_keep
	r := f(x)
	sinkString(r)
}

func ctrl_2__ref_keep(n string) string {rt.P("fixture.go:581:6 ctrl_2__ref_keep")
	return n
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:585:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:589:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := "c10"
	u := ctxSrc
	_ = u
	f := ctrl_2__ref_keep
	r := f(x)
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_value_call__call": flow_value_call__call,
	"flow_value_call__generic": flow_value_call__generic,
	"flow_value_call__file": flow_value_call__file,
	"flow_value_call__pkg": flow_value_call__pkg,
	"flow_value_call__closure": flow_value_call__closure,
	"flow_value_call__iface": flow_value_call__iface,
	"flow_value_call__field": flow_value_call__field,
	"flow_value_call__elem": flow_value_call__elem,
	"flow_value_call__ref": flow_value_call__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_value_call_string__call": flow_value_call_string__call,
	"flow_value_call_string__generic": flow_value_call_string__generic,
	"flow_value_call_string__file": flow_value_call_string__file,
	"flow_value_call_string__pkg": flow_value_call_string__pkg,
	"flow_value_call_string__closure": flow_value_call_string__closure,
	"flow_value_call_string__iface": flow_value_call_string__iface,
	"flow_value_call_string__field": flow_value_call_string__field,
	"flow_value_call_string__elem": flow_value_call_string__elem,
	"flow_value_call_string__ref": flow_value_call_string__ref,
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
