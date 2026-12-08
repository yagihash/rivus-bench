package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/returnstmt/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowPickflow_return_named__call(a, b int) (r int) {rt.P("fixture.go:14:6 flowPickflow_return_named__call")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:22:6 ctxCallE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_return_named__call(x, y)
	return r
}

func flow_return_named__call() {rt.P("fixture.go:31:6 flow_return_named__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flowPickflow_return_named__generic(a, b int) (r int) {rt.P("fixture.go:37:6 flowPickflow_return_named__generic")
	r = a
	if rt.D() {
		return b
	}
	return
}

func flow_return_named__generic() {rt.P("fixture.go:45:6 flow_return_named__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:51:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_return_named__generic(x, y)
	return r
}

func flowPickflow_return_named__file(a, b int) (r int) {rt.P("fixture.go:61:6 flowPickflow_return_named__file")
	r = a
	if rt.D() {
		return b
	}
	return
}

func flow_return_named__file() {rt.P("fixture.go:69:6 flow_return_named__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_return_named__pkg() {rt.P("fixture.go:75:6 flow_return_named__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flowPickflow_return_named__closure(a, b int) (r int) {rt.P("fixture.go:81:6 flowPickflow_return_named__closure")
	r = a
	if rt.D() {
		return b
	}
	return
}

func flow_return_named__closure() {rt.P("fixture.go:89:6 flow_return_named__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:91:11 func-lit")
		x := ctxSrc
		y := 20
		u := 30
		_ = u
		r := flowPickflow_return_named__closure(x, y)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flowPickflow_return_named__iface(a, b int) (r int) {rt.P("fixture.go:103:6 flowPickflow_return_named__iface")
	r = a
	if rt.D() {
		return b
	}
	return
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:115:17 ctxImplE.Run")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_return_named__iface(x, y)
	return r
}

func flow_return_named__iface() {rt.P("fixture.go:124:6 flow_return_named__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowPickflow_return_named__field(a, b int) (r int) {rt.P("fixture.go:131:6 flowPickflow_return_named__field")
	r = a
	if rt.D() {
		return b
	}
	return
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:141:22 ctxBoxE.Run")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_return_named__field(x, y)
	ctxB.f = r
}

func flow_return_named__field() {rt.P("fixture.go:150:6 flow_return_named__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowPickflow_return_named__elem(a, b int) (r int) {rt.P("fixture.go:158:6 flowPickflow_return_named__elem")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:166:6 ctxElemE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_return_named__elem(x, y)
	return []int{r}
}

func flow_return_named__elem() {rt.P("fixture.go:175:6 flow_return_named__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowPickflow_return_named__ref(a, b int) (r int) {rt.P("fixture.go:182:6 flowPickflow_return_named__ref")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:190:6 ctxOutE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_return_named__ref(x, y)
	*ctxO = r
}

func flow_return_named__ref() {rt.P("fixture.go:199:6 flow_return_named__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func flowPickctrl_1__call(a, b int) (r int) {rt.P("fixture.go:207:6 flowPickctrl_1__call")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:215:6 ctxCallC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__call(x, y)
	return r
}

func ctrl_1__call() {rt.P("fixture.go:224:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func flowPickctrl_1__generic(a, b int) (r int) {rt.P("fixture.go:230:6 flowPickctrl_1__generic")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctrl_1__generic() {rt.P("fixture.go:238:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:244:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__generic(x, y)
	return r
}

func flowPickctrl_1__file(a, b int) (r int) {rt.P("fixture.go:254:6 flowPickctrl_1__file")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctrl_1__file() {rt.P("fixture.go:262:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:268:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func flowPickctrl_1__closure(a, b int) (r int) {rt.P("fixture.go:274:6 flowPickctrl_1__closure")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctrl_1__closure() {rt.P("fixture.go:282:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:284:11 func-lit")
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

func flowPickctrl_1__iface(a, b int) (r int) {rt.P("fixture.go:296:6 flowPickctrl_1__iface")
	r = a
	if rt.D() {
		return b
	}
	return
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:308:17 ctxImplC.Run")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__iface(x, y)
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:317:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowPickctrl_1__field(a, b int) (r int) {rt.P("fixture.go:324:6 flowPickctrl_1__field")
	r = a
	if rt.D() {
		return b
	}
	return
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:334:22 ctxBoxC.Run")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__field(x, y)
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:343:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowPickctrl_1__elem(a, b int) (r int) {rt.P("fixture.go:351:6 flowPickctrl_1__elem")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:359:6 ctxElemC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__elem(x, y)
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:368:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowPickctrl_1__ref(a, b int) (r int) {rt.P("fixture.go:375:6 flowPickctrl_1__ref")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:383:6 ctxOutC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__ref(x, y)
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:392:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_return_named__call": flow_return_named__call,
	"flow_return_named__generic": flow_return_named__generic,
	"flow_return_named__file": flow_return_named__file,
	"flow_return_named__pkg": flow_return_named__pkg,
	"flow_return_named__closure": flow_return_named__closure,
	"flow_return_named__iface": flow_return_named__iface,
	"flow_return_named__field": flow_return_named__field,
	"flow_return_named__elem": flow_return_named__elem,
	"flow_return_named__ref": flow_return_named__ref,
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
