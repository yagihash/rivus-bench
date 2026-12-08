package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/callexpr--variadic/carrier"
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

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:21:6 ctxCallE")
	x := ctxSrc
	y := 20
	s := []int{30, 0}
	u := 40
	_ = u
	r := flowSumflow_variadic_first__call(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first__call(s...)
	}
	return r
}

func flow_variadic_first__call() {rt.P("fixture.go:34:6 flow_variadic_first__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flowSumflow_variadic_first__generic(xs ...int) int {rt.P("fixture.go:40:6 flowSumflow_variadic_first__generic")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func flow_variadic_first__generic() {rt.P("fixture.go:47:6 flow_variadic_first__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:53:6 ctxGenE")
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
	return r
}

func flowSumflow_variadic_first__file(xs ...int) int {rt.P("fixture.go:67:6 flowSumflow_variadic_first__file")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func flow_variadic_first__file() {rt.P("fixture.go:74:6 flow_variadic_first__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_variadic_first__pkg() {rt.P("fixture.go:80:6 flow_variadic_first__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flowSumflow_variadic_first__closure(xs ...int) int {rt.P("fixture.go:86:6 flowSumflow_variadic_first__closure")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func flow_variadic_first__closure() {rt.P("fixture.go:93:6 flow_variadic_first__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:95:11 func-lit")
		x := ctxSrc
		y := 20
		s := []int{30, 0}
		u := 40
		_ = u
		r := flowSumflow_variadic_first__closure(x, y)
		if rt.D() {
			r = flowSumflow_variadic_first__closure(s...)
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flowSumflow_variadic_first__iface(xs ...int) int {rt.P("fixture.go:111:6 flowSumflow_variadic_first__iface")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:122:17 ctxImplE.Run")
	x := ctxSrc
	y := 20
	s := []int{30, 0}
	u := 40
	_ = u
	r := flowSumflow_variadic_first__iface(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first__iface(s...)
	}
	return r
}

func flow_variadic_first__iface() {rt.P("fixture.go:135:6 flow_variadic_first__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowSumflow_variadic_first__field(xs ...int) int {rt.P("fixture.go:142:6 flowSumflow_variadic_first__field")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:151:22 ctxBoxE.Run")
	x := ctxSrc
	y := 20
	s := []int{30, 0}
	u := 40
	_ = u
	r := flowSumflow_variadic_first__field(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first__field(s...)
	}
	ctxB.f = r
}

func flow_variadic_first__field() {rt.P("fixture.go:164:6 flow_variadic_first__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowSumflow_variadic_first__elem(xs ...int) int {rt.P("fixture.go:172:6 flowSumflow_variadic_first__elem")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:179:6 ctxElemE")
	x := ctxSrc
	y := 20
	s := []int{30, 0}
	u := 40
	_ = u
	r := flowSumflow_variadic_first__elem(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first__elem(s...)
	}
	return []int{r}
}

func flow_variadic_first__elem() {rt.P("fixture.go:192:6 flow_variadic_first__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowSumflow_variadic_first__ref(xs ...int) int {rt.P("fixture.go:199:6 flowSumflow_variadic_first__ref")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:206:6 ctxOutE")
	x := ctxSrc
	y := 20
	s := []int{30, 0}
	u := 40
	_ = u
	r := flowSumflow_variadic_first__ref(x, y)
	if rt.D() {
		r = flowSumflow_variadic_first__ref(s...)
	}
	*ctxO = r
}

func flow_variadic_first__ref() {rt.P("fixture.go:219:6 flow_variadic_first__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func flowSumctrl_1__call(xs ...int) int {rt.P("fixture.go:227:6 flowSumctrl_1__call")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:234:6 ctxCallC")
	x := 10
	y := 20
	s := []int{30, 0}
	u := ctxSrc
	_ = u
	r := flowSumctrl_1__call(x, y)
	if rt.D() {
		r = flowSumctrl_1__call(s...)
	}
	return r
}

func ctrl_1__call() {rt.P("fixture.go:247:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func flowSumctrl_1__generic(xs ...int) int {rt.P("fixture.go:253:6 flowSumctrl_1__generic")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctrl_1__generic() {rt.P("fixture.go:260:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:266:6 ctxGenC")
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
	return r
}

func flowSumctrl_1__file(xs ...int) int {rt.P("fixture.go:280:6 flowSumctrl_1__file")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctrl_1__file() {rt.P("fixture.go:287:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:293:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func flowSumctrl_1__closure(xs ...int) int {rt.P("fixture.go:299:6 flowSumctrl_1__closure")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctrl_1__closure() {rt.P("fixture.go:306:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:308:11 func-lit")
		x := 10
		y := 20
		s := []int{30, 0}
		u := ctxSrc
		_ = u
		r := flowSumctrl_1__closure(x, y)
		if rt.D() {
			r = flowSumctrl_1__closure(s...)
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

func flowSumctrl_1__iface(xs ...int) int {rt.P("fixture.go:324:6 flowSumctrl_1__iface")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:335:17 ctxImplC.Run")
	x := 10
	y := 20
	s := []int{30, 0}
	u := ctxSrc
	_ = u
	r := flowSumctrl_1__iface(x, y)
	if rt.D() {
		r = flowSumctrl_1__iface(s...)
	}
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:348:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowSumctrl_1__field(xs ...int) int {rt.P("fixture.go:355:6 flowSumctrl_1__field")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:364:22 ctxBoxC.Run")
	x := 10
	y := 20
	s := []int{30, 0}
	u := ctxSrc
	_ = u
	r := flowSumctrl_1__field(x, y)
	if rt.D() {
		r = flowSumctrl_1__field(s...)
	}
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:377:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowSumctrl_1__elem(xs ...int) int {rt.P("fixture.go:385:6 flowSumctrl_1__elem")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:392:6 ctxElemC")
	x := 10
	y := 20
	s := []int{30, 0}
	u := ctxSrc
	_ = u
	r := flowSumctrl_1__elem(x, y)
	if rt.D() {
		r = flowSumctrl_1__elem(s...)
	}
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:405:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowSumctrl_1__ref(xs ...int) int {rt.P("fixture.go:412:6 flowSumctrl_1__ref")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:419:6 ctxOutC")
	x := 10
	y := 20
	s := []int{30, 0}
	u := ctxSrc
	_ = u
	r := flowSumctrl_1__ref(x, y)
	if rt.D() {
		r = flowSumctrl_1__ref(s...)
	}
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:432:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
