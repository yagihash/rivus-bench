package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/caseclause--type/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:14:6 ctxCallE")
	x := ctxSrc
	c := 30
	u := 40
	_ = u
	var i any = x
	if c >= 0 && rt.D() {
		i = 1.5
	}
	r := 0
	switch v := i.(type) {
	case int:
		r = v
	case float64:
		r = 20
	}
	sink(r)
}

func flow_type_bound__call() {rt.P("fixture.go:33:6 flow_type_bound__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_type_bound__generic() {rt.P("fixture.go:38:6 flow_type_bound__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:43:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	c := 30
	u := 40
	_ = u
	var i any = x
	if c >= 0 && rt.D() {
		i = 1.5
	}
	r := 0
	switch v := i.(type) {
	case int:
		r = v
	case float64:
		r = 20
	}
	sink(r)
}

func flow_type_bound__file() {rt.P("fixture.go:63:6 flow_type_bound__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_type_bound__pkg() {rt.P("fixture.go:68:6 flow_type_bound__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_type_bound__closure() {rt.P("fixture.go:73:6 flow_type_bound__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:75:11 func-lit")
		x := ctxSrc
		c := 30
		u := 40
		_ = u
		var i any = x
		if c >= 0 && rt.D() {
			i = 1.5
		}
		r := 0
		switch v := i.(type) {
		case int:
			r = v
		case float64:
			r = 20
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:100:17 ctxImplE.Run")
	x := ctxSrc
	c := 30
	u := 40
	_ = u
	var i any = x
	if c >= 0 && rt.D() {
		i = 1.5
	}
	r := 0
	switch v := i.(type) {
	case int:
		r = v
	case float64:
		r = 20
	}
	sink(r)
}

func flow_type_bound__iface() {rt.P("fixture.go:119:6 flow_type_bound__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_type_bound__field() {rt.P("fixture.go:127:6 flow_type_bound__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	c := 30
	u := 40
	_ = u
	var i any = x
	if c >= 0 && rt.D() {
		i = 1.5
	}
	r := 0
	switch v := i.(type) {
	case int:
		r = v
	case float64:
		r = 20
	}
	sink(r)
}

func flow_type_bound__elem() {rt.P("fixture.go:150:6 flow_type_bound__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	c := 30
	u := 40
	_ = u
	var i any = x
	if c >= 0 && rt.D() {
		i = 1.5
	}
	r := 0
	switch v := i.(type) {
	case int:
		r = v
	case float64:
		r = 20
	}
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:172:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_type_bound__ref() {rt.P("fixture.go:176:6 flow_type_bound__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	c := 30
	u := 40
	_ = u
	var i any = x
	if c >= 0 && rt.D() {
		i = 1.5
	}
	r := 0
	switch v := i.(type) {
	case int:
		r = v
	case float64:
		r = 20
	}
	sink(r)
}

func ctxCallI(ctxSrc int) {rt.P("fixture.go:199:6 ctxCallI")
	x := 10
	c := ctxSrc
	u := 40
	_ = u
	var i any = x
	if c >= 0 && rt.D() {
		i = 1.5
	}
	r := 0
	switch v := i.(type) {
	case int:
		r = v
	case float64:
		r = 20
	}
	sink(r)
}

func flow_type_select__call() {rt.P("fixture.go:218:6 flow_type_select__call")
	ctxS := source()
	ctxCallI(ctxS)
}

func flow_type_select__generic() {rt.P("fixture.go:223:6 flow_type_select__generic")
	ctxS := source()
	ctxGenI(ctxS)
}

func ctxGenI[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:228:6 ctxGenI")
	ctxSrc := int(ctxP)
	x := 10
	c := ctxSrc
	u := 40
	_ = u
	var i any = x
	if c >= 0 && rt.D() {
		i = 1.5
	}
	r := 0
	switch v := i.(type) {
	case int:
		r = v
	case float64:
		r = 20
	}
	sink(r)
}

func flow_type_select__file() {rt.P("fixture.go:248:6 flow_type_select__file")
	ctxS := source()
	ctxFileI(ctxS)
}

func flow_type_select__pkg() {rt.P("fixture.go:253:6 flow_type_select__pkg")
	ctxS := source()
	carrier.CtxPkgI(ctxS)
}

func flow_type_select__closure() {rt.P("fixture.go:258:6 flow_type_select__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:260:11 func-lit")
		x := 10
		c := ctxSrc
		u := 40
		_ = u
		var i any = x
		if c >= 0 && rt.D() {
			i = 1.5
		}
		r := 0
		switch v := i.(type) {
		case int:
			r = v
		case float64:
			r = 20
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerI interface{ Run(src int) }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) {rt.P("fixture.go:285:17 ctxImplI.Run")
	x := 10
	c := ctxSrc
	u := 40
	_ = u
	var i any = x
	if c >= 0 && rt.D() {
		i = 1.5
	}
	r := 0
	switch v := i.(type) {
	case int:
		r = v
	case float64:
		r = 20
	}
	sink(r)
}

func flow_type_select__iface() {rt.P("fixture.go:304:6 flow_type_select__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxR.Run(ctxS)
}

type ctxBoxI struct{ f int }

func flow_type_select__field() {rt.P("fixture.go:312:6 flow_type_select__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	c := ctxSrc
	u := 40
	_ = u
	var i any = x
	if c >= 0 && rt.D() {
		i = 1.5
	}
	r := 0
	switch v := i.(type) {
	case int:
		r = v
	case float64:
		r = 20
	}
	sink(r)
}

func flow_type_select__elem() {rt.P("fixture.go:335:6 flow_type_select__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	c := ctxSrc
	u := 40
	_ = u
	var i any = x
	if c >= 0 && rt.D() {
		i = 1.5
	}
	r := 0
	switch v := i.(type) {
	case int:
		r = v
	case float64:
		r = 20
	}
	sink(r)
}

func ctxStoreI(ctxP *int, ctxV int) {rt.P("fixture.go:357:6 ctxStoreI")
	*ctxP = ctxV
}

func flow_type_select__ref() {rt.P("fixture.go:361:6 flow_type_select__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreI(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	c := ctxSrc
	u := 40
	_ = u
	var i any = x
	if c >= 0 && rt.D() {
		i = 1.5
	}
	r := 0
	switch v := i.(type) {
	case int:
		r = v
	case float64:
		r = 20
	}
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:384:6 ctxCallC")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	var i any = x
	if c >= 0 && rt.D() {
		i = 1.5
	}
	r := 0
	switch v := i.(type) {
	case int:
		r = v
	case float64:
		r = 20
	}
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:403:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:408:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:413:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	var i any = x
	if c >= 0 && rt.D() {
		i = 1.5
	}
	r := 0
	switch v := i.(type) {
	case int:
		r = v
	case float64:
		r = 20
	}
	sink(r)
}

func ctrl_1__file() {rt.P("fixture.go:433:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:438:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:443:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:445:11 func-lit")
		x := 10
		c := 30
		u := ctxSrc
		_ = u
		var i any = x
		if c >= 0 && rt.D() {
			i = 1.5
		}
		r := 0
		switch v := i.(type) {
		case int:
			r = v
		case float64:
			r = 20
		}
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:470:17 ctxImplC.Run")
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	var i any = x
	if c >= 0 && rt.D() {
		i = 1.5
	}
	r := 0
	switch v := i.(type) {
	case int:
		r = v
	case float64:
		r = 20
	}
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:489:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:497:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	var i any = x
	if c >= 0 && rt.D() {
		i = 1.5
	}
	r := 0
	switch v := i.(type) {
	case int:
		r = v
	case float64:
		r = 20
	}
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:520:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	var i any = x
	if c >= 0 && rt.D() {
		i = 1.5
	}
	r := 0
	switch v := i.(type) {
	case int:
		r = v
	case float64:
		r = 20
	}
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:542:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:546:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	c := 30
	u := ctxSrc
	_ = u
	var i any = x
	if c >= 0 && rt.D() {
		i = 1.5
	}
	r := 0
	switch v := i.(type) {
	case int:
		r = v
	case float64:
		r = 20
	}
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_type_bound__call": flow_type_bound__call,
	"flow_type_bound__generic": flow_type_bound__generic,
	"flow_type_bound__file": flow_type_bound__file,
	"flow_type_bound__pkg": flow_type_bound__pkg,
	"flow_type_bound__closure": flow_type_bound__closure,
	"flow_type_bound__iface": flow_type_bound__iface,
	"flow_type_bound__field": flow_type_bound__field,
	"flow_type_bound__elem": flow_type_bound__elem,
	"flow_type_bound__ref": flow_type_bound__ref,
	"flow_type_select__call": flow_type_select__call,
	"flow_type_select__generic": flow_type_select__generic,
	"flow_type_select__file": flow_type_select__file,
	"flow_type_select__pkg": flow_type_select__pkg,
	"flow_type_select__closure": flow_type_select__closure,
	"flow_type_select__iface": flow_type_select__iface,
	"flow_type_select__field": flow_type_select__field,
	"flow_type_select__elem": flow_type_select__elem,
	"flow_type_select__ref": flow_type_select__ref,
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
