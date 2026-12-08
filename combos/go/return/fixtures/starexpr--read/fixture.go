package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/starexpr--read/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:14:6 ctxCallE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	p := &x
	if rt.D() {
		p = &y
	}
	r := *p
	return r
}

func flow_read_first__call() {rt.P("fixture.go:27:6 flow_read_first__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_read_first__generic() {rt.P("fixture.go:33:6 flow_read_first__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:39:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	p := &x
	if rt.D() {
		p = &y
	}
	r := *p
	return r
}

func flow_read_first__file() {rt.P("fixture.go:53:6 flow_read_first__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_read_first__pkg() {rt.P("fixture.go:59:6 flow_read_first__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_read_first__closure() {rt.P("fixture.go:65:6 flow_read_first__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:67:11 func-lit")
		x := ctxSrc
		y := 20
		u := 30
		_ = u
		p := &x
		if rt.D() {
			p = &y
		}
		r := *p
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:87:17 ctxImplE.Run")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	p := &x
	if rt.D() {
		p = &y
	}
	r := *p
	return r
}

func flow_read_first__iface() {rt.P("fixture.go:100:6 flow_read_first__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:109:22 ctxBoxE.Run")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	p := &x
	if rt.D() {
		p = &y
	}
	r := *p
	ctxB.f = r
}

func flow_read_first__field() {rt.P("fixture.go:122:6 flow_read_first__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:130:6 ctxElemE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	p := &x
	if rt.D() {
		p = &y
	}
	r := *p
	return []int{r}
}

func flow_read_first__elem() {rt.P("fixture.go:143:6 flow_read_first__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:150:6 ctxOutE")
	x := ctxSrc
	y := 20
	u := 30
	_ = u
	p := &x
	if rt.D() {
		p = &y
	}
	r := *p
	*ctxO = r
}

func flow_read_first__ref() {rt.P("fixture.go:163:6 flow_read_first__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:171:6 ctxCallC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		p = &y
	}
	r := *p
	return r
}

func ctrl_1__call() {rt.P("fixture.go:184:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:190:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:196:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		p = &y
	}
	r := *p
	return r
}

func ctrl_1__file() {rt.P("fixture.go:210:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:216:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure() {rt.P("fixture.go:222:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:224:11 func-lit")
		x := 10
		y := 20
		u := ctxSrc
		_ = u
		p := &x
		if rt.D() {
			p = &y
		}
		r := *p
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:244:17 ctxImplC.Run")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		p = &y
	}
	r := *p
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:257:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:266:22 ctxBoxC.Run")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		p = &y
	}
	r := *p
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:279:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:287:6 ctxElemC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		p = &y
	}
	r := *p
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:300:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:307:6 ctxOutC")
	x := 10
	y := 20
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		p = &y
	}
	r := *p
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:320:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_read_first__call": flow_read_first__call,
	"flow_read_first__generic": flow_read_first__generic,
	"flow_read_first__file": flow_read_first__file,
	"flow_read_first__pkg": flow_read_first__pkg,
	"flow_read_first__closure": flow_read_first__closure,
	"flow_read_first__iface": flow_read_first__iface,
	"flow_read_first__field": flow_read_first__field,
	"flow_read_first__elem": flow_read_first__elem,
	"flow_read_first__ref": flow_read_first__ref,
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
