package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowPickflow_call_first__call(a, b int) int {rt.P("fixture.go:13:6 flowPickflow_call_first__call")
	if rt.D() {
		return b
	}
	return a
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:20:6 ctxCallE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__call(x, y)
	sink(r)
}

func flow_call_first__call() {rt.P("fixture.go:29:6 flow_call_first__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flowPickflow_call_first__generic(a, b int) int {rt.P("fixture.go:34:6 flowPickflow_call_first__generic")
	if rt.D() {
		return b
	}
	return a
}

func flow_call_first__generic() {rt.P("fixture.go:41:6 flow_call_first__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:46:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__generic(x, y)
	sink(r)
}

func flowPickflow_call_first__closure(a, b int) int {rt.P("fixture.go:56:6 flowPickflow_call_first__closure")
	if rt.D() {
		return b
	}
	return a
}

func flow_call_first__closure() {rt.P("fixture.go:63:6 flow_call_first__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:65:11 func-lit")
		x := ctxSrc
		y := 20
		u := 30
		_ = u
		r := flowPickflow_call_first__closure(x, y)
		sink(r)
	}
	ctxCl()
}

func flowPickflow_call_first__iface(a, b int) int {rt.P("fixture.go:76:6 flowPickflow_call_first__iface")
	if rt.D() {
		return b
	}
	return a
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:87:17 ctxImplE.Run")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__iface(x, y)
	sink(r)
}

func flow_call_first__iface() {rt.P("fixture.go:96:6 flow_call_first__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flowPickflow_call_first__field(a, b int) int {rt.P("fixture.go:102:6 flowPickflow_call_first__field")
	if rt.D() {
		return b
	}
	return a
}

type ctxBoxE struct{ f int }

func flow_call_first__field() {rt.P("fixture.go:111:6 flow_call_first__field")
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

func flowPickflow_call_first__elem(a, b int) int {rt.P("fixture.go:124:6 flowPickflow_call_first__elem")
	if rt.D() {
		return b
	}
	return a
}

func flow_call_first__elem() {rt.P("fixture.go:131:6 flow_call_first__elem")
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

func flowPickflow_call_first__ref(a, b int) int {rt.P("fixture.go:143:6 flowPickflow_call_first__ref")
	if rt.D() {
		return b
	}
	return a
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:150:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_call_first__ref() {rt.P("fixture.go:154:6 flow_call_first__ref")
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

func flowPickctrl_1__call(a, b int) int {rt.P("fixture.go:167:6 flowPickctrl_1__call")
	if rt.D() {
		return b
	}
	return a
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:174:6 ctxCallC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__call(x, y)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:183:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func flowPickctrl_1__generic(a, b int) int {rt.P("fixture.go:188:6 flowPickctrl_1__generic")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_1__generic() {rt.P("fixture.go:195:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:200:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__generic(x, y)
	sink(r)
}

func flowPickctrl_1__closure(a, b int) int {rt.P("fixture.go:210:6 flowPickctrl_1__closure")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_1__closure() {rt.P("fixture.go:217:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:219:11 func-lit")
		x := 10
		y := 20
		u := ctxSrc
		_ = u
		r := flowPickctrl_1__closure(x, y)
		sink(r)
	}
	ctxCl()
}

func flowPickctrl_1__iface(a, b int) int {rt.P("fixture.go:230:6 flowPickctrl_1__iface")
	if rt.D() {
		return b
	}
	return a
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:241:17 ctxImplC.Run")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__iface(x, y)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:250:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func flowPickctrl_1__field(a, b int) int {rt.P("fixture.go:256:6 flowPickctrl_1__field")
	if rt.D() {
		return b
	}
	return a
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:265:6 ctrl_1__field")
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

func flowPickctrl_1__elem(a, b int) int {rt.P("fixture.go:278:6 flowPickctrl_1__elem")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_1__elem() {rt.P("fixture.go:285:6 ctrl_1__elem")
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

func flowPickctrl_1__ref(a, b int) int {rt.P("fixture.go:297:6 flowPickctrl_1__ref")
	if rt.D() {
		return b
	}
	return a
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:304:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:308:6 ctrl_1__ref")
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
	"flow_call_first__closure": flow_call_first__closure,
	"flow_call_first__iface": flow_call_first__iface,
	"flow_call_first__field": flow_call_first__field,
	"flow_call_first__elem": flow_call_first__elem,
	"flow_call_first__ref": flow_call_first__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
