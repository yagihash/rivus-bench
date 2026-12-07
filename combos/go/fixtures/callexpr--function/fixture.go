package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/callexpr--function/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowPickflow_call_first__call(a, b int) int {rt.P("fixture.go:14:6 flowPickflow_call_first__call")
	if rt.D() {
		return b
	}
	return a
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:21:6 ctxCallE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__call(x, y)
	sink(r)
}

func flow_call_first__call() {rt.P("fixture.go:30:6 flow_call_first__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flowPickflow_call_first__generic(a, b int) int {rt.P("fixture.go:35:6 flowPickflow_call_first__generic")
	if rt.D() {
		return b
	}
	return a
}

func flow_call_first__generic() {rt.P("fixture.go:42:6 flow_call_first__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:47:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__generic(x, y)
	sink(r)
}

func flowPickflow_call_first__file(a, b int) int {rt.P("fixture.go:57:6 flowPickflow_call_first__file")
	if rt.D() {
		return b
	}
	return a
}

func flow_call_first__file() {rt.P("fixture.go:64:6 flow_call_first__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_call_first__pkg() {rt.P("fixture.go:69:6 flow_call_first__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flowPickflow_call_first__closure(a, b int) int {rt.P("fixture.go:74:6 flowPickflow_call_first__closure")
	if rt.D() {
		return b
	}
	return a
}

func flow_call_first__closure() {rt.P("fixture.go:81:6 flow_call_first__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:83:11 func-lit")
		x := ctxSrc
		y := 20
		u := 30
		_ = u
		r := flowPickflow_call_first__closure(x, y)
		sink(r)
	}
	ctxCl()
}

func flowPickflow_call_first__iface(a, b int) int {rt.P("fixture.go:94:6 flowPickflow_call_first__iface")
	if rt.D() {
		return b
	}
	return a
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:105:17 ctxImplE.Run")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__iface(x, y)
	sink(r)
}

func flow_call_first__iface() {rt.P("fixture.go:114:6 flow_call_first__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flowPickflow_call_first__field(a, b int) int {rt.P("fixture.go:120:6 flowPickflow_call_first__field")
	if rt.D() {
		return b
	}
	return a
}

type ctxBoxE struct{ f int }

func flow_call_first__field() {rt.P("fixture.go:129:6 flow_call_first__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__field(x, y)
	sink(r)
}

func flowPickflow_call_first__elem(a, b int) int {rt.P("fixture.go:142:6 flowPickflow_call_first__elem")
	if rt.D() {
		return b
	}
	return a
}

func flow_call_first__elem() {rt.P("fixture.go:149:6 flow_call_first__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__elem(x, y)
	sink(r)
}

func flowPickflow_call_first__ref(a, b int) int {rt.P("fixture.go:161:6 flowPickflow_call_first__ref")
	if rt.D() {
		return b
	}
	return a
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:168:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_call_first__ref() {rt.P("fixture.go:172:6 flow_call_first__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__ref(x, y)
	sink(r)
}

func flowPickctrl_1__call(a, b int) int {rt.P("fixture.go:185:6 flowPickctrl_1__call")
	if rt.D() {
		return b
	}
	return a
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:192:6 ctxCallC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__call(x, y)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:201:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func flowPickctrl_1__generic(a, b int) int {rt.P("fixture.go:206:6 flowPickctrl_1__generic")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_1__generic() {rt.P("fixture.go:213:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:218:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__generic(x, y)
	sink(r)
}

func flowPickctrl_1__file(a, b int) int {rt.P("fixture.go:228:6 flowPickctrl_1__file")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_1__file() {rt.P("fixture.go:235:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:240:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func flowPickctrl_1__closure(a, b int) int {rt.P("fixture.go:245:6 flowPickctrl_1__closure")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_1__closure() {rt.P("fixture.go:252:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:254:11 func-lit")
		x := 10
		y := 20
		u := ctxSrc
		_ = u
		r := flowPickctrl_1__closure(x, y)
		sink(r)
	}
	ctxCl()
}

func flowPickctrl_1__iface(a, b int) int {rt.P("fixture.go:265:6 flowPickctrl_1__iface")
	if rt.D() {
		return b
	}
	return a
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:276:17 ctxImplC.Run")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__iface(x, y)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:285:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func flowPickctrl_1__field(a, b int) int {rt.P("fixture.go:291:6 flowPickctrl_1__field")
	if rt.D() {
		return b
	}
	return a
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:300:6 ctrl_1__field")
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

func flowPickctrl_1__elem(a, b int) int {rt.P("fixture.go:313:6 flowPickctrl_1__elem")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_1__elem() {rt.P("fixture.go:320:6 ctrl_1__elem")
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

func flowPickctrl_1__ref(a, b int) int {rt.P("fixture.go:332:6 flowPickctrl_1__ref")
	if rt.D() {
		return b
	}
	return a
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:339:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:343:6 ctrl_1__ref")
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
	"flow_call_first__call": flow_call_first__call,
	"flow_call_first__generic": flow_call_first__generic,
	"flow_call_first__file": flow_call_first__file,
	"flow_call_first__pkg": flow_call_first__pkg,
	"flow_call_first__closure": flow_call_first__closure,
	"flow_call_first__iface": flow_call_first__iface,
	"flow_call_first__field": flow_call_first__field,
	"flow_call_first__elem": flow_call_first__elem,
	"flow_call_first__ref": flow_call_first__ref,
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
