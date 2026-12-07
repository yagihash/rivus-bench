package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/deferstmt--panic/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_panic_value__call_recover(a int) (r int) {rt.P("fixture.go:14:6 flow_panic_value__call_recover")
	defer func() {rt.P("fixture.go:15:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:22:6 ctxCallE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__call_recover(a)
	sink(r)
}

func flow_panic_value__call() {rt.P("fixture.go:30:6 flow_panic_value__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_panic_value__generic_recover(a int) (r int) {rt.P("fixture.go:35:6 flow_panic_value__generic_recover")
	defer func() {rt.P("fixture.go:36:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func flow_panic_value__generic() {rt.P("fixture.go:43:6 flow_panic_value__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:48:6 ctxGenE")
	ctxSrc := int(ctxP)
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__generic_recover(a)
	sink(r)
}

func flow_panic_value__file_recover(a int) (r int) {rt.P("fixture.go:57:6 flow_panic_value__file_recover")
	defer func() {rt.P("fixture.go:58:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func flow_panic_value__file() {rt.P("fixture.go:65:6 flow_panic_value__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_panic_value__pkg() {rt.P("fixture.go:70:6 flow_panic_value__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_panic_value__closure_recover(a int) (r int) {rt.P("fixture.go:75:6 flow_panic_value__closure_recover")
	defer func() {rt.P("fixture.go:76:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func flow_panic_value__closure() {rt.P("fixture.go:83:6 flow_panic_value__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:85:11 func-lit")
		a := ctxSrc
		u := 20
		_ = u
		r := flow_panic_value__closure_recover(a)
		sink(r)
	}
	ctxCl()
}

func flow_panic_value__iface_recover(a int) (r int) {rt.P("fixture.go:95:6 flow_panic_value__iface_recover")
	defer func() {rt.P("fixture.go:96:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:107:17 ctxImplE.Run")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__iface_recover(a)
	sink(r)
}

func flow_panic_value__iface() {rt.P("fixture.go:115:6 flow_panic_value__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flow_panic_value__field_recover(a int) (r int) {rt.P("fixture.go:121:6 flow_panic_value__field_recover")
	defer func() {rt.P("fixture.go:122:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

type ctxBoxE struct{ f int }

func flow_panic_value__field() {rt.P("fixture.go:131:6 flow_panic_value__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__field_recover(a)
	sink(r)
}

func flow_panic_value__elem_recover(a int) (r int) {rt.P("fixture.go:143:6 flow_panic_value__elem_recover")
	defer func() {rt.P("fixture.go:144:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func flow_panic_value__elem() {rt.P("fixture.go:151:6 flow_panic_value__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__elem_recover(a)
	sink(r)
}

func flow_panic_value__ref_recover(a int) (r int) {rt.P("fixture.go:162:6 flow_panic_value__ref_recover")
	defer func() {rt.P("fixture.go:163:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:170:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_panic_value__ref() {rt.P("fixture.go:174:6 flow_panic_value__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__ref_recover(a)
	sink(r)
}

func ctrl_1__call_recover(a int) (r int) {rt.P("fixture.go:186:6 ctrl_1__call_recover")
	defer func() {rt.P("fixture.go:187:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:194:6 ctxCallC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__call_recover(a)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:202:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic_recover(a int) (r int) {rt.P("fixture.go:207:6 ctrl_1__generic_recover")
	defer func() {rt.P("fixture.go:208:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctrl_1__generic() {rt.P("fixture.go:215:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:220:6 ctxGenC")
	ctxSrc := int(ctxP)
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__generic_recover(a)
	sink(r)
}

func ctrl_1__file_recover(a int) (r int) {rt.P("fixture.go:229:6 ctrl_1__file_recover")
	defer func() {rt.P("fixture.go:230:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctrl_1__file() {rt.P("fixture.go:237:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:242:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure_recover(a int) (r int) {rt.P("fixture.go:247:6 ctrl_1__closure_recover")
	defer func() {rt.P("fixture.go:248:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctrl_1__closure() {rt.P("fixture.go:255:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:257:11 func-lit")
		a := 10
		u := ctxSrc
		_ = u
		r := ctrl_1__closure_recover(a)
		sink(r)
	}
	ctxCl()
}

func ctrl_1__iface_recover(a int) (r int) {rt.P("fixture.go:267:6 ctrl_1__iface_recover")
	defer func() {rt.P("fixture.go:268:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:279:17 ctxImplC.Run")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__iface_recover(a)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:287:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func ctrl_1__field_recover(a int) (r int) {rt.P("fixture.go:293:6 ctrl_1__field_recover")
	defer func() {rt.P("fixture.go:294:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:303:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__field_recover(a)
	sink(r)
}

func ctrl_1__elem_recover(a int) (r int) {rt.P("fixture.go:315:6 ctrl_1__elem_recover")
	defer func() {rt.P("fixture.go:316:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctrl_1__elem() {rt.P("fixture.go:323:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__elem_recover(a)
	sink(r)
}

func ctrl_1__ref_recover(a int) (r int) {rt.P("fixture.go:334:6 ctrl_1__ref_recover")
	defer func() {rt.P("fixture.go:335:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:342:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:346:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__ref_recover(a)
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_panic_value__call": flow_panic_value__call,
	"flow_panic_value__generic": flow_panic_value__generic,
	"flow_panic_value__file": flow_panic_value__file,
	"flow_panic_value__pkg": flow_panic_value__pkg,
	"flow_panic_value__closure": flow_panic_value__closure,
	"flow_panic_value__iface": flow_panic_value__iface,
	"flow_panic_value__field": flow_panic_value__field,
	"flow_panic_value__elem": flow_panic_value__elem,
	"flow_panic_value__ref": flow_panic_value__ref,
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
