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

func ctxCallE(ctxSrc int) {rt.P("fixture.go:21:6 ctxCallE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_return_named__call(x, y)
	sink(r)
}

func flow_return_named__call() {rt.P("fixture.go:30:6 flow_return_named__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flowPickflow_return_named__generic(a, b int) (r int) {rt.P("fixture.go:35:6 flowPickflow_return_named__generic")
	r = a
	if rt.D() {
		return b
	}
	return
}

func flow_return_named__generic() {rt.P("fixture.go:43:6 flow_return_named__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:48:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_return_named__generic(x, y)
	sink(r)
}

func flowPickflow_return_named__closure(a, b int) (r int) {rt.P("fixture.go:58:6 flowPickflow_return_named__closure")
	r = a
	if rt.D() {
		return b
	}
	return
}

func flow_return_named__closure() {rt.P("fixture.go:66:6 flow_return_named__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:68:11 func-lit")
		x := ctxSrc
		y := 20
		u := 30
		_ = u
		r := flowPickflow_return_named__closure(x, y)
		sink(r)
	}
	ctxCl()
}

func flowPickflow_return_named__iface(a, b int) (r int) {rt.P("fixture.go:79:6 flowPickflow_return_named__iface")
	r = a
	if rt.D() {
		return b
	}
	return
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:91:17 ctxImplE.Run")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_return_named__iface(x, y)
	sink(r)
}

func flow_return_named__iface() {rt.P("fixture.go:100:6 flow_return_named__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flowPickflow_return_named__field(a, b int) (r int) {rt.P("fixture.go:106:6 flowPickflow_return_named__field")
	r = a
	if rt.D() {
		return b
	}
	return
}

type ctxBoxE struct{ f int }

func flow_return_named__field() {rt.P("fixture.go:116:6 flow_return_named__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_return_named__field(x, y)
	sink(r)
}

func flowPickflow_return_named__elem(a, b int) (r int) {rt.P("fixture.go:129:6 flowPickflow_return_named__elem")
	r = a
	if rt.D() {
		return b
	}
	return
}

func flow_return_named__elem() {rt.P("fixture.go:137:6 flow_return_named__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_return_named__elem(x, y)
	sink(r)
}

func flowPickflow_return_named__ref(a, b int) (r int) {rt.P("fixture.go:149:6 flowPickflow_return_named__ref")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:157:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_return_named__ref() {rt.P("fixture.go:161:6 flow_return_named__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_return_named__ref(x, y)
	sink(r)
}

func flowPickctrl_1__call(a, b int) (r int) {rt.P("fixture.go:174:6 flowPickctrl_1__call")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:182:6 ctxCallC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__call(x, y)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:191:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func flowPickctrl_1__generic(a, b int) (r int) {rt.P("fixture.go:196:6 flowPickctrl_1__generic")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctrl_1__generic() {rt.P("fixture.go:204:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:209:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__generic(x, y)
	sink(r)
}

func flowPickctrl_1__closure(a, b int) (r int) {rt.P("fixture.go:219:6 flowPickctrl_1__closure")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctrl_1__closure() {rt.P("fixture.go:227:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:229:11 func-lit")
		x := 10
		y := 20
		u := ctxSrc
		_ = u
		r := flowPickctrl_1__closure(x, y)
		sink(r)
	}
	ctxCl()
}

func flowPickctrl_1__iface(a, b int) (r int) {rt.P("fixture.go:240:6 flowPickctrl_1__iface")
	r = a
	if rt.D() {
		return b
	}
	return
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:252:17 ctxImplC.Run")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__iface(x, y)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:261:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func flowPickctrl_1__field(a, b int) (r int) {rt.P("fixture.go:267:6 flowPickctrl_1__field")
	r = a
	if rt.D() {
		return b
	}
	return
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:277:6 ctrl_1__field")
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

func flowPickctrl_1__elem(a, b int) (r int) {rt.P("fixture.go:290:6 flowPickctrl_1__elem")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctrl_1__elem() {rt.P("fixture.go:298:6 ctrl_1__elem")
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

func flowPickctrl_1__ref(a, b int) (r int) {rt.P("fixture.go:310:6 flowPickctrl_1__ref")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:318:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:322:6 ctrl_1__ref")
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
