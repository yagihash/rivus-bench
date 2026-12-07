package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/structtype--interface/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_holder_receiver__call_get interface{ get() int }

type flow_holder_receiver__call_impl struct{ n int }

func (x flow_holder_receiver__call_impl) get() int {rt.P("fixture.go:18:42 flow_holder_receiver__call_impl.get")
	return x.n
}

type flow_holder_receiver__call_holder struct{ g flow_holder_receiver__call_get }

func ctxCallE(ctxSrc int) {rt.P("fixture.go:24:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	h := flow_holder_receiver__call_holder{g: flow_holder_receiver__call_impl{n: x}}
	r := h.g.get()
	sink(r)
}

func flow_holder_receiver__call() {rt.P("fixture.go:33:6 flow_holder_receiver__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flow_holder_receiver__generic_get interface{ get() int }

type flow_holder_receiver__generic_impl struct{ n int }

func (x flow_holder_receiver__generic_impl) get() int {rt.P("fixture.go:42:45 flow_holder_receiver__generic_impl.get")
	return x.n
}

type flow_holder_receiver__generic_holder struct{ g flow_holder_receiver__generic_get }

func flow_holder_receiver__generic() {rt.P("fixture.go:48:6 flow_holder_receiver__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:53:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	h := flow_holder_receiver__generic_holder{g: flow_holder_receiver__generic_impl{n: x}}
	r := h.g.get()
	sink(r)
}

type flow_holder_receiver__file_get interface{ get() int }

type flow_holder_receiver__file_impl struct{ n int }

func (x flow_holder_receiver__file_impl) get() int {rt.P("fixture.go:67:42 flow_holder_receiver__file_impl.get")
	return x.n
}

type flow_holder_receiver__file_holder struct{ g flow_holder_receiver__file_get }

func flow_holder_receiver__file() {rt.P("fixture.go:73:6 flow_holder_receiver__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_holder_receiver__pkg() {rt.P("fixture.go:78:6 flow_holder_receiver__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

type flow_holder_receiver__closure_get interface{ get() int }

type flow_holder_receiver__closure_impl struct{ n int }

func (x flow_holder_receiver__closure_impl) get() int {rt.P("fixture.go:87:45 flow_holder_receiver__closure_impl.get")
	return x.n
}

type flow_holder_receiver__closure_holder struct{ g flow_holder_receiver__closure_get }

func flow_holder_receiver__closure() {rt.P("fixture.go:93:6 flow_holder_receiver__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:95:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		h := flow_holder_receiver__closure_holder{g: flow_holder_receiver__closure_impl{n: x}}
		r := h.g.get()
		sink(r)
	}
	ctxCl()
}

type flow_holder_receiver__iface_get interface{ get() int }

type flow_holder_receiver__iface_impl struct{ n int }

func (x flow_holder_receiver__iface_impl) get() int {rt.P("fixture.go:110:43 flow_holder_receiver__iface_impl.get")
	return x.n
}

type flow_holder_receiver__iface_holder struct{ g flow_holder_receiver__iface_get }

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:120:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	h := flow_holder_receiver__iface_holder{g: flow_holder_receiver__iface_impl{n: x}}
	r := h.g.get()
	sink(r)
}

func flow_holder_receiver__iface() {rt.P("fixture.go:129:6 flow_holder_receiver__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flow_holder_receiver__field_get interface{ get() int }

type flow_holder_receiver__field_impl struct{ n int }

func (x flow_holder_receiver__field_impl) get() int {rt.P("fixture.go:139:43 flow_holder_receiver__field_impl.get")
	return x.n
}

type flow_holder_receiver__field_holder struct{ g flow_holder_receiver__field_get }

type ctxBoxE struct{ f int }

func flow_holder_receiver__field() {rt.P("fixture.go:147:6 flow_holder_receiver__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	h := flow_holder_receiver__field_holder{g: flow_holder_receiver__field_impl{n: x}}
	r := h.g.get()
	sink(r)
}

type flow_holder_receiver__elem_get interface{ get() int }

type flow_holder_receiver__elem_impl struct{ n int }

func (x flow_holder_receiver__elem_impl) get() int {rt.P("fixture.go:164:42 flow_holder_receiver__elem_impl.get")
	return x.n
}

type flow_holder_receiver__elem_holder struct{ g flow_holder_receiver__elem_get }

func flow_holder_receiver__elem() {rt.P("fixture.go:170:6 flow_holder_receiver__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	h := flow_holder_receiver__elem_holder{g: flow_holder_receiver__elem_impl{n: x}}
	r := h.g.get()
	sink(r)
}

type flow_holder_receiver__ref_get interface{ get() int }

type flow_holder_receiver__ref_impl struct{ n int }

func (x flow_holder_receiver__ref_impl) get() int {rt.P("fixture.go:186:41 flow_holder_receiver__ref_impl.get")
	return x.n
}

type flow_holder_receiver__ref_holder struct{ g flow_holder_receiver__ref_get }

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:192:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_holder_receiver__ref() {rt.P("fixture.go:196:6 flow_holder_receiver__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	h := flow_holder_receiver__ref_holder{g: flow_holder_receiver__ref_impl{n: x}}
	r := h.g.get()
	sink(r)
}

type ctrl_1__call_get interface{ get() int }

type ctrl_1__call_impl struct{ n int }

func (x ctrl_1__call_impl) get() int {rt.P("fixture.go:213:28 ctrl_1__call_impl.get")
	return x.n
}

type ctrl_1__call_holder struct{ g ctrl_1__call_get }

func ctxCallC(ctxSrc int) {rt.P("fixture.go:219:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__call_holder{g: ctrl_1__call_impl{n: x}}
	r := h.g.get()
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

type ctrl_1__generic_holder struct{ g ctrl_1__generic_get }

func ctrl_1__generic() {rt.P("fixture.go:243:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:248:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__generic_holder{g: ctrl_1__generic_impl{n: x}}
	r := h.g.get()
	sink(r)
}

type ctrl_1__file_get interface{ get() int }

type ctrl_1__file_impl struct{ n int }

func (x ctrl_1__file_impl) get() int {rt.P("fixture.go:262:28 ctrl_1__file_impl.get")
	return x.n
}

type ctrl_1__file_holder struct{ g ctrl_1__file_get }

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

type ctrl_1__closure_holder struct{ g ctrl_1__closure_get }

func ctrl_1__closure() {rt.P("fixture.go:288:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:290:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		h := ctrl_1__closure_holder{g: ctrl_1__closure_impl{n: x}}
		r := h.g.get()
		sink(r)
	}
	ctxCl()
}

type ctrl_1__iface_get interface{ get() int }

type ctrl_1__iface_impl struct{ n int }

func (x ctrl_1__iface_impl) get() int {rt.P("fixture.go:305:29 ctrl_1__iface_impl.get")
	return x.n
}

type ctrl_1__iface_holder struct{ g ctrl_1__iface_get }

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:315:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__iface_holder{g: ctrl_1__iface_impl{n: x}}
	r := h.g.get()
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

type ctrl_1__field_holder struct{ g ctrl_1__field_get }

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:342:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__field_holder{g: ctrl_1__field_impl{n: x}}
	r := h.g.get()
	sink(r)
}

type ctrl_1__elem_get interface{ get() int }

type ctrl_1__elem_impl struct{ n int }

func (x ctrl_1__elem_impl) get() int {rt.P("fixture.go:359:28 ctrl_1__elem_impl.get")
	return x.n
}

type ctrl_1__elem_holder struct{ g ctrl_1__elem_get }

func ctrl_1__elem() {rt.P("fixture.go:365:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__elem_holder{g: ctrl_1__elem_impl{n: x}}
	r := h.g.get()
	sink(r)
}

type ctrl_1__ref_get interface{ get() int }

type ctrl_1__ref_impl struct{ n int }

func (x ctrl_1__ref_impl) get() int {rt.P("fixture.go:381:27 ctrl_1__ref_impl.get")
	return x.n
}

type ctrl_1__ref_holder struct{ g ctrl_1__ref_get }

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
	h := ctrl_1__ref_holder{g: ctrl_1__ref_impl{n: x}}
	r := h.g.get()
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_holder_receiver__call": flow_holder_receiver__call,
	"flow_holder_receiver__generic": flow_holder_receiver__generic,
	"flow_holder_receiver__file": flow_holder_receiver__file,
	"flow_holder_receiver__pkg": flow_holder_receiver__pkg,
	"flow_holder_receiver__closure": flow_holder_receiver__closure,
	"flow_holder_receiver__iface": flow_holder_receiver__iface,
	"flow_holder_receiver__field": flow_holder_receiver__field,
	"flow_holder_receiver__elem": flow_holder_receiver__elem,
	"flow_holder_receiver__ref": flow_holder_receiver__ref,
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
