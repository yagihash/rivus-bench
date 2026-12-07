package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_defer_result__call_named(a int) (r int) {rt.P("fixture.go:13:6 flow_defer_result__call_named")
	defer func() {rt.P("fixture.go:14:8 func-lit")
		r += a
	}()
	return 0
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:20:6 ctxCallE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__call_named(a)
	sink(r)
}

func flow_defer_result__call() {rt.P("fixture.go:28:6 flow_defer_result__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_defer_result__generic_named(a int) (r int) {rt.P("fixture.go:33:6 flow_defer_result__generic_named")
	defer func() {rt.P("fixture.go:34:8 func-lit")
		r += a
	}()
	return 0
}

func flow_defer_result__generic() {rt.P("fixture.go:40:6 flow_defer_result__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:45:6 ctxGenE")
	ctxSrc := int(ctxP)
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__generic_named(a)
	sink(r)
}

func flow_defer_result__closure_named(a int) (r int) {rt.P("fixture.go:54:6 flow_defer_result__closure_named")
	defer func() {rt.P("fixture.go:55:8 func-lit")
		r += a
	}()
	return 0
}

func flow_defer_result__closure() {rt.P("fixture.go:61:6 flow_defer_result__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:63:11 func-lit")
		a := ctxSrc
		u := 20
		_ = u
		r := flow_defer_result__closure_named(a)
		sink(r)
	}
	ctxCl()
}

func flow_defer_result__iface_named(a int) (r int) {rt.P("fixture.go:73:6 flow_defer_result__iface_named")
	defer func() {rt.P("fixture.go:74:8 func-lit")
		r += a
	}()
	return 0
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:84:17 ctxImplE.Run")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__iface_named(a)
	sink(r)
}

func flow_defer_result__iface() {rt.P("fixture.go:92:6 flow_defer_result__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flow_defer_result__field_named(a int) (r int) {rt.P("fixture.go:98:6 flow_defer_result__field_named")
	defer func() {rt.P("fixture.go:99:8 func-lit")
		r += a
	}()
	return 0
}

type ctxBoxE struct{ f int }

func flow_defer_result__field() {rt.P("fixture.go:107:6 flow_defer_result__field")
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

func flow_defer_result__elem_named(a int) (r int) {rt.P("fixture.go:119:6 flow_defer_result__elem_named")
	defer func() {rt.P("fixture.go:120:8 func-lit")
		r += a
	}()
	return 0
}

func flow_defer_result__elem() {rt.P("fixture.go:126:6 flow_defer_result__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	a := ctxSrc
	u := 20
	_ = u
	r := flow_defer_result__elem_named(a)
	sink(r)
}

func flow_defer_result__ref_named(a int) (r int) {rt.P("fixture.go:137:6 flow_defer_result__ref_named")
	defer func() {rt.P("fixture.go:138:8 func-lit")
		r += a
	}()
	return 0
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:144:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_defer_result__ref() {rt.P("fixture.go:148:6 flow_defer_result__ref")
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

func ctrl_1__call_named(a int) (r int) {rt.P("fixture.go:160:6 ctrl_1__call_named")
	defer func() {rt.P("fixture.go:161:8 func-lit")
		r += a
	}()
	return 0
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:167:6 ctxCallC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__call_named(a)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:175:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic_named(a int) (r int) {rt.P("fixture.go:180:6 ctrl_1__generic_named")
	defer func() {rt.P("fixture.go:181:8 func-lit")
		r += a
	}()
	return 0
}

func ctrl_1__generic() {rt.P("fixture.go:187:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:192:6 ctxGenC")
	ctxSrc := int(ctxP)
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__generic_named(a)
	sink(r)
}

func ctrl_1__closure_named(a int) (r int) {rt.P("fixture.go:201:6 ctrl_1__closure_named")
	defer func() {rt.P("fixture.go:202:8 func-lit")
		r += a
	}()
	return 0
}

func ctrl_1__closure() {rt.P("fixture.go:208:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:210:11 func-lit")
		a := 10
		u := ctxSrc
		_ = u
		r := ctrl_1__closure_named(a)
		sink(r)
	}
	ctxCl()
}

func ctrl_1__iface_named(a int) (r int) {rt.P("fixture.go:220:6 ctrl_1__iface_named")
	defer func() {rt.P("fixture.go:221:8 func-lit")
		r += a
	}()
	return 0
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:231:17 ctxImplC.Run")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__iface_named(a)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:239:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func ctrl_1__field_named(a int) (r int) {rt.P("fixture.go:245:6 ctrl_1__field_named")
	defer func() {rt.P("fixture.go:246:8 func-lit")
		r += a
	}()
	return 0
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:254:6 ctrl_1__field")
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

func ctrl_1__elem_named(a int) (r int) {rt.P("fixture.go:266:6 ctrl_1__elem_named")
	defer func() {rt.P("fixture.go:267:8 func-lit")
		r += a
	}()
	return 0
}

func ctrl_1__elem() {rt.P("fixture.go:273:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__elem_named(a)
	sink(r)
}

func ctrl_1__ref_named(a int) (r int) {rt.P("fixture.go:284:6 ctrl_1__ref_named")
	defer func() {rt.P("fixture.go:285:8 func-lit")
		r += a
	}()
	return 0
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:291:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:295:6 ctrl_1__ref")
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
	"flow_defer_result__closure": flow_defer_result__closure,
	"flow_defer_result__iface": flow_defer_result__iface,
	"flow_defer_result__field": flow_defer_result__field,
	"flow_defer_result__elem": flow_defer_result__elem,
	"flow_defer_result__ref": flow_defer_result__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
