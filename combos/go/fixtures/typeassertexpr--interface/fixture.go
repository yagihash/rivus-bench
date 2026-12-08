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

type flowGetter_flow_assert_interface_string__call interface{ get() string }

type flowG_flow_assert_interface_string__call struct{ n string }

func (g flowG_flow_assert_interface_string__call) get() string {rt.P("fixture.go:432:51 flowG_flow_assert_interface_string__call.get")
	return g.n
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:436:6 ctxCallSE")
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = flowG_flow_assert_interface_string__call{n: x}
	s, ok := i.(flowGetter_flow_assert_interface_string__call)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

func flow_assert_interface_string__call() {rt.P("fixture.go:449:6 flow_assert_interface_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

type flowGetter_flow_assert_interface_string__generic interface{ get() string }

type flowG_flow_assert_interface_string__generic struct{ n string }

func (g flowG_flow_assert_interface_string__generic) get() string {rt.P("fixture.go:458:54 flowG_flow_assert_interface_string__generic.get")
	return g.n
}

func flow_assert_interface_string__generic() {rt.P("fixture.go:462:6 flow_assert_interface_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:467:6 ctxGenSE")
	ctxSrc := string(ctxP)
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = flowG_flow_assert_interface_string__generic{n: x}
	s, ok := i.(flowGetter_flow_assert_interface_string__generic)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

type flowGetter_flow_assert_interface_string__file interface{ get() string }

type flowG_flow_assert_interface_string__file struct{ n string }

func (g flowG_flow_assert_interface_string__file) get() string {rt.P("fixture.go:485:51 flowG_flow_assert_interface_string__file.get")
	return g.n
}

func flow_assert_interface_string__file() {rt.P("fixture.go:489:6 flow_assert_interface_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_assert_interface_string__pkg() {rt.P("fixture.go:494:6 flow_assert_interface_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

type flowGetter_flow_assert_interface_string__closure interface{ get() string }

type flowG_flow_assert_interface_string__closure struct{ n string }

func (g flowG_flow_assert_interface_string__closure) get() string {rt.P("fixture.go:503:54 flowG_flow_assert_interface_string__closure.get")
	return g.n
}

func flow_assert_interface_string__closure() {rt.P("fixture.go:507:6 flow_assert_interface_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:509:11 func-lit")
		x := ctxSrc
		u := "c20"
		_ = u
		var i any = flowG_flow_assert_interface_string__closure{n: x}
		s, ok := i.(flowGetter_flow_assert_interface_string__closure)
		r := "mark"
		if ok {
			r = s.get()
		}
		sinkString(r)
	}
	ctxCl()
}

type flowGetter_flow_assert_interface_string__iface interface{ get() string }

type flowG_flow_assert_interface_string__iface struct{ n string }

func (g flowG_flow_assert_interface_string__iface) get() string {rt.P("fixture.go:528:52 flowG_flow_assert_interface_string__iface.get")
	return g.n
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:536:18 ctxImplSE.Run")
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = flowG_flow_assert_interface_string__iface{n: x}
	s, ok := i.(flowGetter_flow_assert_interface_string__iface)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

func flow_assert_interface_string__iface() {rt.P("fixture.go:549:6 flow_assert_interface_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type flowGetter_flow_assert_interface_string__field interface{ get() string }

type flowG_flow_assert_interface_string__field struct{ n string }

func (g flowG_flow_assert_interface_string__field) get() string {rt.P("fixture.go:559:52 flowG_flow_assert_interface_string__field.get")
	return g.n
}

type ctxBoxSE struct{ f string }

func flow_assert_interface_string__field() {rt.P("fixture.go:565:6 flow_assert_interface_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = flowG_flow_assert_interface_string__field{n: x}
	s, ok := i.(flowGetter_flow_assert_interface_string__field)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

type flowGetter_flow_assert_interface_string__elem interface{ get() string }

type flowG_flow_assert_interface_string__elem struct{ n string }

func (g flowG_flow_assert_interface_string__elem) get() string {rt.P("fixture.go:586:51 flowG_flow_assert_interface_string__elem.get")
	return g.n
}

func flow_assert_interface_string__elem() {rt.P("fixture.go:590:6 flow_assert_interface_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = flowG_flow_assert_interface_string__elem{n: x}
	s, ok := i.(flowGetter_flow_assert_interface_string__elem)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

type flowGetter_flow_assert_interface_string__ref interface{ get() string }

type flowG_flow_assert_interface_string__ref struct{ n string }

func (g flowG_flow_assert_interface_string__ref) get() string {rt.P("fixture.go:610:50 flowG_flow_assert_interface_string__ref.get")
	return g.n
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:614:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_assert_interface_string__ref() {rt.P("fixture.go:618:6 flow_assert_interface_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := "c20"
	_ = u
	var i any = flowG_flow_assert_interface_string__ref{n: x}
	s, ok := i.(flowGetter_flow_assert_interface_string__ref)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

type flowGetter_ctrl_2__call interface{ get() string }

type flowG_ctrl_2__call struct{ n string }

func (g flowG_ctrl_2__call) get() string {rt.P("fixture.go:639:29 flowG_ctrl_2__call.get")
	return g.n
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:643:6 ctxCallSC")
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_2__call{n: x}
	s, ok := i.(flowGetter_ctrl_2__call)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:656:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

type flowGetter_ctrl_2__generic interface{ get() string }

type flowG_ctrl_2__generic struct{ n string }

func (g flowG_ctrl_2__generic) get() string {rt.P("fixture.go:665:32 flowG_ctrl_2__generic.get")
	return g.n
}

func ctrl_2__generic() {rt.P("fixture.go:669:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:674:6 ctxGenSC")
	ctxSrc := string(ctxP)
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_2__generic{n: x}
	s, ok := i.(flowGetter_ctrl_2__generic)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

type flowGetter_ctrl_2__file interface{ get() string }

type flowG_ctrl_2__file struct{ n string }

func (g flowG_ctrl_2__file) get() string {rt.P("fixture.go:692:29 flowG_ctrl_2__file.get")
	return g.n
}

func ctrl_2__file() {rt.P("fixture.go:696:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:701:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

type flowGetter_ctrl_2__closure interface{ get() string }

type flowG_ctrl_2__closure struct{ n string }

func (g flowG_ctrl_2__closure) get() string {rt.P("fixture.go:710:32 flowG_ctrl_2__closure.get")
	return g.n
}

func ctrl_2__closure() {rt.P("fixture.go:714:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:716:11 func-lit")
		x := "c10"
		u := ctxSrc
		_ = u
		var i any = flowG_ctrl_2__closure{n: x}
		s, ok := i.(flowGetter_ctrl_2__closure)
		r := "mark"
		if ok {
			r = s.get()
		}
		sinkString(r)
	}
	ctxCl()
}

type flowGetter_ctrl_2__iface interface{ get() string }

type flowG_ctrl_2__iface struct{ n string }

func (g flowG_ctrl_2__iface) get() string {rt.P("fixture.go:735:30 flowG_ctrl_2__iface.get")
	return g.n
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:743:18 ctxImplSC.Run")
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_2__iface{n: x}
	s, ok := i.(flowGetter_ctrl_2__iface)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:756:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type flowGetter_ctrl_2__field interface{ get() string }

type flowG_ctrl_2__field struct{ n string }

func (g flowG_ctrl_2__field) get() string {rt.P("fixture.go:766:30 flowG_ctrl_2__field.get")
	return g.n
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:772:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_2__field{n: x}
	s, ok := i.(flowGetter_ctrl_2__field)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

type flowGetter_ctrl_2__elem interface{ get() string }

type flowG_ctrl_2__elem struct{ n string }

func (g flowG_ctrl_2__elem) get() string {rt.P("fixture.go:793:29 flowG_ctrl_2__elem.get")
	return g.n
}

func ctrl_2__elem() {rt.P("fixture.go:797:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_2__elem{n: x}
	s, ok := i.(flowGetter_ctrl_2__elem)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
}

type flowGetter_ctrl_2__ref interface{ get() string }

type flowG_ctrl_2__ref struct{ n string }

func (g flowG_ctrl_2__ref) get() string {rt.P("fixture.go:817:28 flowG_ctrl_2__ref.get")
	return g.n
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:821:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:825:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := "c10"
	u := ctxSrc
	_ = u
	var i any = flowG_ctrl_2__ref{n: x}
	s, ok := i.(flowGetter_ctrl_2__ref)
	r := "mark"
	if ok {
		r = s.get()
	}
	sinkString(r)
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
	"flow_assert_interface_string__call": flow_assert_interface_string__call,
	"flow_assert_interface_string__generic": flow_assert_interface_string__generic,
	"flow_assert_interface_string__file": flow_assert_interface_string__file,
	"flow_assert_interface_string__pkg": flow_assert_interface_string__pkg,
	"flow_assert_interface_string__closure": flow_assert_interface_string__closure,
	"flow_assert_interface_string__iface": flow_assert_interface_string__iface,
	"flow_assert_interface_string__field": flow_assert_interface_string__field,
	"flow_assert_interface_string__elem": flow_assert_interface_string__elem,
	"flow_assert_interface_string__ref": flow_assert_interface_string__ref,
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
