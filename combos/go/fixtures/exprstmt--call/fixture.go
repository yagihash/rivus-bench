package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/exprstmt--call/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_call_effect__call_work(p *int, v int) int {rt.P("fixture.go:14:6 flow_call_effect__call_work")
	*p = v
	return v
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:19:6 ctxCallE")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__call_work(&x, a)
	sink(x)
}

func flow_call_effect__call() {rt.P("fixture.go:28:6 flow_call_effect__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_call_effect__generic_work(p *int, v int) int {rt.P("fixture.go:33:6 flow_call_effect__generic_work")
	*p = v
	return v
}

func flow_call_effect__generic() {rt.P("fixture.go:38:6 flow_call_effect__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:43:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__generic_work(&x, a)
	sink(x)
}

func flow_call_effect__file_work(p *int, v int) int {rt.P("fixture.go:53:6 flow_call_effect__file_work")
	*p = v
	return v
}

func flow_call_effect__file() {rt.P("fixture.go:58:6 flow_call_effect__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_call_effect__pkg() {rt.P("fixture.go:63:6 flow_call_effect__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_call_effect__closure_work(p *int, v int) int {rt.P("fixture.go:68:6 flow_call_effect__closure_work")
	*p = v
	return v
}

func flow_call_effect__closure() {rt.P("fixture.go:73:6 flow_call_effect__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:75:11 func-lit")
		x := 0
		a := ctxSrc
		u := 20
		_ = u
		flow_call_effect__closure_work(&x, a)
		sink(x)
	}
	ctxCl()
}

func flow_call_effect__iface_work(p *int, v int) int {rt.P("fixture.go:86:6 flow_call_effect__iface_work")
	*p = v
	return v
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:95:17 ctxImplE.Run")
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__iface_work(&x, a)
	sink(x)
}

func flow_call_effect__iface() {rt.P("fixture.go:104:6 flow_call_effect__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flow_call_effect__field_work(p *int, v int) int {rt.P("fixture.go:110:6 flow_call_effect__field_work")
	*p = v
	return v
}

type ctxBoxE struct{ f int }

func flow_call_effect__field() {rt.P("fixture.go:117:6 flow_call_effect__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__field_work(&x, a)
	sink(x)
}

func flow_call_effect__elem_work(p *int, v int) int {rt.P("fixture.go:130:6 flow_call_effect__elem_work")
	*p = v
	return v
}

func flow_call_effect__elem() {rt.P("fixture.go:135:6 flow_call_effect__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__elem_work(&x, a)
	sink(x)
}

func flow_call_effect__ref_work(p *int, v int) int {rt.P("fixture.go:147:6 flow_call_effect__ref_work")
	*p = v
	return v
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:152:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_call_effect__ref() {rt.P("fixture.go:156:6 flow_call_effect__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 0
	a := ctxSrc
	u := 20
	_ = u
	flow_call_effect__ref_work(&x, a)
	sink(x)
}

func ctrl_1__call_work(p *int, v int) int {rt.P("fixture.go:169:6 ctrl_1__call_work")
	*p = v
	return v
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:174:6 ctxCallC")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__call_work(&x, a)
	sink(x)
}

func ctrl_1__call() {rt.P("fixture.go:183:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic_work(p *int, v int) int {rt.P("fixture.go:188:6 ctrl_1__generic_work")
	*p = v
	return v
}

func ctrl_1__generic() {rt.P("fixture.go:193:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:198:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__generic_work(&x, a)
	sink(x)
}

func ctrl_1__file_work(p *int, v int) int {rt.P("fixture.go:208:6 ctrl_1__file_work")
	*p = v
	return v
}

func ctrl_1__file() {rt.P("fixture.go:213:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:218:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure_work(p *int, v int) int {rt.P("fixture.go:223:6 ctrl_1__closure_work")
	*p = v
	return v
}

func ctrl_1__closure() {rt.P("fixture.go:228:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:230:11 func-lit")
		x := 0
		a := 10
		u := ctxSrc
		_ = u
		ctrl_1__closure_work(&x, a)
		sink(x)
	}
	ctxCl()
}

func ctrl_1__iface_work(p *int, v int) int {rt.P("fixture.go:241:6 ctrl_1__iface_work")
	*p = v
	return v
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:250:17 ctxImplC.Run")
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__iface_work(&x, a)
	sink(x)
}

func ctrl_1__iface() {rt.P("fixture.go:259:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func ctrl_1__field_work(p *int, v int) int {rt.P("fixture.go:265:6 ctrl_1__field_work")
	*p = v
	return v
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:272:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__field_work(&x, a)
	sink(x)
}

func ctrl_1__elem_work(p *int, v int) int {rt.P("fixture.go:285:6 ctrl_1__elem_work")
	*p = v
	return v
}

func ctrl_1__elem() {rt.P("fixture.go:290:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__elem_work(&x, a)
	sink(x)
}

func ctrl_1__ref_work(p *int, v int) int {rt.P("fixture.go:302:6 ctrl_1__ref_work")
	*p = v
	return v
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:307:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:311:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 0
	a := 10
	u := ctxSrc
	_ = u
	ctrl_1__ref_work(&x, a)
	sink(x)
}

func flow_call_effect_string__call_work(p *string, v string) string {rt.P("fixture.go:324:6 flow_call_effect_string__call_work")
	*p = v
	return v
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:329:6 ctxCallSE")
	x := ""
	a := ctxSrc
	u := "c20"
	_ = u
	flow_call_effect_string__call_work(&x, a)
	sinkString(x)
}

func flow_call_effect_string__call() {rt.P("fixture.go:338:6 flow_call_effect_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flow_call_effect_string__generic_work(p *string, v string) string {rt.P("fixture.go:343:6 flow_call_effect_string__generic_work")
	*p = v
	return v
}

func flow_call_effect_string__generic() {rt.P("fixture.go:348:6 flow_call_effect_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:353:6 ctxGenSE")
	ctxSrc := string(ctxP)
	x := ""
	a := ctxSrc
	u := "c20"
	_ = u
	flow_call_effect_string__generic_work(&x, a)
	sinkString(x)
}

func flow_call_effect_string__file_work(p *string, v string) string {rt.P("fixture.go:363:6 flow_call_effect_string__file_work")
	*p = v
	return v
}

func flow_call_effect_string__file() {rt.P("fixture.go:368:6 flow_call_effect_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_call_effect_string__pkg() {rt.P("fixture.go:373:6 flow_call_effect_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flow_call_effect_string__closure_work(p *string, v string) string {rt.P("fixture.go:378:6 flow_call_effect_string__closure_work")
	*p = v
	return v
}

func flow_call_effect_string__closure() {rt.P("fixture.go:383:6 flow_call_effect_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:385:11 func-lit")
		x := ""
		a := ctxSrc
		u := "c20"
		_ = u
		flow_call_effect_string__closure_work(&x, a)
		sinkString(x)
	}
	ctxCl()
}

func flow_call_effect_string__iface_work(p *string, v string) string {rt.P("fixture.go:396:6 flow_call_effect_string__iface_work")
	*p = v
	return v
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:405:18 ctxImplSE.Run")
	x := ""
	a := ctxSrc
	u := "c20"
	_ = u
	flow_call_effect_string__iface_work(&x, a)
	sinkString(x)
}

func flow_call_effect_string__iface() {rt.P("fixture.go:414:6 flow_call_effect_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

func flow_call_effect_string__field_work(p *string, v string) string {rt.P("fixture.go:420:6 flow_call_effect_string__field_work")
	*p = v
	return v
}

type ctxBoxSE struct{ f string }

func flow_call_effect_string__field() {rt.P("fixture.go:427:6 flow_call_effect_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ""
	a := ctxSrc
	u := "c20"
	_ = u
	flow_call_effect_string__field_work(&x, a)
	sinkString(x)
}

func flow_call_effect_string__elem_work(p *string, v string) string {rt.P("fixture.go:440:6 flow_call_effect_string__elem_work")
	*p = v
	return v
}

func flow_call_effect_string__elem() {rt.P("fixture.go:445:6 flow_call_effect_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := ""
	a := ctxSrc
	u := "c20"
	_ = u
	flow_call_effect_string__elem_work(&x, a)
	sinkString(x)
}

func flow_call_effect_string__ref_work(p *string, v string) string {rt.P("fixture.go:457:6 flow_call_effect_string__ref_work")
	*p = v
	return v
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:462:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_call_effect_string__ref() {rt.P("fixture.go:466:6 flow_call_effect_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ""
	a := ctxSrc
	u := "c20"
	_ = u
	flow_call_effect_string__ref_work(&x, a)
	sinkString(x)
}

func ctrl_2__call_work(p *string, v string) string {rt.P("fixture.go:479:6 ctrl_2__call_work")
	*p = v
	return v
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:484:6 ctxCallSC")
	x := ""
	a := "c10"
	u := ctxSrc
	_ = u
	ctrl_2__call_work(&x, a)
	sinkString(x)
}

func ctrl_2__call() {rt.P("fixture.go:493:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic_work(p *string, v string) string {rt.P("fixture.go:498:6 ctrl_2__generic_work")
	*p = v
	return v
}

func ctrl_2__generic() {rt.P("fixture.go:503:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:508:6 ctxGenSC")
	ctxSrc := string(ctxP)
	x := ""
	a := "c10"
	u := ctxSrc
	_ = u
	ctrl_2__generic_work(&x, a)
	sinkString(x)
}

func ctrl_2__file_work(p *string, v string) string {rt.P("fixture.go:518:6 ctrl_2__file_work")
	*p = v
	return v
}

func ctrl_2__file() {rt.P("fixture.go:523:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:528:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure_work(p *string, v string) string {rt.P("fixture.go:533:6 ctrl_2__closure_work")
	*p = v
	return v
}

func ctrl_2__closure() {rt.P("fixture.go:538:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:540:11 func-lit")
		x := ""
		a := "c10"
		u := ctxSrc
		_ = u
		ctrl_2__closure_work(&x, a)
		sinkString(x)
	}
	ctxCl()
}

func ctrl_2__iface_work(p *string, v string) string {rt.P("fixture.go:551:6 ctrl_2__iface_work")
	*p = v
	return v
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:560:18 ctxImplSC.Run")
	x := ""
	a := "c10"
	u := ctxSrc
	_ = u
	ctrl_2__iface_work(&x, a)
	sinkString(x)
}

func ctrl_2__iface() {rt.P("fixture.go:569:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

func ctrl_2__field_work(p *string, v string) string {rt.P("fixture.go:575:6 ctrl_2__field_work")
	*p = v
	return v
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:582:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ""
	a := "c10"
	u := ctxSrc
	_ = u
	ctrl_2__field_work(&x, a)
	sinkString(x)
}

func ctrl_2__elem_work(p *string, v string) string {rt.P("fixture.go:595:6 ctrl_2__elem_work")
	*p = v
	return v
}

func ctrl_2__elem() {rt.P("fixture.go:600:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := ""
	a := "c10"
	u := ctxSrc
	_ = u
	ctrl_2__elem_work(&x, a)
	sinkString(x)
}

func ctrl_2__ref_work(p *string, v string) string {rt.P("fixture.go:612:6 ctrl_2__ref_work")
	*p = v
	return v
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:617:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:621:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ""
	a := "c10"
	u := ctxSrc
	_ = u
	ctrl_2__ref_work(&x, a)
	sinkString(x)
}

var flowVariants = map[string]func(){
	"flow_call_effect__call": flow_call_effect__call,
	"flow_call_effect__generic": flow_call_effect__generic,
	"flow_call_effect__file": flow_call_effect__file,
	"flow_call_effect__pkg": flow_call_effect__pkg,
	"flow_call_effect__closure": flow_call_effect__closure,
	"flow_call_effect__iface": flow_call_effect__iface,
	"flow_call_effect__field": flow_call_effect__field,
	"flow_call_effect__elem": flow_call_effect__elem,
	"flow_call_effect__ref": flow_call_effect__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_call_effect_string__call": flow_call_effect_string__call,
	"flow_call_effect_string__generic": flow_call_effect_string__generic,
	"flow_call_effect_string__file": flow_call_effect_string__file,
	"flow_call_effect_string__pkg": flow_call_effect_string__pkg,
	"flow_call_effect_string__closure": flow_call_effect_string__closure,
	"flow_call_effect_string__iface": flow_call_effect_string__iface,
	"flow_call_effect_string__field": flow_call_effect_string__field,
	"flow_call_effect_string__elem": flow_call_effect_string__elem,
	"flow_call_effect_string__ref": flow_call_effect_string__ref,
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
