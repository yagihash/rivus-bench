package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:13:6 ctxCallE")
	var a [2]int
	a[0] = ctxSrc
	a[1] = 20
	c := 30
	u := 40
	_ = u
	p := &a
	if rt.D() {
		p[0] = c
	}
	r := a[0]
	if rt.D() {
		r = a[1]
	}
	return r
}

func flow_array_first__call() {rt.P("fixture.go:31:6 flow_array_first__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_array_first__generic() {rt.P("fixture.go:37:6 flow_array_first__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:43:6 ctxGenE")
	ctxSrc := int(ctxP)
	var a [2]int
	a[0] = ctxSrc
	a[1] = 20
	c := 30
	u := 40
	_ = u
	p := &a
	if rt.D() {
		p[0] = c
	}
	r := a[0]
	if rt.D() {
		r = a[1]
	}
	return r
}

func flow_array_first__closure() {rt.P("fixture.go:62:6 flow_array_first__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:64:11 func-lit")
		var a [2]int
		a[0] = ctxSrc
		a[1] = 20
		c := 30
		u := 40
		_ = u
		p := &a
		if rt.D() {
			p[0] = c
		}
		r := a[0]
		if rt.D() {
			r = a[1]
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:89:17 ctxImplE.Run")
	var a [2]int
	a[0] = ctxSrc
	a[1] = 20
	c := 30
	u := 40
	_ = u
	p := &a
	if rt.D() {
		p[0] = c
	}
	r := a[0]
	if rt.D() {
		r = a[1]
	}
	return r
}

func flow_array_first__iface() {rt.P("fixture.go:107:6 flow_array_first__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:116:22 ctxBoxE.Run")
	var a [2]int
	a[0] = ctxSrc
	a[1] = 20
	c := 30
	u := 40
	_ = u
	p := &a
	if rt.D() {
		p[0] = c
	}
	r := a[0]
	if rt.D() {
		r = a[1]
	}
	ctxB.f = r
}

func flow_array_first__field() {rt.P("fixture.go:134:6 flow_array_first__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:142:6 ctxElemE")
	var a [2]int
	a[0] = ctxSrc
	a[1] = 20
	c := 30
	u := 40
	_ = u
	p := &a
	if rt.D() {
		p[0] = c
	}
	r := a[0]
	if rt.D() {
		r = a[1]
	}
	return []int{r}
}

func flow_array_first__elem() {rt.P("fixture.go:160:6 flow_array_first__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:167:6 ctxOutE")
	var a [2]int
	a[0] = ctxSrc
	a[1] = 20
	c := 30
	u := 40
	_ = u
	p := &a
	if rt.D() {
		p[0] = c
	}
	r := a[0]
	if rt.D() {
		r = a[1]
	}
	*ctxO = r
}

func flow_array_first__ref() {rt.P("fixture.go:185:6 flow_array_first__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:193:6 ctxCallC")
	var a [2]int
	a[0] = 10
	a[1] = 20
	c := 30
	u := ctxSrc
	_ = u
	p := &a
	if rt.D() {
		p[0] = c
	}
	r := a[0]
	if rt.D() {
		r = a[1]
	}
	return r
}

func ctrl_1__call() {rt.P("fixture.go:211:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:217:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:223:6 ctxGenC")
	ctxSrc := int(ctxP)
	var a [2]int
	a[0] = 10
	a[1] = 20
	c := 30
	u := ctxSrc
	_ = u
	p := &a
	if rt.D() {
		p[0] = c
	}
	r := a[0]
	if rt.D() {
		r = a[1]
	}
	return r
}

func ctrl_1__closure() {rt.P("fixture.go:242:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:244:11 func-lit")
		var a [2]int
		a[0] = 10
		a[1] = 20
		c := 30
		u := ctxSrc
		_ = u
		p := &a
		if rt.D() {
			p[0] = c
		}
		r := a[0]
		if rt.D() {
			r = a[1]
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:269:17 ctxImplC.Run")
	var a [2]int
	a[0] = 10
	a[1] = 20
	c := 30
	u := ctxSrc
	_ = u
	p := &a
	if rt.D() {
		p[0] = c
	}
	r := a[0]
	if rt.D() {
		r = a[1]
	}
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:287:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:296:22 ctxBoxC.Run")
	var a [2]int
	a[0] = 10
	a[1] = 20
	c := 30
	u := ctxSrc
	_ = u
	p := &a
	if rt.D() {
		p[0] = c
	}
	r := a[0]
	if rt.D() {
		r = a[1]
	}
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:314:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:322:6 ctxElemC")
	var a [2]int
	a[0] = 10
	a[1] = 20
	c := 30
	u := ctxSrc
	_ = u
	p := &a
	if rt.D() {
		p[0] = c
	}
	r := a[0]
	if rt.D() {
		r = a[1]
	}
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:340:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:347:6 ctxOutC")
	var a [2]int
	a[0] = 10
	a[1] = 20
	c := 30
	u := ctxSrc
	_ = u
	p := &a
	if rt.D() {
		p[0] = c
	}
	r := a[0]
	if rt.D() {
		r = a[1]
	}
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:365:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_array_first__call": flow_array_first__call,
	"flow_array_first__generic": flow_array_first__generic,
	"flow_array_first__closure": flow_array_first__closure,
	"flow_array_first__iface": flow_array_first__iface,
	"flow_array_first__field": flow_array_first__field,
	"flow_array_first__elem": flow_array_first__elem,
	"flow_array_first__ref": flow_array_first__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
