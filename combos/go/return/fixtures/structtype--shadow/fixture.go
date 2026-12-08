package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/structtype--shadow/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_shadow_inner__call_in struct{ v int }

type flow_shadow_inner__call_out struct {
	flow_shadow_inner__call_in
	v int
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:21:6 ctxCallE")
	o := flow_shadow_inner__call_out{flow_shadow_inner__call_in: flow_shadow_inner__call_in{v: ctxSrc}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner__call_in.v
	}
	return r
}

func flow_shadow_inner__call() {rt.P("fixture.go:32:6 flow_shadow_inner__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

type flow_shadow_inner__generic_in struct{ v int }

type flow_shadow_inner__generic_out struct {
	flow_shadow_inner__generic_in
	v int
}

func flow_shadow_inner__generic() {rt.P("fixture.go:45:6 flow_shadow_inner__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:51:6 ctxGenE")
	ctxSrc := int(ctxP)
	o := flow_shadow_inner__generic_out{flow_shadow_inner__generic_in: flow_shadow_inner__generic_in{v: ctxSrc}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner__generic_in.v
	}
	return r
}

type flow_shadow_inner__file_in struct{ v int }

type flow_shadow_inner__file_out struct {
	flow_shadow_inner__file_in
	v int
}

func flow_shadow_inner__file() {rt.P("fixture.go:70:6 flow_shadow_inner__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_shadow_inner__pkg() {rt.P("fixture.go:76:6 flow_shadow_inner__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

type flow_shadow_inner__closure_in struct{ v int }

type flow_shadow_inner__closure_out struct {
	flow_shadow_inner__closure_in
	v int
}

func flow_shadow_inner__closure() {rt.P("fixture.go:89:6 flow_shadow_inner__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:91:11 func-lit")
		o := flow_shadow_inner__closure_out{flow_shadow_inner__closure_in: flow_shadow_inner__closure_in{v: ctxSrc}, v: 20}
		u := 30
		_ = u
		r := o.v
		if rt.D() {
			r = o.flow_shadow_inner__closure_in.v
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flow_shadow_inner__iface_in struct{ v int }

type flow_shadow_inner__iface_out struct {
	flow_shadow_inner__iface_in
	v int
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:116:17 ctxImplE.Run")
	o := flow_shadow_inner__iface_out{flow_shadow_inner__iface_in: flow_shadow_inner__iface_in{v: ctxSrc}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner__iface_in.v
	}
	return r
}

func flow_shadow_inner__iface() {rt.P("fixture.go:127:6 flow_shadow_inner__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flow_shadow_inner__field_in struct{ v int }

type flow_shadow_inner__field_out struct {
	flow_shadow_inner__field_in
	v int
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:143:22 ctxBoxE.Run")
	o := flow_shadow_inner__field_out{flow_shadow_inner__field_in: flow_shadow_inner__field_in{v: ctxSrc}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner__field_in.v
	}
	ctxB.f = r
}

func flow_shadow_inner__field() {rt.P("fixture.go:154:6 flow_shadow_inner__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flow_shadow_inner__elem_in struct{ v int }

type flow_shadow_inner__elem_out struct {
	flow_shadow_inner__elem_in
	v int
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:169:6 ctxElemE")
	o := flow_shadow_inner__elem_out{flow_shadow_inner__elem_in: flow_shadow_inner__elem_in{v: ctxSrc}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner__elem_in.v
	}
	return []int{r}
}

func flow_shadow_inner__elem() {rt.P("fixture.go:180:6 flow_shadow_inner__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flow_shadow_inner__ref_in struct{ v int }

type flow_shadow_inner__ref_out struct {
	flow_shadow_inner__ref_in
	v int
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:194:6 ctxOutE")
	o := flow_shadow_inner__ref_out{flow_shadow_inner__ref_in: flow_shadow_inner__ref_in{v: ctxSrc}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner__ref_in.v
	}
	*ctxO = r
}

func flow_shadow_inner__ref() {rt.P("fixture.go:205:6 flow_shadow_inner__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type ctrl_1__call_in struct{ v int }

type ctrl_1__call_out struct {
	ctrl_1__call_in
	v int
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:220:6 ctxCallC")
	o := ctrl_1__call_out{ctrl_1__call_in: ctrl_1__call_in{v: 10}, v: 20}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_1__call_in.v
	}
	return r
}

func ctrl_1__call() {rt.P("fixture.go:231:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type ctrl_1__generic_in struct{ v int }

type ctrl_1__generic_out struct {
	ctrl_1__generic_in
	v int
}

func ctrl_1__generic() {rt.P("fixture.go:244:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:250:6 ctxGenC")
	ctxSrc := int(ctxP)
	o := ctrl_1__generic_out{ctrl_1__generic_in: ctrl_1__generic_in{v: 10}, v: 20}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_1__generic_in.v
	}
	return r
}

type ctrl_1__file_in struct{ v int }

type ctrl_1__file_out struct {
	ctrl_1__file_in
	v int
}

func ctrl_1__file() {rt.P("fixture.go:269:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:275:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

type ctrl_1__closure_in struct{ v int }

type ctrl_1__closure_out struct {
	ctrl_1__closure_in
	v int
}

func ctrl_1__closure() {rt.P("fixture.go:288:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:290:11 func-lit")
		o := ctrl_1__closure_out{ctrl_1__closure_in: ctrl_1__closure_in{v: 10}, v: 20}
		u := ctxSrc
		_ = u
		r := o.v
		if rt.D() {
			r = o.ctrl_1__closure_in.v
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctrl_1__iface_in struct{ v int }

type ctrl_1__iface_out struct {
	ctrl_1__iface_in
	v int
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:315:17 ctxImplC.Run")
	o := ctrl_1__iface_out{ctrl_1__iface_in: ctrl_1__iface_in{v: 10}, v: 20}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_1__iface_in.v
	}
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:326:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctrl_1__field_in struct{ v int }

type ctrl_1__field_out struct {
	ctrl_1__field_in
	v int
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:342:22 ctxBoxC.Run")
	o := ctrl_1__field_out{ctrl_1__field_in: ctrl_1__field_in{v: 10}, v: 20}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_1__field_in.v
	}
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:353:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type ctrl_1__elem_in struct{ v int }

type ctrl_1__elem_out struct {
	ctrl_1__elem_in
	v int
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:368:6 ctxElemC")
	o := ctrl_1__elem_out{ctrl_1__elem_in: ctrl_1__elem_in{v: 10}, v: 20}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_1__elem_in.v
	}
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:379:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type ctrl_1__ref_in struct{ v int }

type ctrl_1__ref_out struct {
	ctrl_1__ref_in
	v int
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:393:6 ctxOutC")
	o := ctrl_1__ref_out{ctrl_1__ref_in: ctrl_1__ref_in{v: 10}, v: 20}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_1__ref_in.v
	}
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:404:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_shadow_inner__call": flow_shadow_inner__call,
	"flow_shadow_inner__generic": flow_shadow_inner__generic,
	"flow_shadow_inner__file": flow_shadow_inner__file,
	"flow_shadow_inner__pkg": flow_shadow_inner__pkg,
	"flow_shadow_inner__closure": flow_shadow_inner__closure,
	"flow_shadow_inner__iface": flow_shadow_inner__iface,
	"flow_shadow_inner__field": flow_shadow_inner__field,
	"flow_shadow_inner__elem": flow_shadow_inner__elem,
	"flow_shadow_inner__ref": flow_shadow_inner__ref,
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
