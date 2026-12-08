package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/callexpr--function/carrier"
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

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:21:6 ctxCallE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__call(x, y)
	return r
}

func flow_call_first__call() {rt.P("fixture.go:30:6 flow_call_first__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flowPickflow_call_first__generic(a, b int) int {rt.P("fixture.go:36:6 flowPickflow_call_first__generic")
	if rt.D() {
		return b
	}
	return a
}

func flow_call_first__generic() {rt.P("fixture.go:43:6 flow_call_first__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:49:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__generic(x, y)
	return r
}

func flowPickflow_call_first__file(a, b int) int {rt.P("fixture.go:59:6 flowPickflow_call_first__file")
	if rt.D() {
		return b
	}
	return a
}

func flow_call_first__file() {rt.P("fixture.go:66:6 flow_call_first__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_call_first__pkg() {rt.P("fixture.go:72:6 flow_call_first__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flowPickflow_call_first__closure(a, b int) int {rt.P("fixture.go:78:6 flowPickflow_call_first__closure")
	if rt.D() {
		return b
	}
	return a
}

func flow_call_first__closure() {rt.P("fixture.go:85:6 flow_call_first__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:87:11 func-lit")
		x := ctxSrc
		y := 20
		u := 30
		_ = u
		r := flowPickflow_call_first__closure(x, y)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flowPickflow_call_first__iface(a, b int) int {rt.P("fixture.go:99:6 flowPickflow_call_first__iface")
	if rt.D() {
		return b
	}
	return a
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:110:17 ctxImplE.Run")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__iface(x, y)
	return r
}

func flow_call_first__iface() {rt.P("fixture.go:119:6 flow_call_first__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowPickflow_call_first__field(a, b int) int {rt.P("fixture.go:126:6 flowPickflow_call_first__field")
	if rt.D() {
		return b
	}
	return a
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:135:22 ctxBoxE.Run")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__field(x, y)
	ctxB.f = r
}

func flow_call_first__field() {rt.P("fixture.go:144:6 flow_call_first__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowPickflow_call_first__elem(a, b int) int {rt.P("fixture.go:152:6 flowPickflow_call_first__elem")
	if rt.D() {
		return b
	}
	return a
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:159:6 ctxElemE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__elem(x, y)
	return []int{r}
}

func flow_call_first__elem() {rt.P("fixture.go:168:6 flow_call_first__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowPickflow_call_first__ref(a, b int) int {rt.P("fixture.go:175:6 flowPickflow_call_first__ref")
	if rt.D() {
		return b
	}
	return a
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:182:6 ctxOutE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__ref(x, y)
	*ctxO = r
}

func flow_call_first__ref() {rt.P("fixture.go:191:6 flow_call_first__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func flowPickctrl_1__call(a, b int) int {rt.P("fixture.go:199:6 flowPickctrl_1__call")
	if rt.D() {
		return b
	}
	return a
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:206:6 ctxCallC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__call(x, y)
	return r
}

func ctrl_1__call() {rt.P("fixture.go:215:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func flowPickctrl_1__generic(a, b int) int {rt.P("fixture.go:221:6 flowPickctrl_1__generic")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_1__generic() {rt.P("fixture.go:228:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:234:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__generic(x, y)
	return r
}

func flowPickctrl_1__file(a, b int) int {rt.P("fixture.go:244:6 flowPickctrl_1__file")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_1__file() {rt.P("fixture.go:251:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:257:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func flowPickctrl_1__closure(a, b int) int {rt.P("fixture.go:263:6 flowPickctrl_1__closure")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_1__closure() {rt.P("fixture.go:270:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:272:11 func-lit")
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

func flowPickctrl_1__iface(a, b int) int {rt.P("fixture.go:284:6 flowPickctrl_1__iface")
	if rt.D() {
		return b
	}
	return a
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:295:17 ctxImplC.Run")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__iface(x, y)
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:304:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowPickctrl_1__field(a, b int) int {rt.P("fixture.go:311:6 flowPickctrl_1__field")
	if rt.D() {
		return b
	}
	return a
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:320:22 ctxBoxC.Run")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__field(x, y)
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:329:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowPickctrl_1__elem(a, b int) int {rt.P("fixture.go:337:6 flowPickctrl_1__elem")
	if rt.D() {
		return b
	}
	return a
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:344:6 ctxElemC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__elem(x, y)
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:353:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowPickctrl_1__ref(a, b int) int {rt.P("fixture.go:360:6 flowPickctrl_1__ref")
	if rt.D() {
		return b
	}
	return a
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:367:6 ctxOutC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__ref(x, y)
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:376:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
