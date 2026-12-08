package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/typeassertexpr--interface/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowGetter_flow_assert_interface__call interface{ get() int }

type flowG_flow_assert_interface__call struct{ n int }

func (g flowG_flow_assert_interface__call) get() int {rt.P("fixture.go:18:44 flowG_flow_assert_interface__call.get")
	return g.n
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:22:6 ctxCallE")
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

func flow_assert_interface__call() {rt.P("fixture.go:35:6 flow_assert_interface__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

type flowGetter_flow_assert_interface__generic interface{ get() int }

type flowG_flow_assert_interface__generic struct{ n int }

func (g flowG_flow_assert_interface__generic) get() int {rt.P("fixture.go:45:47 flowG_flow_assert_interface__generic.get")
	return g.n
}

func flow_assert_interface__generic() {rt.P("fixture.go:49:6 flow_assert_interface__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:55:6 ctxGenE")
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

type flowGetter_flow_assert_interface__file interface{ get() int }

type flowG_flow_assert_interface__file struct{ n int }

func (g flowG_flow_assert_interface__file) get() int {rt.P("fixture.go:73:44 flowG_flow_assert_interface__file.get")
	return g.n
}

func flow_assert_interface__file() {rt.P("fixture.go:77:6 flow_assert_interface__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_assert_interface__pkg() {rt.P("fixture.go:83:6 flow_assert_interface__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

type flowGetter_flow_assert_interface__closure interface{ get() int }

type flowG_flow_assert_interface__closure struct{ n int }

func (g flowG_flow_assert_interface__closure) get() int {rt.P("fixture.go:93:47 flowG_flow_assert_interface__closure.get")
	return g.n
}

func flow_assert_interface__closure() {rt.P("fixture.go:97:6 flow_assert_interface__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:99:11 func-lit")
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

func (g flowG_flow_assert_interface__iface) get() int {rt.P("fixture.go:119:45 flowG_flow_assert_interface__iface.get")
	return g.n
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:127:17 ctxImplE.Run")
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

func flow_assert_interface__iface() {rt.P("fixture.go:140:6 flow_assert_interface__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowGetter_flow_assert_interface__field interface{ get() int }

type flowG_flow_assert_interface__field struct{ n int }

func (g flowG_flow_assert_interface__field) get() int {rt.P("fixture.go:151:45 flowG_flow_assert_interface__field.get")
	return g.n
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:157:22 ctxBoxE.Run")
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

func flow_assert_interface__field() {rt.P("fixture.go:170:6 flow_assert_interface__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowGetter_flow_assert_interface__elem interface{ get() int }

type flowG_flow_assert_interface__elem struct{ n int }

func (g flowG_flow_assert_interface__elem) get() int {rt.P("fixture.go:182:44 flowG_flow_assert_interface__elem.get")
	return g.n
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:186:6 ctxElemE")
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

func flow_assert_interface__elem() {rt.P("fixture.go:199:6 flow_assert_interface__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowGetter_flow_assert_interface__ref interface{ get() int }

type flowG_flow_assert_interface__ref struct{ n int }

func (g flowG_flow_assert_interface__ref) get() int {rt.P("fixture.go:210:43 flowG_flow_assert_interface__ref.get")
	return g.n
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:214:6 ctxOutE")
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

func flow_assert_interface__ref() {rt.P("fixture.go:227:6 flow_assert_interface__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type flowGetter_ctrl_1__call interface{ get() int }

type flowG_ctrl_1__call struct{ n int }

func (g flowG_ctrl_1__call) get() int {rt.P("fixture.go:239:29 flowG_ctrl_1__call.get")
	return g.n
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:243:6 ctxCallC")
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

func ctrl_1__call() {rt.P("fixture.go:256:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type flowGetter_ctrl_1__generic interface{ get() int }

type flowG_ctrl_1__generic struct{ n int }

func (g flowG_ctrl_1__generic) get() int {rt.P("fixture.go:266:32 flowG_ctrl_1__generic.get")
	return g.n
}

func ctrl_1__generic() {rt.P("fixture.go:270:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:276:6 ctxGenC")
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

type flowGetter_ctrl_1__file interface{ get() int }

type flowG_ctrl_1__file struct{ n int }

func (g flowG_ctrl_1__file) get() int {rt.P("fixture.go:294:29 flowG_ctrl_1__file.get")
	return g.n
}

func ctrl_1__file() {rt.P("fixture.go:298:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:304:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

type flowGetter_ctrl_1__closure interface{ get() int }

type flowG_ctrl_1__closure struct{ n int }

func (g flowG_ctrl_1__closure) get() int {rt.P("fixture.go:314:32 flowG_ctrl_1__closure.get")
	return g.n
}

func ctrl_1__closure() {rt.P("fixture.go:318:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:320:11 func-lit")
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

func (g flowG_ctrl_1__iface) get() int {rt.P("fixture.go:340:30 flowG_ctrl_1__iface.get")
	return g.n
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:348:17 ctxImplC.Run")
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

func ctrl_1__iface() {rt.P("fixture.go:361:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flowGetter_ctrl_1__field interface{ get() int }

type flowG_ctrl_1__field struct{ n int }

func (g flowG_ctrl_1__field) get() int {rt.P("fixture.go:372:30 flowG_ctrl_1__field.get")
	return g.n
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:378:22 ctxBoxC.Run")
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

func ctrl_1__field() {rt.P("fixture.go:391:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flowGetter_ctrl_1__elem interface{ get() int }

type flowG_ctrl_1__elem struct{ n int }

func (g flowG_ctrl_1__elem) get() int {rt.P("fixture.go:403:29 flowG_ctrl_1__elem.get")
	return g.n
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:407:6 ctxElemC")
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

func ctrl_1__elem() {rt.P("fixture.go:420:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flowGetter_ctrl_1__ref interface{ get() int }

type flowG_ctrl_1__ref struct{ n int }

func (g flowG_ctrl_1__ref) get() int {rt.P("fixture.go:431:28 flowG_ctrl_1__ref.get")
	return g.n
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:435:6 ctxOutC")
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

func ctrl_1__ref() {rt.P("fixture.go:448:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_assert_interface__call": flow_assert_interface__call,
	"flow_assert_interface__generic": flow_assert_interface__generic,
	"flow_assert_interface__file": flow_assert_interface__file,
	"flow_assert_interface__pkg": flow_assert_interface__pkg,
	"flow_assert_interface__closure": flow_assert_interface__closure,
	"flow_assert_interface__iface": flow_assert_interface__iface,
	"flow_assert_interface__field": flow_assert_interface__field,
	"flow_assert_interface__elem": flow_assert_interface__elem,
	"flow_assert_interface__ref": flow_assert_interface__ref,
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
