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

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:23:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	h := flow_embedded_receiver__call_holder{flow_embedded_receiver__call_get: flow_embedded_receiver__call_impl{n: x}}
	r := h.get()
	return r
}

func flow_embedded_receiver__call() {rt.P("fixture.go:32:6 flow_embedded_receiver__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

type flow_embedded_receiver__generic_get interface{ get() int }

type flow_embedded_receiver__generic_impl struct{ n int }

func (x flow_embedded_receiver__generic_impl) get() int {rt.P("fixture.go:42:47 flow_embedded_receiver__generic_impl.get")
	return x.n
}

type flow_embedded_receiver__generic_holder struct{ flow_embedded_receiver__generic_get }

func flow_embedded_receiver__generic() {rt.P("fixture.go:48:6 flow_embedded_receiver__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:54:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	h := flow_embedded_receiver__generic_holder{flow_embedded_receiver__generic_get: flow_embedded_receiver__generic_impl{n: x}}
	r := h.get()
	return r
}

type flow_embedded_receiver__closure_get interface{ get() int }

type flow_embedded_receiver__closure_impl struct{ n int }

func (x flow_embedded_receiver__closure_impl) get() int {rt.P("fixture.go:68:47 flow_embedded_receiver__closure_impl.get")
	return x.n
}

type flow_embedded_receiver__closure_holder struct{ flow_embedded_receiver__closure_get }

func flow_embedded_receiver__closure() {rt.P("fixture.go:74:6 flow_embedded_receiver__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:76:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		h := flow_embedded_receiver__closure_holder{flow_embedded_receiver__closure_get: flow_embedded_receiver__closure_impl{n: x}}
		r := h.get()
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flow_embedded_receiver__iface_get interface{ get() int }

type flow_embedded_receiver__iface_impl struct{ n int }

func (x flow_embedded_receiver__iface_impl) get() int {rt.P("fixture.go:92:45 flow_embedded_receiver__iface_impl.get")
	return x.n
}

type flow_embedded_receiver__iface_holder struct{ flow_embedded_receiver__iface_get }

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:102:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	h := flow_embedded_receiver__iface_holder{flow_embedded_receiver__iface_get: flow_embedded_receiver__iface_impl{n: x}}
	r := h.get()
	return r
}

func flow_embedded_receiver__iface() {rt.P("fixture.go:111:6 flow_embedded_receiver__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flow_embedded_receiver__field_get interface{ get() int }

type flow_embedded_receiver__field_impl struct{ n int }

func (x flow_embedded_receiver__field_impl) get() int {rt.P("fixture.go:122:45 flow_embedded_receiver__field_impl.get")
	return x.n
}

type flow_embedded_receiver__field_holder struct{ flow_embedded_receiver__field_get }

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:130:22 ctxBoxE.Run")
	x := ctxSrc
	u := 20
	_ = u
	h := flow_embedded_receiver__field_holder{flow_embedded_receiver__field_get: flow_embedded_receiver__field_impl{n: x}}
	r := h.get()
	ctxB.f = r
}

func flow_embedded_receiver__field() {rt.P("fixture.go:139:6 flow_embedded_receiver__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flow_embedded_receiver__elem_get interface{ get() int }

type flow_embedded_receiver__elem_impl struct{ n int }

func (x flow_embedded_receiver__elem_impl) get() int {rt.P("fixture.go:151:44 flow_embedded_receiver__elem_impl.get")
	return x.n
}

type flow_embedded_receiver__elem_holder struct{ flow_embedded_receiver__elem_get }

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:157:6 ctxElemE")
	x := ctxSrc
	u := 20
	_ = u
	h := flow_embedded_receiver__elem_holder{flow_embedded_receiver__elem_get: flow_embedded_receiver__elem_impl{n: x}}
	r := h.get()
	return []int{r}
}

func flow_embedded_receiver__elem() {rt.P("fixture.go:166:6 flow_embedded_receiver__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flow_embedded_receiver__ref_get interface{ get() int }

type flow_embedded_receiver__ref_impl struct{ n int }

func (x flow_embedded_receiver__ref_impl) get() int {rt.P("fixture.go:177:43 flow_embedded_receiver__ref_impl.get")
	return x.n
}

type flow_embedded_receiver__ref_holder struct{ flow_embedded_receiver__ref_get }

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:183:6 ctxOutE")
	x := ctxSrc
	u := 20
	_ = u
	h := flow_embedded_receiver__ref_holder{flow_embedded_receiver__ref_get: flow_embedded_receiver__ref_impl{n: x}}
	r := h.get()
	*ctxO = r
}

func flow_embedded_receiver__ref() {rt.P("fixture.go:192:6 flow_embedded_receiver__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type ctrl_1__call_get interface{ get() int }

type ctrl_1__call_impl struct{ n int }

func (x ctrl_1__call_impl) get() int {rt.P("fixture.go:204:28 ctrl_1__call_impl.get")
	return x.n
}

type ctrl_1__call_holder struct{ ctrl_1__call_get }

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:210:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__call_holder{ctrl_1__call_get: ctrl_1__call_impl{n: x}}
	r := h.get()
	return r
}

func ctrl_1__call() {rt.P("fixture.go:219:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type ctrl_1__generic_get interface{ get() int }

type ctrl_1__generic_impl struct{ n int }

func (x ctrl_1__generic_impl) get() int {rt.P("fixture.go:229:31 ctrl_1__generic_impl.get")
	return x.n
}

type ctrl_1__generic_holder struct{ ctrl_1__generic_get }

func ctrl_1__generic() {rt.P("fixture.go:235:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:241:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__generic_holder{ctrl_1__generic_get: ctrl_1__generic_impl{n: x}}
	r := h.get()
	return r
}

type ctrl_1__closure_get interface{ get() int }

type ctrl_1__closure_impl struct{ n int }

func (x ctrl_1__closure_impl) get() int {rt.P("fixture.go:255:31 ctrl_1__closure_impl.get")
	return x.n
}

type ctrl_1__closure_holder struct{ ctrl_1__closure_get }

func ctrl_1__closure() {rt.P("fixture.go:261:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:263:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		h := ctrl_1__closure_holder{ctrl_1__closure_get: ctrl_1__closure_impl{n: x}}
		r := h.get()
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctrl_1__iface_get interface{ get() int }

type ctrl_1__iface_impl struct{ n int }

func (x ctrl_1__iface_impl) get() int {rt.P("fixture.go:279:29 ctrl_1__iface_impl.get")
	return x.n
}

type ctrl_1__iface_holder struct{ ctrl_1__iface_get }

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:289:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__iface_holder{ctrl_1__iface_get: ctrl_1__iface_impl{n: x}}
	r := h.get()
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:298:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctrl_1__field_get interface{ get() int }

type ctrl_1__field_impl struct{ n int }

func (x ctrl_1__field_impl) get() int {rt.P("fixture.go:309:29 ctrl_1__field_impl.get")
	return x.n
}

type ctrl_1__field_holder struct{ ctrl_1__field_get }

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:317:22 ctxBoxC.Run")
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__field_holder{ctrl_1__field_get: ctrl_1__field_impl{n: x}}
	r := h.get()
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:326:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type ctrl_1__elem_get interface{ get() int }

type ctrl_1__elem_impl struct{ n int }

func (x ctrl_1__elem_impl) get() int {rt.P("fixture.go:338:28 ctrl_1__elem_impl.get")
	return x.n
}

type ctrl_1__elem_holder struct{ ctrl_1__elem_get }

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:344:6 ctxElemC")
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__elem_holder{ctrl_1__elem_get: ctrl_1__elem_impl{n: x}}
	r := h.get()
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:353:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type ctrl_1__ref_get interface{ get() int }

type ctrl_1__ref_impl struct{ n int }

func (x ctrl_1__ref_impl) get() int {rt.P("fixture.go:364:27 ctrl_1__ref_impl.get")
	return x.n
}

type ctrl_1__ref_holder struct{ ctrl_1__ref_get }

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:370:6 ctxOutC")
	x := 10
	u := ctxSrc
	_ = u
	h := ctrl_1__ref_holder{ctrl_1__ref_get: ctrl_1__ref_impl{n: x}}
	r := h.get()
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:379:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
