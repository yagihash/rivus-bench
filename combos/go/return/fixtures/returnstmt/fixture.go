package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowPickflow_return_named__call(a, b int) (r int) {rt.P("fixture.go:13:6 flowPickflow_return_named__call")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:21:6 ctxCallE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_return_named__call(x, y)
	return r
}

func flow_return_named__call() {rt.P("fixture.go:30:6 flow_return_named__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flowPickflow_return_named__generic(a, b int) (r int) {rt.P("fixture.go:36:6 flowPickflow_return_named__generic")
	r = a
	if rt.D() {
		return b
	}
	return
}

func flow_return_named__generic() {rt.P("fixture.go:44:6 flow_return_named__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:50:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_return_named__generic(x, y)
	return r
}

func flowPickflow_return_named__closure(a, b int) (r int) {rt.P("fixture.go:60:6 flowPickflow_return_named__closure")
	r = a
	if rt.D() {
		return b
	}
	return
}

func flow_return_named__closure() {rt.P("fixture.go:68:6 flow_return_named__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:70:11 func-lit")
		x := ctxSrc
		y := 20
		u := 30
		_ = u
		r := flowPickflow_return_named__closure(x, y)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flowPickflow_return_named__iface(a, b int) (r int) {rt.P("fixture.go:82:6 flowPickflow_return_named__iface")
	r = a
	if rt.D() {
		return b
	}
	return
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:94:17 ctxImplE.Run")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_return_named__iface(x, y)
	return r
}

func flow_return_named__iface() {rt.P("fixture.go:103:6 flow_return_named__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowPickflow_return_named__field(a, b int) (r int) {rt.P("fixture.go:110:6 flowPickflow_return_named__field")
	r = a
	if rt.D() {
		return b
	}
	return
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:120:22 ctxBoxE.Run")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_return_named__field(x, y)
	ctxB.f = r
}

func flow_return_named__field() {rt.P("fixture.go:129:6 flow_return_named__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowPickflow_return_named__elem(a, b int) (r int) {rt.P("fixture.go:137:6 flowPickflow_return_named__elem")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:145:6 ctxElemE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_return_named__elem(x, y)
	return []int{r}
}

func flow_return_named__elem() {rt.P("fixture.go:154:6 flow_return_named__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowPickflow_return_named__ref(a, b int) (r int) {rt.P("fixture.go:161:6 flowPickflow_return_named__ref")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:169:6 ctxOutE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_return_named__ref(x, y)
	*ctxO = r
}

func flow_return_named__ref() {rt.P("fixture.go:178:6 flow_return_named__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func flowPickctrl_1__call(a, b int) (r int) {rt.P("fixture.go:186:6 flowPickctrl_1__call")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:194:6 ctxCallC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__call(x, y)
	return r
}

func ctrl_1__call() {rt.P("fixture.go:203:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func flowPickctrl_1__generic(a, b int) (r int) {rt.P("fixture.go:209:6 flowPickctrl_1__generic")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctrl_1__generic() {rt.P("fixture.go:217:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:223:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__generic(x, y)
	return r
}

func flowPickctrl_1__closure(a, b int) (r int) {rt.P("fixture.go:233:6 flowPickctrl_1__closure")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctrl_1__closure() {rt.P("fixture.go:241:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:243:11 func-lit")
		x := 10
		y := 20
		u := ctxSrc
		_ = u
		r := flowPickctrl_1__closure(x, y)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flowPickctrl_1__iface(a, b int) (r int) {rt.P("fixture.go:255:6 flowPickctrl_1__iface")
	r = a
	if rt.D() {
		return b
	}
	return
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:267:17 ctxImplC.Run")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__iface(x, y)
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:276:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowPickctrl_1__field(a, b int) (r int) {rt.P("fixture.go:283:6 flowPickctrl_1__field")
	r = a
	if rt.D() {
		return b
	}
	return
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:293:22 ctxBoxC.Run")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__field(x, y)
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:302:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowPickctrl_1__elem(a, b int) (r int) {rt.P("fixture.go:310:6 flowPickctrl_1__elem")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:318:6 ctxElemC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__elem(x, y)
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:327:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowPickctrl_1__ref(a, b int) (r int) {rt.P("fixture.go:334:6 flowPickctrl_1__ref")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:342:6 ctxOutC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__ref(x, y)
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:351:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_return_named__call": flow_return_named__call,
	"flow_return_named__generic": flow_return_named__generic,
	"flow_return_named__closure": flow_return_named__closure,
	"flow_return_named__iface": flow_return_named__iface,
	"flow_return_named__field": flow_return_named__field,
	"flow_return_named__elem": flow_return_named__elem,
	"flow_return_named__ref": flow_return_named__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
