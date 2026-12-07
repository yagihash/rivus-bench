package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/interfacetype--dynamic/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_dynamic_first__call_get interface{ get() int }

type flow_dynamic_first__call_x struct{ n int }

func (x flow_dynamic_first__call_x) get() int {rt.P("fixture.go:18:37 flow_dynamic_first__call_x.get")
	return x.n
}

type flow_dynamic_first__call_y struct{ n int }

func (y flow_dynamic_first__call_y) get() int {rt.P("fixture.go:24:37 flow_dynamic_first__call_y.get")
	return y.n + -5
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:28:6 ctxCallE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	var i flow_dynamic_first__call_get = flow_dynamic_first__call_x{n: x}
	if rt.D() {
		i = flow_dynamic_first__call_y{n: y}
	}
	r := i.get()
	sink(r)
}

func flow_dynamic_first__call() {rt.P("fixture.go:41:6 flow_dynamic_first__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flow_dynamic_first__generic_get interface{ get() int }

type flow_dynamic_first__generic_x struct{ n int }

func (x flow_dynamic_first__generic_x) get() int {rt.P("fixture.go:50:40 flow_dynamic_first__generic_x.get")
	return x.n
}

type flow_dynamic_first__generic_y struct{ n int }

func (y flow_dynamic_first__generic_y) get() int {rt.P("fixture.go:56:40 flow_dynamic_first__generic_y.get")
	return y.n + -5
}

func flow_dynamic_first__generic() {rt.P("fixture.go:60:6 flow_dynamic_first__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:65:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	var i flow_dynamic_first__generic_get = flow_dynamic_first__generic_x{n: x}
	if rt.D() {
		i = flow_dynamic_first__generic_y{n: y}
	}
	r := i.get()
	sink(r)
}

type flow_dynamic_first__file_get interface{ get() int }

type flow_dynamic_first__file_x struct{ n int }

func (x flow_dynamic_first__file_x) get() int {rt.P("fixture.go:83:37 flow_dynamic_first__file_x.get")
	return x.n
}

type flow_dynamic_first__file_y struct{ n int }

func (y flow_dynamic_first__file_y) get() int {rt.P("fixture.go:89:37 flow_dynamic_first__file_y.get")
	return y.n + -5
}

func flow_dynamic_first__file() {rt.P("fixture.go:93:6 flow_dynamic_first__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_dynamic_first__pkg() {rt.P("fixture.go:98:6 flow_dynamic_first__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

type flow_dynamic_first__closure_get interface{ get() int }

type flow_dynamic_first__closure_x struct{ n int }

func (x flow_dynamic_first__closure_x) get() int {rt.P("fixture.go:107:40 flow_dynamic_first__closure_x.get")
	return x.n
}

type flow_dynamic_first__closure_y struct{ n int }

func (y flow_dynamic_first__closure_y) get() int {rt.P("fixture.go:113:40 flow_dynamic_first__closure_y.get")
	return y.n + -5
}

func flow_dynamic_first__closure() {rt.P("fixture.go:117:6 flow_dynamic_first__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:119:11 func-lit")
		x := ctxSrc
		y := 20
		u := 30
		_ = u
		var i flow_dynamic_first__closure_get = flow_dynamic_first__closure_x{n: x}
		if rt.D() {
			i = flow_dynamic_first__closure_y{n: y}
		}
		r := i.get()
		sink(r)
	}
	ctxCl()
}

type flow_dynamic_first__iface_get interface{ get() int }

type flow_dynamic_first__iface_x struct{ n int }

func (x flow_dynamic_first__iface_x) get() int {rt.P("fixture.go:138:38 flow_dynamic_first__iface_x.get")
	return x.n
}

type flow_dynamic_first__iface_y struct{ n int }

func (y flow_dynamic_first__iface_y) get() int {rt.P("fixture.go:144:38 flow_dynamic_first__iface_y.get")
	return y.n + -5
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:152:17 ctxImplE.Run")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	var i flow_dynamic_first__iface_get = flow_dynamic_first__iface_x{n: x}
	if rt.D() {
		i = flow_dynamic_first__iface_y{n: y}
	}
	r := i.get()
	sink(r)
}

func flow_dynamic_first__iface() {rt.P("fixture.go:165:6 flow_dynamic_first__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flow_dynamic_first__field_get interface{ get() int }

type flow_dynamic_first__field_x struct{ n int }

func (x flow_dynamic_first__field_x) get() int {rt.P("fixture.go:175:38 flow_dynamic_first__field_x.get")
	return x.n
}

type flow_dynamic_first__field_y struct{ n int }

func (y flow_dynamic_first__field_y) get() int {rt.P("fixture.go:181:38 flow_dynamic_first__field_y.get")
	return y.n + -5
}

type ctxBoxE struct{ f int }

func flow_dynamic_first__field() {rt.P("fixture.go:187:6 flow_dynamic_first__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	var i flow_dynamic_first__field_get = flow_dynamic_first__field_x{n: x}
	if rt.D() {
		i = flow_dynamic_first__field_y{n: y}
	}
	r := i.get()
	sink(r)
}

type flow_dynamic_first__elem_get interface{ get() int }

type flow_dynamic_first__elem_x struct{ n int }

func (x flow_dynamic_first__elem_x) get() int {rt.P("fixture.go:208:37 flow_dynamic_first__elem_x.get")
	return x.n
}

type flow_dynamic_first__elem_y struct{ n int }

func (y flow_dynamic_first__elem_y) get() int {rt.P("fixture.go:214:37 flow_dynamic_first__elem_y.get")
	return y.n + -5
}

func flow_dynamic_first__elem() {rt.P("fixture.go:218:6 flow_dynamic_first__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	var i flow_dynamic_first__elem_get = flow_dynamic_first__elem_x{n: x}
	if rt.D() {
		i = flow_dynamic_first__elem_y{n: y}
	}
	r := i.get()
	sink(r)
}

type flow_dynamic_first__ref_get interface{ get() int }

type flow_dynamic_first__ref_x struct{ n int }

func (x flow_dynamic_first__ref_x) get() int {rt.P("fixture.go:238:36 flow_dynamic_first__ref_x.get")
	return x.n
}

type flow_dynamic_first__ref_y struct{ n int }

func (y flow_dynamic_first__ref_y) get() int {rt.P("fixture.go:244:36 flow_dynamic_first__ref_y.get")
	return y.n + -5
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:248:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_dynamic_first__ref() {rt.P("fixture.go:252:6 flow_dynamic_first__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	var i flow_dynamic_first__ref_get = flow_dynamic_first__ref_x{n: x}
	if rt.D() {
		i = flow_dynamic_first__ref_y{n: y}
	}
	r := i.get()
	sink(r)
}

type ctrl_1__call_get interface{ get() int }

type ctrl_1__call_x struct{ n int }

func (x ctrl_1__call_x) get() int {rt.P("fixture.go:273:25 ctrl_1__call_x.get")
	return x.n
}

type ctrl_1__call_y struct{ n int }

func (y ctrl_1__call_y) get() int {rt.P("fixture.go:279:25 ctrl_1__call_y.get")
	return y.n + -5
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:283:6 ctxCallC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	var i ctrl_1__call_get = ctrl_1__call_x{n: x}
	if rt.D() {
		i = ctrl_1__call_y{n: y}
	}
	r := i.get()
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:296:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type ctrl_1__generic_get interface{ get() int }

type ctrl_1__generic_x struct{ n int }

func (x ctrl_1__generic_x) get() int {rt.P("fixture.go:305:28 ctrl_1__generic_x.get")
	return x.n
}

type ctrl_1__generic_y struct{ n int }

func (y ctrl_1__generic_y) get() int {rt.P("fixture.go:311:28 ctrl_1__generic_y.get")
	return y.n + -5
}

func ctrl_1__generic() {rt.P("fixture.go:315:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:320:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	var i ctrl_1__generic_get = ctrl_1__generic_x{n: x}
	if rt.D() {
		i = ctrl_1__generic_y{n: y}
	}
	r := i.get()
	sink(r)
}

type ctrl_1__file_get interface{ get() int }

type ctrl_1__file_x struct{ n int }

func (x ctrl_1__file_x) get() int {rt.P("fixture.go:338:25 ctrl_1__file_x.get")
	return x.n
}

type ctrl_1__file_y struct{ n int }

func (y ctrl_1__file_y) get() int {rt.P("fixture.go:344:25 ctrl_1__file_y.get")
	return y.n + -5
}

func ctrl_1__file() {rt.P("fixture.go:348:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:353:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

type ctrl_1__closure_get interface{ get() int }

type ctrl_1__closure_x struct{ n int }

func (x ctrl_1__closure_x) get() int {rt.P("fixture.go:362:28 ctrl_1__closure_x.get")
	return x.n
}

type ctrl_1__closure_y struct{ n int }

func (y ctrl_1__closure_y) get() int {rt.P("fixture.go:368:28 ctrl_1__closure_y.get")
	return y.n + -5
}

func ctrl_1__closure() {rt.P("fixture.go:372:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:374:11 func-lit")
		x := 10
		y := 20
		u := ctxSrc
		_ = u
		var i ctrl_1__closure_get = ctrl_1__closure_x{n: x}
		if rt.D() {
			i = ctrl_1__closure_y{n: y}
		}
		r := i.get()
		sink(r)
	}
	ctxCl()
}

type ctrl_1__iface_get interface{ get() int }

type ctrl_1__iface_x struct{ n int }

func (x ctrl_1__iface_x) get() int {rt.P("fixture.go:393:26 ctrl_1__iface_x.get")
	return x.n
}

type ctrl_1__iface_y struct{ n int }

func (y ctrl_1__iface_y) get() int {rt.P("fixture.go:399:26 ctrl_1__iface_y.get")
	return y.n + -5
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:407:17 ctxImplC.Run")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	var i ctrl_1__iface_get = ctrl_1__iface_x{n: x}
	if rt.D() {
		i = ctrl_1__iface_y{n: y}
	}
	r := i.get()
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:420:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctrl_1__field_get interface{ get() int }

type ctrl_1__field_x struct{ n int }

func (x ctrl_1__field_x) get() int {rt.P("fixture.go:430:26 ctrl_1__field_x.get")
	return x.n
}

type ctrl_1__field_y struct{ n int }

func (y ctrl_1__field_y) get() int {rt.P("fixture.go:436:26 ctrl_1__field_y.get")
	return y.n + -5
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:442:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	var i ctrl_1__field_get = ctrl_1__field_x{n: x}
	if rt.D() {
		i = ctrl_1__field_y{n: y}
	}
	r := i.get()
	sink(r)
}

type ctrl_1__elem_get interface{ get() int }

type ctrl_1__elem_x struct{ n int }

func (x ctrl_1__elem_x) get() int {rt.P("fixture.go:463:25 ctrl_1__elem_x.get")
	return x.n
}

type ctrl_1__elem_y struct{ n int }

func (y ctrl_1__elem_y) get() int {rt.P("fixture.go:469:25 ctrl_1__elem_y.get")
	return y.n + -5
}

func ctrl_1__elem() {rt.P("fixture.go:473:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	var i ctrl_1__elem_get = ctrl_1__elem_x{n: x}
	if rt.D() {
		i = ctrl_1__elem_y{n: y}
	}
	r := i.get()
	sink(r)
}

type ctrl_1__ref_get interface{ get() int }

type ctrl_1__ref_x struct{ n int }

func (x ctrl_1__ref_x) get() int {rt.P("fixture.go:493:24 ctrl_1__ref_x.get")
	return x.n
}

type ctrl_1__ref_y struct{ n int }

func (y ctrl_1__ref_y) get() int {rt.P("fixture.go:499:24 ctrl_1__ref_y.get")
	return y.n + -5
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:503:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:507:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	var i ctrl_1__ref_get = ctrl_1__ref_x{n: x}
	if rt.D() {
		i = ctrl_1__ref_y{n: y}
	}
	r := i.get()
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_dynamic_first__call": flow_dynamic_first__call,
	"flow_dynamic_first__generic": flow_dynamic_first__generic,
	"flow_dynamic_first__file": flow_dynamic_first__file,
	"flow_dynamic_first__pkg": flow_dynamic_first__pkg,
	"flow_dynamic_first__closure": flow_dynamic_first__closure,
	"flow_dynamic_first__iface": flow_dynamic_first__iface,
	"flow_dynamic_first__field": flow_dynamic_first__field,
	"flow_dynamic_first__elem": flow_dynamic_first__elem,
	"flow_dynamic_first__ref": flow_dynamic_first__ref,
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
