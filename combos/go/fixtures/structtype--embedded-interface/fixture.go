package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/structtype--embedded-interface/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_embedded_receiver__call_get interface{ get() int }

type flow_embedded_receiver__call_impl struct{ n int }

func (x flow_embedded_receiver__call_impl) get() int {rt.P("fixture.go:18:44 flow_embedded_receiver__call_impl.get")
	return x.n
}

type flow_embedded_receiver__call_holder struct{ flow_embedded_receiver__call_get }

func ctxCallE(ctxSrc int) {rt.P("fixture.go:24:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	h := flow_embedded_receiver__call_holder{flow_embedded_receiver__call_get: flow_embedded_receiver__call_impl{n: x}}
	r := h.get()
	sink(r)
}

func flow_embedded_receiver__call() {rt.P("fixture.go:33:6 flow_embedded_receiver__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flow_embedded_receiver__generic_get interface{ get() int }

type flow_embedded_receiver__generic_impl struct{ n int }

func (x flow_embedded_receiver__generic_impl) get() int {rt.P("fixture.go:42:47 flow_embedded_receiver__generic_impl.get")
	return x.n
}

type flow_embedded_receiver__generic_holder struct{ flow_embedded_receiver__generic_get }

func flow_embedded_receiver__generic() {rt.P("fixture.go:48:6 flow_embedded_receiver__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:53:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	h := flow_embedded_receiver__generic_holder{flow_embedded_receiver__generic_get: flow_embedded_receiver__generic_impl{n: x}}
	r := h.get()
	sink(r)
}

type flow_embedded_receiver__file_get interface{ get() int }

type flow_embedded_receiver__file_impl struct{ n int }

func (x flow_embedded_receiver__file_impl) get() int {rt.P("fixture.go:67:44 flow_embedded_receiver__file_impl.get")
	return x.n
}

type flow_embedded_receiver__file_holder struct{ flow_embedded_receiver__file_get }

func flow_embedded_receiver__file() {rt.P("fixture.go:73:6 flow_embedded_receiver__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_embedded_receiver__pkg() {rt.P("fixture.go:78:6 flow_embedded_receiver__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

type flow_embedded_receiver__closure_get interface{ get() int }

type flow_embedded_receiver__closure_impl struct{ n int }

func (x flow_embedded_receiver__closure_impl) get() int {rt.P("fixture.go:87:47 flow_embedded_receiver__closure_impl.get")
	return x.n
}

type flow_embedded_receiver__closure_holder struct{ flow_embedded_receiver__closure_get }

func flow_embedded_receiver__closure() {rt.P("fixture.go:93:6 flow_embedded_receiver__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:95:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		h := flow_embedded_receiver__closure_holder{flow_embedded_receiver__closure_get: flow_embedded_receiver__closure_impl{n: x}}
		r := h.get()
		sink(r)
	}
	ctxCl()
}

type flow_embedded_receiver__iface_get interface{ get() int }

type flow_embedded_receiver__iface_impl struct{ n int }

func (x flow_embedded_receiver__iface_impl) get() int {rt.P("fixture.go:110:45 flow_embedded_receiver__iface_impl.get")
	return x.n
}

type flow_embedded_receiver__iface_holder struct{ flow_embedded_receiver__iface_get }

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:120:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	h := flow_embedded_receiver__iface_holder{flow_embedded_receiver__iface_get: flow_embedded_receiver__iface_impl{n: x}}
	r := h.get()
	sink(r)
}

func flow_embedded_receiver__iface() {rt.P("fixture.go:129:6 flow_embedded_receiver__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flow_embedded_receiver__field_get interface{ get() int }

type flow_embedded_receiver__field_impl struct{ n int }

func (x flow_embedded_receiver__field_impl) get() int {rt.P("fixture.go:139:45 flow_embedded_receiver__field_impl.get")
	return x.n
}

type flow_embedded_receiver__field_holder struct{ flow_embedded_receiver__field_get }

type ctxBoxE struct{ f int }

func flow_embedded_receiver__field() {rt.P("fixture.go:147:6 flow_embedded_receiver__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	h := flow_embedded_receiver__field_holder{flow_embedded_receiver__field_get: flow_embedded_receiver__field_impl{n: x}}
	r := h.get()
	sink(r)
}

type flow_embedded_receiver__elem_get interface{ get() int }

type flow_embedded_receiver__elem_impl struct{ n int }

func (x flow_embedded_receiver__elem_impl) get() int {rt.P("fixture.go:164:44 flow_embedded_receiver__elem_impl.get")
	return x.n
}

type flow_embedded_receiver__elem_holder struct{ flow_embedded_receiver__elem_get }

func flow_embedded_receiver__elem() {rt.P("fixture.go:170:6 flow_embedded_receiver__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	h := flow_embedded_receiver__elem_holder{flow_embedded_receiver__elem_get: flow_embedded_receiver__elem_impl{n: x}}
	r := h.get()
	sink(r)
}

type flow_embedded_receiver__ref_get interface{ get() int }

type flow_embedded_receiver__ref_impl struct{ n int }

func (x flow_embedded_receiver__ref_impl) get() int {rt.P("fixture.go:186:43 flow_embedded_receiver__ref_impl.get")
	return x.n
}

type flow_embedded_receiver__ref_holder struct{ flow_embedded_receiver__ref_get }

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:192:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_embedded_receiver__ref() {rt.P("fixture.go:196:6 flow_embedded_receiver__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	h := flow_embedded_receiver__ref_holder{flow_embedded_receiver__ref_get: flow_embedded_receiver__ref_impl{n: x}}
	r := h.get()
	sink(r)
}

type ctrl_1__call_get interface{ get() int }

type ctrl_1__call_impl struct{ n int }

func (x ctrl_1__call_impl) get() int {rt.P("fixture.go:213:28 ctrl_1__call_impl.get")
	return x.n
}

type ctrl_1__call_holder struct{ ctrl_1__call_get }

func ctxCallC(ctxSrc int) {rt.P("fixture.go:219:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__call_holder{ctrl_1__call_get: ctrl_1__call_impl{n: x}}
	r := h.get()
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:228:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type ctrl_1__generic_get interface{ get() int }

type ctrl_1__generic_impl struct{ n int }

func (x ctrl_1__generic_impl) get() int {rt.P("fixture.go:237:31 ctrl_1__generic_impl.get")
	return x.n
}

type ctrl_1__generic_holder struct{ ctrl_1__generic_get }

func ctrl_1__generic() {rt.P("fixture.go:243:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:248:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__generic_holder{ctrl_1__generic_get: ctrl_1__generic_impl{n: x}}
	r := h.get()
	sink(r)
}

type ctrl_1__file_get interface{ get() int }

type ctrl_1__file_impl struct{ n int }

func (x ctrl_1__file_impl) get() int {rt.P("fixture.go:262:28 ctrl_1__file_impl.get")
	return x.n
}

type ctrl_1__file_holder struct{ ctrl_1__file_get }

func ctrl_1__file() {rt.P("fixture.go:268:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:273:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

type ctrl_1__closure_get interface{ get() int }

type ctrl_1__closure_impl struct{ n int }

func (x ctrl_1__closure_impl) get() int {rt.P("fixture.go:282:31 ctrl_1__closure_impl.get")
	return x.n
}

type ctrl_1__closure_holder struct{ ctrl_1__closure_get }

func ctrl_1__closure() {rt.P("fixture.go:288:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:290:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		h := ctrl_1__closure_holder{ctrl_1__closure_get: ctrl_1__closure_impl{n: x}}
		r := h.get()
		sink(r)
	}
	ctxCl()
}

type ctrl_1__iface_get interface{ get() int }

type ctrl_1__iface_impl struct{ n int }

func (x ctrl_1__iface_impl) get() int {rt.P("fixture.go:305:29 ctrl_1__iface_impl.get")
	return x.n
}

type ctrl_1__iface_holder struct{ ctrl_1__iface_get }

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:315:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__iface_holder{ctrl_1__iface_get: ctrl_1__iface_impl{n: x}}
	r := h.get()
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:324:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctrl_1__field_get interface{ get() int }

type ctrl_1__field_impl struct{ n int }

func (x ctrl_1__field_impl) get() int {rt.P("fixture.go:334:29 ctrl_1__field_impl.get")
	return x.n
}

type ctrl_1__field_holder struct{ ctrl_1__field_get }

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:342:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__field_holder{ctrl_1__field_get: ctrl_1__field_impl{n: x}}
	r := h.get()
	sink(r)
}

type ctrl_1__elem_get interface{ get() int }

type ctrl_1__elem_impl struct{ n int }

func (x ctrl_1__elem_impl) get() int {rt.P("fixture.go:359:28 ctrl_1__elem_impl.get")
	return x.n
}

type ctrl_1__elem_holder struct{ ctrl_1__elem_get }

func ctrl_1__elem() {rt.P("fixture.go:365:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__elem_holder{ctrl_1__elem_get: ctrl_1__elem_impl{n: x}}
	r := h.get()
	sink(r)
}

type ctrl_1__ref_get interface{ get() int }

type ctrl_1__ref_impl struct{ n int }

func (x ctrl_1__ref_impl) get() int {rt.P("fixture.go:381:27 ctrl_1__ref_impl.get")
	return x.n
}

type ctrl_1__ref_holder struct{ ctrl_1__ref_get }

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:387:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:391:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__ref_holder{ctrl_1__ref_get: ctrl_1__ref_impl{n: x}}
	r := h.get()
	sink(r)
}

type flow_embedded_receiver_string__call_get interface{ get() string }

type flow_embedded_receiver_string__call_impl struct{ n string }

func (x flow_embedded_receiver_string__call_impl) get() string {rt.P("fixture.go:408:51 flow_embedded_receiver_string__call_impl.get")
	return x.n
}

type flow_embedded_receiver_string__call_holder struct{ flow_embedded_receiver_string__call_get }

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:414:6 ctxCallSE")
	x := ctxSrc
	u := "c20"
	_ = u
	h := flow_embedded_receiver_string__call_holder{flow_embedded_receiver_string__call_get: flow_embedded_receiver_string__call_impl{n: x}}
	r := h.get()
	sinkString(r)
}

func flow_embedded_receiver_string__call() {rt.P("fixture.go:423:6 flow_embedded_receiver_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

type flow_embedded_receiver_string__generic_get interface{ get() string }

type flow_embedded_receiver_string__generic_impl struct{ n string }

func (x flow_embedded_receiver_string__generic_impl) get() string {rt.P("fixture.go:432:54 flow_embedded_receiver_string__generic_impl.get")
	return x.n
}

type flow_embedded_receiver_string__generic_holder struct{ flow_embedded_receiver_string__generic_get }

func flow_embedded_receiver_string__generic() {rt.P("fixture.go:438:6 flow_embedded_receiver_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:443:6 ctxGenSE")
	ctxSrc := string(ctxP)
	x := ctxSrc
	u := "c20"
	_ = u
	h := flow_embedded_receiver_string__generic_holder{flow_embedded_receiver_string__generic_get: flow_embedded_receiver_string__generic_impl{n: x}}
	r := h.get()
	sinkString(r)
}

type flow_embedded_receiver_string__file_get interface{ get() string }

type flow_embedded_receiver_string__file_impl struct{ n string }

func (x flow_embedded_receiver_string__file_impl) get() string {rt.P("fixture.go:457:51 flow_embedded_receiver_string__file_impl.get")
	return x.n
}

type flow_embedded_receiver_string__file_holder struct{ flow_embedded_receiver_string__file_get }

func flow_embedded_receiver_string__file() {rt.P("fixture.go:463:6 flow_embedded_receiver_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_embedded_receiver_string__pkg() {rt.P("fixture.go:468:6 flow_embedded_receiver_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

type flow_embedded_receiver_string__closure_get interface{ get() string }

type flow_embedded_receiver_string__closure_impl struct{ n string }

func (x flow_embedded_receiver_string__closure_impl) get() string {rt.P("fixture.go:477:54 flow_embedded_receiver_string__closure_impl.get")
	return x.n
}

type flow_embedded_receiver_string__closure_holder struct{ flow_embedded_receiver_string__closure_get }

func flow_embedded_receiver_string__closure() {rt.P("fixture.go:483:6 flow_embedded_receiver_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:485:11 func-lit")
		x := ctxSrc
		u := "c20"
		_ = u
		h := flow_embedded_receiver_string__closure_holder{flow_embedded_receiver_string__closure_get: flow_embedded_receiver_string__closure_impl{n: x}}
		r := h.get()
		sinkString(r)
	}
	ctxCl()
}

type flow_embedded_receiver_string__iface_get interface{ get() string }

type flow_embedded_receiver_string__iface_impl struct{ n string }

func (x flow_embedded_receiver_string__iface_impl) get() string {rt.P("fixture.go:500:52 flow_embedded_receiver_string__iface_impl.get")
	return x.n
}

type flow_embedded_receiver_string__iface_holder struct{ flow_embedded_receiver_string__iface_get }

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:510:18 ctxImplSE.Run")
	x := ctxSrc
	u := "c20"
	_ = u
	h := flow_embedded_receiver_string__iface_holder{flow_embedded_receiver_string__iface_get: flow_embedded_receiver_string__iface_impl{n: x}}
	r := h.get()
	sinkString(r)
}

func flow_embedded_receiver_string__iface() {rt.P("fixture.go:519:6 flow_embedded_receiver_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type flow_embedded_receiver_string__field_get interface{ get() string }

type flow_embedded_receiver_string__field_impl struct{ n string }

func (x flow_embedded_receiver_string__field_impl) get() string {rt.P("fixture.go:529:52 flow_embedded_receiver_string__field_impl.get")
	return x.n
}

type flow_embedded_receiver_string__field_holder struct{ flow_embedded_receiver_string__field_get }

type ctxBoxSE struct{ f string }

func flow_embedded_receiver_string__field() {rt.P("fixture.go:537:6 flow_embedded_receiver_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := "c20"
	_ = u
	h := flow_embedded_receiver_string__field_holder{flow_embedded_receiver_string__field_get: flow_embedded_receiver_string__field_impl{n: x}}
	r := h.get()
	sinkString(r)
}

type flow_embedded_receiver_string__elem_get interface{ get() string }

type flow_embedded_receiver_string__elem_impl struct{ n string }

func (x flow_embedded_receiver_string__elem_impl) get() string {rt.P("fixture.go:554:51 flow_embedded_receiver_string__elem_impl.get")
	return x.n
}

type flow_embedded_receiver_string__elem_holder struct{ flow_embedded_receiver_string__elem_get }

func flow_embedded_receiver_string__elem() {rt.P("fixture.go:560:6 flow_embedded_receiver_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := "c20"
	_ = u
	h := flow_embedded_receiver_string__elem_holder{flow_embedded_receiver_string__elem_get: flow_embedded_receiver_string__elem_impl{n: x}}
	r := h.get()
	sinkString(r)
}

type flow_embedded_receiver_string__ref_get interface{ get() string }

type flow_embedded_receiver_string__ref_impl struct{ n string }

func (x flow_embedded_receiver_string__ref_impl) get() string {rt.P("fixture.go:576:50 flow_embedded_receiver_string__ref_impl.get")
	return x.n
}

type flow_embedded_receiver_string__ref_holder struct{ flow_embedded_receiver_string__ref_get }

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:582:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_embedded_receiver_string__ref() {rt.P("fixture.go:586:6 flow_embedded_receiver_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := "c20"
	_ = u
	h := flow_embedded_receiver_string__ref_holder{flow_embedded_receiver_string__ref_get: flow_embedded_receiver_string__ref_impl{n: x}}
	r := h.get()
	sinkString(r)
}

type ctrl_2__call_get interface{ get() string }

type ctrl_2__call_impl struct{ n string }

func (x ctrl_2__call_impl) get() string {rt.P("fixture.go:603:28 ctrl_2__call_impl.get")
	return x.n
}

type ctrl_2__call_holder struct{ ctrl_2__call_get }

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:609:6 ctxCallSC")
	x := "c10"
	u := ctxSrc
	_ = u
	h := ctrl_2__call_holder{ctrl_2__call_get: ctrl_2__call_impl{n: x}}
	r := h.get()
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:618:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

type ctrl_2__generic_get interface{ get() string }

type ctrl_2__generic_impl struct{ n string }

func (x ctrl_2__generic_impl) get() string {rt.P("fixture.go:627:31 ctrl_2__generic_impl.get")
	return x.n
}

type ctrl_2__generic_holder struct{ ctrl_2__generic_get }

func ctrl_2__generic() {rt.P("fixture.go:633:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:638:6 ctxGenSC")
	ctxSrc := string(ctxP)
	x := "c10"
	u := ctxSrc
	_ = u
	h := ctrl_2__generic_holder{ctrl_2__generic_get: ctrl_2__generic_impl{n: x}}
	r := h.get()
	sinkString(r)
}

type ctrl_2__file_get interface{ get() string }

type ctrl_2__file_impl struct{ n string }

func (x ctrl_2__file_impl) get() string {rt.P("fixture.go:652:28 ctrl_2__file_impl.get")
	return x.n
}

type ctrl_2__file_holder struct{ ctrl_2__file_get }

func ctrl_2__file() {rt.P("fixture.go:658:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:663:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

type ctrl_2__closure_get interface{ get() string }

type ctrl_2__closure_impl struct{ n string }

func (x ctrl_2__closure_impl) get() string {rt.P("fixture.go:672:31 ctrl_2__closure_impl.get")
	return x.n
}

type ctrl_2__closure_holder struct{ ctrl_2__closure_get }

func ctrl_2__closure() {rt.P("fixture.go:678:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:680:11 func-lit")
		x := "c10"
		u := ctxSrc
		_ = u
		h := ctrl_2__closure_holder{ctrl_2__closure_get: ctrl_2__closure_impl{n: x}}
		r := h.get()
		sinkString(r)
	}
	ctxCl()
}

type ctrl_2__iface_get interface{ get() string }

type ctrl_2__iface_impl struct{ n string }

func (x ctrl_2__iface_impl) get() string {rt.P("fixture.go:695:29 ctrl_2__iface_impl.get")
	return x.n
}

type ctrl_2__iface_holder struct{ ctrl_2__iface_get }

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:705:18 ctxImplSC.Run")
	x := "c10"
	u := ctxSrc
	_ = u
	h := ctrl_2__iface_holder{ctrl_2__iface_get: ctrl_2__iface_impl{n: x}}
	r := h.get()
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:714:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type ctrl_2__field_get interface{ get() string }

type ctrl_2__field_impl struct{ n string }

func (x ctrl_2__field_impl) get() string {rt.P("fixture.go:724:29 ctrl_2__field_impl.get")
	return x.n
}

type ctrl_2__field_holder struct{ ctrl_2__field_get }

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:732:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := "c10"
	u := ctxSrc
	_ = u
	h := ctrl_2__field_holder{ctrl_2__field_get: ctrl_2__field_impl{n: x}}
	r := h.get()
	sinkString(r)
}

type ctrl_2__elem_get interface{ get() string }

type ctrl_2__elem_impl struct{ n string }

func (x ctrl_2__elem_impl) get() string {rt.P("fixture.go:749:28 ctrl_2__elem_impl.get")
	return x.n
}

type ctrl_2__elem_holder struct{ ctrl_2__elem_get }

func ctrl_2__elem() {rt.P("fixture.go:755:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	x := "c10"
	u := ctxSrc
	_ = u
	h := ctrl_2__elem_holder{ctrl_2__elem_get: ctrl_2__elem_impl{n: x}}
	r := h.get()
	sinkString(r)
}

type ctrl_2__ref_get interface{ get() string }

type ctrl_2__ref_impl struct{ n string }

func (x ctrl_2__ref_impl) get() string {rt.P("fixture.go:771:27 ctrl_2__ref_impl.get")
	return x.n
}

type ctrl_2__ref_holder struct{ ctrl_2__ref_get }

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:777:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:781:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := "c10"
	u := ctxSrc
	_ = u
	h := ctrl_2__ref_holder{ctrl_2__ref_get: ctrl_2__ref_impl{n: x}}
	r := h.get()
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_embedded_receiver__call": flow_embedded_receiver__call,
	"flow_embedded_receiver__generic": flow_embedded_receiver__generic,
	"flow_embedded_receiver__file": flow_embedded_receiver__file,
	"flow_embedded_receiver__pkg": flow_embedded_receiver__pkg,
	"flow_embedded_receiver__closure": flow_embedded_receiver__closure,
	"flow_embedded_receiver__iface": flow_embedded_receiver__iface,
	"flow_embedded_receiver__field": flow_embedded_receiver__field,
	"flow_embedded_receiver__elem": flow_embedded_receiver__elem,
	"flow_embedded_receiver__ref": flow_embedded_receiver__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__file": ctrl_1__file,
	"ctrl_1__pkg": ctrl_1__pkg,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
	"flow_embedded_receiver_string__call": flow_embedded_receiver_string__call,
	"flow_embedded_receiver_string__generic": flow_embedded_receiver_string__generic,
	"flow_embedded_receiver_string__file": flow_embedded_receiver_string__file,
	"flow_embedded_receiver_string__pkg": flow_embedded_receiver_string__pkg,
	"flow_embedded_receiver_string__closure": flow_embedded_receiver_string__closure,
	"flow_embedded_receiver_string__iface": flow_embedded_receiver_string__iface,
	"flow_embedded_receiver_string__field": flow_embedded_receiver_string__field,
	"flow_embedded_receiver_string__elem": flow_embedded_receiver_string__elem,
	"flow_embedded_receiver_string__ref": flow_embedded_receiver_string__ref,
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
