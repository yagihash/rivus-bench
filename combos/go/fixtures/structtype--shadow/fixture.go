package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/structtype--shadow/carrier"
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

func ctxCallE(ctxSrc int) {rt.P("fixture.go:21:6 ctxCallE")
	o := flow_shadow_inner__call_out{flow_shadow_inner__call_in: flow_shadow_inner__call_in{v: ctxSrc}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner__call_in.v
	}
	sink(r)
}

func flow_shadow_inner__call() {rt.P("fixture.go:32:6 flow_shadow_inner__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flow_shadow_inner__generic_in struct{ v int }

type flow_shadow_inner__generic_out struct {
	flow_shadow_inner__generic_in
	v int
}

func flow_shadow_inner__generic() {rt.P("fixture.go:44:6 flow_shadow_inner__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:49:6 ctxGenE")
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

type flow_shadow_inner__file_in struct{ v int }

type flow_shadow_inner__file_out struct {
	flow_shadow_inner__file_in
	v int
}

func flow_shadow_inner__file() {rt.P("fixture.go:68:6 flow_shadow_inner__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_shadow_inner__pkg() {rt.P("fixture.go:73:6 flow_shadow_inner__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

type flow_shadow_inner__closure_in struct{ v int }

type flow_shadow_inner__closure_out struct {
	flow_shadow_inner__closure_in
	v int
}

func flow_shadow_inner__closure() {rt.P("fixture.go:85:6 flow_shadow_inner__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:87:11 func-lit")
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

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:111:17 ctxImplE.Run")
	o := flow_shadow_inner__iface_out{flow_shadow_inner__iface_in: flow_shadow_inner__iface_in{v: ctxSrc}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner__iface_in.v
	}
	sink(r)
}

func flow_shadow_inner__iface() {rt.P("fixture.go:122:6 flow_shadow_inner__iface")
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

func flow_shadow_inner__field() {rt.P("fixture.go:137:6 flow_shadow_inner__field")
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

func flow_shadow_inner__elem() {rt.P("fixture.go:159:6 flow_shadow_inner__elem")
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

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:180:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_shadow_inner__ref() {rt.P("fixture.go:184:6 flow_shadow_inner__ref")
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

func ctxCallC(ctxSrc int) {rt.P("fixture.go:206:6 ctxCallC")
	o := ctrl_1__call_out{ctrl_1__call_in: ctrl_1__call_in{v: 10}, v: 20}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_1__call_in.v
	}
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:217:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type ctrl_1__generic_in struct{ v int }

type ctrl_1__generic_out struct {
	ctrl_1__generic_in
	v int
}

func ctrl_1__generic() {rt.P("fixture.go:229:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:234:6 ctxGenC")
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

type ctrl_1__file_in struct{ v int }

type ctrl_1__file_out struct {
	ctrl_1__file_in
	v int
}

func ctrl_1__file() {rt.P("fixture.go:253:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:258:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

type ctrl_1__closure_in struct{ v int }

type ctrl_1__closure_out struct {
	ctrl_1__closure_in
	v int
}

func ctrl_1__closure() {rt.P("fixture.go:270:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:272:11 func-lit")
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

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:296:17 ctxImplC.Run")
	o := ctrl_1__iface_out{ctrl_1__iface_in: ctrl_1__iface_in{v: 10}, v: 20}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_1__iface_in.v
	}
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:307:6 ctrl_1__iface")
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

func ctrl_1__field() {rt.P("fixture.go:322:6 ctrl_1__field")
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

func ctrl_1__elem() {rt.P("fixture.go:344:6 ctrl_1__elem")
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

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:365:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:369:6 ctrl_1__ref")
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

type flow_shadow_inner_string__call_in struct{ v string }

type flow_shadow_inner_string__call_out struct {
	flow_shadow_inner_string__call_in
	v string
}

func ctxCallSE(ctxSrc string) {rt.P("fixture.go:391:6 ctxCallSE")
	o := flow_shadow_inner_string__call_out{flow_shadow_inner_string__call_in: flow_shadow_inner_string__call_in{v: ctxSrc}, v: "c20"}
	u := "c30"
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner_string__call_in.v
	}
	sinkString(r)
}

func flow_shadow_inner_string__call() {rt.P("fixture.go:402:6 flow_shadow_inner_string__call")
	ctxS := sourceString()
	ctxCallSE(ctxS)
}

type flow_shadow_inner_string__generic_in struct{ v string }

type flow_shadow_inner_string__generic_out struct {
	flow_shadow_inner_string__generic_in
	v string
}

func flow_shadow_inner_string__generic() {rt.P("fixture.go:414:6 flow_shadow_inner_string__generic")
	ctxS := sourceString()
	ctxGenSE(ctxS)
}

func ctxGenSE[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:419:6 ctxGenSE")
	ctxSrc := string(ctxP)
	o := flow_shadow_inner_string__generic_out{flow_shadow_inner_string__generic_in: flow_shadow_inner_string__generic_in{v: ctxSrc}, v: "c20"}
	u := "c30"
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner_string__generic_in.v
	}
	sinkString(r)
}

type flow_shadow_inner_string__file_in struct{ v string }

type flow_shadow_inner_string__file_out struct {
	flow_shadow_inner_string__file_in
	v string
}

func flow_shadow_inner_string__file() {rt.P("fixture.go:438:6 flow_shadow_inner_string__file")
	ctxS := sourceString()
	ctxFileSE(ctxS)
}

func flow_shadow_inner_string__pkg() {rt.P("fixture.go:443:6 flow_shadow_inner_string__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSE(ctxS)
}

type flow_shadow_inner_string__closure_in struct{ v string }

type flow_shadow_inner_string__closure_out struct {
	flow_shadow_inner_string__closure_in
	v string
}

func flow_shadow_inner_string__closure() {rt.P("fixture.go:455:6 flow_shadow_inner_string__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:457:11 func-lit")
		o := flow_shadow_inner_string__closure_out{flow_shadow_inner_string__closure_in: flow_shadow_inner_string__closure_in{v: ctxSrc}, v: "c20"}
		u := "c30"
		_ = u
		r := o.v
		if rt.D() {
			r = o.flow_shadow_inner_string__closure_in.v
		}
		sinkString(r)
	}
	ctxCl()
}

type flow_shadow_inner_string__iface_in struct{ v string }

type flow_shadow_inner_string__iface_out struct {
	flow_shadow_inner_string__iface_in
	v string
}

type ctxRunnerSE interface{ Run(src string) }

type ctxImplSE struct{}

func (ctxImplSE) Run(ctxSrc string) {rt.P("fixture.go:481:18 ctxImplSE.Run")
	o := flow_shadow_inner_string__iface_out{flow_shadow_inner_string__iface_in: flow_shadow_inner_string__iface_in{v: ctxSrc}, v: "c20"}
	u := "c30"
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner_string__iface_in.v
	}
	sinkString(r)
}

func flow_shadow_inner_string__iface() {rt.P("fixture.go:492:6 flow_shadow_inner_string__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSE = ctxImplSE{}
	ctxR.Run(ctxS)
}

type flow_shadow_inner_string__field_in struct{ v string }

type flow_shadow_inner_string__field_out struct {
	flow_shadow_inner_string__field_in
	v string
}

type ctxBoxSE struct{ f string }

func flow_shadow_inner_string__field() {rt.P("fixture.go:507:6 flow_shadow_inner_string__field")
	ctxS := sourceString()
	var ctxB ctxBoxSE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	o := flow_shadow_inner_string__field_out{flow_shadow_inner_string__field_in: flow_shadow_inner_string__field_in{v: ctxSrc}, v: "c20"}
	u := "c30"
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner_string__field_in.v
	}
	sinkString(r)
}

type flow_shadow_inner_string__elem_in struct{ v string }

type flow_shadow_inner_string__elem_out struct {
	flow_shadow_inner_string__elem_in
	v string
}

func flow_shadow_inner_string__elem() {rt.P("fixture.go:529:6 flow_shadow_inner_string__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	o := flow_shadow_inner_string__elem_out{flow_shadow_inner_string__elem_in: flow_shadow_inner_string__elem_in{v: ctxSrc}, v: "c20"}
	u := "c30"
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner_string__elem_in.v
	}
	sinkString(r)
}

type flow_shadow_inner_string__ref_in struct{ v string }

type flow_shadow_inner_string__ref_out struct {
	flow_shadow_inner_string__ref_in
	v string
}

func ctxStoreSE(ctxP *string, ctxV string) {rt.P("fixture.go:550:6 ctxStoreSE")
	*ctxP = ctxV
}

func flow_shadow_inner_string__ref() {rt.P("fixture.go:554:6 flow_shadow_inner_string__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	o := flow_shadow_inner_string__ref_out{flow_shadow_inner_string__ref_in: flow_shadow_inner_string__ref_in{v: ctxSrc}, v: "c20"}
	u := "c30"
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner_string__ref_in.v
	}
	sinkString(r)
}

type ctrl_2__call_in struct{ v string }

type ctrl_2__call_out struct {
	ctrl_2__call_in
	v string
}

func ctxCallSC(ctxSrc string) {rt.P("fixture.go:576:6 ctxCallSC")
	o := ctrl_2__call_out{ctrl_2__call_in: ctrl_2__call_in{v: "c10"}, v: "c20"}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_2__call_in.v
	}
	sinkString(r)
}

func ctrl_2__call() {rt.P("fixture.go:587:6 ctrl_2__call")
	ctxS := sourceString()
	ctxCallSC(ctxS)
}

type ctrl_2__generic_in struct{ v string }

type ctrl_2__generic_out struct {
	ctrl_2__generic_in
	v string
}

func ctrl_2__generic() {rt.P("fixture.go:599:6 ctrl_2__generic")
	ctxS := sourceString()
	ctxGenSC(ctxS)
}

func ctxGenSC[ctxT ~string](ctxP ctxT) {rt.P("fixture.go:604:6 ctxGenSC")
	ctxSrc := string(ctxP)
	o := ctrl_2__generic_out{ctrl_2__generic_in: ctrl_2__generic_in{v: "c10"}, v: "c20"}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_2__generic_in.v
	}
	sinkString(r)
}

type ctrl_2__file_in struct{ v string }

type ctrl_2__file_out struct {
	ctrl_2__file_in
	v string
}

func ctrl_2__file() {rt.P("fixture.go:623:6 ctrl_2__file")
	ctxS := sourceString()
	ctxFileSC(ctxS)
}

func ctrl_2__pkg() {rt.P("fixture.go:628:6 ctrl_2__pkg")
	ctxS := sourceString()
	carrier.CtxPkgSC(ctxS)
}

type ctrl_2__closure_in struct{ v string }

type ctrl_2__closure_out struct {
	ctrl_2__closure_in
	v string
}

func ctrl_2__closure() {rt.P("fixture.go:640:6 ctrl_2__closure")
	ctxSrc := sourceString()
	ctxCl := func() {rt.P("fixture.go:642:11 func-lit")
		o := ctrl_2__closure_out{ctrl_2__closure_in: ctrl_2__closure_in{v: "c10"}, v: "c20"}
		u := ctxSrc
		_ = u
		r := o.v
		if rt.D() {
			r = o.ctrl_2__closure_in.v
		}
		sinkString(r)
	}
	ctxCl()
}

type ctrl_2__iface_in struct{ v string }

type ctrl_2__iface_out struct {
	ctrl_2__iface_in
	v string
}

type ctxRunnerSC interface{ Run(src string) }

type ctxImplSC struct{}

func (ctxImplSC) Run(ctxSrc string) {rt.P("fixture.go:666:18 ctxImplSC.Run")
	o := ctrl_2__iface_out{ctrl_2__iface_in: ctrl_2__iface_in{v: "c10"}, v: "c20"}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_2__iface_in.v
	}
	sinkString(r)
}

func ctrl_2__iface() {rt.P("fixture.go:677:6 ctrl_2__iface")
	ctxS := sourceString()
	var ctxR ctxRunnerSC = ctxImplSC{}
	ctxR.Run(ctxS)
}

type ctrl_2__field_in struct{ v string }

type ctrl_2__field_out struct {
	ctrl_2__field_in
	v string
}

type ctxBoxSC struct{ f string }

func ctrl_2__field() {rt.P("fixture.go:692:6 ctrl_2__field")
	ctxS := sourceString()
	var ctxB ctxBoxSC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	o := ctrl_2__field_out{ctrl_2__field_in: ctrl_2__field_in{v: "c10"}, v: "c20"}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_2__field_in.v
	}
	sinkString(r)
}

type ctrl_2__elem_in struct{ v string }

type ctrl_2__elem_out struct {
	ctrl_2__elem_in
	v string
}

func ctrl_2__elem() {rt.P("fixture.go:714:6 ctrl_2__elem")
	ctxS := sourceString()
	ctxE := []string{ctxS}
	ctxSrc := ctxE[0]
	o := ctrl_2__elem_out{ctrl_2__elem_in: ctrl_2__elem_in{v: "c10"}, v: "c20"}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_2__elem_in.v
	}
	sinkString(r)
}

type ctrl_2__ref_in struct{ v string }

type ctrl_2__ref_out struct {
	ctrl_2__ref_in
	v string
}

func ctxStoreSC(ctxP *string, ctxV string) {rt.P("fixture.go:735:6 ctxStoreSC")
	*ctxP = ctxV
}

func ctrl_2__ref() {rt.P("fixture.go:739:6 ctrl_2__ref")
	ctxS := sourceString()
	var ctxSlot string
	ctxStoreSC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	o := ctrl_2__ref_out{ctrl_2__ref_in: ctrl_2__ref_in{v: "c10"}, v: "c20"}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_2__ref_in.v
	}
	sinkString(r)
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
	"flow_shadow_inner_string__call": flow_shadow_inner_string__call,
	"flow_shadow_inner_string__generic": flow_shadow_inner_string__generic,
	"flow_shadow_inner_string__file": flow_shadow_inner_string__file,
	"flow_shadow_inner_string__pkg": flow_shadow_inner_string__pkg,
	"flow_shadow_inner_string__closure": flow_shadow_inner_string__closure,
	"flow_shadow_inner_string__iface": flow_shadow_inner_string__iface,
	"flow_shadow_inner_string__field": flow_shadow_inner_string__field,
	"flow_shadow_inner_string__elem": flow_shadow_inner_string__elem,
	"flow_shadow_inner_string__ref": flow_shadow_inner_string__ref,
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
