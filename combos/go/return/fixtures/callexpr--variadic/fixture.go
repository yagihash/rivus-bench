package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowSumflow_variadic_first__call(xs ...int) int {rt.P("fixture.go:13:6 flowSumflow_variadic_first__call")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:20:6 ctxCallE")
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

func flow_variadic_first__call() {rt.P("fixture.go:33:6 flow_variadic_first__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flowSumflow_variadic_first__generic(xs ...int) int {rt.P("fixture.go:39:6 flowSumflow_variadic_first__generic")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func flow_variadic_first__generic() {rt.P("fixture.go:46:6 flow_variadic_first__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:52:6 ctxGenE")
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

func flowSumflow_variadic_first__closure(xs ...int) int {rt.P("fixture.go:66:6 flowSumflow_variadic_first__closure")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func flow_variadic_first__closure() {rt.P("fixture.go:73:6 flow_variadic_first__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:75:11 func-lit")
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

func flowSumflow_variadic_first__iface(xs ...int) int {rt.P("fixture.go:91:6 flowSumflow_variadic_first__iface")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:102:17 ctxImplE.Run")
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

func flow_variadic_first__iface() {rt.P("fixture.go:115:6 flow_variadic_first__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowSumflow_variadic_first__field(xs ...int) int {rt.P("fixture.go:122:6 flowSumflow_variadic_first__field")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:131:22 ctxBoxE.Run")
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

func flow_variadic_first__field() {rt.P("fixture.go:144:6 flow_variadic_first__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowSumflow_variadic_first__elem(xs ...int) int {rt.P("fixture.go:152:6 flowSumflow_variadic_first__elem")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:159:6 ctxElemE")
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

func flow_variadic_first__elem() {rt.P("fixture.go:172:6 flow_variadic_first__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowSumflow_variadic_first__ref(xs ...int) int {rt.P("fixture.go:179:6 flowSumflow_variadic_first__ref")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:186:6 ctxOutE")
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

func flow_variadic_first__ref() {rt.P("fixture.go:199:6 flow_variadic_first__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func flowSumctrl_1__call(xs ...int) int {rt.P("fixture.go:207:6 flowSumctrl_1__call")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:214:6 ctxCallC")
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

func ctrl_1__call() {rt.P("fixture.go:227:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func flowSumctrl_1__generic(xs ...int) int {rt.P("fixture.go:233:6 flowSumctrl_1__generic")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctrl_1__generic() {rt.P("fixture.go:240:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:246:6 ctxGenC")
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

func flowSumctrl_1__closure(xs ...int) int {rt.P("fixture.go:260:6 flowSumctrl_1__closure")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctrl_1__closure() {rt.P("fixture.go:267:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:269:11 func-lit")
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

func flowSumctrl_1__iface(xs ...int) int {rt.P("fixture.go:285:6 flowSumctrl_1__iface")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:296:17 ctxImplC.Run")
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

func ctrl_1__iface() {rt.P("fixture.go:309:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

func flowSumctrl_1__field(xs ...int) int {rt.P("fixture.go:316:6 flowSumctrl_1__field")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:325:22 ctxBoxC.Run")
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

func ctrl_1__field() {rt.P("fixture.go:338:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func flowSumctrl_1__elem(xs ...int) int {rt.P("fixture.go:346:6 flowSumctrl_1__elem")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:353:6 ctxElemC")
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

func ctrl_1__elem() {rt.P("fixture.go:366:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func flowSumctrl_1__ref(xs ...int) int {rt.P("fixture.go:373:6 flowSumctrl_1__ref")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:380:6 ctxOutC")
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

func ctrl_1__ref() {rt.P("fixture.go:393:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_variadic_first__call": flow_variadic_first__call,
	"flow_variadic_first__generic": flow_variadic_first__generic,
	"flow_variadic_first__closure": flow_variadic_first__closure,
	"flow_variadic_first__iface": flow_variadic_first__iface,
	"flow_variadic_first__field": flow_variadic_first__field,
	"flow_variadic_first__elem": flow_variadic_first__elem,
	"flow_variadic_first__ref": flow_variadic_first__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
