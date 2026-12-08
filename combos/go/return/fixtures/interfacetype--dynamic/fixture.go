package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/interfacetype--dynamic/carrier"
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

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:28:6 ctxCallE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	var i flow_dynamic_first__call_get = flow_dynamic_first__call_x{n: x}
	if rt.D() {
		i = flow_dynamic_first__call_y{n: y}
	}
	r := i.get()
	return r
}

func flow_dynamic_first__call() {rt.P("fixture.go:41:6 flow_dynamic_first__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

type flow_dynamic_first__generic_get interface{ get() int }

type flow_dynamic_first__generic_x struct{ n int }

func (x flow_dynamic_first__generic_x) get() int {rt.P("fixture.go:51:40 flow_dynamic_first__generic_x.get")
	return x.n
}

type flow_dynamic_first__generic_y struct{ n int }

func (y flow_dynamic_first__generic_y) get() int {rt.P("fixture.go:57:40 flow_dynamic_first__generic_y.get")
	return y.n + -5
}

func flow_dynamic_first__generic() {rt.P("fixture.go:61:6 flow_dynamic_first__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:67:6 ctxGenE")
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
	return r
}

type flow_dynamic_first__file_get interface{ get() int }

type flow_dynamic_first__file_x struct{ n int }

func (x flow_dynamic_first__file_x) get() int {rt.P("fixture.go:85:37 flow_dynamic_first__file_x.get")
	return x.n
}

type flow_dynamic_first__file_y struct{ n int }

func (y flow_dynamic_first__file_y) get() int {rt.P("fixture.go:91:37 flow_dynamic_first__file_y.get")
	return y.n + -5
}

func flow_dynamic_first__file() {rt.P("fixture.go:95:6 flow_dynamic_first__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_dynamic_first__pkg() {rt.P("fixture.go:101:6 flow_dynamic_first__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

type flow_dynamic_first__closure_get interface{ get() int }

type flow_dynamic_first__closure_x struct{ n int }

func (x flow_dynamic_first__closure_x) get() int {rt.P("fixture.go:111:40 flow_dynamic_first__closure_x.get")
	return x.n
}

type flow_dynamic_first__closure_y struct{ n int }

func (y flow_dynamic_first__closure_y) get() int {rt.P("fixture.go:117:40 flow_dynamic_first__closure_y.get")
	return y.n + -5
}

func flow_dynamic_first__closure() {rt.P("fixture.go:121:6 flow_dynamic_first__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:123:11 func-lit")
		x := ctxSrc
		y := 20
		u := 30
		_ = u
		var i flow_dynamic_first__closure_get = flow_dynamic_first__closure_x{n: x}
		if rt.D() {
			i = flow_dynamic_first__closure_y{n: y}
		}
		r := i.get()
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type flow_dynamic_first__iface_get interface{ get() int }

type flow_dynamic_first__iface_x struct{ n int }

func (x flow_dynamic_first__iface_x) get() int {rt.P("fixture.go:143:38 flow_dynamic_first__iface_x.get")
	return x.n
}

type flow_dynamic_first__iface_y struct{ n int }

func (y flow_dynamic_first__iface_y) get() int {rt.P("fixture.go:149:38 flow_dynamic_first__iface_y.get")
	return y.n + -5
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:157:17 ctxImplE.Run")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	var i flow_dynamic_first__iface_get = flow_dynamic_first__iface_x{n: x}
	if rt.D() {
		i = flow_dynamic_first__iface_y{n: y}
	}
	r := i.get()
	return r
}

func flow_dynamic_first__iface() {rt.P("fixture.go:170:6 flow_dynamic_first__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flow_dynamic_first__field_get interface{ get() int }

type flow_dynamic_first__field_x struct{ n int }

func (x flow_dynamic_first__field_x) get() int {rt.P("fixture.go:181:38 flow_dynamic_first__field_x.get")
	return x.n
}

type flow_dynamic_first__field_y struct{ n int }

func (y flow_dynamic_first__field_y) get() int {rt.P("fixture.go:187:38 flow_dynamic_first__field_y.get")
	return y.n + -5
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:193:22 ctxBoxE.Run")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	var i flow_dynamic_first__field_get = flow_dynamic_first__field_x{n: x}
	if rt.D() {
		i = flow_dynamic_first__field_y{n: y}
	}
	r := i.get()
	ctxB.f = r
}

func flow_dynamic_first__field() {rt.P("fixture.go:206:6 flow_dynamic_first__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flow_dynamic_first__elem_get interface{ get() int }

type flow_dynamic_first__elem_x struct{ n int }

func (x flow_dynamic_first__elem_x) get() int {rt.P("fixture.go:218:37 flow_dynamic_first__elem_x.get")
	return x.n
}

type flow_dynamic_first__elem_y struct{ n int }

func (y flow_dynamic_first__elem_y) get() int {rt.P("fixture.go:224:37 flow_dynamic_first__elem_y.get")
	return y.n + -5
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:228:6 ctxElemE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	var i flow_dynamic_first__elem_get = flow_dynamic_first__elem_x{n: x}
	if rt.D() {
		i = flow_dynamic_first__elem_y{n: y}
	}
	r := i.get()
	return []int{r}
}

func flow_dynamic_first__elem() {rt.P("fixture.go:241:6 flow_dynamic_first__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flow_dynamic_first__ref_get interface{ get() int }

type flow_dynamic_first__ref_x struct{ n int }

func (x flow_dynamic_first__ref_x) get() int {rt.P("fixture.go:252:36 flow_dynamic_first__ref_x.get")
	return x.n
}

type flow_dynamic_first__ref_y struct{ n int }

func (y flow_dynamic_first__ref_y) get() int {rt.P("fixture.go:258:36 flow_dynamic_first__ref_y.get")
	return y.n + -5
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:262:6 ctxOutE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	var i flow_dynamic_first__ref_get = flow_dynamic_first__ref_x{n: x}
	if rt.D() {
		i = flow_dynamic_first__ref_y{n: y}
	}
	r := i.get()
	*ctxO = r
}

func flow_dynamic_first__ref() {rt.P("fixture.go:275:6 flow_dynamic_first__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type ctrl_1__call_get interface{ get() int }

type ctrl_1__call_x struct{ n int }

func (x ctrl_1__call_x) get() int {rt.P("fixture.go:287:25 ctrl_1__call_x.get")
	return x.n
}

type ctrl_1__call_y struct{ n int }

func (y ctrl_1__call_y) get() int {rt.P("fixture.go:293:25 ctrl_1__call_y.get")
	return y.n + -5
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:297:6 ctxCallC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	var i ctrl_1__call_get = ctrl_1__call_x{n: x}
	if rt.D() {
		i = ctrl_1__call_y{n: y}
	}
	r := i.get()
	return r
}

func ctrl_1__call() {rt.P("fixture.go:310:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type ctrl_1__generic_get interface{ get() int }

type ctrl_1__generic_x struct{ n int }

func (x ctrl_1__generic_x) get() int {rt.P("fixture.go:320:28 ctrl_1__generic_x.get")
	return x.n
}

type ctrl_1__generic_y struct{ n int }

func (y ctrl_1__generic_y) get() int {rt.P("fixture.go:326:28 ctrl_1__generic_y.get")
	return y.n + -5
}

func ctrl_1__generic() {rt.P("fixture.go:330:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:336:6 ctxGenC")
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
	return r
}

type ctrl_1__file_get interface{ get() int }

type ctrl_1__file_x struct{ n int }

func (x ctrl_1__file_x) get() int {rt.P("fixture.go:354:25 ctrl_1__file_x.get")
	return x.n
}

type ctrl_1__file_y struct{ n int }

func (y ctrl_1__file_y) get() int {rt.P("fixture.go:360:25 ctrl_1__file_y.get")
	return y.n + -5
}

func ctrl_1__file() {rt.P("fixture.go:364:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:370:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

type ctrl_1__closure_get interface{ get() int }

type ctrl_1__closure_x struct{ n int }

func (x ctrl_1__closure_x) get() int {rt.P("fixture.go:380:28 ctrl_1__closure_x.get")
	return x.n
}

type ctrl_1__closure_y struct{ n int }

func (y ctrl_1__closure_y) get() int {rt.P("fixture.go:386:28 ctrl_1__closure_y.get")
	return y.n + -5
}

func ctrl_1__closure() {rt.P("fixture.go:390:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:392:11 func-lit")
		x := 10
		y := 20
		u := ctxSrc
		_ = u
		var i ctrl_1__closure_get = ctrl_1__closure_x{n: x}
		if rt.D() {
			i = ctrl_1__closure_y{n: y}
		}
		r := i.get()
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctrl_1__iface_get interface{ get() int }

type ctrl_1__iface_x struct{ n int }

func (x ctrl_1__iface_x) get() int {rt.P("fixture.go:412:26 ctrl_1__iface_x.get")
	return x.n
}

type ctrl_1__iface_y struct{ n int }

func (y ctrl_1__iface_y) get() int {rt.P("fixture.go:418:26 ctrl_1__iface_y.get")
	return y.n + -5
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:426:17 ctxImplC.Run")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	var i ctrl_1__iface_get = ctrl_1__iface_x{n: x}
	if rt.D() {
		i = ctrl_1__iface_y{n: y}
	}
	r := i.get()
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:439:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctrl_1__field_get interface{ get() int }

type ctrl_1__field_x struct{ n int }

func (x ctrl_1__field_x) get() int {rt.P("fixture.go:450:26 ctrl_1__field_x.get")
	return x.n
}

type ctrl_1__field_y struct{ n int }

func (y ctrl_1__field_y) get() int {rt.P("fixture.go:456:26 ctrl_1__field_y.get")
	return y.n + -5
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:462:22 ctxBoxC.Run")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	var i ctrl_1__field_get = ctrl_1__field_x{n: x}
	if rt.D() {
		i = ctrl_1__field_y{n: y}
	}
	r := i.get()
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:475:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type ctrl_1__elem_get interface{ get() int }

type ctrl_1__elem_x struct{ n int }

func (x ctrl_1__elem_x) get() int {rt.P("fixture.go:487:25 ctrl_1__elem_x.get")
	return x.n
}

type ctrl_1__elem_y struct{ n int }

func (y ctrl_1__elem_y) get() int {rt.P("fixture.go:493:25 ctrl_1__elem_y.get")
	return y.n + -5
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:497:6 ctxElemC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	var i ctrl_1__elem_get = ctrl_1__elem_x{n: x}
	if rt.D() {
		i = ctrl_1__elem_y{n: y}
	}
	r := i.get()
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:510:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type ctrl_1__ref_get interface{ get() int }

type ctrl_1__ref_x struct{ n int }

func (x ctrl_1__ref_x) get() int {rt.P("fixture.go:521:24 ctrl_1__ref_x.get")
	return x.n
}

type ctrl_1__ref_y struct{ n int }

func (y ctrl_1__ref_y) get() int {rt.P("fixture.go:527:24 ctrl_1__ref_y.get")
	return y.n + -5
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:531:6 ctxOutC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	var i ctrl_1__ref_get = ctrl_1__ref_x{n: x}
	if rt.D() {
		i = ctrl_1__ref_y{n: y}
	}
	r := i.get()
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:544:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
