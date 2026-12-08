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

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:20:6 ctxCallE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__call(x, y)
	return r
}

func flow_call_first__call() {rt.P("fixture.go:29:6 flow_call_first__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flowPickflow_call_first__generic(a, b int) int {rt.P("fixture.go:35:6 flowPickflow_call_first__generic")
	if rt.D() {
		return b
	}
	return a
}

func flow_call_first__generic() {rt.P("fixture.go:42:6 flow_call_first__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:48:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__generic(x, y)
	return r
}

func flowPickflow_call_first__closure(a, b int) int {rt.P("fixture.go:58:6 flowPickflow_call_first__closure")
	if rt.D() {
		return b
	}
	return a
}

func flow_call_first__closure() {rt.P("fixture.go:65:6 flow_call_first__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:67:11 func-lit")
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

func flowPickflow_call_first__iface(a, b int) int {rt.P("fixture.go:79:6 flowPickflow_call_first__iface")
	if rt.D() {
		return b
	}
	return a
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:90:17 ctxImplE.Run")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__iface(x, y)
	return r
}

func flow_call_first__iface() {rt.P("fixture.go:99:6 flow_call_first__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowPickflow_call_first__field(a, b int) int {rt.P("fixture.go:106:6 flowPickflow_call_first__field")
	if rt.D() {
		return b
	}
	return a
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:115:22 ctxBoxE.Run")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__field(x, y)
	ctxB.f = r
}

func flow_call_first__field() {rt.P("fixture.go:124:6 flow_call_first__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowPickflow_call_first__elem(a, b int) int {rt.P("fixture.go:132:6 flowPickflow_call_first__elem")
	if rt.D() {
		return b
	}
	return a
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:139:6 ctxElemE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__elem(x, y)
	return []int{r}
}

func flow_call_first__elem() {rt.P("fixture.go:148:6 flow_call_first__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowPickflow_call_first__ref(a, b int) int {rt.P("fixture.go:155:6 flowPickflow_call_first__ref")
	if rt.D() {
		return b
	}
	return a
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:162:6 ctxOutE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_call_first__ref(x, y)
	*ctxO = r
}

func flow_call_first__ref() {rt.P("fixture.go:171:6 flow_call_first__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func flowPickctrl_1__call(a, b int) int {rt.P("fixture.go:179:6 flowPickctrl_1__call")
	if rt.D() {
		return b
	}
	return a
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:186:6 ctxCallC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__call(x, y)
	return r
}

func ctrl_1__call() {rt.P("fixture.go:195:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func flowPickctrl_1__generic(a, b int) int {rt.P("fixture.go:201:6 flowPickctrl_1__generic")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_1__generic() {rt.P("fixture.go:208:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:214:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__generic(x, y)
	return r
}

func flowPickctrl_1__closure(a, b int) int {rt.P("fixture.go:224:6 flowPickctrl_1__closure")
	if rt.D() {
		return b
	}
	return a
}

func ctrl_1__closure() {rt.P("fixture.go:231:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:233:11 func-lit")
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

func flowPickctrl_1__iface(a, b int) int {rt.P("fixture.go:245:6 flowPickctrl_1__iface")
	if rt.D() {
		return b
	}
	return a
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:256:17 ctxImplC.Run")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__iface(x, y)
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:265:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowPickctrl_1__field(a, b int) int {rt.P("fixture.go:272:6 flowPickctrl_1__field")
	if rt.D() {
		return b
	}
	return a
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:281:22 ctxBoxC.Run")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__field(x, y)
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:290:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowPickctrl_1__elem(a, b int) int {rt.P("fixture.go:298:6 flowPickctrl_1__elem")
	if rt.D() {
		return b
	}
	return a
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:305:6 ctxElemC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__elem(x, y)
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:314:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowPickctrl_1__ref(a, b int) int {rt.P("fixture.go:321:6 flowPickctrl_1__ref")
	if rt.D() {
		return b
	}
	return a
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:328:6 ctxOutC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__ref(x, y)
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:337:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
