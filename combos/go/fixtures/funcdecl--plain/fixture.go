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

func ctxCallE(ctxSrc int) {rt.P("fixture.go:22:6 ctxCallE")
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__call(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__call(x, y, z)
	}
	sink(r)
}

func flow_param_result__call() {rt.P("fixture.go:33:6 flow_param_result__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flowPick_flow_param_result__generic(a, b int, rest ...int) (r int) {rt.P("fixture.go:38:6 flowPick_flow_param_result__generic")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func flow_param_result__generic() {rt.P("fixture.go:47:6 flow_param_result__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:52:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__generic(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__generic(x, y, z)
	}
	sink(r)
}

func flowPick_flow_param_result__closure(a, b int, rest ...int) (r int) {rt.P("fixture.go:64:6 flowPick_flow_param_result__closure")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func flow_param_result__closure() {rt.P("fixture.go:73:6 flow_param_result__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:75:11 func-lit")
		x := ctxSrc
		y := 20
		z := 30
		r := flowPick_flow_param_result__closure(x, y)
		if rt.D() {
			r = flowPick_flow_param_result__closure(x, y, z)
		}
		sink(r)
	}
	ctxCl()
}

func flowPick_flow_param_result__iface(a, b int, rest ...int) (r int) {rt.P("fixture.go:88:6 flowPick_flow_param_result__iface")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:101:17 ctxImplE.Run")
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__iface(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__iface(x, y, z)
	}
	sink(r)
}

func flow_param_result__iface() {rt.P("fixture.go:112:6 flow_param_result__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flowPick_flow_param_result__field(a, b int, rest ...int) (r int) {rt.P("fixture.go:118:6 flowPick_flow_param_result__field")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

type ctxBoxE struct{ f int }

func flow_param_result__field() {rt.P("fixture.go:129:6 flow_param_result__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__field(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__field(x, y, z)
	}
	sink(r)
}

func flowPick_flow_param_result__elem(a, b int, rest ...int) (r int) {rt.P("fixture.go:144:6 flowPick_flow_param_result__elem")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func flow_param_result__elem() {rt.P("fixture.go:153:6 flow_param_result__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__elem(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__elem(x, y, z)
	}
	sink(r)
}

func flowPick_flow_param_result__ref(a, b int, rest ...int) (r int) {rt.P("fixture.go:167:6 flowPick_flow_param_result__ref")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:176:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_param_result__ref() {rt.P("fixture.go:180:6 flow_param_result__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__ref(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__ref(x, y, z)
	}
	sink(r)
}

func flowPick_ctrl_1__call(a, b int, rest ...int) (r int) {rt.P("fixture.go:195:6 flowPick_ctrl_1__call")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:204:6 ctxCallC")
	x := 10
	y := ctxSrc
	z := 30
	r := flowPick_ctrl_1__call(x, y)
	if rt.D() {
		r = flowPick_ctrl_1__call(x, y, z)
	}
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:215:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func flowPick_ctrl_1__generic(a, b int, rest ...int) (r int) {rt.P("fixture.go:220:6 flowPick_ctrl_1__generic")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctrl_1__generic() {rt.P("fixture.go:229:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:234:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	y := ctxSrc
	z := 30
	r := flowPick_ctrl_1__generic(x, y)
	if rt.D() {
		r = flowPick_ctrl_1__generic(x, y, z)
	}
	sink(r)
}

func flowPick_ctrl_1__closure(a, b int, rest ...int) (r int) {rt.P("fixture.go:246:6 flowPick_ctrl_1__closure")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctrl_1__closure() {rt.P("fixture.go:255:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:257:11 func-lit")
		x := 10
		y := ctxSrc
		z := 30
		r := flowPick_ctrl_1__closure(x, y)
		if rt.D() {
			r = flowPick_ctrl_1__closure(x, y, z)
		}
		sink(r)
	}
	ctxCl()
}

func flowPick_ctrl_1__iface(a, b int, rest ...int) (r int) {rt.P("fixture.go:270:6 flowPick_ctrl_1__iface")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:283:17 ctxImplC.Run")
	x := 10
	y := ctxSrc
	z := 30
	r := flowPick_ctrl_1__iface(x, y)
	if rt.D() {
		r = flowPick_ctrl_1__iface(x, y, z)
	}
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:294:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func flowPick_ctrl_1__field(a, b int, rest ...int) (r int) {rt.P("fixture.go:300:6 flowPick_ctrl_1__field")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:311:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	y := ctxSrc
	z := 30
	r := flowPick_ctrl_1__field(x, y)
	if rt.D() {
		r = flowPick_ctrl_1__field(x, y, z)
	}
	sink(r)
}

func flowPick_ctrl_1__elem(a, b int, rest ...int) (r int) {rt.P("fixture.go:326:6 flowPick_ctrl_1__elem")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctrl_1__elem() {rt.P("fixture.go:335:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	y := ctxSrc
	z := 30
	r := flowPick_ctrl_1__elem(x, y)
	if rt.D() {
		r = flowPick_ctrl_1__elem(x, y, z)
	}
	sink(r)
}

func flowPick_ctrl_1__ref(a, b int, rest ...int) (r int) {rt.P("fixture.go:349:6 flowPick_ctrl_1__ref")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:358:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:362:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	y := ctxSrc
	z := 30
	r := flowPick_ctrl_1__ref(x, y)
	if rt.D() {
		r = flowPick_ctrl_1__ref(x, y, z)
	}
	sink(r)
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
