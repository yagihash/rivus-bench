package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_pointer_keep__call_in struct{ v int }

type flow_pointer_keep__call_out struct{ *flow_pointer_keep__call_in }

func ctxCallE(ctxSrc int) {rt.P("fixture.go:17:6 ctxCallE")
	in := &flow_pointer_keep__call_in{v: ctxSrc}
	o := flow_pointer_keep__call_out{flow_pointer_keep__call_in: in}
	c := 20
	u := 30
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sink(r)
}

func flow_pointer_keep__call() {rt.P("fixture.go:30:6 flow_pointer_keep__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flow_pointer_keep__generic_in struct{ v int }

type flow_pointer_keep__generic_out struct{ *flow_pointer_keep__generic_in }

func flow_pointer_keep__generic() {rt.P("fixture.go:39:6 flow_pointer_keep__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:44:6 ctxGenE")
	ctxSrc := int(ctxP)
	in := &flow_pointer_keep__generic_in{v: ctxSrc}
	o := flow_pointer_keep__generic_out{flow_pointer_keep__generic_in: in}
	c := 20
	u := 30
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sink(r)
}

type flow_pointer_keep__closure_in struct{ v int }

type flow_pointer_keep__closure_out struct{ *flow_pointer_keep__closure_in }

func flow_pointer_keep__closure() {rt.P("fixture.go:62:6 flow_pointer_keep__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:64:11 func-lit")
		in := &flow_pointer_keep__closure_in{v: ctxSrc}
		o := flow_pointer_keep__closure_out{flow_pointer_keep__closure_in: in}
		c := 20
		u := 30
		_ = u
		if rt.D() {
			in.v = c
		}
		r := o.v
		sink(r)
	}
	ctxCl()
}

type flow_pointer_keep__iface_in struct{ v int }

type flow_pointer_keep__iface_out struct{ *flow_pointer_keep__iface_in }

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:87:17 ctxImplE.Run")
	in := &flow_pointer_keep__iface_in{v: ctxSrc}
	o := flow_pointer_keep__iface_out{flow_pointer_keep__iface_in: in}
	c := 20
	u := 30
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sink(r)
}

func flow_pointer_keep__iface() {rt.P("fixture.go:100:6 flow_pointer_keep__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flow_pointer_keep__field_in struct{ v int }

type flow_pointer_keep__field_out struct{ *flow_pointer_keep__field_in }

type ctxBoxE struct{ f int }

func flow_pointer_keep__field() {rt.P("fixture.go:112:6 flow_pointer_keep__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	in := &flow_pointer_keep__field_in{v: ctxSrc}
	o := flow_pointer_keep__field_out{flow_pointer_keep__field_in: in}
	c := 20
	u := 30
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sink(r)
}

type flow_pointer_keep__elem_in struct{ v int }

type flow_pointer_keep__elem_out struct{ *flow_pointer_keep__elem_in }

func flow_pointer_keep__elem() {rt.P("fixture.go:133:6 flow_pointer_keep__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	in := &flow_pointer_keep__elem_in{v: ctxSrc}
	o := flow_pointer_keep__elem_out{flow_pointer_keep__elem_in: in}
	c := 20
	u := 30
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sink(r)
}

type flow_pointer_keep__ref_in struct{ v int }

type flow_pointer_keep__ref_out struct{ *flow_pointer_keep__ref_in }

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:153:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_pointer_keep__ref() {rt.P("fixture.go:157:6 flow_pointer_keep__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	in := &flow_pointer_keep__ref_in{v: ctxSrc}
	o := flow_pointer_keep__ref_out{flow_pointer_keep__ref_in: in}
	c := 20
	u := 30
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sink(r)
}

type ctrl_1__call_in struct{ v int }

type ctrl_1__call_out struct{ *ctrl_1__call_in }

func ctxCallC(ctxSrc int) {rt.P("fixture.go:178:6 ctxCallC")
	in := &ctrl_1__call_in{v: 10}
	o := ctrl_1__call_out{ctrl_1__call_in: in}
	c := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:191:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type ctrl_1__generic_in struct{ v int }

type ctrl_1__generic_out struct{ *ctrl_1__generic_in }

func ctrl_1__generic() {rt.P("fixture.go:200:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:205:6 ctxGenC")
	ctxSrc := int(ctxP)
	in := &ctrl_1__generic_in{v: 10}
	o := ctrl_1__generic_out{ctrl_1__generic_in: in}
	c := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sink(r)
}

type ctrl_1__closure_in struct{ v int }

type ctrl_1__closure_out struct{ *ctrl_1__closure_in }

func ctrl_1__closure() {rt.P("fixture.go:223:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:225:11 func-lit")
		in := &ctrl_1__closure_in{v: 10}
		o := ctrl_1__closure_out{ctrl_1__closure_in: in}
		c := 20
		u := ctxSrc
		_ = u
		if rt.D() {
			in.v = c
		}
		r := o.v
		sink(r)
	}
	ctxCl()
}

type ctrl_1__iface_in struct{ v int }

type ctrl_1__iface_out struct{ *ctrl_1__iface_in }

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:248:17 ctxImplC.Run")
	in := &ctrl_1__iface_in{v: 10}
	o := ctrl_1__iface_out{ctrl_1__iface_in: in}
	c := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:261:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctrl_1__field_in struct{ v int }

type ctrl_1__field_out struct{ *ctrl_1__field_in }

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:273:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	in := &ctrl_1__field_in{v: 10}
	o := ctrl_1__field_out{ctrl_1__field_in: in}
	c := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sink(r)
}

type ctrl_1__elem_in struct{ v int }

type ctrl_1__elem_out struct{ *ctrl_1__elem_in }

func ctrl_1__elem() {rt.P("fixture.go:294:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	in := &ctrl_1__elem_in{v: 10}
	o := ctrl_1__elem_out{ctrl_1__elem_in: in}
	c := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sink(r)
}

type ctrl_1__ref_in struct{ v int }

type ctrl_1__ref_out struct{ *ctrl_1__ref_in }

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:314:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:318:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	in := &ctrl_1__ref_in{v: 10}
	o := ctrl_1__ref_out{ctrl_1__ref_in: in}
	c := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_pointer_keep__call": flow_pointer_keep__call,
	"flow_pointer_keep__generic": flow_pointer_keep__generic,
	"flow_pointer_keep__closure": flow_pointer_keep__closure,
	"flow_pointer_keep__iface": flow_pointer_keep__iface,
	"flow_pointer_keep__field": flow_pointer_keep__field,
	"flow_pointer_keep__elem": flow_pointer_keep__elem,
	"flow_pointer_keep__ref": flow_pointer_keep__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
