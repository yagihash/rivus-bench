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

func ctxCallE(ctxSrc int) {rt.P("fixture.go:21:6 ctxCallE")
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

func flow_assert_interface__call() {rt.P("fixture.go:34:6 flow_assert_interface__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flowGetter_flow_assert_interface__generic interface{ get() int }

type flowG_flow_assert_interface__generic struct{ n int }

func (g flowG_flow_assert_interface__generic) get() int {rt.P("fixture.go:43:47 flowG_flow_assert_interface__generic.get")
	return g.n
}

func flow_assert_interface__generic() {rt.P("fixture.go:47:6 flow_assert_interface__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:52:6 ctxGenE")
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

type flowGetter_flow_assert_interface__closure interface{ get() int }

type flowG_flow_assert_interface__closure struct{ n int }

func (g flowG_flow_assert_interface__closure) get() int {rt.P("fixture.go:70:47 flowG_flow_assert_interface__closure.get")
	return g.n
}

func flow_assert_interface__closure() {rt.P("fixture.go:74:6 flow_assert_interface__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:76:11 func-lit")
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

func (g flowG_flow_assert_interface__iface) get() int {rt.P("fixture.go:95:45 flowG_flow_assert_interface__iface.get")
	return g.n
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:103:17 ctxImplE.Run")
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

func flow_assert_interface__iface() {rt.P("fixture.go:116:6 flow_assert_interface__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flowGetter_flow_assert_interface__field interface{ get() int }

type flowG_flow_assert_interface__field struct{ n int }

func (g flowG_flow_assert_interface__field) get() int {rt.P("fixture.go:126:45 flowG_flow_assert_interface__field.get")
	return g.n
}

type ctxBoxE struct{ f int }

func flow_assert_interface__field() {rt.P("fixture.go:132:6 flow_assert_interface__field")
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

func (g flowG_flow_assert_interface__elem) get() int {rt.P("fixture.go:153:44 flowG_flow_assert_interface__elem.get")
	return g.n
}

func flow_assert_interface__elem() {rt.P("fixture.go:157:6 flow_assert_interface__elem")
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

func (g flowG_flow_assert_interface__ref) get() int {rt.P("fixture.go:177:43 flowG_flow_assert_interface__ref.get")
	return g.n
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:181:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_assert_interface__ref() {rt.P("fixture.go:185:6 flow_assert_interface__ref")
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

func (g flowG_ctrl_1__call) get() int {rt.P("fixture.go:206:29 flowG_ctrl_1__call.get")
	return g.n
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:210:6 ctxCallC")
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

func ctrl_1__call() {rt.P("fixture.go:223:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type flowGetter_ctrl_1__generic interface{ get() int }

type flowG_ctrl_1__generic struct{ n int }

func (g flowG_ctrl_1__generic) get() int {rt.P("fixture.go:232:32 flowG_ctrl_1__generic.get")
	return g.n
}

func ctrl_1__generic() {rt.P("fixture.go:236:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:241:6 ctxGenC")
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

type flowGetter_ctrl_1__closure interface{ get() int }

type flowG_ctrl_1__closure struct{ n int }

func (g flowG_ctrl_1__closure) get() int {rt.P("fixture.go:259:32 flowG_ctrl_1__closure.get")
	return g.n
}

func ctrl_1__closure() {rt.P("fixture.go:263:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:265:11 func-lit")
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

func (g flowG_ctrl_1__iface) get() int {rt.P("fixture.go:284:30 flowG_ctrl_1__iface.get")
	return g.n
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:292:17 ctxImplC.Run")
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

func ctrl_1__iface() {rt.P("fixture.go:305:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type flowGetter_ctrl_1__field interface{ get() int }

type flowG_ctrl_1__field struct{ n int }

func (g flowG_ctrl_1__field) get() int {rt.P("fixture.go:315:30 flowG_ctrl_1__field.get")
	return g.n
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:321:6 ctrl_1__field")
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

func (g flowG_ctrl_1__elem) get() int {rt.P("fixture.go:342:29 flowG_ctrl_1__elem.get")
	return g.n
}

func ctrl_1__elem() {rt.P("fixture.go:346:6 ctrl_1__elem")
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

func (g flowG_ctrl_1__ref) get() int {rt.P("fixture.go:366:28 flowG_ctrl_1__ref.get")
	return g.n
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:370:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:374:6 ctrl_1__ref")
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
