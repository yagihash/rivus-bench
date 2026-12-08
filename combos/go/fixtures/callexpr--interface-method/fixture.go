package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/callexpr--interface-method/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flowAdderflow_iface_receiver__call interface{ add(n int) int }

type flowImplflow_iface_receiver__call struct{ base int }

func (a flowImplflow_iface_receiver__call) add(n int) int {rt.P("fixture.go:18:44 flowImplflow_iface_receiver__call.add")
	return a.base + n
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:22:6 ctxCallE")
	var s flowAdderflow_iface_receiver__call = flowImplflow_iface_receiver__call{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

func flow_iface_receiver__call() {rt.P("fixture.go:31:6 flow_iface_receiver__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flowAdderflow_iface_receiver__generic interface{ add(n int) int }

type flowImplflow_iface_receiver__generic struct{ base int }

func (a flowImplflow_iface_receiver__generic) add(n int) int {rt.P("fixture.go:40:47 flowImplflow_iface_receiver__generic.add")
	return a.base + n
}

func flow_iface_receiver__generic() {rt.P("fixture.go:44:6 flow_iface_receiver__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:49:6 ctxGenE")
	ctxSrc := int(ctxP)
	var s flowAdderflow_iface_receiver__generic = flowImplflow_iface_receiver__generic{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

type flowAdderflow_iface_receiver__file interface{ add(n int) int }

type flowImplflow_iface_receiver__file struct{ base int }

func (a flowImplflow_iface_receiver__file) add(n int) int {rt.P("fixture.go:63:44 flowImplflow_iface_receiver__file.add")
	return a.base + n
}

func flow_iface_receiver__file() {rt.P("fixture.go:67:6 flow_iface_receiver__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_iface_receiver__pkg() {rt.P("fixture.go:72:6 flow_iface_receiver__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

type flowAdderflow_iface_receiver__closure interface{ add(n int) int }

type flowImplflow_iface_receiver__closure struct{ base int }

func (a flowImplflow_iface_receiver__closure) add(n int) int {rt.P("fixture.go:81:47 flowImplflow_iface_receiver__closure.add")
	return a.base + n
}

func flow_iface_receiver__closure() {rt.P("fixture.go:85:6 flow_iface_receiver__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:87:11 func-lit")
		var s flowAdderflow_iface_receiver__closure = flowImplflow_iface_receiver__closure{base: ctxSrc}
		n := 20
		u := 30
		_ = u
		r := s.add(n)
		sink(r)
	}
	ctxCl()
}

type flowAdderflow_iface_receiver__iface interface{ add(n int) int }

type flowImplflow_iface_receiver__iface struct{ base int }

func (a flowImplflow_iface_receiver__iface) add(n int) int {rt.P("fixture.go:102:45 flowImplflow_iface_receiver__iface.add")
	return a.base + n
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:110:17 ctxImplE.Run")
	var s flowAdderflow_iface_receiver__iface = flowImplflow_iface_receiver__iface{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

func flow_iface_receiver__iface() {rt.P("fixture.go:119:6 flow_iface_receiver__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flowAdderflow_iface_receiver__field interface{ add(n int) int }

type flowImplflow_iface_receiver__field struct{ base int }

func (a flowImplflow_iface_receiver__field) add(n int) int {rt.P("fixture.go:129:45 flowImplflow_iface_receiver__field.add")
	return a.base + n
}

type ctxBoxE struct{ f int }

func flow_iface_receiver__field() {rt.P("fixture.go:135:6 flow_iface_receiver__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	var s flowAdderflow_iface_receiver__field = flowImplflow_iface_receiver__field{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

type flowAdderflow_iface_receiver__elem interface{ add(n int) int }

type flowImplflow_iface_receiver__elem struct{ base int }

func (a flowImplflow_iface_receiver__elem) add(n int) int {rt.P("fixture.go:152:44 flowImplflow_iface_receiver__elem.add")
	return a.base + n
}

func flow_iface_receiver__elem() {rt.P("fixture.go:156:6 flow_iface_receiver__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	var s flowAdderflow_iface_receiver__elem = flowImplflow_iface_receiver__elem{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

type flowAdderflow_iface_receiver__ref interface{ add(n int) int }

type flowImplflow_iface_receiver__ref struct{ base int }

func (a flowImplflow_iface_receiver__ref) add(n int) int {rt.P("fixture.go:172:43 flowImplflow_iface_receiver__ref.add")
	return a.base + n
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:176:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_iface_receiver__ref() {rt.P("fixture.go:180:6 flow_iface_receiver__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	var s flowAdderflow_iface_receiver__ref = flowImplflow_iface_receiver__ref{base: ctxSrc}
	n := 20
	u := 30
	_ = u
	r := s.add(n)
	sink(r)
}

type flowAdderctrl_1__call interface{ add(n int) int }

type flowImplctrl_1__call struct{ base int }

func (a flowImplctrl_1__call) add(n int) int {rt.P("fixture.go:197:31 flowImplctrl_1__call.add")
	return a.base + n
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:201:6 ctxCallC")
	var s flowAdderctrl_1__call = flowImplctrl_1__call{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:210:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type flowAdderctrl_1__generic interface{ add(n int) int }

type flowImplctrl_1__generic struct{ base int }

func (a flowImplctrl_1__generic) add(n int) int {rt.P("fixture.go:219:34 flowImplctrl_1__generic.add")
	return a.base + n
}

func ctrl_1__generic() {rt.P("fixture.go:223:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:228:6 ctxGenC")
	ctxSrc := int(ctxP)
	var s flowAdderctrl_1__generic = flowImplctrl_1__generic{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
}

type flowAdderctrl_1__file interface{ add(n int) int }

type flowImplctrl_1__file struct{ base int }

func (a flowImplctrl_1__file) add(n int) int {rt.P("fixture.go:242:31 flowImplctrl_1__file.add")
	return a.base + n
}

func ctrl_1__file() {rt.P("fixture.go:246:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:251:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

type flowAdderctrl_1__closure interface{ add(n int) int }

type flowImplctrl_1__closure struct{ base int }

func (a flowImplctrl_1__closure) add(n int) int {rt.P("fixture.go:260:34 flowImplctrl_1__closure.add")
	return a.base + n
}

func ctrl_1__closure() {rt.P("fixture.go:264:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:266:11 func-lit")
		var s flowAdderctrl_1__closure = flowImplctrl_1__closure{base: 10}
		n := 20
		u := ctxSrc
		_ = u
		r := s.add(n)
		sink(r)
	}
	ctxCl()
}

type flowAdderctrl_1__iface interface{ add(n int) int }

type flowImplctrl_1__iface struct{ base int }

func (a flowImplctrl_1__iface) add(n int) int {rt.P("fixture.go:281:32 flowImplctrl_1__iface.add")
	return a.base + n
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:289:17 ctxImplC.Run")
	var s flowAdderctrl_1__iface = flowImplctrl_1__iface{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:298:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type flowAdderctrl_1__field interface{ add(n int) int }

type flowImplctrl_1__field struct{ base int }

func (a flowImplctrl_1__field) add(n int) int {rt.P("fixture.go:308:32 flowImplctrl_1__field.add")
	return a.base + n
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:314:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	var s flowAdderctrl_1__field = flowImplctrl_1__field{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
}

type flowAdderctrl_1__elem interface{ add(n int) int }

type flowImplctrl_1__elem struct{ base int }

func (a flowImplctrl_1__elem) add(n int) int {rt.P("fixture.go:331:31 flowImplctrl_1__elem.add")
	return a.base + n
}

func ctrl_1__elem() {rt.P("fixture.go:335:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	var s flowAdderctrl_1__elem = flowImplctrl_1__elem{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
}

type flowAdderctrl_1__ref interface{ add(n int) int }

type flowImplctrl_1__ref struct{ base int }

func (a flowImplctrl_1__ref) add(n int) int {rt.P("fixture.go:351:30 flowImplctrl_1__ref.add")
	return a.base + n
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:355:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:359:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	var s flowAdderctrl_1__ref = flowImplctrl_1__ref{base: 10}
	n := 20
	u := ctxSrc
	_ = u
	r := s.add(n)
	sink(r)
}

type flowAdderflow_iface_receiver_string__call interface{ add(n string) string }

type flowImplflow_iface_receiver_string__call struct{ base string }

func (a flowImplflow_iface_receiver_string__call) add(n string) string {rt.P("fixture.go:376:51 flowImplflow_iface_receiver_string__call.add")
	return a.base + n
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:380:6 ctxCallSE")
	var s flowAdderflow_iface_receiver_string__call = flowImplflow_iface_receiver_string__call{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
}

func flow_iface_receiver_string__call() {rt.P("fixture.go:389:6 flow_iface_receiver_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

type flowAdderflow_iface_receiver_string__generic interface{ add(n string) string }

type flowImplflow_iface_receiver_string__generic struct{ base string }

func (a flowImplflow_iface_receiver_string__generic) add(n string) string {rt.P("fixture.go:398:54 flowImplflow_iface_receiver_string__generic.add")
	return a.base + n
}

func flow_iface_receiver_string__generic() {rt.P("fixture.go:402:6 flow_iface_receiver_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:407:6 ctxGenSE")
	ctxSrc := string(ctxP)
	var s flowAdderflow_iface_receiver_string__generic = flowImplflow_iface_receiver_string__generic{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
}

type flowAdderflow_iface_receiver_string__file interface{ add(n string) string }

type flowImplflow_iface_receiver_string__file struct{ base string }

func (a flowImplflow_iface_receiver_string__file) add(n string) string {rt.P("fixture.go:421:51 flowImplflow_iface_receiver_string__file.add")
	return a.base + n
}

func flow_iface_receiver_string__file() {rt.P("fixture.go:425:6 flow_iface_receiver_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_iface_receiver_string__pkg() {rt.P("fixture.go:430:6 flow_iface_receiver_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

type flowAdderflow_iface_receiver_string__closure interface{ add(n string) string }

type flowImplflow_iface_receiver_string__closure struct{ base string }

func (a flowImplflow_iface_receiver_string__closure) add(n string) string {rt.P("fixture.go:439:54 flowImplflow_iface_receiver_string__closure.add")
	return a.base + n
}

func flow_iface_receiver_string__closure() {rt.P("fixture.go:443:6 flow_iface_receiver_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:445:11 func-lit")
		var s flowAdderflow_iface_receiver_string__closure = flowImplflow_iface_receiver_string__closure{base: ctxSrc}
		n := "c20"
		u := "c30"
		_ = u
		r := s.add(n)
		sinkString(r)
	}
	ctxCl()
}

type flowAdderflow_iface_receiver_string__iface interface{ add(n string) string }

type flowImplflow_iface_receiver_string__iface struct{ base string }

func (a flowImplflow_iface_receiver_string__iface) add(n string) string {rt.P("fixture.go:460:52 flowImplflow_iface_receiver_string__iface.add")
	return a.base + n
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:468:18 ctxImplSE.Run")
	var s flowAdderflow_iface_receiver_string__iface = flowImplflow_iface_receiver_string__iface{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
}

func flow_iface_receiver_string__iface() {rt.P("fixture.go:477:6 flow_iface_receiver_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type flowAdderflow_iface_receiver_string__field interface{ add(n string) string }

type flowImplflow_iface_receiver_string__field struct{ base string }

func (a flowImplflow_iface_receiver_string__field) add(n string) string {rt.P("fixture.go:487:52 flowImplflow_iface_receiver_string__field.add")
	return a.base + n
}

type ctxBoxSE struct{ f string }

func flow_iface_receiver_string__field() {rt.P("fixture.go:493:6 flow_iface_receiver_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	var s flowAdderflow_iface_receiver_string__field = flowImplflow_iface_receiver_string__field{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
}

type flowAdderflow_iface_receiver_string__elem interface{ add(n string) string }

type flowImplflow_iface_receiver_string__elem struct{ base string }

func (a flowImplflow_iface_receiver_string__elem) add(n string) string {rt.P("fixture.go:510:51 flowImplflow_iface_receiver_string__elem.add")
	return a.base + n
}

func flow_iface_receiver_string__elem() {rt.P("fixture.go:514:6 flow_iface_receiver_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	var s flowAdderflow_iface_receiver_string__elem = flowImplflow_iface_receiver_string__elem{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
}

type flowAdderflow_iface_receiver_string__ref interface{ add(n string) string }

type flowImplflow_iface_receiver_string__ref struct{ base string }

func (a flowImplflow_iface_receiver_string__ref) add(n string) string {rt.P("fixture.go:530:50 flowImplflow_iface_receiver_string__ref.add")
	return a.base + n
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:534:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_iface_receiver_string__ref() {rt.P("fixture.go:538:6 flow_iface_receiver_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	var s flowAdderflow_iface_receiver_string__ref = flowImplflow_iface_receiver_string__ref{base: ctxSrc}
	n := "c20"
	u := "c30"
	_ = u
	r := s.add(n)
	sinkString(r)
}

type flowAdderctrl_2__call interface{ add(n string) string }

type flowImplctrl_2__call struct{ base string }

func (a flowImplctrl_2__call) add(n string) string {rt.P("fixture.go:555:31 flowImplctrl_2__call.add")
	return a.base + n
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:559:6 ctxCallSC")
	var s flowAdderctrl_2__call = flowImplctrl_2__call{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := s.add(n)
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:568:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

type flowAdderctrl_2__generic interface{ add(n string) string }

type flowImplctrl_2__generic struct{ base string }

func (a flowImplctrl_2__generic) add(n string) string {rt.P("fixture.go:577:34 flowImplctrl_2__generic.add")
	return a.base + n
}

func ctrl_2__generic() {rt.P("fixture.go:581:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:586:6 ctxGenSC")
	ctxSrc := string(ctxP)
	var s flowAdderctrl_2__generic = flowImplctrl_2__generic{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := s.add(n)
	sinkString(r)
}

type flowAdderctrl_2__file interface{ add(n string) string }

type flowImplctrl_2__file struct{ base string }

func (a flowImplctrl_2__file) add(n string) string {rt.P("fixture.go:600:31 flowImplctrl_2__file.add")
	return a.base + n
}

func ctrl_2__file() {rt.P("fixture.go:604:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:609:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

type flowAdderctrl_2__closure interface{ add(n string) string }

type flowImplctrl_2__closure struct{ base string }

func (a flowImplctrl_2__closure) add(n string) string {rt.P("fixture.go:618:34 flowImplctrl_2__closure.add")
	return a.base + n
}

func ctrl_2__closure() {rt.P("fixture.go:622:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:624:11 func-lit")
		var s flowAdderctrl_2__closure = flowImplctrl_2__closure{base: "c10"}
		n := "c20"
		u := ctxSrc
		_ = u
		r := s.add(n)
		sinkString(r)
	}
	ctxCl()
}

type flowAdderctrl_2__iface interface{ add(n string) string }

type flowImplctrl_2__iface struct{ base string }

func (a flowImplctrl_2__iface) add(n string) string {rt.P("fixture.go:639:32 flowImplctrl_2__iface.add")
	return a.base + n
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:647:18 ctxImplSC.Run")
	var s flowAdderctrl_2__iface = flowImplctrl_2__iface{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := s.add(n)
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:656:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type flowAdderctrl_2__field interface{ add(n string) string }

type flowImplctrl_2__field struct{ base string }

func (a flowImplctrl_2__field) add(n string) string {rt.P("fixture.go:666:32 flowImplctrl_2__field.add")
	return a.base + n
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:672:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	var s flowAdderctrl_2__field = flowImplctrl_2__field{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := s.add(n)
	sinkString(r)
}

type flowAdderctrl_2__elem interface{ add(n string) string }

type flowImplctrl_2__elem struct{ base string }

func (a flowImplctrl_2__elem) add(n string) string {rt.P("fixture.go:689:31 flowImplctrl_2__elem.add")
	return a.base + n
}

func ctrl_2__elem() {rt.P("fixture.go:693:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	var s flowAdderctrl_2__elem = flowImplctrl_2__elem{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := s.add(n)
	sinkString(r)
}

type flowAdderctrl_2__ref interface{ add(n string) string }

type flowImplctrl_2__ref struct{ base string }

func (a flowImplctrl_2__ref) add(n string) string {rt.P("fixture.go:709:30 flowImplctrl_2__ref.add")
	return a.base + n
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:713:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:717:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	var s flowAdderctrl_2__ref = flowImplctrl_2__ref{base: "c10"}
	n := "c20"
	u := ctxSrc
	_ = u
	r := s.add(n)
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_iface_receiver__call": flow_iface_receiver__call,
	"flow_iface_receiver__generic": flow_iface_receiver__generic,
	"flow_iface_receiver__file": flow_iface_receiver__file,
	"flow_iface_receiver__pkg": flow_iface_receiver__pkg,
	"flow_iface_receiver__closure": flow_iface_receiver__closure,
	"flow_iface_receiver__iface": flow_iface_receiver__iface,
	"flow_iface_receiver__field": flow_iface_receiver__field,
	"flow_iface_receiver__elem": flow_iface_receiver__elem,
	"flow_iface_receiver__ref": flow_iface_receiver__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_iface_receiver_string__call": flow_iface_receiver_string__call,
	"flow_iface_receiver_string__generic": flow_iface_receiver_string__generic,
	"flow_iface_receiver_string__file": flow_iface_receiver_string__file,
	"flow_iface_receiver_string__pkg": flow_iface_receiver_string__pkg,
	"flow_iface_receiver_string__closure": flow_iface_receiver_string__closure,
	"flow_iface_receiver_string__iface": flow_iface_receiver_string__iface,
	"flow_iface_receiver_string__field": flow_iface_receiver_string__field,
	"flow_iface_receiver_string__elem": flow_iface_receiver_string__elem,
	"flow_iface_receiver_string__ref": flow_iface_receiver_string__ref,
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
