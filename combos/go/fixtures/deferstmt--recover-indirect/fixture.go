package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_indirect_recover__call_try() any {rt.P("fixture.go:13:6 flow_indirect_recover__call_try")
	return recover()
}

func flow_indirect_recover__call_indirect(a int) (r int) {rt.P("fixture.go:17:6 flow_indirect_recover__call_indirect")
	defer func() {rt.P("fixture.go:18:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:22:8 func-lit")
		x := flow_indirect_recover__call_try()
		_ = x
	}()
	panic(a)
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:29:6 ctxCallE")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__call_indirect(a)
	sink(r)
}

func flow_indirect_recover__call() {rt.P("fixture.go:37:6 flow_indirect_recover__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_indirect_recover__generic_try() any {rt.P("fixture.go:42:6 flow_indirect_recover__generic_try")
	return recover()
}

func flow_indirect_recover__generic_indirect(a int) (r int) {rt.P("fixture.go:46:6 flow_indirect_recover__generic_indirect")
	defer func() {rt.P("fixture.go:47:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:51:8 func-lit")
		x := flow_indirect_recover__generic_try()
		_ = x
	}()
	panic(a)
}

func flow_indirect_recover__generic() {rt.P("fixture.go:58:6 flow_indirect_recover__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:63:6 ctxGenE")
	ctxSrc := int(ctxP)
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__generic_indirect(a)
	sink(r)
}

func flow_indirect_recover__closure_try() any {rt.P("fixture.go:72:6 flow_indirect_recover__closure_try")
	return recover()
}

func flow_indirect_recover__closure_indirect(a int) (r int) {rt.P("fixture.go:76:6 flow_indirect_recover__closure_indirect")
	defer func() {rt.P("fixture.go:77:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:81:8 func-lit")
		x := flow_indirect_recover__closure_try()
		_ = x
	}()
	panic(a)
}

func flow_indirect_recover__closure() {rt.P("fixture.go:88:6 flow_indirect_recover__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:90:11 func-lit")
		a := ctxSrc
		u := 20
		_ = u
		r := flow_indirect_recover__closure_indirect(a)
		sink(r)
	}
	ctxCl()
}

func flow_indirect_recover__iface_try() any {rt.P("fixture.go:100:6 flow_indirect_recover__iface_try")
	return recover()
}

func flow_indirect_recover__iface_indirect(a int) (r int) {rt.P("fixture.go:104:6 flow_indirect_recover__iface_indirect")
	defer func() {rt.P("fixture.go:105:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:109:8 func-lit")
		x := flow_indirect_recover__iface_try()
		_ = x
	}()
	panic(a)
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:120:17 ctxImplE.Run")
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__iface_indirect(a)
	sink(r)
}

