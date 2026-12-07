package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_shadow_inner__call_in struct{ v int }

type flow_shadow_inner__call_out struct {
	flow_shadow_inner__call_in
	v int
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:20:6 ctxCallE")
	o := flow_shadow_inner__call_out{flow_shadow_inner__call_in: flow_shadow_inner__call_in{v: ctxSrc}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner__call_in.v
	}
	sink(r)
}

func flow_shadow_inner__call() {rt.P("fixture.go:31:6 flow_shadow_inner__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flow_shadow_inner__generic_in struct{ v int }

type flow_shadow_inner__generic_out struct {
	flow_shadow_inner__generic_in
	v int
}

func flow_shadow_inner__generic() {rt.P("fixture.go:43:6 flow_shadow_inner__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:48:6 ctxGenE")
	ctxSrc := int(ctxP)
	o := flow_shadow_inner__generic_out{flow_shadow_inner__generic_in: flow_shadow_inner__generic_in{v: ctxSrc}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner__generic_in.v
	}
	sink(r)
}

type flow_shadow_inner__closure_in struct{ v int }

type flow_shadow_inner__closure_out struct {
	flow_shadow_inner__closure_in
	v int
}

func flow_shadow_inner__closure() {rt.P("fixture.go:67:6 flow_shadow_inner__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:69:11 func-lit")
		o := flow_shadow_inner__closure_out{flow_shadow_inner__closure_in: flow_shadow_inner__closure_in{v: ctxSrc}, v: 20}
		u := 30
		_ = u
		r := o.v
		if rt.D() {
			r = o.flow_shadow_inner__closure_in.v
		}
		sink(r)
	}
	ctxCl()
}

type flow_shadow_inner__iface_in struct{ v int }

type flow_shadow_inner__iface_out struct {
	flow_shadow_inner__iface_in
	v int
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:93:17 ctxImplE.Run")
	o := flow_shadow_inner__iface_out{flow_shadow_inner__iface_in: flow_shadow_inner__iface_in{v: ctxSrc}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner__iface_in.v
	}
	sink(r)
}

func flow_shadow_inner__iface() {rt.P("fixture.go:104:6 flow_shadow_inner__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flow_shadow_inner__field_in struct{ v int }

type flow_shadow_inner__field_out struct {
	flow_shadow_inner__field_in
	v int
}

type ctxBoxE struct{ f int }

func flow_shadow_inner__field() {rt.P("fixture.go:119:6 flow_shadow_inner__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	o := flow_shadow_inner__field_out{flow_shadow_inner__field_in: flow_shadow_inner__field_in{v: ctxSrc}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner__field_in.v
	}
	sink(r)
}

type flow_shadow_inner__elem_in struct{ v int }

type flow_shadow_inner__elem_out struct {
	flow_shadow_inner__elem_in
	v int
}

func flow_shadow_inner__elem() {rt.P("fixture.go:141:6 flow_shadow_inner__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	o := flow_shadow_inner__elem_out{flow_shadow_inner__elem_in: flow_shadow_inner__elem_in{v: ctxSrc}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner__elem_in.v
	}
	sink(r)
}

type flow_shadow_inner__ref_in struct{ v int }

type flow_shadow_inner__ref_out struct {
	flow_shadow_inner__ref_in
	v int
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:162:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_shadow_inner__ref() {rt.P("fixture.go:166:6 flow_shadow_inner__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	o := flow_shadow_inner__ref_out{flow_shadow_inner__ref_in: flow_shadow_inner__ref_in{v: ctxSrc}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner__ref_in.v
	}
	sink(r)
}

type ctrl_1__call_in struct{ v int }

type ctrl_1__call_out struct {
	ctrl_1__call_in
	v int
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:188:6 ctxCallC")
	o := ctrl_1__call_out{ctrl_1__call_in: ctrl_1__call_in{v: 10}, v: 20}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_1__call_in.v
	}
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:199:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type ctrl_1__generic_in struct{ v int }

type ctrl_1__generic_out struct {
	ctrl_1__generic_in
	v int
}

func ctrl_1__generic() {rt.P("fixture.go:211:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:216:6 ctxGenC")
	ctxSrc := int(ctxP)
	o := ctrl_1__generic_out{ctrl_1__generic_in: ctrl_1__generic_in{v: 10}, v: 20}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_1__generic_in.v
	}
	sink(r)
}

type ctrl_1__closure_in struct{ v int }

type ctrl_1__closure_out struct {
	ctrl_1__closure_in
	v int
}

func ctrl_1__closure() {rt.P("fixture.go:235:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:237:11 func-lit")
		o := ctrl_1__closure_out{ctrl_1__closure_in: ctrl_1__closure_in{v: 10}, v: 20}
		u := ctxSrc
		_ = u
		r := o.v
		if rt.D() {
			r = o.ctrl_1__closure_in.v
		}
		sink(r)
	}
	ctxCl()
}

type ctrl_1__iface_in struct{ v int }

type ctrl_1__iface_out struct {
	ctrl_1__iface_in
	v int
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:261:17 ctxImplC.Run")
	o := ctrl_1__iface_out{ctrl_1__iface_in: ctrl_1__iface_in{v: 10}, v: 20}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_1__iface_in.v
	}
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:272:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctrl_1__field_in struct{ v int }

type ctrl_1__field_out struct {
	ctrl_1__field_in
	v int
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:287:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	o := ctrl_1__field_out{ctrl_1__field_in: ctrl_1__field_in{v: 10}, v: 20}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_1__field_in.v
	}
	sink(r)
}

type ctrl_1__elem_in struct{ v int }

type ctrl_1__elem_out struct {
	ctrl_1__elem_in
	v int
}

func ctrl_1__elem() {rt.P("fixture.go:309:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	o := ctrl_1__elem_out{ctrl_1__elem_in: ctrl_1__elem_in{v: 10}, v: 20}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_1__elem_in.v
	}
	sink(r)
}

type ctrl_1__ref_in struct{ v int }

type ctrl_1__ref_out struct {
	ctrl_1__ref_in
	v int
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:330:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:334:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	o := ctrl_1__ref_out{ctrl_1__ref_in: ctrl_1__ref_in{v: 10}, v: 20}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_1__ref_in.v
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_shadow_inner__call": flow_shadow_inner__call,
	"flow_shadow_inner__generic": flow_shadow_inner__generic,
	"flow_shadow_inner__closure": flow_shadow_inner__closure,
	"flow_shadow_inner__iface": flow_shadow_inner__iface,
	"flow_shadow_inner__field": flow_shadow_inner__field,
	"flow_shadow_inner__elem": flow_shadow_inner__elem,
	"flow_shadow_inner__ref": flow_shadow_inner__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
