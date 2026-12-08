package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/funclit--returned/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowCounter_flow_returned_capture__call(n int) func() int {rt.P("fixture.go:14:6 flowCounter_flow_returned_capture__call")
	return func() int {rt.P("fixture.go:15:9 func-lit")
		n += 0
		return n
	}
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:21:6 ctxCallE")
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__call(a)
	r := c()
	sink(r)
}

func flow_returned_capture__call() {rt.P("fixture.go:30:6 flow_returned_capture__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flowCounter_flow_returned_capture__generic(n int) func() int {rt.P("fixture.go:35:6 flowCounter_flow_returned_capture__generic")
	return func() int {rt.P("fixture.go:36:9 func-lit")
		n += 0
		return n
	}
}

func flow_returned_capture__generic() {rt.P("fixture.go:42:6 flow_returned_capture__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:47:6 ctxGenE")
	ctxSrc := int(ctxP)
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__generic(a)
	r := c()
	sink(r)
}

func flowCounter_flow_returned_capture__file(n int) func() int {rt.P("fixture.go:57:6 flowCounter_flow_returned_capture__file")
	return func() int {rt.P("fixture.go:58:9 func-lit")
		n += 0
		return n
	}
}

func flow_returned_capture__file() {rt.P("fixture.go:64:6 flow_returned_capture__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_returned_capture__pkg() {rt.P("fixture.go:69:6 flow_returned_capture__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flowCounter_flow_returned_capture__closure(n int) func() int {rt.P("fixture.go:74:6 flowCounter_flow_returned_capture__closure")
	return func() int {rt.P("fixture.go:75:9 func-lit")
		n += 0
		return n
	}
}

func flow_returned_capture__closure() {rt.P("fixture.go:81:6 flow_returned_capture__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:83:11 func-lit")
		a := ctxSrc
		u := 20
		_ = u
		c := flowCounter_flow_returned_capture__closure(a)
		r := c()
		sink(r)
	}
	ctxCl()
}

func flowCounter_flow_returned_capture__iface(n int) func() int {rt.P("fixture.go:94:6 flowCounter_flow_returned_capture__iface")
	return func() int {rt.P("fixture.go:95:9 func-lit")
		n += 0
		return n
	}
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:105:17 ctxImplE.Run")
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__iface(a)
	r := c()
	sink(r)
}

func flow_returned_capture__iface() {rt.P("fixture.go:114:6 flow_returned_capture__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flowCounter_flow_returned_capture__field(n int) func() int {rt.P("fixture.go:120:6 flowCounter_flow_returned_capture__field")
	return func() int {rt.P("fixture.go:121:9 func-lit")
		n += 0
		return n
	}
}

type ctxBoxE struct{ f int }

func flow_returned_capture__field() {rt.P("fixture.go:129:6 flow_returned_capture__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__field(a)
	r := c()
	sink(r)
}

func flowCounter_flow_returned_capture__elem(n int) func() int {rt.P("fixture.go:142:6 flowCounter_flow_returned_capture__elem")
	return func() int {rt.P("fixture.go:143:9 func-lit")
		n += 0
		return n
	}
}

func flow_returned_capture__elem() {rt.P("fixture.go:149:6 flow_returned_capture__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__elem(a)
	r := c()
	sink(r)
}

func flowCounter_flow_returned_capture__ref(n int) func() int {rt.P("fixture.go:161:6 flowCounter_flow_returned_capture__ref")
	return func() int {rt.P("fixture.go:162:9 func-lit")
		n += 0
		return n
	}
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:168:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_returned_capture__ref() {rt.P("fixture.go:172:6 flow_returned_capture__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := ctxSrc
	u := 20
	_ = u
	c := flowCounter_flow_returned_capture__ref(a)
	r := c()
	sink(r)
}

func flowCounter_ctrl_1__call(n int) func() int {rt.P("fixture.go:185:6 flowCounter_ctrl_1__call")
	return func() int {rt.P("fixture.go:186:9 func-lit")
		n += 0
		return n
	}
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:192:6 ctxCallC")
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__call(a)
	r := c()
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:201:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func flowCounter_ctrl_1__generic(n int) func() int {rt.P("fixture.go:206:6 flowCounter_ctrl_1__generic")
	return func() int {rt.P("fixture.go:207:9 func-lit")
		n += 0
		return n
	}
}

func ctrl_1__generic() {rt.P("fixture.go:213:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:218:6 ctxGenC")
	ctxSrc := int(ctxP)
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__generic(a)
	r := c()
	sink(r)
}

func flowCounter_ctrl_1__file(n int) func() int {rt.P("fixture.go:228:6 flowCounter_ctrl_1__file")
	return func() int {rt.P("fixture.go:229:9 func-lit")
		n += 0
		return n
	}
}

func ctrl_1__file() {rt.P("fixture.go:235:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:240:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func flowCounter_ctrl_1__closure(n int) func() int {rt.P("fixture.go:245:6 flowCounter_ctrl_1__closure")
	return func() int {rt.P("fixture.go:246:9 func-lit")
		n += 0
		return n
	}
}

func ctrl_1__closure() {rt.P("fixture.go:252:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:254:11 func-lit")
		a := 10
		u := ctxSrc
		_ = u
		c := flowCounter_ctrl_1__closure(a)
		r := c()
		sink(r)
	}
	ctxCl()
}

func flowCounter_ctrl_1__iface(n int) func() int {rt.P("fixture.go:265:6 flowCounter_ctrl_1__iface")
	return func() int {rt.P("fixture.go:266:9 func-lit")
		n += 0
		return n
	}
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:276:17 ctxImplC.Run")
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__iface(a)
	r := c()
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:285:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func flowCounter_ctrl_1__field(n int) func() int {rt.P("fixture.go:291:6 flowCounter_ctrl_1__field")
	return func() int {rt.P("fixture.go:292:9 func-lit")
		n += 0
		return n
	}
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:300:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__field(a)
	r := c()
	sink(r)
}

func flowCounter_ctrl_1__elem(n int) func() int {rt.P("fixture.go:313:6 flowCounter_ctrl_1__elem")
	return func() int {rt.P("fixture.go:314:9 func-lit")
		n += 0
		return n
	}
}

func ctrl_1__elem() {rt.P("fixture.go:320:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__elem(a)
	r := c()
	sink(r)
}

func flowCounter_ctrl_1__ref(n int) func() int {rt.P("fixture.go:332:6 flowCounter_ctrl_1__ref")
	return func() int {rt.P("fixture.go:333:9 func-lit")
		n += 0
		return n
	}
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:339:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:343:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := 10
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_1__ref(a)
	r := c()
	sink(r)
}

func flowCounter_flow_returned_capture_string__call(n string) func() string {rt.P("fixture.go:356:6 flowCounter_flow_returned_capture_string__call")
	return func() string {rt.P("fixture.go:357:9 func-lit")
		n += ""
		return n
	}
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:363:6 ctxCallSE")
	a := ctxSrc
	u := "c20"
	_ = u
	c := flowCounter_flow_returned_capture_string__call(a)
	r := c()
	sinkString(r)
}

func flow_returned_capture_string__call() {rt.P("fixture.go:372:6 flow_returned_capture_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flowCounter_flow_returned_capture_string__generic(n string) func() string {rt.P("fixture.go:377:6 flowCounter_flow_returned_capture_string__generic")
	return func() string {rt.P("fixture.go:378:9 func-lit")
		n += ""
		return n
	}
}

func flow_returned_capture_string__generic() {rt.P("fixture.go:384:6 flow_returned_capture_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:389:6 ctxGenSE")
	ctxSrc := string(ctxP)
	a := ctxSrc
	u := "c20"
	_ = u
	c := flowCounter_flow_returned_capture_string__generic(a)
	r := c()
	sinkString(r)
}

func flowCounter_flow_returned_capture_string__file(n string) func() string {rt.P("fixture.go:399:6 flowCounter_flow_returned_capture_string__file")
	return func() string {rt.P("fixture.go:400:9 func-lit")
		n += ""
		return n
	}
}

func flow_returned_capture_string__file() {rt.P("fixture.go:406:6 flow_returned_capture_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_returned_capture_string__pkg() {rt.P("fixture.go:411:6 flow_returned_capture_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flowCounter_flow_returned_capture_string__closure(n string) func() string {rt.P("fixture.go:416:6 flowCounter_flow_returned_capture_string__closure")
	return func() string {rt.P("fixture.go:417:9 func-lit")
		n += ""
		return n
	}
}

func flow_returned_capture_string__closure() {rt.P("fixture.go:423:6 flow_returned_capture_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:425:11 func-lit")
		a := ctxSrc
		u := "c20"
		_ = u
		c := flowCounter_flow_returned_capture_string__closure(a)
		r := c()
		sinkString(r)
	}
	ctxCl()
}

func flowCounter_flow_returned_capture_string__iface(n string) func() string {rt.P("fixture.go:436:6 flowCounter_flow_returned_capture_string__iface")
	return func() string {rt.P("fixture.go:437:9 func-lit")
		n += ""
		return n
	}
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:447:18 ctxImplSE.Run")
	a := ctxSrc
	u := "c20"
	_ = u
	c := flowCounter_flow_returned_capture_string__iface(a)
	r := c()
	sinkString(r)
}

func flow_returned_capture_string__iface() {rt.P("fixture.go:456:6 flow_returned_capture_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

func flowCounter_flow_returned_capture_string__field(n string) func() string {rt.P("fixture.go:462:6 flowCounter_flow_returned_capture_string__field")
	return func() string {rt.P("fixture.go:463:9 func-lit")
		n += ""
		return n
	}
}

type ctxBoxSE struct{ f string }

func flow_returned_capture_string__field() {rt.P("fixture.go:471:6 flow_returned_capture_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := ctxSrc
	u := "c20"
	_ = u
	c := flowCounter_flow_returned_capture_string__field(a)
	r := c()
	sinkString(r)
}

func flowCounter_flow_returned_capture_string__elem(n string) func() string {rt.P("fixture.go:484:6 flowCounter_flow_returned_capture_string__elem")
	return func() string {rt.P("fixture.go:485:9 func-lit")
		n += ""
		return n
	}
}

func flow_returned_capture_string__elem() {rt.P("fixture.go:491:6 flow_returned_capture_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	a := ctxSrc
	u := "c20"
	_ = u
	c := flowCounter_flow_returned_capture_string__elem(a)
	r := c()
	sinkString(r)
}

func flowCounter_flow_returned_capture_string__ref(n string) func() string {rt.P("fixture.go:503:6 flowCounter_flow_returned_capture_string__ref")
	return func() string {rt.P("fixture.go:504:9 func-lit")
		n += ""
		return n
	}
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:510:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_returned_capture_string__ref() {rt.P("fixture.go:514:6 flow_returned_capture_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := ctxSrc
	u := "c20"
	_ = u
	c := flowCounter_flow_returned_capture_string__ref(a)
	r := c()
	sinkString(r)
}

func flowCounter_ctrl_2__call(n string) func() string {rt.P("fixture.go:527:6 flowCounter_ctrl_2__call")
	return func() string {rt.P("fixture.go:528:9 func-lit")
		n += ""
		return n
	}
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:534:6 ctxCallSC")
	a := "c10"
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_2__call(a)
	r := c()
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:543:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func flowCounter_ctrl_2__generic(n string) func() string {rt.P("fixture.go:548:6 flowCounter_ctrl_2__generic")
	return func() string {rt.P("fixture.go:549:9 func-lit")
		n += ""
		return n
	}
}

func ctrl_2__generic() {rt.P("fixture.go:555:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:560:6 ctxGenSC")
	ctxSrc := string(ctxP)
	a := "c10"
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_2__generic(a)
	r := c()
	sinkString(r)
}

func flowCounter_ctrl_2__file(n string) func() string {rt.P("fixture.go:570:6 flowCounter_ctrl_2__file")
	return func() string {rt.P("fixture.go:571:9 func-lit")
		n += ""
		return n
	}
}

func ctrl_2__file() {rt.P("fixture.go:577:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:582:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func flowCounter_ctrl_2__closure(n string) func() string {rt.P("fixture.go:587:6 flowCounter_ctrl_2__closure")
	return func() string {rt.P("fixture.go:588:9 func-lit")
		n += ""
		return n
	}
}

func ctrl_2__closure() {rt.P("fixture.go:594:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:596:11 func-lit")
		a := "c10"
		u := ctxSrc
		_ = u
		c := flowCounter_ctrl_2__closure(a)
		r := c()
		sinkString(r)
	}
	ctxCl()
}

func flowCounter_ctrl_2__iface(n string) func() string {rt.P("fixture.go:607:6 flowCounter_ctrl_2__iface")
	return func() string {rt.P("fixture.go:608:9 func-lit")
		n += ""
		return n
	}
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:618:18 ctxImplSC.Run")
	a := "c10"
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_2__iface(a)
	r := c()
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:627:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

func flowCounter_ctrl_2__field(n string) func() string {rt.P("fixture.go:633:6 flowCounter_ctrl_2__field")
	return func() string {rt.P("fixture.go:634:9 func-lit")
		n += ""
		return n
	}
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:642:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := "c10"
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_2__field(a)
	r := c()
	sinkString(r)
}

func flowCounter_ctrl_2__elem(n string) func() string {rt.P("fixture.go:655:6 flowCounter_ctrl_2__elem")
	return func() string {rt.P("fixture.go:656:9 func-lit")
		n += ""
		return n
	}
}

func ctrl_2__elem() {rt.P("fixture.go:662:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	a := "c10"
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_2__elem(a)
	r := c()
	sinkString(r)
}

func flowCounter_ctrl_2__ref(n string) func() string {rt.P("fixture.go:674:6 flowCounter_ctrl_2__ref")
	return func() string {rt.P("fixture.go:675:9 func-lit")
		n += ""
		return n
	}
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:681:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:685:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := "c10"
	u := ctxSrc
	_ = u
	c := flowCounter_ctrl_2__ref(a)
	r := c()
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_returned_capture__call": flow_returned_capture__call,
	"flow_returned_capture__generic": flow_returned_capture__generic,
	"flow_returned_capture__file": flow_returned_capture__file,
	"flow_returned_capture__pkg": flow_returned_capture__pkg,
	"flow_returned_capture__closure": flow_returned_capture__closure,
	"flow_returned_capture__iface": flow_returned_capture__iface,
	"flow_returned_capture__field": flow_returned_capture__field,
	"flow_returned_capture__elem": flow_returned_capture__elem,
	"flow_returned_capture__ref": flow_returned_capture__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_returned_capture_string__call": flow_returned_capture_string__call,
	"flow_returned_capture_string__generic": flow_returned_capture_string__generic,
	"flow_returned_capture_string__file": flow_returned_capture_string__file,
	"flow_returned_capture_string__pkg": flow_returned_capture_string__pkg,
	"flow_returned_capture_string__closure": flow_returned_capture_string__closure,
	"flow_returned_capture_string__iface": flow_returned_capture_string__iface,
	"flow_returned_capture_string__field": flow_returned_capture_string__field,
	"flow_returned_capture_string__elem": flow_returned_capture_string__elem,
	"flow_returned_capture_string__ref": flow_returned_capture_string__ref,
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
