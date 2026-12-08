package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/structtype--pointer/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_pointer_keep__call_in struct{ v int }

type flow_pointer_keep__call_out struct{ *flow_pointer_keep__call_in }

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:18:6 ctxCallE")
	in := &flow_pointer_keep__call_in{v: ctxSrc}
	o := flow_pointer_keep__call_out{flow_pointer_keep__call_in: in}
	c := 20
	u := 30
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	return r
}

func flow_pointer_keep__call() {rt.P("fixture.go:31:6 flow_pointer_keep__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

type flow_pointer_keep__generic_in struct{ v int }

type flow_pointer_keep__generic_out struct{ *flow_pointer_keep__generic_in }

func flow_pointer_keep__generic() {rt.P("fixture.go:41:6 flow_pointer_keep__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:47:6 ctxGenE")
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
	return r
}

type flow_pointer_keep__file_in struct{ v int }

type flow_pointer_keep__file_out struct{ *flow_pointer_keep__file_in }

func flow_pointer_keep__file() {rt.P("fixture.go:65:6 flow_pointer_keep__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_pointer_keep__pkg() {rt.P("fixture.go:71:6 flow_pointer_keep__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

type flow_pointer_keep__closure_in struct{ v int }

type flow_pointer_keep__closure_out struct{ *flow_pointer_keep__closure_in }

func flow_pointer_keep__closure() {rt.P("fixture.go:81:6 flow_pointer_keep__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:83:11 func-lit")
		in := &flow_pointer_keep__closure_in{v: ctxSrc}
		o := flow_pointer_keep__closure_out{flow_pointer_keep__closure_in: in}
		c := 20
		u := 30
		_ = u
		if rt.D() {
			in.v = c
		}
		r := o.v
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flow_pointer_keep__iface_in struct{ v int }

type flow_pointer_keep__iface_out struct{ *flow_pointer_keep__iface_in }

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:107:17 ctxImplE.Run")
	in := &flow_pointer_keep__iface_in{v: ctxSrc}
	o := flow_pointer_keep__iface_out{flow_pointer_keep__iface_in: in}
	c := 20
	u := 30
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	return r
}

func flow_pointer_keep__iface() {rt.P("fixture.go:120:6 flow_pointer_keep__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flow_pointer_keep__field_in struct{ v int }

type flow_pointer_keep__field_out struct{ *flow_pointer_keep__field_in }

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:133:22 ctxBoxE.Run")
	in := &flow_pointer_keep__field_in{v: ctxSrc}
	o := flow_pointer_keep__field_out{flow_pointer_keep__field_in: in}
	c := 20
	u := 30
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	ctxB.f = r
}

func flow_pointer_keep__field() {rt.P("fixture.go:146:6 flow_pointer_keep__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flow_pointer_keep__elem_in struct{ v int }

type flow_pointer_keep__elem_out struct{ *flow_pointer_keep__elem_in }

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:158:6 ctxElemE")
	in := &flow_pointer_keep__elem_in{v: ctxSrc}
	o := flow_pointer_keep__elem_out{flow_pointer_keep__elem_in: in}
	c := 20
	u := 30
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	return []int{r}
}

func flow_pointer_keep__elem() {rt.P("fixture.go:171:6 flow_pointer_keep__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flow_pointer_keep__ref_in struct{ v int }

type flow_pointer_keep__ref_out struct{ *flow_pointer_keep__ref_in }

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:182:6 ctxOutE")
	in := &flow_pointer_keep__ref_in{v: ctxSrc}
	o := flow_pointer_keep__ref_out{flow_pointer_keep__ref_in: in}
	c := 20
	u := 30
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	*ctxO = r
}

func flow_pointer_keep__ref() {rt.P("fixture.go:195:6 flow_pointer_keep__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type ctrl_1__call_in struct{ v int }

type ctrl_1__call_out struct{ *ctrl_1__call_in }

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:207:6 ctxCallC")
	in := &ctrl_1__call_in{v: 10}
	o := ctrl_1__call_out{ctrl_1__call_in: in}
	c := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	return r
}

func ctrl_1__call() {rt.P("fixture.go:220:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type ctrl_1__generic_in struct{ v int }

type ctrl_1__generic_out struct{ *ctrl_1__generic_in }

func ctrl_1__generic() {rt.P("fixture.go:230:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:236:6 ctxGenC")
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
	return r
}

type ctrl_1__file_in struct{ v int }

type ctrl_1__file_out struct{ *ctrl_1__file_in }

func ctrl_1__file() {rt.P("fixture.go:254:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:260:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

type ctrl_1__closure_in struct{ v int }

type ctrl_1__closure_out struct{ *ctrl_1__closure_in }

func ctrl_1__closure() {rt.P("fixture.go:270:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:272:11 func-lit")
		in := &ctrl_1__closure_in{v: 10}
		o := ctrl_1__closure_out{ctrl_1__closure_in: in}
		c := 20
		u := ctxSrc
		_ = u
		if rt.D() {
			in.v = c
		}
		r := o.v
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctrl_1__iface_in struct{ v int }

type ctrl_1__iface_out struct{ *ctrl_1__iface_in }

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:296:17 ctxImplC.Run")
	in := &ctrl_1__iface_in{v: 10}
	o := ctrl_1__iface_out{ctrl_1__iface_in: in}
	c := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:309:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctrl_1__field_in struct{ v int }

type ctrl_1__field_out struct{ *ctrl_1__field_in }

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:322:22 ctxBoxC.Run")
	in := &ctrl_1__field_in{v: 10}
	o := ctrl_1__field_out{ctrl_1__field_in: in}
	c := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:335:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type ctrl_1__elem_in struct{ v int }

type ctrl_1__elem_out struct{ *ctrl_1__elem_in }

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:347:6 ctxElemC")
	in := &ctrl_1__elem_in{v: 10}
	o := ctrl_1__elem_out{ctrl_1__elem_in: in}
	c := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:360:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type ctrl_1__ref_in struct{ v int }

type ctrl_1__ref_out struct{ *ctrl_1__ref_in }

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:371:6 ctxOutC")
	in := &ctrl_1__ref_in{v: 10}
	o := ctrl_1__ref_out{ctrl_1__ref_in: in}
	c := 20
	u := ctxSrc
	_ = u
	if rt.D() {
		in.v = c
	}
	r := o.v
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:384:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_pointer_keep__call": flow_pointer_keep__call,
	"flow_pointer_keep__generic": flow_pointer_keep__generic,
	"flow_pointer_keep__file": flow_pointer_keep__file,
	"flow_pointer_keep__pkg": flow_pointer_keep__pkg,
	"flow_pointer_keep__closure": flow_pointer_keep__closure,
	"flow_pointer_keep__iface": flow_pointer_keep__iface,
	"flow_pointer_keep__field": flow_pointer_keep__field,
	"flow_pointer_keep__elem": flow_pointer_keep__elem,
	"flow_pointer_keep__ref": flow_pointer_keep__ref,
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
