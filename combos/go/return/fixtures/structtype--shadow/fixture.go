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

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:20:6 ctxCallE")
	o := flow_shadow_inner__call_out{flow_shadow_inner__call_in: flow_shadow_inner__call_in{v: ctxSrc}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner__call_in.v
	}
	return r
}

func flow_shadow_inner__call() {rt.P("fixture.go:31:6 flow_shadow_inner__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

type flow_shadow_inner__generic_in struct{ v int }

type flow_shadow_inner__generic_out struct {
	flow_shadow_inner__generic_in
	v int
}

func flow_shadow_inner__generic() {rt.P("fixture.go:44:6 flow_shadow_inner__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:50:6 ctxGenE")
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

type flow_shadow_inner__closure_in struct{ v int }

type flow_shadow_inner__closure_out struct {
	flow_shadow_inner__closure_in
	v int
}

func flow_shadow_inner__closure() {rt.P("fixture.go:69:6 flow_shadow_inner__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:71:11 func-lit")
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

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:96:17 ctxImplE.Run")
	o := flow_shadow_inner__iface_out{flow_shadow_inner__iface_in: flow_shadow_inner__iface_in{v: ctxSrc}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner__iface_in.v
	}
	return r
}

func flow_shadow_inner__iface() {rt.P("fixture.go:107:6 flow_shadow_inner__iface")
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

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:123:22 ctxBoxE.Run")
	o := flow_shadow_inner__field_out{flow_shadow_inner__field_in: flow_shadow_inner__field_in{v: ctxSrc}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner__field_in.v
	}
	ctxB.f = r
}

func flow_shadow_inner__field() {rt.P("fixture.go:134:6 flow_shadow_inner__field")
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

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:149:6 ctxElemE")
	o := flow_shadow_inner__elem_out{flow_shadow_inner__elem_in: flow_shadow_inner__elem_in{v: ctxSrc}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner__elem_in.v
	}
	return []int{r}
}

func flow_shadow_inner__elem() {rt.P("fixture.go:160:6 flow_shadow_inner__elem")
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

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:174:6 ctxOutE")
	o := flow_shadow_inner__ref_out{flow_shadow_inner__ref_in: flow_shadow_inner__ref_in{v: ctxSrc}, v: 20}
	u := 30
	_ = u
	r := o.v
	if rt.D() {
		r = o.flow_shadow_inner__ref_in.v
	}
	*ctxO = r
}

func flow_shadow_inner__ref() {rt.P("fixture.go:185:6 flow_shadow_inner__ref")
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

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:200:6 ctxCallC")
	o := ctrl_1__call_out{ctrl_1__call_in: ctrl_1__call_in{v: 10}, v: 20}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_1__call_in.v
	}
	return r
}

func ctrl_1__call() {rt.P("fixture.go:211:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type ctrl_1__generic_in struct{ v int }

type ctrl_1__generic_out struct {
	ctrl_1__generic_in
	v int
}

func ctrl_1__generic() {rt.P("fixture.go:224:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:230:6 ctxGenC")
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

type ctrl_1__closure_in struct{ v int }

type ctrl_1__closure_out struct {
	ctrl_1__closure_in
	v int
}

func ctrl_1__closure() {rt.P("fixture.go:249:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:251:11 func-lit")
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

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:276:17 ctxImplC.Run")
	o := ctrl_1__iface_out{ctrl_1__iface_in: ctrl_1__iface_in{v: 10}, v: 20}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_1__iface_in.v
	}
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:287:6 ctrl_1__iface")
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

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:303:22 ctxBoxC.Run")
	o := ctrl_1__field_out{ctrl_1__field_in: ctrl_1__field_in{v: 10}, v: 20}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_1__field_in.v
	}
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:314:6 ctrl_1__field")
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

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:329:6 ctxElemC")
	o := ctrl_1__elem_out{ctrl_1__elem_in: ctrl_1__elem_in{v: 10}, v: 20}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_1__elem_in.v
	}
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:340:6 ctrl_1__elem")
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

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:354:6 ctxOutC")
	o := ctrl_1__ref_out{ctrl_1__ref_in: ctrl_1__ref_in{v: 10}, v: 20}
	u := ctxSrc
	_ = u
	r := o.v
	if rt.D() {
		r = o.ctrl_1__ref_in.v
	}
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:365:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
