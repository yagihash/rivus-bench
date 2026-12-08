package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/callexpr--func-value/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowPickflow_value_first__call(a, b int) int {rt.P("fixture.go:14:6 flowPickflow_value_first__call")
	if rt.D() {
		return b
	}
	return a
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:21:6 ctxCallE")
	f := flowPickflow_value_first__call
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := f(x, y)
	sink(r)
}

func flow_value_first__call() {rt.P("fixture.go:31:6 flow_value_first__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flowPickflow_value_first__generic(a, b int) int {rt.P("fixture.go:36:6 flowPickflow_value_first__generic")
	if rt.D() {
		return b
	}
	return a
}

func flow_value_first__generic() {rt.P("fixture.go:43:6 flow_value_first__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:48:6 ctxGenE")
	ctxSrc := int(ctxP)
	f := flowPickflow_value_first__generic
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := f(x, y)
	sink(r)
}

func flowPickflow_value_first__file(a, b int) int {rt.P("fixture.go:59:6 flowPickflow_value_first__file")
	if rt.D() {
		return b
	}
	return a
}

func flow_value_first__file() {rt.P("fixture.go:66:6 flow_value_first__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_value_first__pkg() {rt.P("fixture.go:71:6 flow_value_first__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flowPickflow_value_first__closure(a, b int) int {rt.P("fixture.go:76:6 flowPickflow_value_first__closure")
	if rt.D() {
		return b
	}
	return a
}

func flow_value_first__closure() {rt.P("fixture.go:83:6 flow_value_first__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:85:11 func-lit")
		f := flowPickflow_value_first__closure
		x := ctxSrc
		y := 20
		u := 30
		_ = u
		r := f(x, y)
		sink(r)
	}
	ctxCl()
}

func flowPickflow_value_first__iface(a, b int) int {rt.P("fixture.go:97:6 flowPickflow_value_first__iface")
	if rt.D() {
		return b
	}
	return a
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:108:17 ctxImplE.Run")
	f := flowPickflow_value_first__iface
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := f(x, y)
	sink(r)
}

func flow_value_first__iface() {rt.P("fixture.go:118:6 flow_value_first__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flowPickflow_value_first__field(a, b int) int {rt.P("fixture.go:124:6 flowPickflow_value_first__field")
	if rt.D() {
		return b
	}
	return a
}

type ctxBoxE struct{ f int }

func flow_value_first__field() {rt.P("fixture.go:133:6 flow_value_first__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	f := flowPickflow_value_first__field
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := f(x, y)
	sink(r)
}

func flowPickflow_value_first__elem(a, b int) int {rt.P("fixture.go:147:6 flowPickflow_value_first__elem")
	if rt.D() {
		return b
	}
	return a
}

func flow_value_first__elem() {rt.P("fixture.go:154:6 flow_value_first__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	f := flowPickflow_value_first__elem
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := f(x, y)
	sink(r)
}

func flowPickflow_value_first__ref(a, b int) int {rt.P("fixture.go:167:6 flowPickflow_value_first__ref")
	if rt.D() {
		return b
	}
	return a
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:174:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_value_first__ref() {rt.P("fixture.go:178:6 flow_value_first__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	f := flowPickflow_value_first__ref
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := f(x, y)
	sink(r)
}

func flowPickctrl_1__call(a, b int) int {rt.P("fixture.go:192:6 flowPickctrl_1__call")
	if rt.D() {
		return b
	}
	return a
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:199:6 ctxCallC")
	f := flowPickctrl_1__call
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := f(x, y)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:209:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func flowPickctrl_1__generic(a, b int) int {rt.P("fixture.go:214:6 flowPickctrl_1__generic")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_1__generic() {rt.P("fixture.go:221:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:226:6 ctxGenC")
	ctxSrc := int(ctxP)
	f := flowPickctrl_1__generic
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := f(x, y)
	sink(r)
}

func flowPickctrl_1__file(a, b int) int {rt.P("fixture.go:237:6 flowPickctrl_1__file")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_1__file() {rt.P("fixture.go:244:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:249:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func flowPickctrl_1__closure(a, b int) int {rt.P("fixture.go:254:6 flowPickctrl_1__closure")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_1__closure() {rt.P("fixture.go:261:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:263:11 func-lit")
		f := flowPickctrl_1__closure
		x := 10
		y := 20
		u := ctxSrc
		_ = u
		r := f(x, y)
		sink(r)
	}
	ctxCl()
}

func flowPickctrl_1__iface(a, b int) int {rt.P("fixture.go:275:6 flowPickctrl_1__iface")
	if rt.D() {
		return b
	}
	return a
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:286:17 ctxImplC.Run")
	f := flowPickctrl_1__iface
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := f(x, y)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:296:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func flowPickctrl_1__field(a, b int) int {rt.P("fixture.go:302:6 flowPickctrl_1__field")
	if rt.D() {
		return b
	}
	return a
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:311:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	f := flowPickctrl_1__field
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := f(x, y)
	sink(r)
}

func flowPickctrl_1__elem(a, b int) int {rt.P("fixture.go:325:6 flowPickctrl_1__elem")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_1__elem() {rt.P("fixture.go:332:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	f := flowPickctrl_1__elem
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := f(x, y)
	sink(r)
}

func flowPickctrl_1__ref(a, b int) int {rt.P("fixture.go:345:6 flowPickctrl_1__ref")
	if rt.D() {
		return b
	}
	return a
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:352:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:356:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	f := flowPickctrl_1__ref
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := f(x, y)
	sink(r)
}

func flowPickflow_value_first_string__call(a, b string) string {rt.P("fixture.go:370:6 flowPickflow_value_first_string__call")
	if rt.D() {
		return b
	}
	return a
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:377:6 ctxCallSE")
	f := flowPickflow_value_first_string__call
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := f(x, y)
	sinkString(r)
}

func flow_value_first_string__call() {rt.P("fixture.go:387:6 flow_value_first_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flowPickflow_value_first_string__generic(a, b string) string {rt.P("fixture.go:392:6 flowPickflow_value_first_string__generic")
	if rt.D() {
		return b
	}
	return a
}

func flow_value_first_string__generic() {rt.P("fixture.go:399:6 flow_value_first_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:404:6 ctxGenSE")
	ctxSrc := string(ctxP)
	f := flowPickflow_value_first_string__generic
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := f(x, y)
	sinkString(r)
}

func flowPickflow_value_first_string__file(a, b string) string {rt.P("fixture.go:415:6 flowPickflow_value_first_string__file")
	if rt.D() {
		return b
	}
	return a
}

func flow_value_first_string__file() {rt.P("fixture.go:422:6 flow_value_first_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_value_first_string__pkg() {rt.P("fixture.go:427:6 flow_value_first_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flowPickflow_value_first_string__closure(a, b string) string {rt.P("fixture.go:432:6 flowPickflow_value_first_string__closure")
	if rt.D() {
		return b
	}
	return a
}

func flow_value_first_string__closure() {rt.P("fixture.go:439:6 flow_value_first_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:441:11 func-lit")
		f := flowPickflow_value_first_string__closure
		x := ctxSrc
		y := "c20"
		u := "c30"
		_ = u
		r := f(x, y)
		sinkString(r)
	}
	ctxCl()
}

func flowPickflow_value_first_string__iface(a, b string) string {rt.P("fixture.go:453:6 flowPickflow_value_first_string__iface")
	if rt.D() {
		return b
	}
	return a
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:464:18 ctxImplSE.Run")
	f := flowPickflow_value_first_string__iface
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := f(x, y)
	sinkString(r)
}

func flow_value_first_string__iface() {rt.P("fixture.go:474:6 flow_value_first_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

func flowPickflow_value_first_string__field(a, b string) string {rt.P("fixture.go:480:6 flowPickflow_value_first_string__field")
	if rt.D() {
		return b
	}
	return a
}

type ctxBoxSE struct{ f string }

func flow_value_first_string__field() {rt.P("fixture.go:489:6 flow_value_first_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	f := flowPickflow_value_first_string__field
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := f(x, y)
	sinkString(r)
}

func flowPickflow_value_first_string__elem(a, b string) string {rt.P("fixture.go:503:6 flowPickflow_value_first_string__elem")
	if rt.D() {
		return b
	}
	return a
}

func flow_value_first_string__elem() {rt.P("fixture.go:510:6 flow_value_first_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	f := flowPickflow_value_first_string__elem
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := f(x, y)
	sinkString(r)
}

func flowPickflow_value_first_string__ref(a, b string) string {rt.P("fixture.go:523:6 flowPickflow_value_first_string__ref")
	if rt.D() {
		return b
	}
	return a
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:530:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_value_first_string__ref() {rt.P("fixture.go:534:6 flow_value_first_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	f := flowPickflow_value_first_string__ref
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := f(x, y)
	sinkString(r)
}

func flowPickctrl_2__call(a, b string) string {rt.P("fixture.go:548:6 flowPickctrl_2__call")
	if rt.D() {
		return b
	}
	return a
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:555:6 ctxCallSC")
	f := flowPickctrl_2__call
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := f(x, y)
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:565:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func flowPickctrl_2__generic(a, b string) string {rt.P("fixture.go:570:6 flowPickctrl_2__generic")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_2__generic() {rt.P("fixture.go:577:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:582:6 ctxGenSC")
	ctxSrc := string(ctxP)
	f := flowPickctrl_2__generic
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := f(x, y)
	sinkString(r)
}

func flowPickctrl_2__file(a, b string) string {rt.P("fixture.go:593:6 flowPickctrl_2__file")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_2__file() {rt.P("fixture.go:600:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:605:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func flowPickctrl_2__closure(a, b string) string {rt.P("fixture.go:610:6 flowPickctrl_2__closure")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_2__closure() {rt.P("fixture.go:617:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:619:11 func-lit")
		f := flowPickctrl_2__closure
		x := "c10"
		y := "c20"
		u := ctxSrc
		_ = u
		r := f(x, y)
		sinkString(r)
	}
	ctxCl()
}

func flowPickctrl_2__iface(a, b string) string {rt.P("fixture.go:631:6 flowPickctrl_2__iface")
	if rt.D() {
		return b
	}
	return a
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:642:18 ctxImplSC.Run")
	f := flowPickctrl_2__iface
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := f(x, y)
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:652:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

func flowPickctrl_2__field(a, b string) string {rt.P("fixture.go:658:6 flowPickctrl_2__field")
	if rt.D() {
		return b
	}
	return a
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:667:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	f := flowPickctrl_2__field
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := f(x, y)
	sinkString(r)
}

func flowPickctrl_2__elem(a, b string) string {rt.P("fixture.go:681:6 flowPickctrl_2__elem")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_2__elem() {rt.P("fixture.go:688:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	f := flowPickctrl_2__elem
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := f(x, y)
	sinkString(r)
}

func flowPickctrl_2__ref(a, b string) string {rt.P("fixture.go:701:6 flowPickctrl_2__ref")
	if rt.D() {
		return b
	}
	return a
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:708:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:712:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	f := flowPickctrl_2__ref
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := f(x, y)
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_value_first__call": flow_value_first__call,
	"flow_value_first__generic": flow_value_first__generic,
	"flow_value_first__file": flow_value_first__file,
	"flow_value_first__pkg": flow_value_first__pkg,
	"flow_value_first__closure": flow_value_first__closure,
	"flow_value_first__iface": flow_value_first__iface,
	"flow_value_first__field": flow_value_first__field,
	"flow_value_first__elem": flow_value_first__elem,
	"flow_value_first__ref": flow_value_first__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_value_first_string__call": flow_value_first_string__call,
	"flow_value_first_string__generic": flow_value_first_string__generic,
	"flow_value_first_string__file": flow_value_first_string__file,
	"flow_value_first_string__pkg": flow_value_first_string__pkg,
	"flow_value_first_string__closure": flow_value_first_string__closure,
	"flow_value_first_string__iface": flow_value_first_string__iface,
	"flow_value_first_string__field": flow_value_first_string__field,
	"flow_value_first_string__elem": flow_value_first_string__elem,
	"flow_value_first_string__ref": flow_value_first_string__ref,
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
