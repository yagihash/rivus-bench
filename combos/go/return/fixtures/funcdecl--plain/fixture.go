package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/funcdecl--plain/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowPick_flow_param_result__call(a, b int, rest ...int) (r int) {rt.P("fixture.go:14:6 flowPick_flow_param_result__call")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:23:6 ctxCallE")
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__call(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__call(x, y, z)
	}
	return r
}

func flow_param_result__call() {rt.P("fixture.go:34:6 flow_param_result__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flowPick_flow_param_result__generic(a, b int, rest ...int) (r int) {rt.P("fixture.go:40:6 flowPick_flow_param_result__generic")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func flow_param_result__generic() {rt.P("fixture.go:49:6 flow_param_result__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:55:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__generic(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__generic(x, y, z)
	}
	return r
}

func flowPick_flow_param_result__file(a, b int, rest ...int) (r int) {rt.P("fixture.go:67:6 flowPick_flow_param_result__file")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func flow_param_result__file() {rt.P("fixture.go:76:6 flow_param_result__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_param_result__pkg() {rt.P("fixture.go:82:6 flow_param_result__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flowPick_flow_param_result__closure(a, b int, rest ...int) (r int) {rt.P("fixture.go:88:6 flowPick_flow_param_result__closure")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func flow_param_result__closure() {rt.P("fixture.go:97:6 flow_param_result__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:99:11 func-lit")
		x := ctxSrc
		y := 20
		z := 30
		r := flowPick_flow_param_result__closure(x, y)
		if rt.D() {
			r = flowPick_flow_param_result__closure(x, y, z)
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flowPick_flow_param_result__iface(a, b int, rest ...int) (r int) {rt.P("fixture.go:113:6 flowPick_flow_param_result__iface")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:126:17 ctxImplE.Run")
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__iface(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__iface(x, y, z)
	}
	return r
}

func flow_param_result__iface() {rt.P("fixture.go:137:6 flow_param_result__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowPick_flow_param_result__field(a, b int, rest ...int) (r int) {rt.P("fixture.go:144:6 flowPick_flow_param_result__field")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:155:22 ctxBoxE.Run")
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__field(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__field(x, y, z)
	}
	ctxB.f = r
}

func flow_param_result__field() {rt.P("fixture.go:166:6 flow_param_result__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowPick_flow_param_result__elem(a, b int, rest ...int) (r int) {rt.P("fixture.go:174:6 flowPick_flow_param_result__elem")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:183:6 ctxElemE")
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__elem(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__elem(x, y, z)
	}
	return []int{r}
}

func flow_param_result__elem() {rt.P("fixture.go:194:6 flow_param_result__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowPick_flow_param_result__ref(a, b int, rest ...int) (r int) {rt.P("fixture.go:201:6 flowPick_flow_param_result__ref")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:210:6 ctxOutE")
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__ref(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__ref(x, y, z)
	}
	*ctxO = r
}

func flow_param_result__ref() {rt.P("fixture.go:221:6 flow_param_result__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func flowPick_ctrl_1__call(a, b int, rest ...int) (r int) {rt.P("fixture.go:229:6 flowPick_ctrl_1__call")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:238:6 ctxCallC")
	x := 10
	y := ctxSrc
	z := 30
	r := flowPick_ctrl_1__call(x, y)
	if rt.D() {
		r = flowPick_ctrl_1__call(x, y, z)
	}
	return r
}

func ctrl_1__call() {rt.P("fixture.go:249:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func flowPick_ctrl_1__generic(a, b int, rest ...int) (r int) {rt.P("fixture.go:255:6 flowPick_ctrl_1__generic")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctrl_1__generic() {rt.P("fixture.go:264:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:270:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	y := ctxSrc
	z := 30
	r := flowPick_ctrl_1__generic(x, y)
	if rt.D() {
		r = flowPick_ctrl_1__generic(x, y, z)
	}
	return r
}

func flowPick_ctrl_1__file(a, b int, rest ...int) (r int) {rt.P("fixture.go:282:6 flowPick_ctrl_1__file")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctrl_1__file() {rt.P("fixture.go:291:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:297:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func flowPick_ctrl_1__closure(a, b int, rest ...int) (r int) {rt.P("fixture.go:303:6 flowPick_ctrl_1__closure")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctrl_1__closure() {rt.P("fixture.go:312:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:314:11 func-lit")
		x := 10
		y := ctxSrc
		z := 30
		r := flowPick_ctrl_1__closure(x, y)
		if rt.D() {
			r = flowPick_ctrl_1__closure(x, y, z)
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flowPick_ctrl_1__iface(a, b int, rest ...int) (r int) {rt.P("fixture.go:328:6 flowPick_ctrl_1__iface")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:341:17 ctxImplC.Run")
	x := 10
	y := ctxSrc
	z := 30
	r := flowPick_ctrl_1__iface(x, y)
	if rt.D() {
		r = flowPick_ctrl_1__iface(x, y, z)
	}
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:352:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowPick_ctrl_1__field(a, b int, rest ...int) (r int) {rt.P("fixture.go:359:6 flowPick_ctrl_1__field")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:370:22 ctxBoxC.Run")
	x := 10
	y := ctxSrc
	z := 30
	r := flowPick_ctrl_1__field(x, y)
	if rt.D() {
		r = flowPick_ctrl_1__field(x, y, z)
	}
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:381:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowPick_ctrl_1__elem(a, b int, rest ...int) (r int) {rt.P("fixture.go:389:6 flowPick_ctrl_1__elem")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:398:6 ctxElemC")
	x := 10
	y := ctxSrc
	z := 30
	r := flowPick_ctrl_1__elem(x, y)
	if rt.D() {
		r = flowPick_ctrl_1__elem(x, y, z)
	}
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:409:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowPick_ctrl_1__ref(a, b int, rest ...int) (r int) {rt.P("fixture.go:416:6 flowPick_ctrl_1__ref")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:425:6 ctxOutC")
	x := 10
	y := ctxSrc
	z := 30
	r := flowPick_ctrl_1__ref(x, y)
	if rt.D() {
		r = flowPick_ctrl_1__ref(x, y, z)
	}
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:436:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_param_result__call": flow_param_result__call,
	"flow_param_result__generic": flow_param_result__generic,
	"flow_param_result__file": flow_param_result__file,
	"flow_param_result__pkg": flow_param_result__pkg,
	"flow_param_result__closure": flow_param_result__closure,
	"flow_param_result__iface": flow_param_result__iface,
	"flow_param_result__field": flow_param_result__field,
	"flow_param_result__elem": flow_param_result__elem,
	"flow_param_result__ref": flow_param_result__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
