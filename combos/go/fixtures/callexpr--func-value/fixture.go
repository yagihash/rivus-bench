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
}
