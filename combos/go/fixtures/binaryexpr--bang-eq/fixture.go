package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/binaryexpr--bang-eq/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowKeyint(v int) int {rt.P("fixture.go:14:6 flowKeyint")
	return v & 1
}

func flowKeystring(v string) string {rt.P("fixture.go:18:6 flowKeystring")
	n := len(v) - 1
	return v[n:]
}

func ctxCallI(ctxSrc int) {rt.P("fixture.go:23:6 ctxCallI")
	x0 := ctxSrc
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := 30
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func flow_left__call() {rt.P("fixture.go:37:6 flow_left__call")
	ctxS := source()
	ctxCallI(ctxS)
}

func flow_left__generic() {rt.P("fixture.go:42:6 flow_left__generic")
	ctxS := source()
	ctxGenI(ctxS)
}

func ctxGenI[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:47:6 ctxGenI")
	ctxSrc := int(ctxP)
	x0 := ctxSrc
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := 30
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func flow_left__file() {rt.P("fixture.go:62:6 flow_left__file")
	ctxS := source()
	ctxFileI(ctxS)
}

func flow_left__pkg() {rt.P("fixture.go:67:6 flow_left__pkg")
	ctxS := source()
	carrier.CtxPkgI(ctxS)
}

func flow_left__closure() {rt.P("fixture.go:72:6 flow_left__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:74:11 func-lit")
		x0 := ctxSrc
		y0 := 20
		x := flowKeyint(x0)
		y := flowKeyint(y0)
		u := 30
		_ = u
		r := 0
		if x != y {
			r = 1
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerI interface{ Run(src int) }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) {rt.P("fixture.go:94:17 ctxImplI.Run")
	x0 := ctxSrc
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := 30
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func flow_left__iface() {rt.P("fixture.go:108:6 flow_left__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxR.Run(ctxS)
}

type ctxBoxI struct{ f int }

func flow_left__field() {rt.P("fixture.go:116:6 flow_left__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x0 := ctxSrc
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := 30
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func flow_left__elem() {rt.P("fixture.go:134:6 flow_left__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x0 := ctxSrc
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := 30
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func ctxStoreI(ctxP *int, ctxV int) {rt.P("fixture.go:151:6 ctxStoreI")
	*ctxP = ctxV
}

func flow_left__ref() {rt.P("fixture.go:155:6 flow_left__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreI(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x0 := ctxSrc
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := 30
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:173:6 ctxCallC")
	x0 := 10
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:187:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:192:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:197:6 ctxGenC")
	ctxSrc := int(ctxP)
	x0 := 10
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func ctrl_1__file() {rt.P("fixture.go:212:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:217:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:222:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:224:11 func-lit")
		x0 := 10
		y0 := 20
		x := flowKeyint(x0)
		y := flowKeyint(y0)
		u := ctxSrc
		_ = u
		r := 0
		if x != y {
			r = 1
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:244:17 ctxImplC.Run")
	x0 := 10
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:258:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:266:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x0 := 10
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:284:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x0 := 10
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:301:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:305:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x0 := 10
	y0 := 20
	x := flowKeyint(x0)
	y := flowKeyint(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func ctxCallSI(ctxSrc string) {rt.P("fixture.go:323:6 ctxCallSI")
	x0 := ctxSrc
	y0 := "c20"
	x := flowKeystring(x0)
	y := flowKeystring(y0)
	u := "c30"
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func flow_left_string__call() {rt.P("fixture.go:337:6 flow_left_string__call")
	ctxS := sourceString()
	ctxCallSI(ctxS)
}

func flow_left_string__generic() {rt.P("fixture.go:342:6 flow_left_string__generic")
	ctxS := sourceString()
	ctxGenSI(ctxS)
}

func ctxGenSI[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:347:6 ctxGenSI")
	ctxSrc := string(ctxP)
	x0 := ctxSrc
	y0 := "c20"
	x := flowKeystring(x0)
	y := flowKeystring(y0)
	u := "c30"
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func flow_left_string__file() {rt.P("fixture.go:362:6 flow_left_string__file")
	ctxS := sourceString()
	ctxFileSI(ctxS)
}

func flow_left_string__pkg() {rt.P("fixture.go:367:6 flow_left_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSI(ctxS)
}

func flow_left_string__closure() {rt.P("fixture.go:372:6 flow_left_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:374:11 func-lit")
		x0 := ctxSrc
		y0 := "c20"
		x := flowKeystring(x0)
		y := flowKeystring(y0)
		u := "c30"
		_ = u
		r := 0
		if x != y {
			r = 1
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerSI interface{ Run(src string) }

type ctxImplSI struct{}

func (ctxImplSI) Run(ctxSrc string) {rt.P("fixture.go:394:18 ctxImplSI.Run")
	x0 := ctxSrc
	y0 := "c20"
	x := flowKeystring(x0)
	y := flowKeystring(y0)
	u := "c30"
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func flow_left_string__iface() {rt.P("fixture.go:408:6 flow_left_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSI = ctxImplSI{}
	ctxR.Run(ctxS)
}

type ctxBoxSI struct{ f string }

func flow_left_string__field() {rt.P("fixture.go:416:6 flow_left_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSI
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x0 := ctxSrc
	y0 := "c20"
	x := flowKeystring(x0)
	y := flowKeystring(y0)
	u := "c30"
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func flow_left_string__elem() {rt.P("fixture.go:434:6 flow_left_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x0 := ctxSrc
	y0 := "c20"
	x := flowKeystring(x0)
	y := flowKeystring(y0)
	u := "c30"
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func ctxStoreSI(ctxP *string, ctxV string) {rt.P("fixture.go:451:6 ctxStoreSI")
	*ctxP = ctxV
}

func flow_left_string__ref() {rt.P("fixture.go:455:6 flow_left_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSI(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x0 := ctxSrc
	y0 := "c20"
	x := flowKeystring(x0)
	y := flowKeystring(y0)
	u := "c30"
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:473:6 ctxCallSC")
	x0 := "c10"
	y0 := "c20"
	x := flowKeystring(x0)
	y := flowKeystring(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func ctrl_2__call() {rt.P("fixture.go:487:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func ctrl_2__generic() {rt.P("fixture.go:492:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:497:6 ctxGenSC")
	ctxSrc := string(ctxP)
	x0 := "c10"
	y0 := "c20"
	x := flowKeystring(x0)
	y := flowKeystring(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func ctrl_2__file() {rt.P("fixture.go:512:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:517:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func ctrl_2__closure() {rt.P("fixture.go:522:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:524:11 func-lit")
		x0 := "c10"
		y0 := "c20"
		x := flowKeystring(x0)
		y := flowKeystring(y0)
		u := ctxSrc
		_ = u
		r := 0
		if x != y {
			r = 1
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:544:18 ctxImplSC.Run")
	x0 := "c10"
	y0 := "c20"
	x := flowKeystring(x0)
	y := flowKeystring(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func ctrl_2__iface() {rt.P("fixture.go:558:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:566:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x0 := "c10"
	y0 := "c20"
	x := flowKeystring(x0)
	y := flowKeystring(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func ctrl_2__elem() {rt.P("fixture.go:584:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x0 := "c10"
	y0 := "c20"
	x := flowKeystring(x0)
	y := flowKeystring(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:601:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:605:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x0 := "c10"
	y0 := "c20"
	x := flowKeystring(x0)
	y := flowKeystring(y0)
	u := ctxSrc
	_ = u
	r := 0
	if x != y {
		r = 1
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_left__call": flow_left__call,
	"flow_left__generic": flow_left__generic,
	"flow_left__file": flow_left__file,
	"flow_left__pkg": flow_left__pkg,
	"flow_left__closure": flow_left__closure,
	"flow_left__iface": flow_left__iface,
	"flow_left__field": flow_left__field,
	"flow_left__elem": flow_left__elem,
	"flow_left__ref": flow_left__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_left_string__call": flow_left_string__call,
	"flow_left_string__generic": flow_left_string__generic,
	"flow_left_string__file": flow_left_string__file,
	"flow_left_string__pkg": flow_left_string__pkg,
	"flow_left_string__closure": flow_left_string__closure,
	"flow_left_string__iface": flow_left_string__iface,
	"flow_left_string__field": flow_left_string__field,
	"flow_left_string__elem": flow_left_string__elem,
	"flow_left_string__ref": flow_left_string__ref,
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
