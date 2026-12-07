package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

type flow_dynamic_first__call_get interface{ get() int }

type flow_dynamic_first__call_x struct{ n int }

func (x flow_dynamic_first__call_x) get() int {rt.P("fixture.go:17:37 flow_dynamic_first__call_x.get")
	return x.n
}

type flow_dynamic_first__call_y struct{ n int }

func (y flow_dynamic_first__call_y) get() int {rt.P("fixture.go:23:37 flow_dynamic_first__call_y.get")
	return y.n + -5
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:27:6 ctxCallE")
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

func flow_dynamic_first__call() {rt.P("fixture.go:40:6 flow_dynamic_first__call")
	ctxS := source()
	ctxCallE(ctxS)
}

type flow_dynamic_first__generic_get interface{ get() int }

type flow_dynamic_first__generic_x struct{ n int }

func (x flow_dynamic_first__generic_x) get() int {rt.P("fixture.go:49:40 flow_dynamic_first__generic_x.get")
	return x.n
}

type flow_dynamic_first__generic_y struct{ n int }

func (y flow_dynamic_first__generic_y) get() int {rt.P("fixture.go:55:40 flow_dynamic_first__generic_y.get")
	return y.n + -5
}

func flow_dynamic_first__generic() {rt.P("fixture.go:59:6 flow_dynamic_first__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:64:6 ctxGenE")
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

type flow_dynamic_first__closure_get interface{ get() int }

type flow_dynamic_first__closure_x struct{ n int }

func (x flow_dynamic_first__closure_x) get() int {rt.P("fixture.go:82:40 flow_dynamic_first__closure_x.get")
	return x.n
}

type flow_dynamic_first__closure_y struct{ n int }

func (y flow_dynamic_first__closure_y) get() int {rt.P("fixture.go:88:40 flow_dynamic_first__closure_y.get")
	return y.n + -5
}

func flow_dynamic_first__closure() {rt.P("fixture.go:92:6 flow_dynamic_first__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:94:11 func-lit")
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

func (x flow_dynamic_first__iface_x) get() int {rt.P("fixture.go:113:38 flow_dynamic_first__iface_x.get")
	return x.n
}

type flow_dynamic_first__iface_y struct{ n int }

func (y flow_dynamic_first__iface_y) get() int {rt.P("fixture.go:119:38 flow_dynamic_first__iface_y.get")
	return y.n + -5
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:127:17 ctxImplE.Run")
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

func flow_dynamic_first__iface() {rt.P("fixture.go:140:6 flow_dynamic_first__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type flow_dynamic_first__field_get interface{ get() int }

type flow_dynamic_first__field_x struct{ n int }

func (x flow_dynamic_first__field_x) get() int {rt.P("fixture.go:150:38 flow_dynamic_first__field_x.get")
	return x.n
}

type flow_dynamic_first__field_y struct{ n int }

func (y flow_dynamic_first__field_y) get() int {rt.P("fixture.go:156:38 flow_dynamic_first__field_y.get")
	return y.n + -5
}

type ctxBoxE struct{ f int }

func flow_dynamic_first__field() {rt.P("fixture.go:162:6 flow_dynamic_first__field")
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

func (x flow_dynamic_first__elem_x) get() int {rt.P("fixture.go:183:37 flow_dynamic_first__elem_x.get")
	return x.n
}

type flow_dynamic_first__elem_y struct{ n int }

func (y flow_dynamic_first__elem_y) get() int {rt.P("fixture.go:189:37 flow_dynamic_first__elem_y.get")
	return y.n + -5
}

func flow_dynamic_first__elem() {rt.P("fixture.go:193:6 flow_dynamic_first__elem")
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

func (x flow_dynamic_first__ref_x) get() int {rt.P("fixture.go:213:36 flow_dynamic_first__ref_x.get")
	return x.n
}

type flow_dynamic_first__ref_y struct{ n int }

func (y flow_dynamic_first__ref_y) get() int {rt.P("fixture.go:219:36 flow_dynamic_first__ref_y.get")
	return y.n + -5
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:223:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_dynamic_first__ref() {rt.P("fixture.go:227:6 flow_dynamic_first__ref")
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

func (x ctrl_1__call_x) get() int {rt.P("fixture.go:248:25 ctrl_1__call_x.get")
	return x.n
}

type ctrl_1__call_y struct{ n int }

func (y ctrl_1__call_y) get() int {rt.P("fixture.go:254:25 ctrl_1__call_y.get")
	return y.n + -5
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:258:6 ctxCallC")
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

func ctrl_1__call() {rt.P("fixture.go:271:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

type ctrl_1__generic_get interface{ get() int }

type ctrl_1__generic_x struct{ n int }

func (x ctrl_1__generic_x) get() int {rt.P("fixture.go:280:28 ctrl_1__generic_x.get")
	return x.n
}

type ctrl_1__generic_y struct{ n int }

func (y ctrl_1__generic_y) get() int {rt.P("fixture.go:286:28 ctrl_1__generic_y.get")
	return y.n + -5
}

func ctrl_1__generic() {rt.P("fixture.go:290:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:295:6 ctxGenC")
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

type ctrl_1__closure_get interface{ get() int }

type ctrl_1__closure_x struct{ n int }

func (x ctrl_1__closure_x) get() int {rt.P("fixture.go:313:28 ctrl_1__closure_x.get")
	return x.n
}

type ctrl_1__closure_y struct{ n int }

func (y ctrl_1__closure_y) get() int {rt.P("fixture.go:319:28 ctrl_1__closure_y.get")
	return y.n + -5
}

func ctrl_1__closure() {rt.P("fixture.go:323:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:325:11 func-lit")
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

func (x ctrl_1__iface_x) get() int {rt.P("fixture.go:344:26 ctrl_1__iface_x.get")
	return x.n
}

type ctrl_1__iface_y struct{ n int }

func (y ctrl_1__iface_y) get() int {rt.P("fixture.go:350:26 ctrl_1__iface_y.get")
	return y.n + -5
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:358:17 ctxImplC.Run")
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

func ctrl_1__iface() {rt.P("fixture.go:371:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctrl_1__field_get interface{ get() int }

type ctrl_1__field_x struct{ n int }

func (x ctrl_1__field_x) get() int {rt.P("fixture.go:381:26 ctrl_1__field_x.get")
	return x.n
}

type ctrl_1__field_y struct{ n int }

func (y ctrl_1__field_y) get() int {rt.P("fixture.go:387:26 ctrl_1__field_y.get")
	return y.n + -5
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:393:6 ctrl_1__field")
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

func (x ctrl_1__elem_x) get() int {rt.P("fixture.go:414:25 ctrl_1__elem_x.get")
	return x.n
}

type ctrl_1__elem_y struct{ n int }

func (y ctrl_1__elem_y) get() int {rt.P("fixture.go:420:25 ctrl_1__elem_y.get")
	return y.n + -5
}

func ctrl_1__elem() {rt.P("fixture.go:424:6 ctrl_1__elem")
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

func (x ctrl_1__ref_x) get() int {rt.P("fixture.go:444:24 ctrl_1__ref_x.get")
	return x.n
}

type ctrl_1__ref_y struct{ n int }

func (y ctrl_1__ref_y) get() int {rt.P("fixture.go:450:24 ctrl_1__ref_y.get")
	return y.n + -5
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:454:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:458:6 ctrl_1__ref")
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
	"flow_dynamic_first__closure": flow_dynamic_first__closure,
	"flow_dynamic_first__iface": flow_dynamic_first__iface,
	"flow_dynamic_first__field": flow_dynamic_first__field,
	"flow_dynamic_first__elem": flow_dynamic_first__elem,
	"flow_dynamic_first__ref": flow_dynamic_first__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
