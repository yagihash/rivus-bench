package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_panic_value__call_recover(a int) (r int) {rt.P("fixture.go:13:6 flow_panic_value__call_recover")
	defer func() {rt.P("fixture.go:14:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:21:6 ctxCallE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__call_recover(a)
	sink(r)
}

func flow_panic_value__call() {rt.P("fixture.go:29:6 flow_panic_value__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_panic_value__generic_recover(a int) (r int) {rt.P("fixture.go:34:6 flow_panic_value__generic_recover")
	defer func() {rt.P("fixture.go:35:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func flow_panic_value__generic() {rt.P("fixture.go:42:6 flow_panic_value__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:47:6 ctxGenE")
	ctxSrc := int(ctxP)
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__generic_recover(a)
	sink(r)
}

func flow_panic_value__closure_recover(a int) (r int) {rt.P("fixture.go:56:6 flow_panic_value__closure_recover")
	defer func() {rt.P("fixture.go:57:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func flow_panic_value__closure() {rt.P("fixture.go:64:6 flow_panic_value__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:66:11 func-lit")
		a := ctxSrc
		u := 20
		_ = u
		r := flow_panic_value__closure_recover(a)
		sink(r)
	}
	ctxCl()
}

func flow_panic_value__iface_recover(a int) (r int) {rt.P("fixture.go:76:6 flow_panic_value__iface_recover")
	defer func() {rt.P("fixture.go:77:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:88:17 ctxImplE.Run")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__iface_recover(a)
	sink(r)
}

func flow_panic_value__iface() {rt.P("fixture.go:96:6 flow_panic_value__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flow_panic_value__field_recover(a int) (r int) {rt.P("fixture.go:102:6 flow_panic_value__field_recover")
	defer func() {rt.P("fixture.go:103:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

type ctxBoxE struct{ f int }

func flow_panic_value__field() {rt.P("fixture.go:112:6 flow_panic_value__field")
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

func flow_panic_value__elem_recover(a int) (r int) {rt.P("fixture.go:124:6 flow_panic_value__elem_recover")
	defer func() {rt.P("fixture.go:125:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func flow_panic_value__elem() {rt.P("fixture.go:132:6 flow_panic_value__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	a := ctxSrc
	u := 20
	_ = u
	r := flow_panic_value__elem_recover(a)
	sink(r)
}

func flow_panic_value__ref_recover(a int) (r int) {rt.P("fixture.go:143:6 flow_panic_value__ref_recover")
	defer func() {rt.P("fixture.go:144:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:151:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_panic_value__ref() {rt.P("fixture.go:155:6 flow_panic_value__ref")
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

func ctrl_1__call_recover(a int) (r int) {rt.P("fixture.go:167:6 ctrl_1__call_recover")
	defer func() {rt.P("fixture.go:168:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:175:6 ctxCallC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__call_recover(a)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:183:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic_recover(a int) (r int) {rt.P("fixture.go:188:6 ctrl_1__generic_recover")
	defer func() {rt.P("fixture.go:189:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctrl_1__generic() {rt.P("fixture.go:196:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:201:6 ctxGenC")
	ctxSrc := int(ctxP)
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__generic_recover(a)
	sink(r)
}

func ctrl_1__closure_recover(a int) (r int) {rt.P("fixture.go:210:6 ctrl_1__closure_recover")
	defer func() {rt.P("fixture.go:211:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctrl_1__closure() {rt.P("fixture.go:218:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:220:11 func-lit")
		a := 10
		u := ctxSrc
		_ = u
		r := ctrl_1__closure_recover(a)
		sink(r)
	}
	ctxCl()
}

func ctrl_1__iface_recover(a int) (r int) {rt.P("fixture.go:230:6 ctrl_1__iface_recover")
	defer func() {rt.P("fixture.go:231:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:242:17 ctxImplC.Run")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__iface_recover(a)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:250:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func ctrl_1__field_recover(a int) (r int) {rt.P("fixture.go:256:6 ctrl_1__field_recover")
	defer func() {rt.P("fixture.go:257:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:266:6 ctrl_1__field")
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

func ctrl_1__elem_recover(a int) (r int) {rt.P("fixture.go:278:6 ctrl_1__elem_recover")
	defer func() {rt.P("fixture.go:279:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctrl_1__elem() {rt.P("fixture.go:286:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__elem_recover(a)
	sink(r)
}

func ctrl_1__ref_recover(a int) (r int) {rt.P("fixture.go:297:6 ctrl_1__ref_recover")
	defer func() {rt.P("fixture.go:298:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	panic(a)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:305:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:309:6 ctrl_1__ref")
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
	"flow_panic_value__closure": flow_panic_value__closure,
	"flow_panic_value__iface": flow_panic_value__iface,
	"flow_panic_value__field": flow_panic_value__field,
	"flow_panic_value__elem": flow_panic_value__elem,
	"flow_panic_value__ref": flow_panic_value__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
