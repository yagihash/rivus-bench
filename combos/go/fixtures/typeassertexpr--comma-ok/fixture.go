package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:13:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	var i any = x
	if rt.D() {
		i = 2.5
	}
	v, ok := i.(int)
	if !ok {
		v = -5
	}
	sink(v)
}

func flow_assert_value__call() {rt.P("fixture.go:28:6 flow_assert_value__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_assert_value__generic() {rt.P("fixture.go:33:6 flow_assert_value__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:38:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	var i any = x
	if rt.D() {
		i = 2.5
	}
	v, ok := i.(int)
	if !ok {
		v = -5
	}
	sink(v)
}

func flow_assert_value__closure() {rt.P("fixture.go:54:6 flow_assert_value__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:56:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		var i any = x
		if rt.D() {
			i = 2.5
		}
		v, ok := i.(int)
		if !ok {
			v = -5
		}
		sink(v)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:77:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	var i any = x
	if rt.D() {
		i = 2.5
	}
	v, ok := i.(int)
	if !ok {
		v = -5
	}
	sink(v)
}

func flow_assert_value__iface() {rt.P("fixture.go:92:6 flow_assert_value__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_assert_value__field() {rt.P("fixture.go:100:6 flow_assert_value__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	var i any = x
	if rt.D() {
		i = 2.5
	}
	v, ok := i.(int)
	if !ok {
		v = -5
	}
	sink(v)
}

func flow_assert_value__elem() {rt.P("fixture.go:119:6 flow_assert_value__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	var i any = x
	if rt.D() {
		i = 2.5
	}
	v, ok := i.(int)
	if !ok {
		v = -5
	}
	sink(v)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:137:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_assert_value__ref() {rt.P("fixture.go:141:6 flow_assert_value__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	var i any = x
	if rt.D() {
		i = 2.5
	}
	v, ok := i.(int)
	if !ok {
		v = -5
	}
	sink(v)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:160:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	var i any = x
	if rt.D() {
		i = 2.5
	}
	v, ok := i.(int)
	if !ok {
		v = -5
	}
	sink(v)
}

func ctrl_1__call() {rt.P("fixture.go:175:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:180:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:185:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	var i any = x
	if rt.D() {
		i = 2.5
	}
	v, ok := i.(int)
	if !ok {
		v = -5
	}
	sink(v)
}

func ctrl_1__closure() {rt.P("fixture.go:201:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:203:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		var i any = x
		if rt.D() {
			i = 2.5
		}
		v, ok := i.(int)
		if !ok {
			v = -5
		}
		sink(v)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:224:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	var i any = x
	if rt.D() {
		i = 2.5
	}
	v, ok := i.(int)
	if !ok {
		v = -5
	}
	sink(v)
}

func ctrl_1__iface() {rt.P("fixture.go:239:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:247:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	var i any = x
	if rt.D() {
		i = 2.5
	}
	v, ok := i.(int)
	if !ok {
		v = -5
	}
	sink(v)
}

func ctrl_1__elem() {rt.P("fixture.go:266:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	var i any = x
	if rt.D() {
		i = 2.5
	}
	v, ok := i.(int)
	if !ok {
		v = -5
	}
	sink(v)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:284:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:288:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	var i any = x
	if rt.D() {
		i = 2.5
	}
	v, ok := i.(int)
	if !ok {
		v = -5
	}
	sink(v)
}

var flowVariants = map[string]func(){
	"flow_assert_value__call": flow_assert_value__call,
	"flow_assert_value__generic": flow_assert_value__generic,
	"flow_assert_value__closure": flow_assert_value__closure,
	"flow_assert_value__iface": flow_assert_value__iface,
	"flow_assert_value__field": flow_assert_value__field,
	"flow_assert_value__elem": flow_assert_value__elem,
	"flow_assert_value__ref": flow_assert_value__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
