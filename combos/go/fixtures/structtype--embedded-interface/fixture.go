package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_embedded_receiver__call_get interface{ get() int }

type flow_embedded_receiver__call_impl struct{ n int }

func (x flow_embedded_receiver__call_impl) get() int {rt.P("fixture.go:17:44 flow_embedded_receiver__call_impl.get")
	return x.n
}

type flow_embedded_receiver__call_holder struct{ flow_embedded_receiver__call_get }

func ctxCallE(ctxSrc int) {rt.P("fixture.go:23:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	h := flow_embedded_receiver__call_holder{flow_embedded_receiver__call_get: flow_embedded_receiver__call_impl{n: x}}
	r := h.get()
	sink(r)
}

func flow_embedded_receiver__call() {rt.P("fixture.go:32:6 flow_embedded_receiver__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flow_embedded_receiver__generic_get interface{ get() int }

type flow_embedded_receiver__generic_impl struct{ n int }

func (x flow_embedded_receiver__generic_impl) get() int {rt.P("fixture.go:41:47 flow_embedded_receiver__generic_impl.get")
	return x.n
}

type flow_embedded_receiver__generic_holder struct{ flow_embedded_receiver__generic_get }

func flow_embedded_receiver__generic() {rt.P("fixture.go:47:6 flow_embedded_receiver__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:52:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	h := flow_embedded_receiver__generic_holder{flow_embedded_receiver__generic_get: flow_embedded_receiver__generic_impl{n: x}}
	r := h.get()
	sink(r)
}

type flow_embedded_receiver__closure_get interface{ get() int }

type flow_embedded_receiver__closure_impl struct{ n int }

func (x flow_embedded_receiver__closure_impl) get() int {rt.P("fixture.go:66:47 flow_embedded_receiver__closure_impl.get")
	return x.n
}

type flow_embedded_receiver__closure_holder struct{ flow_embedded_receiver__closure_get }

func flow_embedded_receiver__closure() {rt.P("fixture.go:72:6 flow_embedded_receiver__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:74:11 func-lit")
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

func (x flow_embedded_receiver__iface_impl) get() int {rt.P("fixture.go:89:45 flow_embedded_receiver__iface_impl.get")
	return x.n
}

type flow_embedded_receiver__iface_holder struct{ flow_embedded_receiver__iface_get }

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:99:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	h := flow_embedded_receiver__iface_holder{flow_embedded_receiver__iface_get: flow_embedded_receiver__iface_impl{n: x}}
	r := h.get()
	sink(r)
}

func flow_embedded_receiver__iface() {rt.P("fixture.go:108:6 flow_embedded_receiver__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flow_embedded_receiver__field_get interface{ get() int }

type flow_embedded_receiver__field_impl struct{ n int }

func (x flow_embedded_receiver__field_impl) get() int {rt.P("fixture.go:118:45 flow_embedded_receiver__field_impl.get")
	return x.n
}

type flow_embedded_receiver__field_holder struct{ flow_embedded_receiver__field_get }

type ctxBoxE struct{ f int }

func flow_embedded_receiver__field() {rt.P("fixture.go:126:6 flow_embedded_receiver__field")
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

func (x flow_embedded_receiver__elem_impl) get() int {rt.P("fixture.go:143:44 flow_embedded_receiver__elem_impl.get")
	return x.n
}

type flow_embedded_receiver__elem_holder struct{ flow_embedded_receiver__elem_get }

func flow_embedded_receiver__elem() {rt.P("fixture.go:149:6 flow_embedded_receiver__elem")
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

func (x flow_embedded_receiver__ref_impl) get() int {rt.P("fixture.go:165:43 flow_embedded_receiver__ref_impl.get")
	return x.n
}

type flow_embedded_receiver__ref_holder struct{ flow_embedded_receiver__ref_get }

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:171:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_embedded_receiver__ref() {rt.P("fixture.go:175:6 flow_embedded_receiver__ref")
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

func (x ctrl_1__call_impl) get() int {rt.P("fixture.go:192:28 ctrl_1__call_impl.get")
	return x.n
}

type ctrl_1__call_holder struct{ ctrl_1__call_get }

func ctxCallC(ctxSrc int) {rt.P("fixture.go:198:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__call_holder{ctrl_1__call_get: ctrl_1__call_impl{n: x}}
	r := h.get()
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:207:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type ctrl_1__generic_get interface{ get() int }

type ctrl_1__generic_impl struct{ n int }

func (x ctrl_1__generic_impl) get() int {rt.P("fixture.go:216:31 ctrl_1__generic_impl.get")
	return x.n
}

type ctrl_1__generic_holder struct{ ctrl_1__generic_get }

func ctrl_1__generic() {rt.P("fixture.go:222:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:227:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__generic_holder{ctrl_1__generic_get: ctrl_1__generic_impl{n: x}}
	r := h.get()
	sink(r)
}

type ctrl_1__closure_get interface{ get() int }

type ctrl_1__closure_impl struct{ n int }

func (x ctrl_1__closure_impl) get() int {rt.P("fixture.go:241:31 ctrl_1__closure_impl.get")
	return x.n
}

type ctrl_1__closure_holder struct{ ctrl_1__closure_get }

func ctrl_1__closure() {rt.P("fixture.go:247:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:249:11 func-lit")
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

func (x ctrl_1__iface_impl) get() int {rt.P("fixture.go:264:29 ctrl_1__iface_impl.get")
	return x.n
}

type ctrl_1__iface_holder struct{ ctrl_1__iface_get }

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:274:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__iface_holder{ctrl_1__iface_get: ctrl_1__iface_impl{n: x}}
	r := h.get()
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:283:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctrl_1__field_get interface{ get() int }

type ctrl_1__field_impl struct{ n int }

func (x ctrl_1__field_impl) get() int {rt.P("fixture.go:293:29 ctrl_1__field_impl.get")
	return x.n
}

type ctrl_1__field_holder struct{ ctrl_1__field_get }

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:301:6 ctrl_1__field")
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

func (x ctrl_1__elem_impl) get() int {rt.P("fixture.go:318:28 ctrl_1__elem_impl.get")
	return x.n
}

type ctrl_1__elem_holder struct{ ctrl_1__elem_get }

func ctrl_1__elem() {rt.P("fixture.go:324:6 ctrl_1__elem")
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

func (x ctrl_1__ref_impl) get() int {rt.P("fixture.go:340:27 ctrl_1__ref_impl.get")
	return x.n
}

type ctrl_1__ref_holder struct{ ctrl_1__ref_get }

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:346:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:350:6 ctrl_1__ref")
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

var flowVariants = map[string]func(){
	"flow_embedded_receiver__call": flow_embedded_receiver__call,
	"flow_embedded_receiver__generic": flow_embedded_receiver__generic,
	"flow_embedded_receiver__closure": flow_embedded_receiver__closure,
	"flow_embedded_receiver__iface": flow_embedded_receiver__iface,
	"flow_embedded_receiver__field": flow_embedded_receiver__field,
	"flow_embedded_receiver__elem": flow_embedded_receiver__elem,
	"flow_embedded_receiver__ref": flow_embedded_receiver__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
