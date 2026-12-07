package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/callexpr--variadic/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowSumflow_variadic_first__call(xs ...int) int {rt.P("fixture.go:14:6 flowSumflow_variadic_first__call")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:21:6 ctxCallE")
	x := ctxSrc
	y := 20
	s := []int{30, 0}
	u := 40
	_ = u
	r := flowSumflow_variadic_first__call(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first__call(s...)
	}
	sink(r)
}

func flow_variadic_first__call() {rt.P("fixture.go:34:6 flow_variadic_first__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flowSumflow_variadic_first__generic(xs ...int) int {rt.P("fixture.go:39:6 flowSumflow_variadic_first__generic")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func flow_variadic_first__generic() {rt.P("fixture.go:46:6 flow_variadic_first__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:51:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	y := 20
	s := []int{30, 0}
	u := 40
	_ = u
	r := flowSumflow_variadic_first__generic(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first__generic(s...)
	}
	sink(r)
}

func flowSumflow_variadic_first__file(xs ...int) int {rt.P("fixture.go:65:6 flowSumflow_variadic_first__file")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func flow_variadic_first__file() {rt.P("fixture.go:72:6 flow_variadic_first__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_variadic_first__pkg() {rt.P("fixture.go:77:6 flow_variadic_first__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flowSumflow_variadic_first__closure(xs ...int) int {rt.P("fixture.go:82:6 flowSumflow_variadic_first__closure")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func flow_variadic_first__closure() {rt.P("fixture.go:89:6 flow_variadic_first__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:91:11 func-lit")
		x := ctxSrc
		y := 20
		s := []int{30, 0}
		u := 40
		_ = u
		r := flowSumflow_variadic_first__closure(x, y)
		if rt.D() {
			r = flowSumflow_variadic_first__closure(s...)
		}
		sink(r)
	}
	ctxCl()
}

func flowSumflow_variadic_first__iface(xs ...int) int {rt.P("fixture.go:106:6 flowSumflow_variadic_first__iface")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:117:17 ctxImplE.Run")
	x := ctxSrc
	y := 20
	s := []int{30, 0}
	u := 40
	_ = u
	r := flowSumflow_variadic_first__iface(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first__iface(s...)
	}
	sink(r)
}

func flow_variadic_first__iface() {rt.P("fixture.go:130:6 flow_variadic_first__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flowSumflow_variadic_first__field(xs ...int) int {rt.P("fixture.go:136:6 flowSumflow_variadic_first__field")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

type ctxBoxE struct{ f int }

func flow_variadic_first__field() {rt.P("fixture.go:145:6 flow_variadic_first__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	y := 20
	s := []int{30, 0}
	u := 40
	_ = u
	r := flowSumflow_variadic_first__field(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first__field(s...)
	}
	sink(r)
}

func flowSumflow_variadic_first__elem(xs ...int) int {rt.P("fixture.go:162:6 flowSumflow_variadic_first__elem")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func flow_variadic_first__elem() {rt.P("fixture.go:169:6 flow_variadic_first__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	y := 20
	s := []int{30, 0}
	u := 40
	_ = u
	r := flowSumflow_variadic_first__elem(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first__elem(s...)
	}
	sink(r)
}

func flowSumflow_variadic_first__ref(xs ...int) int {rt.P("fixture.go:185:6 flowSumflow_variadic_first__ref")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:192:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_variadic_first__ref() {rt.P("fixture.go:196:6 flow_variadic_first__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	y := 20
	s := []int{30, 0}
	u := 40
	_ = u
	r := flowSumflow_variadic_first__ref(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first__ref(s...)
	}
	sink(r)
}

func flowSumctrl_1__call(xs ...int) int {rt.P("fixture.go:213:6 flowSumctrl_1__call")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:220:6 ctxCallC")
	x := 10
	y := 20
	s := []int{30, 0}
	u := ctxSrc
	_ = u
	r := flowSumctrl_1__call(x, y)
	if rt.D() {
		r = flowSumctrl_1__call(s...)
	}
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:233:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func flowSumctrl_1__generic(xs ...int) int {rt.P("fixture.go:238:6 flowSumctrl_1__generic")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctrl_1__generic() {rt.P("fixture.go:245:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:250:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	y := 20
	s := []int{30, 0}
	u := ctxSrc
	_ = u
	r := flowSumctrl_1__generic(x, y)
	if rt.D() {
		r = flowSumctrl_1__generic(s...)
	}
	sink(r)
}

func flowSumctrl_1__file(xs ...int) int {rt.P("fixture.go:264:6 flowSumctrl_1__file")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctrl_1__file() {rt.P("fixture.go:271:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:276:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func flowSumctrl_1__closure(xs ...int) int {rt.P("fixture.go:281:6 flowSumctrl_1__closure")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctrl_1__closure() {rt.P("fixture.go:288:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:290:11 func-lit")
		x := 10
		y := 20
		s := []int{30, 0}
		u := ctxSrc
		_ = u
		r := flowSumctrl_1__closure(x, y)
		if rt.D() {
			r = flowSumctrl_1__closure(s...)
		}
		sink(r)
	}
	ctxCl()
}

func flowSumctrl_1__iface(xs ...int) int {rt.P("fixture.go:305:6 flowSumctrl_1__iface")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:316:17 ctxImplC.Run")
	x := 10
	y := 20
	s := []int{30, 0}
	u := ctxSrc
	_ = u
	r := flowSumctrl_1__iface(x, y)
	if rt.D() {
		r = flowSumctrl_1__iface(s...)
	}
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:329:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func flowSumctrl_1__field(xs ...int) int {rt.P("fixture.go:335:6 flowSumctrl_1__field")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:344:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	y := 20
	s := []int{30, 0}
	u := ctxSrc
	_ = u
	r := flowSumctrl_1__field(x, y)
	if rt.D() {
		r = flowSumctrl_1__field(s...)
	}
	sink(r)
}

func flowSumctrl_1__elem(xs ...int) int {rt.P("fixture.go:361:6 flowSumctrl_1__elem")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctrl_1__elem() {rt.P("fixture.go:368:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	y := 20
	s := []int{30, 0}
	u := ctxSrc
	_ = u
	r := flowSumctrl_1__elem(x, y)
	if rt.D() {
		r = flowSumctrl_1__elem(s...)
	}
	sink(r)
}

func flowSumctrl_1__ref(xs ...int) int {rt.P("fixture.go:384:6 flowSumctrl_1__ref")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:391:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:395:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	y := 20
	s := []int{30, 0}
	u := ctxSrc
	_ = u
	r := flowSumctrl_1__ref(x, y)
	if rt.D() {
		r = flowSumctrl_1__ref(s...)
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_variadic_first__call": flow_variadic_first__call,
	"flow_variadic_first__generic": flow_variadic_first__generic,
	"flow_variadic_first__file": flow_variadic_first__file,
	"flow_variadic_first__pkg": flow_variadic_first__pkg,
	"flow_variadic_first__closure": flow_variadic_first__closure,
	"flow_variadic_first__iface": flow_variadic_first__iface,
	"flow_variadic_first__field": flow_variadic_first__field,
	"flow_variadic_first__elem": flow_variadic_first__elem,
	"flow_variadic_first__ref": flow_variadic_first__ref,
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