func flow_indirect_recover__iface() {rt.P("fixture.go:128:6 flow_indirect_recover__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

func flow_indirect_recover__field_try() any {rt.P("fixture.go:134:6 flow_indirect_recover__field_try")
	return recover()
}

func flow_indirect_recover__field_indirect(a int) (r int) {rt.P("fixture.go:138:6 flow_indirect_recover__field_indirect")
	defer func() {rt.P("fixture.go:139:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:143:8 func-lit")
		x := flow_indirect_recover__field_try()
		_ = x
	}()
	panic(a)
}

type ctxBoxE struct{ f int }

func flow_indirect_recover__field() {rt.P("fixture.go:152:6 flow_indirect_recover__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__field_indirect(a)
	sink(r)
}

func flow_indirect_recover__elem_try() any {rt.P("fixture.go:164:6 flow_indirect_recover__elem_try")
	return recover()
}

func flow_indirect_recover__elem_indirect(a int) (r int) {rt.P("fixture.go:168:6 flow_indirect_recover__elem_indirect")
	defer func() {rt.P("fixture.go:169:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:173:8 func-lit")
		x := flow_indirect_recover__elem_try()
		_ = x
	}()
	panic(a)
}

func flow_indirect_recover__elem() {rt.P("fixture.go:180:6 flow_indirect_recover__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__elem_indirect(a)
	sink(r)
}

func flow_indirect_recover__ref_try() any {rt.P("fixture.go:191:6 flow_indirect_recover__ref_try")
	return recover()
}

func flow_indirect_recover__ref_indirect(a int) (r int) {rt.P("fixture.go:195:6 flow_indirect_recover__ref_indirect")
	defer func() {rt.P("fixture.go:196:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:200:8 func-lit")
		x := flow_indirect_recover__ref_try()
		_ = x
	}()
	panic(a)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:207:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_indirect_recover__ref() {rt.P("fixture.go:211:6 flow_indirect_recover__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := ctxSrc
	u := 20
	_ = u
	r := flow_indirect_recover__ref_indirect(a)
	sink(r)
}

func ctrl_1__call_try() any {rt.P("fixture.go:223:6 ctrl_1__call_try")
	return recover()
}

func ctrl_1__call_indirect(a int) (r int) {rt.P("fixture.go:227:6 ctrl_1__call_indirect")
	defer func() {rt.P("fixture.go:228:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:232:8 func-lit")
		x := ctrl_1__call_try()
		_ = x
	}()
	panic(a)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:239:6 ctxCallC")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__call_indirect(a)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:247:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic_try() any {rt.P("fixture.go:252:6 ctrl_1__generic_try")
	return recover()
}

func ctrl_1__generic_indirect(a int) (r int) {rt.P("fixture.go:256:6 ctrl_1__generic_indirect")
	defer func() {rt.P("fixture.go:257:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:261:8 func-lit")
		x := ctrl_1__generic_try()
		_ = x
	}()
	panic(a)
}

func ctrl_1__generic() {rt.P("fixture.go:268:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:273:6 ctxGenC")
	ctxSrc := int(ctxP)
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__generic_indirect(a)
	sink(r)
}

func ctrl_1__closure_try() any {rt.P("fixture.go:282:6 ctrl_1__closure_try")
	return recover()
}

func ctrl_1__closure_indirect(a int) (r int) {rt.P("fixture.go:286:6 ctrl_1__closure_indirect")
	defer func() {rt.P("fixture.go:287:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:291:8 func-lit")
		x := ctrl_1__closure_try()
		_ = x
	}()
	panic(a)
}

func ctrl_1__closure() {rt.P("fixture.go:298:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:300:11 func-lit")
		a := 10
		u := ctxSrc
		_ = u
		r := ctrl_1__closure_indirect(a)
		sink(r)
	}
	ctxCl()
}

func ctrl_1__iface_try() any {rt.P("fixture.go:310:6 ctrl_1__iface_try")
	return recover()
}

func ctrl_1__iface_indirect(a int) (r int) {rt.P("fixture.go:314:6 ctrl_1__iface_indirect")
	defer func() {rt.P("fixture.go:315:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:319:8 func-lit")
		x := ctrl_1__iface_try()
		_ = x
	}()
	panic(a)
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:330:17 ctxImplC.Run")
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__iface_indirect(a)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:338:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

func ctrl_1__field_try() any {rt.P("fixture.go:344:6 ctrl_1__field_try")
	return recover()
}

func ctrl_1__field_indirect(a int) (r int) {rt.P("fixture.go:348:6 ctrl_1__field_indirect")
	defer func() {rt.P("fixture.go:349:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:353:8 func-lit")
		x := ctrl_1__field_try()
		_ = x
	}()
	panic(a)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:362:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__field_indirect(a)
	sink(r)
}

func ctrl_1__elem_try() any {rt.P("fixture.go:374:6 ctrl_1__elem_try")
	return recover()
}

func ctrl_1__elem_indirect(a int) (r int) {rt.P("fixture.go:378:6 ctrl_1__elem_indirect")
	defer func() {rt.P("fixture.go:379:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:383:8 func-lit")
		x := ctrl_1__elem_try()
		_ = x
	}()
	panic(a)
}

func ctrl_1__elem() {rt.P("fixture.go:390:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__elem_indirect(a)
	sink(r)
}

func ctrl_1__ref_try() any {rt.P("fixture.go:401:6 ctrl_1__ref_try")
	return recover()
}

func ctrl_1__ref_indirect(a int) (r int) {rt.P("fixture.go:405:6 ctrl_1__ref_indirect")
	defer func() {rt.P("fixture.go:406:8 func-lit")
		v := recover()
		r = v.(int)
	}()
	defer func() {rt.P("fixture.go:410:8 func-lit")
		x := ctrl_1__ref_try()
		_ = x
	}()
	panic(a)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:417:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:421:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	a := 10
	u := ctxSrc
	_ = u
	r := ctrl_1__ref_indirect(a)
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_indirect_recover__call": flow_indirect_recover__call,
	"flow_indirect_recover__generic": flow_indirect_recover__generic,
	"flow_indirect_recover__closure": flow_indirect_recover__closure,
	"flow_indirect_recover__iface": flow_indirect_recover__iface,
	"flow_indirect_recover__field": flow_indirect_recover__field,
	"flow_indirect_recover__elem": flow_indirect_recover__elem,
	"flow_indirect_recover__ref": flow_indirect_recover__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
