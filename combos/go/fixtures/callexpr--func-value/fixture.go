package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowPickflow_value_first__call(a, b int) int {rt.P("fixture.go:13:6 flowPickflow_value_first__call")
	if rt.D() {
		return b
	}
	return a
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:20:6 ctxCallE")
	f := flowPickflow_value_first__call
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := f(x, y)
	sink(r)
}

func flow_value_first__call() {rt.P("fixture.go:30:6 flow_value_first__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flowPickflow_value_first__generic(a, b int) int {rt.P("fixture.go:35:6 flowPickflow_value_first__generic")
	if rt.D() {
		return b
	}
	return a
}

func flow_value_first__generic() {rt.P("fixture.go:42:6 flow_value_first__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:47:6 ctxGenE")
	ctxSrc := int(ctxP)
	f := flowPickflow_value_first__generic
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := f(x, y)
	sink(r)
}

func flowPickflow_value_first__closure(a, b int) int {rt.P("fixture.go:58:6 flowPickflow_value_first__closure")
	if rt.D() {
		return b
	}
	return a
}

func flow_value_first__closure() {rt.P("fixture.go:65:6 flow_value_first__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:67:11 func-lit")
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

func flowPickflow_value_first__iface(a, b int) int {rt.P("fixture.go:79:6 flowPickflow_value_first__iface")
	if rt.D() {
		return b
	}
	return a
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:90:17 ctxImplE.Run")
	f := flowPickflow_value_first__iface
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := f(x, y)
	sink(r)
}

func flow_value_first__iface() {rt.P("fixture.go:100:6 flow_value_first__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flowPickflow_value_first__field(a, b int) int {rt.P("fixture.go:106:6 flowPickflow_value_first__field")
	if rt.D() {
		return b
	}
	return a
}

type ctxBoxE struct{ f int }

func flow_value_first__field() {rt.P("fixture.go:115:6 flow_value_first__field")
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

func flowPickflow_value_first__elem(a, b int) int {rt.P("fixture.go:129:6 flowPickflow_value_first__elem")
	if rt.D() {
		return b
	}
	return a
}

func flow_value_first__elem() {rt.P("fixture.go:136:6 flow_value_first__elem")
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

func flowPickflow_value_first__ref(a, b int) int {rt.P("fixture.go:149:6 flowPickflow_value_first__ref")
	if rt.D() {
		return b
	}
	return a
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:156:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_value_first__ref() {rt.P("fixture.go:160:6 flow_value_first__ref")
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

func flowPickctrl_1__call(a, b int) int {rt.P("fixture.go:174:6 flowPickctrl_1__call")
	if rt.D() {
		return b
	}
	return a
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:181:6 ctxCallC")
	f := flowPickctrl_1__call
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := f(x, y)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:191:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func flowPickctrl_1__generic(a, b int) int {rt.P("fixture.go:196:6 flowPickctrl_1__generic")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_1__generic() {rt.P("fixture.go:203:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:208:6 ctxGenC")
	ctxSrc := int(ctxP)
	f := flowPickctrl_1__generic
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := f(x, y)
	sink(r)
}

func flowPickctrl_1__closure(a, b int) int {rt.P("fixture.go:219:6 flowPickctrl_1__closure")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_1__closure() {rt.P("fixture.go:226:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:228:11 func-lit")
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

func flowPickctrl_1__iface(a, b int) int {rt.P("fixture.go:240:6 flowPickctrl_1__iface")
	if rt.D() {
		return b
	}
	return a
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:251:17 ctxImplC.Run")
	f := flowPickctrl_1__iface
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := f(x, y)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:261:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func flowPickctrl_1__field(a, b int) int {rt.P("fixture.go:267:6 flowPickctrl_1__field")
	if rt.D() {
		return b
	}
	return a
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:276:6 ctrl_1__field")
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

func flowPickctrl_1__elem(a, b int) int {rt.P("fixture.go:290:6 flowPickctrl_1__elem")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_1__elem() {rt.P("fixture.go:297:6 ctrl_1__elem")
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

func flowPickctrl_1__ref(a, b int) int {rt.P("fixture.go:310:6 flowPickctrl_1__ref")
	if rt.D() {
		return b
	}
	return a
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:317:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:321:6 ctrl_1__ref")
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
	"flow_value_first__closure": flow_value_first__closure,
	"flow_value_first__iface": flow_value_first__iface,
	"flow_value_first__field": flow_value_first__field,
	"flow_value_first__elem": flow_value_first__elem,
	"flow_value_first__ref": flow_value_first__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
