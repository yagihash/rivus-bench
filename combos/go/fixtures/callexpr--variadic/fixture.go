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

func ctxCallE(ctxSrc int) {rt.P("fixture.go:20:6 ctxCallE")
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

func flow_variadic_first__call() {rt.P("fixture.go:33:6 flow_variadic_first__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flowSumflow_variadic_first__generic(xs ...int) int {rt.P("fixture.go:38:6 flowSumflow_variadic_first__generic")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func flow_variadic_first__generic() {rt.P("fixture.go:45:6 flow_variadic_first__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:50:6 ctxGenE")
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

func flowSumflow_variadic_first__closure(xs ...int) int {rt.P("fixture.go:64:6 flowSumflow_variadic_first__closure")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func flow_variadic_first__closure() {rt.P("fixture.go:71:6 flow_variadic_first__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:73:11 func-lit")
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

func flowSumflow_variadic_first__iface(xs ...int) int {rt.P("fixture.go:88:6 flowSumflow_variadic_first__iface")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:99:17 ctxImplE.Run")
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

func flow_variadic_first__iface() {rt.P("fixture.go:112:6 flow_variadic_first__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flowSumflow_variadic_first__field(xs ...int) int {rt.P("fixture.go:118:6 flowSumflow_variadic_first__field")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

type ctxBoxE struct{ f int }

func flow_variadic_first__field() {rt.P("fixture.go:127:6 flow_variadic_first__field")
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

func flowSumflow_variadic_first__elem(xs ...int) int {rt.P("fixture.go:144:6 flowSumflow_variadic_first__elem")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func flow_variadic_first__elem() {rt.P("fixture.go:151:6 flow_variadic_first__elem")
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

func flowSumflow_variadic_first__ref(xs ...int) int {rt.P("fixture.go:167:6 flowSumflow_variadic_first__ref")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:174:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_variadic_first__ref() {rt.P("fixture.go:178:6 flow_variadic_first__ref")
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

func flowSumctrl_1__call(xs ...int) int {rt.P("fixture.go:195:6 flowSumctrl_1__call")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:202:6 ctxCallC")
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

func ctrl_1__call() {rt.P("fixture.go:215:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func flowSumctrl_1__generic(xs ...int) int {rt.P("fixture.go:220:6 flowSumctrl_1__generic")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctrl_1__generic() {rt.P("fixture.go:227:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:232:6 ctxGenC")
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

func flowSumctrl_1__closure(xs ...int) int {rt.P("fixture.go:246:6 flowSumctrl_1__closure")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctrl_1__closure() {rt.P("fixture.go:253:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:255:11 func-lit")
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

func flowSumctrl_1__iface(xs ...int) int {rt.P("fixture.go:270:6 flowSumctrl_1__iface")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:281:17 ctxImplC.Run")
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

func ctrl_1__iface() {rt.P("fixture.go:294:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func flowSumctrl_1__field(xs ...int) int {rt.P("fixture.go:300:6 flowSumctrl_1__field")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:309:6 ctrl_1__field")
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

func flowSumctrl_1__elem(xs ...int) int {rt.P("fixture.go:326:6 flowSumctrl_1__elem")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctrl_1__elem() {rt.P("fixture.go:333:6 ctrl_1__elem")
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

func flowSumctrl_1__ref(xs ...int) int {rt.P("fixture.go:349:6 flowSumctrl_1__ref")
	if rt.D() {
		return xs[1]
	}
	return xs[0]
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:356:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:360:6 ctrl_1__ref")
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
