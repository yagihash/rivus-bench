package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowGetter_flow_assert_interface__call interface{ get() int }

type flowG_flow_assert_interface__call struct{ n int }

func (g flowG_flow_assert_interface__call) get() int {rt.P("fixture.go:17:44 flowG_flow_assert_interface__call.get")
	return g.n
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:21:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__call{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__call)
	r := -5
	if ok {
		r = s.get()
	}
	return r
}

func flow_assert_interface__call() {rt.P("fixture.go:34:6 flow_assert_interface__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

type flowGetter_flow_assert_interface__generic interface{ get() int }

type flowG_flow_assert_interface__generic struct{ n int }

func (g flowG_flow_assert_interface__generic) get() int {rt.P("fixture.go:44:47 flowG_flow_assert_interface__generic.get")
	return g.n
}

func flow_assert_interface__generic() {rt.P("fixture.go:48:6 flow_assert_interface__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:54:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__generic{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__generic)
	r := -5
	if ok {
		r = s.get()
	}
	return r
}

type flowGetter_flow_assert_interface__closure interface{ get() int }

type flowG_flow_assert_interface__closure struct{ n int }

func (g flowG_flow_assert_interface__closure) get() int {rt.P("fixture.go:72:47 flowG_flow_assert_interface__closure.get")
	return g.n
}

func flow_assert_interface__closure() {rt.P("fixture.go:76:6 flow_assert_interface__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:78:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		var i any = flowG_flow_assert_interface__closure{n: x}
		s, ok := i.(flowGetter_flow_assert_interface__closure)
		r := -5
		if ok {
			r = s.get()
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowGetter_flow_assert_interface__iface interface{ get() int }

type flowG_flow_assert_interface__iface struct{ n int }

func (g flowG_flow_assert_interface__iface) get() int {rt.P("fixture.go:98:45 flowG_flow_assert_interface__iface.get")
	return g.n
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:106:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__iface{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__iface)
	r := -5
	if ok {
		r = s.get()
	}
	return r
}

func flow_assert_interface__iface() {rt.P("fixture.go:119:6 flow_assert_interface__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowGetter_flow_assert_interface__field interface{ get() int }

type flowG_flow_assert_interface__field struct{ n int }

func (g flowG_flow_assert_interface__field) get() int {rt.P("fixture.go:130:45 flowG_flow_assert_interface__field.get")
	return g.n
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:136:22 ctxBoxE.Run")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__field{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__field)
	r := -5
	if ok {
		r = s.get()
	}
	ctxB.f = r
}

func flow_assert_interface__field() {rt.P("fixture.go:149:6 flow_assert_interface__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowGetter_flow_assert_interface__elem interface{ get() int }

type flowG_flow_assert_interface__elem struct{ n int }

func (g flowG_flow_assert_interface__elem) get() int {rt.P("fixture.go:161:44 flowG_flow_assert_interface__elem.get")
	return g.n
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:165:6 ctxElemE")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__elem{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__elem)
	r := -5
	if ok {
		r = s.get()
	}
	return []int{r}
}

func flow_assert_interface__elem() {rt.P("fixture.go:178:6 flow_assert_interface__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowGetter_flow_assert_interface__ref interface{ get() int }

type flowG_flow_assert_interface__ref struct{ n int }

func (g flowG_flow_assert_interface__ref) get() int {rt.P("fixture.go:189:43 flowG_flow_assert_interface__ref.get")
	return g.n
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:193:6 ctxOutE")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__ref{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__ref)
	r := -5
	if ok {
		r = s.get()
	}
	*ctxO = r
}

func flow_assert_interface__ref() {rt.P("fixture.go:206:6 flow_assert_interface__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowGetter_ctrl_1__call interface{ get() int }

type flowG_ctrl_1__call struct{ n int }

func (g flowG_ctrl_1__call) get() int {rt.P("fixture.go:218:29 flowG_ctrl_1__call.get")
	return g.n
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:222:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__call{n: x}
	s, ok := i.(flowGetter_ctrl_1__call)
	r := -5
	if ok {
		r = s.get()
	}
	return r
}

func ctrl_1__call() {rt.P("fixture.go:235:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type flowGetter_ctrl_1__generic interface{ get() int }

type flowG_ctrl_1__generic struct{ n int }

func (g flowG_ctrl_1__generic) get() int {rt.P("fixture.go:245:32 flowG_ctrl_1__generic.get")
	return g.n
}

func ctrl_1__generic() {rt.P("fixture.go:249:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:255:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__generic{n: x}
	s, ok := i.(flowGetter_ctrl_1__generic)
	r := -5
	if ok {
		r = s.get()
	}
	return r
}

type flowGetter_ctrl_1__closure interface{ get() int }

type flowG_ctrl_1__closure struct{ n int }

func (g flowG_ctrl_1__closure) get() int {rt.P("fixture.go:273:32 flowG_ctrl_1__closure.get")
	return g.n
}

func ctrl_1__closure() {rt.P("fixture.go:277:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:279:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		var i any = flowG_ctrl_1__closure{n: x}
		s, ok := i.(flowGetter_ctrl_1__closure)
		r := -5
		if ok {
			r = s.get()
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flowGetter_ctrl_1__iface interface{ get() int }

type flowG_ctrl_1__iface struct{ n int }

func (g flowG_ctrl_1__iface) get() int {rt.P("fixture.go:299:30 flowG_ctrl_1__iface.get")
	return g.n
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:307:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__iface{n: x}
	s, ok := i.(flowGetter_ctrl_1__iface)
	r := -5
	if ok {
		r = s.get()
	}
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:320:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowGetter_ctrl_1__field interface{ get() int }

type flowG_ctrl_1__field struct{ n int }

func (g flowG_ctrl_1__field) get() int {rt.P("fixture.go:331:30 flowG_ctrl_1__field.get")
	return g.n
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:337:22 ctxBoxC.Run")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__field{n: x}
	s, ok := i.(flowGetter_ctrl_1__field)
	r := -5
	if ok {
		r = s.get()
	}
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:350:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowGetter_ctrl_1__elem interface{ get() int }

type flowG_ctrl_1__elem struct{ n int }

func (g flowG_ctrl_1__elem) get() int {rt.P("fixture.go:362:29 flowG_ctrl_1__elem.get")
	return g.n
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:366:6 ctxElemC")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__elem{n: x}
	s, ok := i.(flowGetter_ctrl_1__elem)
	r := -5
	if ok {
		r = s.get()
	}
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:379:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowGetter_ctrl_1__ref interface{ get() int }

type flowG_ctrl_1__ref struct{ n int }

func (g flowG_ctrl_1__ref) get() int {rt.P("fixture.go:390:28 flowG_ctrl_1__ref.get")
	return g.n
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:394:6 ctxOutC")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__ref{n: x}
	s, ok := i.(flowGetter_ctrl_1__ref)
	r := -5
	if ok {
		r = s.get()
	}
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:407:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_assert_interface__call": flow_assert_interface__call,
	"flow_assert_interface__generic": flow_assert_interface__generic,
	"flow_assert_interface__closure": flow_assert_interface__closure,
	"flow_assert_interface__iface": flow_assert_interface__iface,
	"flow_assert_interface__field": flow_assert_interface__field,
	"flow_assert_interface__elem": flow_assert_interface__elem,
	"flow_assert_interface__ref": flow_assert_interface__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
