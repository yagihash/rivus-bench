package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowPick_flow_param_result__call(a, b int, rest ...int) (r int) {rt.P("fixture.go:13:6 flowPick_flow_param_result__call")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:22:6 ctxCallE")
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__call(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__call(x, y, z)
	}
	return r
}

func flow_param_result__call() {rt.P("fixture.go:33:6 flow_param_result__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flowPick_flow_param_result__generic(a, b int, rest ...int) (r int) {rt.P("fixture.go:39:6 flowPick_flow_param_result__generic")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func flow_param_result__generic() {rt.P("fixture.go:48:6 flow_param_result__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:54:6 ctxGenE")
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

func flowPick_flow_param_result__closure(a, b int, rest ...int) (r int) {rt.P("fixture.go:66:6 flowPick_flow_param_result__closure")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func flow_param_result__closure() {rt.P("fixture.go:75:6 flow_param_result__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:77:11 func-lit")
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

func flowPick_flow_param_result__iface(a, b int, rest ...int) (r int) {rt.P("fixture.go:91:6 flowPick_flow_param_result__iface")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:104:17 ctxImplE.Run")
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__iface(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__iface(x, y, z)
	}
	return r
}

func flow_param_result__iface() {rt.P("fixture.go:115:6 flow_param_result__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowPick_flow_param_result__field(a, b int, rest ...int) (r int) {rt.P("fixture.go:122:6 flowPick_flow_param_result__field")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:133:22 ctxBoxE.Run")
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__field(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__field(x, y, z)
	}
	ctxB.f = r
}

func flow_param_result__field() {rt.P("fixture.go:144:6 flow_param_result__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowPick_flow_param_result__elem(a, b int, rest ...int) (r int) {rt.P("fixture.go:152:6 flowPick_flow_param_result__elem")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:161:6 ctxElemE")
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__elem(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__elem(x, y, z)
	}
	return []int{r}
}

func flow_param_result__elem() {rt.P("fixture.go:172:6 flow_param_result__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowPick_flow_param_result__ref(a, b int, rest ...int) (r int) {rt.P("fixture.go:179:6 flowPick_flow_param_result__ref")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:188:6 ctxOutE")
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__ref(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__ref(x, y, z)
	}
	*ctxO = r
}

func flow_param_result__ref() {rt.P("fixture.go:199:6 flow_param_result__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func flowPick_ctrl_1__call(a, b int, rest ...int) (r int) {rt.P("fixture.go:207:6 flowPick_ctrl_1__call")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:216:6 ctxCallC")
	x := 10
	y := ctxSrc
	z := 30
	r := flowPick_ctrl_1__call(x, y)
	if rt.D() {
		r = flowPick_ctrl_1__call(x, y, z)
	}
	return r
}

func ctrl_1__call() {rt.P("fixture.go:227:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func flowPick_ctrl_1__generic(a, b int, rest ...int) (r int) {rt.P("fixture.go:233:6 flowPick_ctrl_1__generic")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctrl_1__generic() {rt.P("fixture.go:242:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:248:6 ctxGenC")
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

func flowPick_ctrl_1__closure(a, b int, rest ...int) (r int) {rt.P("fixture.go:260:6 flowPick_ctrl_1__closure")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctrl_1__closure() {rt.P("fixture.go:269:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:271:11 func-lit")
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

func flowPick_ctrl_1__iface(a, b int, rest ...int) (r int) {rt.P("fixture.go:285:6 flowPick_ctrl_1__iface")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:298:17 ctxImplC.Run")
	x := 10
	y := ctxSrc
	z := 30
	r := flowPick_ctrl_1__iface(x, y)
	if rt.D() {
		r = flowPick_ctrl_1__iface(x, y, z)
	}
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:309:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowPick_ctrl_1__field(a, b int, rest ...int) (r int) {rt.P("fixture.go:316:6 flowPick_ctrl_1__field")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:327:22 ctxBoxC.Run")
	x := 10
	y := ctxSrc
	z := 30
	r := flowPick_ctrl_1__field(x, y)
	if rt.D() {
		r = flowPick_ctrl_1__field(x, y, z)
	}
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:338:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowPick_ctrl_1__elem(a, b int, rest ...int) (r int) {rt.P("fixture.go:346:6 flowPick_ctrl_1__elem")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:355:6 ctxElemC")
	x := 10
	y := ctxSrc
	z := 30
	r := flowPick_ctrl_1__elem(x, y)
	if rt.D() {
		r = flowPick_ctrl_1__elem(x, y, z)
	}
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:366:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowPick_ctrl_1__ref(a, b int, rest ...int) (r int) {rt.P("fixture.go:373:6 flowPick_ctrl_1__ref")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:382:6 ctxOutC")
	x := 10
	y := ctxSrc
	z := 30
	r := flowPick_ctrl_1__ref(x, y)
	if rt.D() {
		r = flowPick_ctrl_1__ref(x, y, z)
	}
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:393:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_param_result__call": flow_param_result__call,
	"flow_param_result__generic": flow_param_result__generic,
	"flow_param_result__closure": flow_param_result__closure,
	"flow_param_result__iface": flow_param_result__iface,
	"flow_param_result__field": flow_param_result__field,
	"flow_param_result__elem": flow_param_result__elem,
	"flow_param_result__ref": flow_param_result__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
