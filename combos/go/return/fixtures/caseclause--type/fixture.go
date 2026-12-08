package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/caseclause--type/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:14:6 ctxCallE")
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
	return r
}

func flow_type_bound__call() {rt.P("fixture.go:33:6 flow_type_bound__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_type_bound__generic() {rt.P("fixture.go:39:6 flow_type_bound__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:45:6 ctxGenE")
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
	return r
}

func flow_type_bound__file() {rt.P("fixture.go:65:6 flow_type_bound__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_type_bound__pkg() {rt.P("fixture.go:71:6 flow_type_bound__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_type_bound__closure() {rt.P("fixture.go:77:6 flow_type_bound__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:79:11 func-lit")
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
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:105:17 ctxImplE.Run")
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
	return r
}

func flow_type_bound__iface() {rt.P("fixture.go:124:6 flow_type_bound__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:133:22 ctxBoxE.Run")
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
	ctxB.f = r
}

func flow_type_bound__field() {rt.P("fixture.go:152:6 flow_type_bound__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:160:6 ctxElemE")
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
	return []int{r}
}

func flow_type_bound__elem() {rt.P("fixture.go:179:6 flow_type_bound__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:186:6 ctxOutE")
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
	*ctxO = r
}

func flow_type_bound__ref() {rt.P("fixture.go:205:6 flow_type_bound__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallI(ctxSrc int) int {rt.P("fixture.go:213:6 ctxCallI")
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
	return r
}

func flow_type_select__call() {rt.P("fixture.go:232:6 flow_type_select__call")
	ctxS := source()
	ctxR := ctxCallI(ctxS)
	sink(ctxR)
}

func flow_type_select__generic() {rt.P("fixture.go:238:6 flow_type_select__generic")
	ctxS := source()
	ctxR := ctxGenI(ctxS)
	sink(ctxR)
}

func ctxGenI[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:244:6 ctxGenI")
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
	return r
}

func flow_type_select__file() {rt.P("fixture.go:264:6 flow_type_select__file")
	ctxS := source()
	ctxR := ctxFileI(ctxS)
	sink(ctxR)
}

func flow_type_select__pkg() {rt.P("fixture.go:270:6 flow_type_select__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgI(ctxS)
	sink(ctxR)
}

func flow_type_select__closure() {rt.P("fixture.go:276:6 flow_type_select__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:278:11 func-lit")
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
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerI interface{ Run(src int) int }

type ctxImplI struct{}

func (ctxImplI) Run(ctxSrc int) int {rt.P("fixture.go:304:17 ctxImplI.Run")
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
	return r
}

func flow_type_select__iface() {rt.P("fixture.go:323:6 flow_type_select__iface")
	ctxS := source()
	var ctxR ctxRunnerI = ctxImplI{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxI struct{ f int }

func (ctxB *ctxBoxI) Run(ctxSrc int) {rt.P("fixture.go:332:22 ctxBoxI.Run")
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
	ctxB.f = r
}

func flow_type_select__field() {rt.P("fixture.go:351:6 flow_type_select__field")
	ctxS := source()
	var ctxB ctxBoxI
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemI(ctxSrc int) []int {rt.P("fixture.go:359:6 ctxElemI")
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
	return []int{r}
}

func flow_type_select__elem() {rt.P("fixture.go:378:6 flow_type_select__elem")
	ctxS := source()
	ctxE := ctxElemI(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutI(ctxSrc int, ctxO *int) {rt.P("fixture.go:385:6 ctxOutI")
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
	*ctxO = r
}

func flow_type_select__ref() {rt.P("fixture.go:404:6 flow_type_select__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutI(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:412:6 ctxCallC")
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
	return r
}

func ctrl_1__call() {rt.P("fixture.go:431:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:437:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:443:6 ctxGenC")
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
	return r
}

func ctrl_1__file() {rt.P("fixture.go:463:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:469:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure() {rt.P("fixture.go:475:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:477:11 func-lit")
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
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:503:17 ctxImplC.Run")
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
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:522:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:531:22 ctxBoxC.Run")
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
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:550:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:558:6 ctxElemC")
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
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:577:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:584:6 ctxOutC")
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
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:603:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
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
