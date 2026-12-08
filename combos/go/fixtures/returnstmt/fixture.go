package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/returnstmt/carrier"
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

func ctxCallE(ctxSrc int) {rt.P("fixture.go:22:6 ctxCallE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_return_named__call(x, y)
	sink(r)
}

func flow_return_named__call() {rt.P("fixture.go:31:6 flow_return_named__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flowPickflow_return_named__generic(a, b int) (r int) {rt.P("fixture.go:36:6 flowPickflow_return_named__generic")
	r = a
	if rt.D() {
		return b
	}
	return
}

func flow_return_named__generic() {rt.P("fixture.go:44:6 flow_return_named__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:49:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_return_named__generic(x, y)
	sink(r)
}

func flowPickflow_return_named__file(a, b int) (r int) {rt.P("fixture.go:59:6 flowPickflow_return_named__file")
	r = a
	if rt.D() {
		return b
	}
	return
}

func flow_return_named__file() {rt.P("fixture.go:67:6 flow_return_named__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_return_named__pkg() {rt.P("fixture.go:72:6 flow_return_named__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flowPickflow_return_named__closure(a, b int) (r int) {rt.P("fixture.go:77:6 flowPickflow_return_named__closure")
	r = a
	if rt.D() {
		return b
	}
	return
}

func flow_return_named__closure() {rt.P("fixture.go:85:6 flow_return_named__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:87:11 func-lit")
		x := ctxSrc
		y := 20
		u := 30
		_ = u
		r := flowPickflow_return_named__closure(x, y)
		sink(r)
	}
	ctxCl()
}

func flowPickflow_return_named__iface(a, b int) (r int) {rt.P("fixture.go:98:6 flowPickflow_return_named__iface")
	r = a
	if rt.D() {
		return b
	}
	return
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:110:17 ctxImplE.Run")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	r := flowPickflow_return_named__iface(x, y)
	sink(r)
}

func flow_return_named__iface() {rt.P("fixture.go:119:6 flow_return_named__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flowPickflow_return_named__field(a, b int) (r int) {rt.P("fixture.go:125:6 flowPickflow_return_named__field")
	r = a
	if rt.D() {
		return b
	}
	return
}

type ctxBoxE struct{ f int }

func flow_return_named__field() {rt.P("fixture.go:135:6 flow_return_named__field")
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

func flowPickflow_return_named__elem(a, b int) (r int) {rt.P("fixture.go:148:6 flowPickflow_return_named__elem")
	r = a
	if rt.D() {
		return b
	}
	return
}

func flow_return_named__elem() {rt.P("fixture.go:156:6 flow_return_named__elem")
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

func flowPickflow_return_named__ref(a, b int) (r int) {rt.P("fixture.go:168:6 flowPickflow_return_named__ref")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:176:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_return_named__ref() {rt.P("fixture.go:180:6 flow_return_named__ref")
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

func flowPickctrl_1__call(a, b int) (r int) {rt.P("fixture.go:193:6 flowPickctrl_1__call")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:201:6 ctxCallC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__call(x, y)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:210:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func flowPickctrl_1__generic(a, b int) (r int) {rt.P("fixture.go:215:6 flowPickctrl_1__generic")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctrl_1__generic() {rt.P("fixture.go:223:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:228:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__generic(x, y)
	sink(r)
}

func flowPickctrl_1__file(a, b int) (r int) {rt.P("fixture.go:238:6 flowPickctrl_1__file")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctrl_1__file() {rt.P("fixture.go:246:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:251:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func flowPickctrl_1__closure(a, b int) (r int) {rt.P("fixture.go:256:6 flowPickctrl_1__closure")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctrl_1__closure() {rt.P("fixture.go:264:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:266:11 func-lit")
		x := 10
		y := 20
		u := ctxSrc
		_ = u
		r := flowPickctrl_1__closure(x, y)
		sink(r)
	}
	ctxCl()
}

func flowPickctrl_1__iface(a, b int) (r int) {rt.P("fixture.go:277:6 flowPickctrl_1__iface")
	r = a
	if rt.D() {
		return b
	}
	return
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:289:17 ctxImplC.Run")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	r := flowPickctrl_1__iface(x, y)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:298:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func flowPickctrl_1__field(a, b int) (r int) {rt.P("fixture.go:304:6 flowPickctrl_1__field")
	r = a
	if rt.D() {
		return b
	}
	return
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:314:6 ctrl_1__field")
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

func flowPickctrl_1__elem(a, b int) (r int) {rt.P("fixture.go:327:6 flowPickctrl_1__elem")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctrl_1__elem() {rt.P("fixture.go:335:6 ctrl_1__elem")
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

func flowPickctrl_1__ref(a, b int) (r int) {rt.P("fixture.go:347:6 flowPickctrl_1__ref")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:355:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:359:6 ctrl_1__ref")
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

func flowPickflow_return_named_string__call(a, b string) (r string) {rt.P("fixture.go:372:6 flowPickflow_return_named_string__call")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:380:6 ctxCallSE")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := flowPickflow_return_named_string__call(x, y)
	sinkString(r)
}

func flow_return_named_string__call() {rt.P("fixture.go:389:6 flow_return_named_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

func flowPickflow_return_named_string__generic(a, b string) (r string) {rt.P("fixture.go:394:6 flowPickflow_return_named_string__generic")
	r = a
	if rt.D() {
		return b
	}
	return
}

func flow_return_named_string__generic() {rt.P("fixture.go:402:6 flow_return_named_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:407:6 ctxGenSE")
	ctxSrc := string(ctxP)
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := flowPickflow_return_named_string__generic(x, y)
	sinkString(r)
}

func flowPickflow_return_named_string__file(a, b string) (r string) {rt.P("fixture.go:417:6 flowPickflow_return_named_string__file")
	r = a
	if rt.D() {
		return b
	}
	return
}

func flow_return_named_string__file() {rt.P("fixture.go:425:6 flow_return_named_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_return_named_string__pkg() {rt.P("fixture.go:430:6 flow_return_named_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

func flowPickflow_return_named_string__closure(a, b string) (r string) {rt.P("fixture.go:435:6 flowPickflow_return_named_string__closure")
	r = a
	if rt.D() {
		return b
	}
	return
}

func flow_return_named_string__closure() {rt.P("fixture.go:443:6 flow_return_named_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:445:11 func-lit")
		x := ctxSrc
		y := "c20"
		u := "c30"
		_ = u
		r := flowPickflow_return_named_string__closure(x, y)
		sinkString(r)
	}
	ctxCl()
}

func flowPickflow_return_named_string__iface(a, b string) (r string) {rt.P("fixture.go:456:6 flowPickflow_return_named_string__iface")
	r = a
	if rt.D() {
		return b
	}
	return
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:468:18 ctxImplSE.Run")
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := flowPickflow_return_named_string__iface(x, y)
	sinkString(r)
}

func flow_return_named_string__iface() {rt.P("fixture.go:477:6 flow_return_named_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

func flowPickflow_return_named_string__field(a, b string) (r string) {rt.P("fixture.go:483:6 flowPickflow_return_named_string__field")
	r = a
	if rt.D() {
		return b
	}
	return
}

type ctxBoxSE struct{ f string }

func flow_return_named_string__field() {rt.P("fixture.go:493:6 flow_return_named_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := flowPickflow_return_named_string__field(x, y)
	sinkString(r)
}

func flowPickflow_return_named_string__elem(a, b string) (r string) {rt.P("fixture.go:506:6 flowPickflow_return_named_string__elem")
	r = a
	if rt.D() {
		return b
	}
	return
}

func flow_return_named_string__elem() {rt.P("fixture.go:514:6 flow_return_named_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := flowPickflow_return_named_string__elem(x, y)
	sinkString(r)
}

func flowPickflow_return_named_string__ref(a, b string) (r string) {rt.P("fixture.go:526:6 flowPickflow_return_named_string__ref")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:534:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_return_named_string__ref() {rt.P("fixture.go:538:6 flow_return_named_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	y := "c20"
	u := "c30"
	_ = u
	r := flowPickflow_return_named_string__ref(x, y)
	sinkString(r)
}

func flowPickctrl_2__call(a, b string) (r string) {rt.P("fixture.go:551:6 flowPickctrl_2__call")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:559:6 ctxCallSC")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := flowPickctrl_2__call(x, y)
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:568:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

func flowPickctrl_2__generic(a, b string) (r string) {rt.P("fixture.go:573:6 flowPickctrl_2__generic")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctrl_2__generic() {rt.P("fixture.go:581:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:586:6 ctxGenSC")
	ctxSrc := string(ctxP)
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := flowPickctrl_2__generic(x, y)
	sinkString(r)
}

func flowPickctrl_2__file(a, b string) (r string) {rt.P("fixture.go:596:6 flowPickctrl_2__file")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctrl_2__file() {rt.P("fixture.go:604:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:609:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

func flowPickctrl_2__closure(a, b string) (r string) {rt.P("fixture.go:614:6 flowPickctrl_2__closure")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctrl_2__closure() {rt.P("fixture.go:622:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:624:11 func-lit")
		x := "c10"
		y := "c20"
		u := ctxSrc
		_ = u
		r := flowPickctrl_2__closure(x, y)
		sinkString(r)
	}
	ctxCl()
}

func flowPickctrl_2__iface(a, b string) (r string) {rt.P("fixture.go:635:6 flowPickctrl_2__iface")
	r = a
	if rt.D() {
		return b
	}
	return
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:647:18 ctxImplSC.Run")
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := flowPickctrl_2__iface(x, y)
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:656:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

func flowPickctrl_2__field(a, b string) (r string) {rt.P("fixture.go:662:6 flowPickctrl_2__field")
	r = a
	if rt.D() {
		return b
	}
	return
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:672:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := flowPickctrl_2__field(x, y)
	sinkString(r)
}

func flowPickctrl_2__elem(a, b string) (r string) {rt.P("fixture.go:685:6 flowPickctrl_2__elem")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctrl_2__elem() {rt.P("fixture.go:693:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := flowPickctrl_2__elem(x, y)
	sinkString(r)
}

func flowPickctrl_2__ref(a, b string) (r string) {rt.P("fixture.go:705:6 flowPickctrl_2__ref")
	r = a
	if rt.D() {
		return b
	}
	return
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:713:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:717:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := "c10"
	y := "c20"
	u := ctxSrc
	_ = u
	r := flowPickctrl_2__ref(x, y)
	sinkString(r)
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
	"flow_return_named_string__call": flow_return_named_string__call,
	"flow_return_named_string__generic": flow_return_named_string__generic,
	"flow_return_named_string__file": flow_return_named_string__file,
	"flow_return_named_string__pkg": flow_return_named_string__pkg,
	"flow_return_named_string__closure": flow_return_named_string__closure,
	"flow_return_named_string__iface": flow_return_named_string__iface,
	"flow_return_named_string__field": flow_return_named_string__field,
	"flow_return_named_string__elem": flow_return_named_string__elem,
	"flow_return_named_string__ref": flow_return_named_string__ref,
	"ctrl_2__call": ctrl_2__call,
	"ctrl_2__generic": ctrl_2__generic,
	"ctrl_2__file": ctrl_2__file,
	"ctrl_2__pkg": ctrl_2__pkg,
	"ctrl_2__closure": ctrl_2__closure,
	"ctrl_2__iface": ctrl_2__iface,
	"ctrl_2__field": ctrl_2__field,
	"ctrl_2__elem": ctrl_2__elem,
	"ctrl_2__ref": ctrl_2__ref,
}
