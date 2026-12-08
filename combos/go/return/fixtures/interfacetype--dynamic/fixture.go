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

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:27:6 ctxCallE")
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

func flow_dynamic_first__call() {rt.P("fixture.go:40:6 flow_dynamic_first__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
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
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:66:6 ctxGenE")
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

type flow_dynamic_first__closure_get interface{ get() int }

type flow_dynamic_first__closure_x struct{ n int }

func (x flow_dynamic_first__closure_x) get() int {rt.P("fixture.go:84:40 flow_dynamic_first__closure_x.get")
	return x.n
}

type flow_dynamic_first__closure_y struct{ n int }

func (y flow_dynamic_first__closure_y) get() int {rt.P("fixture.go:90:40 flow_dynamic_first__closure_y.get")
	return y.n + -5
}

func flow_dynamic_first__closure() {rt.P("fixture.go:94:6 flow_dynamic_first__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:96:11 func-lit")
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

func (x flow_dynamic_first__iface_x) get() int {rt.P("fixture.go:116:38 flow_dynamic_first__iface_x.get")
	return x.n
}

type flow_dynamic_first__iface_y struct{ n int }

func (y flow_dynamic_first__iface_y) get() int {rt.P("fixture.go:122:38 flow_dynamic_first__iface_y.get")
	return y.n + -5
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:130:17 ctxImplE.Run")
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

func flow_dynamic_first__iface() {rt.P("fixture.go:143:6 flow_dynamic_first__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type flow_dynamic_first__field_get interface{ get() int }

type flow_dynamic_first__field_x struct{ n int }

func (x flow_dynamic_first__field_x) get() int {rt.P("fixture.go:154:38 flow_dynamic_first__field_x.get")
	return x.n
}

type flow_dynamic_first__field_y struct{ n int }

func (y flow_dynamic_first__field_y) get() int {rt.P("fixture.go:160:38 flow_dynamic_first__field_y.get")
	return y.n + -5
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:166:22 ctxBoxE.Run")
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

func flow_dynamic_first__field() {rt.P("fixture.go:179:6 flow_dynamic_first__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type flow_dynamic_first__elem_get interface{ get() int }

type flow_dynamic_first__elem_x struct{ n int }

func (x flow_dynamic_first__elem_x) get() int {rt.P("fixture.go:191:37 flow_dynamic_first__elem_x.get")
	return x.n
}

type flow_dynamic_first__elem_y struct{ n int }

func (y flow_dynamic_first__elem_y) get() int {rt.P("fixture.go:197:37 flow_dynamic_first__elem_y.get")
	return y.n + -5
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:201:6 ctxElemE")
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

func flow_dynamic_first__elem() {rt.P("fixture.go:214:6 flow_dynamic_first__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type flow_dynamic_first__ref_get interface{ get() int }

type flow_dynamic_first__ref_x struct{ n int }

func (x flow_dynamic_first__ref_x) get() int {rt.P("fixture.go:225:36 flow_dynamic_first__ref_x.get")
	return x.n
}

type flow_dynamic_first__ref_y struct{ n int }

func (y flow_dynamic_first__ref_y) get() int {rt.P("fixture.go:231:36 flow_dynamic_first__ref_y.get")
	return y.n + -5
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:235:6 ctxOutE")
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

func flow_dynamic_first__ref() {rt.P("fixture.go:248:6 flow_dynamic_first__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

type ctrl_1__call_get interface{ get() int }

type ctrl_1__call_x struct{ n int }

func (x ctrl_1__call_x) get() int {rt.P("fixture.go:260:25 ctrl_1__call_x.get")
	return x.n
}

type ctrl_1__call_y struct{ n int }

func (y ctrl_1__call_y) get() int {rt.P("fixture.go:266:25 ctrl_1__call_y.get")
	return y.n + -5
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:270:6 ctxCallC")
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

func ctrl_1__call() {rt.P("fixture.go:283:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

type ctrl_1__generic_get interface{ get() int }

type ctrl_1__generic_x struct{ n int }

func (x ctrl_1__generic_x) get() int {rt.P("fixture.go:293:28 ctrl_1__generic_x.get")
	return x.n
}

type ctrl_1__generic_y struct{ n int }

func (y ctrl_1__generic_y) get() int {rt.P("fixture.go:299:28 ctrl_1__generic_y.get")
	return y.n + -5
}

func ctrl_1__generic() {rt.P("fixture.go:303:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:309:6 ctxGenC")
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

type ctrl_1__closure_get interface{ get() int }

type ctrl_1__closure_x struct{ n int }

func (x ctrl_1__closure_x) get() int {rt.P("fixture.go:327:28 ctrl_1__closure_x.get")
	return x.n
}

type ctrl_1__closure_y struct{ n int }

func (y ctrl_1__closure_y) get() int {rt.P("fixture.go:333:28 ctrl_1__closure_y.get")
	return y.n + -5
}

func ctrl_1__closure() {rt.P("fixture.go:337:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:339:11 func-lit")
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

func (x ctrl_1__iface_x) get() int {rt.P("fixture.go:359:26 ctrl_1__iface_x.get")
	return x.n
}

type ctrl_1__iface_y struct{ n int }

func (y ctrl_1__iface_y) get() int {rt.P("fixture.go:365:26 ctrl_1__iface_y.get")
	return y.n + -5
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:373:17 ctxImplC.Run")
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

func ctrl_1__iface() {rt.P("fixture.go:386:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctrl_1__field_get interface{ get() int }

type ctrl_1__field_x struct{ n int }

func (x ctrl_1__field_x) get() int {rt.P("fixture.go:397:26 ctrl_1__field_x.get")
	return x.n
}

type ctrl_1__field_y struct{ n int }

func (y ctrl_1__field_y) get() int {rt.P("fixture.go:403:26 ctrl_1__field_y.get")
	return y.n + -5
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:409:22 ctxBoxC.Run")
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

func ctrl_1__field() {rt.P("fixture.go:422:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

type ctrl_1__elem_get interface{ get() int }

type ctrl_1__elem_x struct{ n int }

func (x ctrl_1__elem_x) get() int {rt.P("fixture.go:434:25 ctrl_1__elem_x.get")
	return x.n
}

type ctrl_1__elem_y struct{ n int }

func (y ctrl_1__elem_y) get() int {rt.P("fixture.go:440:25 ctrl_1__elem_y.get")
	return y.n + -5
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:444:6 ctxElemC")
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

func ctrl_1__elem() {rt.P("fixture.go:457:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

type ctrl_1__ref_get interface{ get() int }

type ctrl_1__ref_x struct{ n int }

func (x ctrl_1__ref_x) get() int {rt.P("fixture.go:468:24 ctrl_1__ref_x.get")
	return x.n
}

type ctrl_1__ref_y struct{ n int }

func (y ctrl_1__ref_y) get() int {rt.P("fixture.go:474:24 ctrl_1__ref_y.get")
	return y.n + -5
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:478:6 ctxOutC")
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

func ctrl_1__ref() {rt.P("fixture.go:491:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
