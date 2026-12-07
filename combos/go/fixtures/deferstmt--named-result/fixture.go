package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/deferstmt--named-result/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_defer_result__call_named(a int) (r int) {rt.P("fixture.go:14:6 flow_defer_result__call_named")
	defer func() {rt.P("fixture.go:15:8 func-lit")
		r += a
	}()
	return 0
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:21:6 ctxCallE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__call_named(a)
	sink(r)
}

func flow_defer_result__call() {rt.P("fixture.go:29:6 flow_defer_result__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_defer_result__generic_named(a int) (r int) {rt.P("fixture.go:34:6 flow_defer_result__generic_named")
	defer func() {rt.P("fixture.go:35:8 func-lit")
		r += a
	}()
	return 0
}

func flow_defer_result__generic() {rt.P("fixture.go:41:6 flow_defer_result__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:46:6 ctxGenE")
	ctxSrc := int(ctxP)
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__generic_named(a)
	sink(r)
}

func flow_defer_result__file_named(a int) (r int) {rt.P("fixture.go:55:6 flow_defer_result__file_named")
	defer func() {rt.P("fixture.go:56:8 func-lit")
		r += a
	}()
	return 0
}

func flow_defer_result__file() {rt.P("fixture.go:62:6 flow_defer_result__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_defer_result__pkg() {rt.P("fixture.go:67:6 flow_defer_result__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_defer_result__closure_named(a int) (r int) {rt.P("fixture.go:72:6 flow_defer_result__closure_named")
	defer func() {rt.P("fixture.go:73:8 func-lit")
		r += a
	}()
	return 0
}

func flow_defer_result__closure() {rt.P("fixture.go:79:6 flow_defer_result__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:81:11 func-lit")
		a := ctxSrc
		u := 20
		_ = u
		r := flow_defer_result__closure_named(a)
		sink(r)
	}
	ctxCl()
}

func flow_defer_result__iface_named(a int) (r int) {rt.P("fixture.go:91:6 flow_defer_result__iface_named")
	defer func() {rt.P("fixture.go:92:8 func-lit")
		r += a
	}()
	return 0
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:102:17 ctxImplE.Run")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__iface_named(a)
	sink(r)
}

func flow_defer_result__iface() {rt.P("fixture.go:110:6 flow_defer_result__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flow_defer_result__field_named(a int) (r int) {rt.P("fixture.go:116:6 flow_defer_result__field_named")
	defer func() {rt.P("fixture.go:117:8 func-lit")
		r += a
	}()
	return 0
}

type ctxBoxE struct{ f int }

func flow_defer_result__field() {rt.P("fixture.go:125:6 flow_defer_result__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__field_named(a)
	sink(r)
}

func flow_defer_result__elem_named(a int) (r int) {rt.P("fixture.go:137:6 flow_defer_result__elem_named")
	defer func() {rt.P("fixture.go:138:8 func-lit")
		r += a
	}()
	return 0
}

func flow_defer_result__elem() {rt.P("fixture.go:144:6 flow_defer_result__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__elem_named(a)
	sink(r)
}

func flow_defer_result__ref_named(a int) (r int) {rt.P("fixture.go:155:6 flow_defer_result__ref_named")
	defer func() {rt.P("fixture.go:156:8 func-lit")
		r += a
	}()
	return 0
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:162:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_defer_result__ref() {rt.P("fixture.go:166:6 flow_defer_result__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__ref_named(a)
	sink(r)
}

func ctrl_1__call_named(a int) (r int) {rt.P("fixture.go:178:6 ctrl_1__call_named")
	defer func() {rt.P("fixture.go:179:8 func-lit")
		r += a
	}()
	return 0
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:185:6 ctxCallC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__call_named(a)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:193:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic_named(a int) (r int) {rt.P("fixture.go:198:6 ctrl_1__generic_named")
	defer func() {rt.P("fixture.go:199:8 func-lit")
		r += a
	}()
	return 0
}

func ctrl_1__generic() {rt.P("fixture.go:205:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:210:6 ctxGenC")
	ctxSrc := int(ctxP)
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__generic_named(a)
	sink(r)
}

func ctrl_1__file_named(a int) (r int) {rt.P("fixture.go:219:6 ctrl_1__file_named")
	defer func() {rt.P("fixture.go:220:8 func-lit")
		r += a
	}()
	return 0
}

func ctrl_1__file() {rt.P("fixture.go:226:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:231:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure_named(a int) (r int) {rt.P("fixture.go:236:6 ctrl_1__closure_named")
	defer func() {rt.P("fixture.go:237:8 func-lit")
		r += a
	}()
	return 0
}

func ctrl_1__closure() {rt.P("fixture.go:243:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:245:11 func-lit")
		a := 10
		u := ctxSrc
		_ = u
		r := ctrl_1__closure_named(a)
		sink(r)
	}
	ctxCl()
}

func ctrl_1__iface_named(a int) (r int) {rt.P("fixture.go:255:6 ctrl_1__iface_named")
	defer func() {rt.P("fixture.go:256:8 func-lit")
		r += a
	}()
	return 0
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:266:17 ctxImplC.Run")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__iface_named(a)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:274:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func ctrl_1__field_named(a int) (r int) {rt.P("fixture.go:280:6 ctrl_1__field_named")
	defer func() {rt.P("fixture.go:281:8 func-lit")
		r += a
	}()
	return 0
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:289:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__field_named(a)
	sink(r)
}

func ctrl_1__elem_named(a int) (r int) {rt.P("fixture.go:301:6 ctrl_1__elem_named")
	defer func() {rt.P("fixture.go:302:8 func-lit")
		r += a
	}()
	return 0
}

func ctrl_1__elem() {rt.P("fixture.go:308:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__elem_named(a)
	sink(r)
}

func ctrl_1__ref_named(a int) (r int) {rt.P("fixture.go:319:6 ctrl_1__ref_named")
	defer func() {rt.P("fixture.go:320:8 func-lit")
		r += a
	}()
	return 0
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:326:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:330:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__ref_named(a)
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_defer_result__call": flow_defer_result__call,
	"flow_defer_result__generic": flow_defer_result__generic,
	"flow_defer_result__file": flow_defer_result__file,
	"flow_defer_result__pkg": flow_defer_result__pkg,
	"flow_defer_result__closure": flow_defer_result__closure,
	"flow_defer_result__iface": flow_defer_result__iface,
	"flow_defer_result__field": flow_defer_result__field,
	"flow_defer_result__elem": flow_defer_result__elem,
	"flow_defer_result__ref": flow_defer_result__ref,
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
