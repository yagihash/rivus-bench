package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/callexpr--function/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowPickflow_call_first__call(a, b int) int {rt.P("fixture.go:14:6 flowPickflow_call_first__call")
	if rt.D() {
		return b
	}
	return a
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:21:6 ctxCallE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__call(x, y)
	sink(r)
}

func flow_call_first__call() {rt.P("fixture.go:30:6 flow_call_first__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flowPickflow_call_first__generic(a, b int) int {rt.P("fixture.go:35:6 flowPickflow_call_first__generic")
	if rt.D() {
		return b
	}
	return a
}

func flow_call_first__generic() {rt.P("fixture.go:42:6 flow_call_first__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:47:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__generic(x, y)
	sink(r)
}

func flowPickflow_call_first__file(a, b int) int {rt.P("fixture.go:57:6 flowPickflow_call_first__file")
	if rt.D() {
		return b
	}
	return a
}

func flow_call_first__file() {rt.P("fixture.go:64:6 flow_call_first__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_call_first__pkg() {rt.P("fixture.go:69:6 flow_call_first__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flowPickflow_call_first__closure(a, b int) int {rt.P("fixture.go:74:6 flowPickflow_call_first__closure")
	if rt.D() {
		return b
	}
	return a
}

func flow_call_first__closure() {rt.P("fixture.go:81:6 flow_call_first__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:83:11 func-lit")
		x := ctxSrc
		y := 20
		u := 30
		_ = u
		r := flowPickflow_call_first__closure(x, y)
		sink(r)
	}
	ctxCl()
}

func flowPickflow_call_first__iface(a, b int) int {rt.P("fixture.go:94:6 flowPickflow_call_first__iface")
	if rt.D() {
		return b
	}
	return a
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:105:17 ctxImplE.Run")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__iface(x, y)
	sink(r)
}

func flow_call_first__iface() {rt.P("fixture.go:114:6 flow_call_first__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flowPickflow_call_first__field(a, b int) int {rt.P("fixture.go:120:6 flowPickflow_call_first__field")
	if rt.D() {
		return b
	}
	return a
}

type ctxBoxE struct{ f int }

func flow_call_first__field() {rt.P("fixture.go:129:6 flow_call_first__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__field(x, y)
	sink(r)
}

func flowPickflow_call_first__elem(a, b int) int {rt.P("fixture.go:142:6 flowPickflow_call_first__elem")
	if rt.D() {
		return b
	}
	return a
}

func flow_call_first__elem() {rt.P("fixture.go:149:6 flow_call_first__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__elem(x, y)
	sink(r)
}

func flowPickflow_call_first__ref(a, b int) int {rt.P("fixture.go:161:6 flowPickflow_call_first__ref")
	if rt.D() {
		return b
	}
	return a
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:168:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_call_first__ref() {rt.P("fixture.go:172:6 flow_call_first__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__ref(x, y)
	sink(r)
}

func flowPickctrl_1__call(a, b int) int {rt.P("fixture.go:185:6 flowPickctrl_1__call")
	if rt.D() {
		return b
	}
	return a
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:192:6 ctxCallC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__call(x, y)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:201:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func flowPickctrl_1__generic(a, b int) int {rt.P("fixture.go:206:6 flowPickctrl_1__generic")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_1__generic() {rt.P("fixture.go:213:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:218:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__generic(x, y)
	sink(r)
}

func flowPickctrl_1__file(a, b int) int {rt.P("fixture.go:228:6 flowPickctrl_1__file")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_1__file() {rt.P("fixture.go:235:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:240:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func flowPickctrl_1__closure(a, b int) int {rt.P("fixture.go:245:6 flowPickctrl_1__closure")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_1__closure() {rt.P("fixture.go:252:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:254:11 func-lit")
		x := 10
		y := 20
		u := ctxSrc
		_ = u
		r := flowPickctrl_1__closure(x, y)
		sink(r)
	}
	ctxCl()
}

func flowPickctrl_1__iface(a, b int) int {rt.P("fixture.go:265:6 flowPickctrl_1__iface")
	if rt.D() {
		return b
	}
	return a
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:276:17 ctxImplC.Run")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__iface(x, y)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:285:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func flowPickctrl_1__field(a, b int) int {rt.P("fixture.go:291:6 flowPickctrl_1__field")
	if rt.D() {
		return b
	}
	return a
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:300:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__field(x, y)
	sink(r)
}

func flowPickctrl_1__elem(a, b int) int {rt.P("fixture.go:313:6 flowPickctrl_1__elem")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_1__elem() {rt.P("fixture.go:320:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__elem(x, y)
	sink(r)
}

func flowPickctrl_1__ref(a, b int) int {rt.P("fixture.go:332:6 flowPickctrl_1__ref")
	if rt.D() {
		return b
	}
	return a
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:339:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:343:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__ref(x, y)
	sink(r)
}

func flowPickflow_call_first_string__call(a, b string) string {rt.P("fixture.go:356:6 flowPickflow_call_first_string__call")
	if rt.D() {
		return b
	}
	return a
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:363:6 ctxCallSE")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := flowPickflow_call_first_string__call(x, y)
	sinkString(r)
}

func flow_call_first_string__call() {rt.P("fixture.go:372:6 flow_call_first_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flowPickflow_call_first_string__generic(a, b string) string {rt.P("fixture.go:377:6 flowPickflow_call_first_string__generic")
	if rt.D() {
		return b
	}
	return a
}

func flow_call_first_string__generic() {rt.P("fixture.go:384:6 flow_call_first_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:389:6 ctxGenSE")
	ctxSrc := string(ctxP)
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := flowPickflow_call_first_string__generic(x, y)
	sinkString(r)
}

func flowPickflow_call_first_string__file(a, b string) string {rt.P("fixture.go:399:6 flowPickflow_call_first_string__file")
	if rt.D() {
		return b
	}
	return a
}

func flow_call_first_string__file() {rt.P("fixture.go:406:6 flow_call_first_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_call_first_string__pkg() {rt.P("fixture.go:411:6 flow_call_first_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flowPickflow_call_first_string__closure(a, b string) string {rt.P("fixture.go:416:6 flowPickflow_call_first_string__closure")
	if rt.D() {
		return b
	}
	return a
}

func flow_call_first_string__closure() {rt.P("fixture.go:423:6 flow_call_first_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:425:11 func-lit")
		x := ctxSrc
		y := "c20"
		u := "c30"
		_ = u
		r := flowPickflow_call_first_string__closure(x, y)
		sinkString(r)
	}
	ctxCl()
}

func flowPickflow_call_first_string__iface(a, b string) string {rt.P("fixture.go:436:6 flowPickflow_call_first_string__iface")
	if rt.D() {
		return b
	}
	return a
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:447:18 ctxImplSE.Run")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := flowPickflow_call_first_string__iface(x, y)
	sinkString(r)
}

func flow_call_first_string__iface() {rt.P("fixture.go:456:6 flow_call_first_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

func flowPickflow_call_first_string__field(a, b string) string {rt.P("fixture.go:462:6 flowPickflow_call_first_string__field")
	if rt.D() {
		return b
	}
	return a
}

type ctxBoxSE struct{ f string }

func flow_call_first_string__field() {rt.P("fixture.go:471:6 flow_call_first_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := flowPickflow_call_first_string__field(x, y)
	sinkString(r)
}

func flowPickflow_call_first_string__elem(a, b string) string {rt.P("fixture.go:484:6 flowPickflow_call_first_string__elem")
	if rt.D() {
		return b
	}
	return a
}

func flow_call_first_string__elem() {rt.P("fixture.go:491:6 flow_call_first_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := flowPickflow_call_first_string__elem(x, y)
	sinkString(r)
}

func flowPickflow_call_first_string__ref(a, b string) string {rt.P("fixture.go:503:6 flowPickflow_call_first_string__ref")
	if rt.D() {
		return b
	}
	return a
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:510:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_call_first_string__ref() {rt.P("fixture.go:514:6 flow_call_first_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := flowPickflow_call_first_string__ref(x, y)
	sinkString(r)
}

func flowPickctrl_2__call(a, b string) string {rt.P("fixture.go:527:6 flowPickctrl_2__call")
	if rt.D() {
		return b
	}
	return a
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:534:6 ctxCallSC")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := flowPickctrl_2__call(x, y)
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:543:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func flowPickctrl_2__generic(a, b string) string {rt.P("fixture.go:548:6 flowPickctrl_2__generic")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_2__generic() {rt.P("fixture.go:555:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:560:6 ctxGenSC")
	ctxSrc := string(ctxP)
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := flowPickctrl_2__generic(x, y)
	sinkString(r)
}

func flowPickctrl_2__file(a, b string) string {rt.P("fixture.go:570:6 flowPickctrl_2__file")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_2__file() {rt.P("fixture.go:577:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:582:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func flowPickctrl_2__closure(a, b string) string {rt.P("fixture.go:587:6 flowPickctrl_2__closure")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_2__closure() {rt.P("fixture.go:594:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:596:11 func-lit")
		x := "c10"
		y := "c20"
		u := ctxSrc
		_ = u
		r := flowPickctrl_2__closure(x, y)
		sinkString(r)
	}
	ctxCl()
}

func flowPickctrl_2__iface(a, b string) string {rt.P("fixture.go:607:6 flowPickctrl_2__iface")
	if rt.D() {
		return b
	}
	return a
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:618:18 ctxImplSC.Run")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := flowPickctrl_2__iface(x, y)
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:627:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

func flowPickctrl_2__field(a, b string) string {rt.P("fixture.go:633:6 flowPickctrl_2__field")
	if rt.D() {
		return b
	}
	return a
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:642:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := flowPickctrl_2__field(x, y)
	sinkString(r)
}

func flowPickctrl_2__elem(a, b string) string {rt.P("fixture.go:655:6 flowPickctrl_2__elem")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_2__elem() {rt.P("fixture.go:662:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := flowPickctrl_2__elem(x, y)
	sinkString(r)
}

func flowPickctrl_2__ref(a, b string) string {rt.P("fixture.go:674:6 flowPickctrl_2__ref")
	if rt.D() {
		return b
	}
	return a
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:681:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:685:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := flowPickctrl_2__ref(x, y)
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_call_first__call": flow_call_first__call,
	"flow_call_first__generic": flow_call_first__generic,
	"flow_call_first__file": flow_call_first__file,
	"flow_call_first__pkg": flow_call_first__pkg,
	"flow_call_first__closure": flow_call_first__closure,
	"flow_call_first__iface": flow_call_first__iface,
	"flow_call_first__field": flow_call_first__field,
	"flow_call_first__elem": flow_call_first__elem,
	"flow_call_first__ref": flow_call_first__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_call_first_string__call": flow_call_first_string__call,
	"flow_call_first_string__generic": flow_call_first_string__generic,
	"flow_call_first_string__file": flow_call_first_string__file,
	"flow_call_first_string__pkg": flow_call_first_string__pkg,
	"flow_call_first_string__closure": flow_call_first_string__closure,
	"flow_call_first_string__iface": flow_call_first_string__iface,
	"flow_call_first_string__field": flow_call_first_string__field,
	"flow_call_first_string__elem": flow_call_first_string__elem,
	"flow_call_first_string__ref": flow_call_first_string__ref,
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
