package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/typeassertexpr--interface/carrier"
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

func ctxCallE(ctxSrc int) {rt.P("fixture.go:22:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__call{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__call)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

func flow_assert_interface__call() {rt.P("fixture.go:35:6 flow_assert_interface__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flowGetter_flow_assert_interface__generic interface{ get() int }

type flowG_flow_assert_interface__generic struct{ n int }

func (g flowG_flow_assert_interface__generic) get() int {rt.P("fixture.go:44:47 flowG_flow_assert_interface__generic.get")
	return g.n
}

func flow_assert_interface__generic() {rt.P("fixture.go:48:6 flow_assert_interface__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:53:6 ctxGenE")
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
	sink(r)
}

type flowGetter_flow_assert_interface__file interface{ get() int }

type flowG_flow_assert_interface__file struct{ n int }

func (g flowG_flow_assert_interface__file) get() int {rt.P("fixture.go:71:44 flowG_flow_assert_interface__file.get")
	return g.n
}

func flow_assert_interface__file() {rt.P("fixture.go:75:6 flow_assert_interface__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_assert_interface__pkg() {rt.P("fixture.go:80:6 flow_assert_interface__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

type flowGetter_flow_assert_interface__closure interface{ get() int }

type flowG_flow_assert_interface__closure struct{ n int }

func (g flowG_flow_assert_interface__closure) get() int {rt.P("fixture.go:89:47 flowG_flow_assert_interface__closure.get")
	return g.n
}

func flow_assert_interface__closure() {rt.P("fixture.go:93:6 flow_assert_interface__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:95:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		var i any = flowG_flow_assert_interface__closure{n: x}
		s, ok := i.(flowGetter_flow_assert_interface__closure)
		r := -5
		if ok {
			r = s.get()
		}
		sink(r)
	}
	ctxCl()
}

type flowGetter_flow_assert_interface__iface interface{ get() int }

type flowG_flow_assert_interface__iface struct{ n int }

func (g flowG_flow_assert_interface__iface) get() int {rt.P("fixture.go:114:45 flowG_flow_assert_interface__iface.get")
	return g.n
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:122:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__iface{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__iface)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

func flow_assert_interface__iface() {rt.P("fixture.go:135:6 flow_assert_interface__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flowGetter_flow_assert_interface__field interface{ get() int }

type flowG_flow_assert_interface__field struct{ n int }

func (g flowG_flow_assert_interface__field) get() int {rt.P("fixture.go:145:45 flowG_flow_assert_interface__field.get")
	return g.n
}

type ctxBoxE struct{ f int }

func flow_assert_interface__field() {rt.P("fixture.go:151:6 flow_assert_interface__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__field{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__field)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

type flowGetter_flow_assert_interface__elem interface{ get() int }

type flowG_flow_assert_interface__elem struct{ n int }

func (g flowG_flow_assert_interface__elem) get() int {rt.P("fixture.go:172:44 flowG_flow_assert_interface__elem.get")
	return g.n
}

func flow_assert_interface__elem() {rt.P("fixture.go:176:6 flow_assert_interface__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__elem{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__elem)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

type flowGetter_flow_assert_interface__ref interface{ get() int }

type flowG_flow_assert_interface__ref struct{ n int }

func (g flowG_flow_assert_interface__ref) get() int {rt.P("fixture.go:196:43 flowG_flow_assert_interface__ref.get")
	return g.n
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:200:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_assert_interface__ref() {rt.P("fixture.go:204:6 flow_assert_interface__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	var i any = flowG_flow_assert_interface__ref{n: x}
	s, ok := i.(flowGetter_flow_assert_interface__ref)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

type flowGetter_ctrl_1__call interface{ get() int }

type flowG_ctrl_1__call struct{ n int }

func (g flowG_ctrl_1__call) get() int {rt.P("fixture.go:225:29 flowG_ctrl_1__call.get")
	return g.n
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:229:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__call{n: x}
	s, ok := i.(flowGetter_ctrl_1__call)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:242:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type flowGetter_ctrl_1__generic interface{ get() int }

type flowG_ctrl_1__generic struct{ n int }

func (g flowG_ctrl_1__generic) get() int {rt.P("fixture.go:251:32 flowG_ctrl_1__generic.get")
	return g.n
}

func ctrl_1__generic() {rt.P("fixture.go:255:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:260:6 ctxGenC")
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
	sink(r)
}

type flowGetter_ctrl_1__file interface{ get() int }

type flowG_ctrl_1__file struct{ n int }

func (g flowG_ctrl_1__file) get() int {rt.P("fixture.go:278:29 flowG_ctrl_1__file.get")
	return g.n
}

func ctrl_1__file() {rt.P("fixture.go:282:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:287:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

type flowGetter_ctrl_1__closure interface{ get() int }

type flowG_ctrl_1__closure struct{ n int }

func (g flowG_ctrl_1__closure) get() int {rt.P("fixture.go:296:32 flowG_ctrl_1__closure.get")
	return g.n
}

func ctrl_1__closure() {rt.P("fixture.go:300:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:302:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		var i any = flowG_ctrl_1__closure{n: x}
		s, ok := i.(flowGetter_ctrl_1__closure)
		r := -5
		if ok {
			r = s.get()
		}
		sink(r)
	}
	ctxCl()
}

type flowGetter_ctrl_1__iface interface{ get() int }

type flowG_ctrl_1__iface struct{ n int }

func (g flowG_ctrl_1__iface) get() int {rt.P("fixture.go:321:30 flowG_ctrl_1__iface.get")
	return g.n
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:329:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__iface{n: x}
	s, ok := i.(flowGetter_ctrl_1__iface)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:342:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type flowGetter_ctrl_1__field interface{ get() int }

type flowG_ctrl_1__field struct{ n int }

func (g flowG_ctrl_1__field) get() int {rt.P("fixture.go:352:30 flowG_ctrl_1__field.get")
	return g.n
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:358:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__field{n: x}
	s, ok := i.(flowGetter_ctrl_1__field)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

type flowGetter_ctrl_1__elem interface{ get() int }

type flowG_ctrl_1__elem struct{ n int }

func (g flowG_ctrl_1__elem) get() int {rt.P("fixture.go:379:29 flowG_ctrl_1__elem.get")
	return g.n
}

func ctrl_1__elem() {rt.P("fixture.go:383:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__elem{n: x}
	s, ok := i.(flowGetter_ctrl_1__elem)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
}

type flowGetter_ctrl_1__ref interface{ get() int }

type flowG_ctrl_1__ref struct{ n int }

func (g flowG_ctrl_1__ref) get() int {rt.P("fixture.go:403:28 flowG_ctrl_1__ref.get")
	return g.n
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:407:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:411:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_1__ref{n: x}
	s, ok := i.(flowGetter_ctrl_1__ref)
	r := -5
	if ok {
		r = s.get()
	}
	sink(r)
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
