package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/callexpr--func-value/carrier"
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

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:21:6 ctxCallE")
	f := flowPickflow_value_first__call
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := f(x, y)
	return r
}

func flow_value_first__call() {rt.P("fixture.go:31:6 flow_value_first__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flowPickflow_value_first__generic(a, b int) int {rt.P("fixture.go:37:6 flowPickflow_value_first__generic")
	if rt.D() {
		return b
	}
	return a
}

func flow_value_first__generic() {rt.P("fixture.go:44:6 flow_value_first__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:50:6 ctxGenE")
	ctxSrc := int(ctxP)
	f := flowPickflow_value_first__generic
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := f(x, y)
	return r
}

func flowPickflow_value_first__file(a, b int) int {rt.P("fixture.go:61:6 flowPickflow_value_first__file")
	if rt.D() {
		return b
	}
	return a
}

func flow_value_first__file() {rt.P("fixture.go:68:6 flow_value_first__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_value_first__pkg() {rt.P("fixture.go:74:6 flow_value_first__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flowPickflow_value_first__closure(a, b int) int {rt.P("fixture.go:80:6 flowPickflow_value_first__closure")
	if rt.D() {
		return b
	}
	return a
}

func flow_value_first__closure() {rt.P("fixture.go:87:6 flow_value_first__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:89:11 func-lit")
		f := flowPickflow_value_first__closure
		x := ctxSrc
		y := 20
		u := 30
		_ = u
		r := f(x, y)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flowPickflow_value_first__iface(a, b int) int {rt.P("fixture.go:102:6 flowPickflow_value_first__iface")
	if rt.D() {
		return b
	}
	return a
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:113:17 ctxImplE.Run")
	f := flowPickflow_value_first__iface
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := f(x, y)
	return r
}

func flow_value_first__iface() {rt.P("fixture.go:123:6 flow_value_first__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowPickflow_value_first__field(a, b int) int {rt.P("fixture.go:130:6 flowPickflow_value_first__field")
	if rt.D() {
		return b
	}
	return a
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:139:22 ctxBoxE.Run")
	f := flowPickflow_value_first__field
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := f(x, y)
	ctxB.f = r
}

func flow_value_first__field() {rt.P("fixture.go:149:6 flow_value_first__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowPickflow_value_first__elem(a, b int) int {rt.P("fixture.go:157:6 flowPickflow_value_first__elem")
	if rt.D() {
		return b
	}
	return a
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:164:6 ctxElemE")
	f := flowPickflow_value_first__elem
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := f(x, y)
	return []int{r}
}

func flow_value_first__elem() {rt.P("fixture.go:174:6 flow_value_first__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowPickflow_value_first__ref(a, b int) int {rt.P("fixture.go:181:6 flowPickflow_value_first__ref")
	if rt.D() {
		return b
	}
	return a
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:188:6 ctxOutE")
	f := flowPickflow_value_first__ref
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := f(x, y)
	*ctxO = r
}

func flow_value_first__ref() {rt.P("fixture.go:198:6 flow_value_first__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func flowPickctrl_1__call(a, b int) int {rt.P("fixture.go:206:6 flowPickctrl_1__call")
	if rt.D() {
		return b
	}
	return a
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:213:6 ctxCallC")
	f := flowPickctrl_1__call
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := f(x, y)
	return r
}

func ctrl_1__call() {rt.P("fixture.go:223:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func flowPickctrl_1__generic(a, b int) int {rt.P("fixture.go:229:6 flowPickctrl_1__generic")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_1__generic() {rt.P("fixture.go:236:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:242:6 ctxGenC")
	ctxSrc := int(ctxP)
	f := flowPickctrl_1__generic
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := f(x, y)
	return r
}

func flowPickctrl_1__file(a, b int) int {rt.P("fixture.go:253:6 flowPickctrl_1__file")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_1__file() {rt.P("fixture.go:260:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:266:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func flowPickctrl_1__closure(a, b int) int {rt.P("fixture.go:272:6 flowPickctrl_1__closure")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_1__closure() {rt.P("fixture.go:279:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:281:11 func-lit")
		f := flowPickctrl_1__closure
		x := 10
		y := 20
		u := ctxSrc
		_ = u
		r := f(x, y)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flowPickctrl_1__iface(a, b int) int {rt.P("fixture.go:294:6 flowPickctrl_1__iface")
	if rt.D() {
		return b
	}
	return a
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:305:17 ctxImplC.Run")
	f := flowPickctrl_1__iface
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := f(x, y)
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:315:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowPickctrl_1__field(a, b int) int {rt.P("fixture.go:322:6 flowPickctrl_1__field")
	if rt.D() {
		return b
	}
	return a
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:331:22 ctxBoxC.Run")
	f := flowPickctrl_1__field
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := f(x, y)
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:341:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowPickctrl_1__elem(a, b int) int {rt.P("fixture.go:349:6 flowPickctrl_1__elem")
	if rt.D() {
		return b
	}
	return a
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:356:6 ctxElemC")
	f := flowPickctrl_1__elem
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := f(x, y)
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:366:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowPickctrl_1__ref(a, b int) int {rt.P("fixture.go:373:6 flowPickctrl_1__ref")
	if rt.D() {
		return b
	}
	return a
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:380:6 ctxOutC")
	f := flowPickctrl_1__ref
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := f(x, y)
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:390:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
