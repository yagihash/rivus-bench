package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/funcdecl--plain/carrier"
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

func ctxCallE(ctxSrc int) {rt.P("fixture.go:23:6 ctxCallE")
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__call(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__call(x, y, z)
	}
	sink(r)
}

func flow_param_result__call() {rt.P("fixture.go:34:6 flow_param_result__call")
	ctxS := source()
	ctxCallE(ctxS)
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
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:53:6 ctxGenE")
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

func flowPick_flow_param_result__file(a, b int, rest ...int) (r int) {rt.P("fixture.go:65:6 flowPick_flow_param_result__file")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func flow_param_result__file() {rt.P("fixture.go:74:6 flow_param_result__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_param_result__pkg() {rt.P("fixture.go:79:6 flow_param_result__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flowPick_flow_param_result__closure(a, b int, rest ...int) (r int) {rt.P("fixture.go:84:6 flowPick_flow_param_result__closure")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func flow_param_result__closure() {rt.P("fixture.go:93:6 flow_param_result__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:95:11 func-lit")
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

func flowPick_flow_param_result__iface(a, b int, rest ...int) (r int) {rt.P("fixture.go:108:6 flowPick_flow_param_result__iface")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:121:17 ctxImplE.Run")
	x := ctxSrc
	y := 20
	z := 30
	r := flowPick_flow_param_result__iface(x, y)
	if rt.D() {
		r = flowPick_flow_param_result__iface(x, y, z)
	}
	sink(r)
}

func flow_param_result__iface() {rt.P("fixture.go:132:6 flow_param_result__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flowPick_flow_param_result__field(a, b int, rest ...int) (r int) {rt.P("fixture.go:138:6 flowPick_flow_param_result__field")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

type ctxBoxE struct{ f int }

func flow_param_result__field() {rt.P("fixture.go:149:6 flow_param_result__field")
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

func flowPick_flow_param_result__elem(a, b int, rest ...int) (r int) {rt.P("fixture.go:164:6 flowPick_flow_param_result__elem")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func flow_param_result__elem() {rt.P("fixture.go:173:6 flow_param_result__elem")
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

func flowPick_flow_param_result__ref(a, b int, rest ...int) (r int) {rt.P("fixture.go:187:6 flowPick_flow_param_result__ref")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:196:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_param_result__ref() {rt.P("fixture.go:200:6 flow_param_result__ref")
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

func flowPick_ctrl_1__call(a, b int, rest ...int) (r int) {rt.P("fixture.go:215:6 flowPick_ctrl_1__call")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:224:6 ctxCallC")
	x := 10
	y := ctxSrc
	z := 30
	r := flowPick_ctrl_1__call(x, y)
	if rt.D() {
		r = flowPick_ctrl_1__call(x, y, z)
	}
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:235:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func flowPick_ctrl_1__generic(a, b int, rest ...int) (r int) {rt.P("fixture.go:240:6 flowPick_ctrl_1__generic")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctrl_1__generic() {rt.P("fixture.go:249:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:254:6 ctxGenC")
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

func flowPick_ctrl_1__file(a, b int, rest ...int) (r int) {rt.P("fixture.go:266:6 flowPick_ctrl_1__file")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctrl_1__file() {rt.P("fixture.go:275:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:280:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func flowPick_ctrl_1__closure(a, b int, rest ...int) (r int) {rt.P("fixture.go:285:6 flowPick_ctrl_1__closure")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctrl_1__closure() {rt.P("fixture.go:294:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:296:11 func-lit")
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

func flowPick_ctrl_1__iface(a, b int, rest ...int) (r int) {rt.P("fixture.go:309:6 flowPick_ctrl_1__iface")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:322:17 ctxImplC.Run")
	x := 10
	y := ctxSrc
	z := 30
	r := flowPick_ctrl_1__iface(x, y)
	if rt.D() {
		r = flowPick_ctrl_1__iface(x, y, z)
	}
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:333:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func flowPick_ctrl_1__field(a, b int, rest ...int) (r int) {rt.P("fixture.go:339:6 flowPick_ctrl_1__field")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:350:6 ctrl_1__field")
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

func flowPick_ctrl_1__elem(a, b int, rest ...int) (r int) {rt.P("fixture.go:365:6 flowPick_ctrl_1__elem")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctrl_1__elem() {rt.P("fixture.go:374:6 ctrl_1__elem")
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

func flowPick_ctrl_1__ref(a, b int, rest ...int) (r int) {rt.P("fixture.go:388:6 flowPick_ctrl_1__ref")
	_ = b
	r = a
	if len(rest) > 0 {
		r = rest[0]
	}
	return
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:397:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:401:6 ctrl_1__ref")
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
