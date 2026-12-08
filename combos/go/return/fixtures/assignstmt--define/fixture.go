package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/assignstmt--define/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:14:6 ctxCallE")
	a := ctxSrc
	x := 40
	if rt.D() {
		x := 20
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	return r
}

func flow_define_old__call() {rt.P("fixture.go:32:6 flow_define_old__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_define_old__generic() {rt.P("fixture.go:38:6 flow_define_old__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:44:6 ctxGenE")
	ctxSrc := int(ctxP)
	a := ctxSrc
	x := 40
	if rt.D() {
		x := 20
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	return r
}

func flow_define_old__file() {rt.P("fixture.go:63:6 flow_define_old__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_define_old__pkg() {rt.P("fixture.go:69:6 flow_define_old__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_define_old__closure() {rt.P("fixture.go:75:6 flow_define_old__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:77:11 func-lit")
		a := ctxSrc
		x := 40
		if rt.D() {
			x := 20
			_ = x
		}
		b, a := a, 30
		r := x
		if rt.D() {
			r = b
		}
		if rt.D() {
			r = a
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:102:17 ctxImplE.Run")
	a := ctxSrc
	x := 40
	if rt.D() {
		x := 20
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	return r
}

func flow_define_old__iface() {rt.P("fixture.go:120:6 flow_define_old__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:129:22 ctxBoxE.Run")
	a := ctxSrc
	x := 40
	if rt.D() {
		x := 20
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	ctxB.f = r
}

func flow_define_old__field() {rt.P("fixture.go:147:6 flow_define_old__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:155:6 ctxElemE")
	a := ctxSrc
	x := 40
	if rt.D() {
		x := 20
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	return []int{r}
}

func flow_define_old__elem() {rt.P("fixture.go:173:6 flow_define_old__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:180:6 ctxOutE")
	a := ctxSrc
	x := 40
	if rt.D() {
		x := 20
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	*ctxO = r
}

func flow_define_old__ref() {rt.P("fixture.go:198:6 flow_define_old__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:206:6 ctxCallC")
	a := 10
	x := 40
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	return r
}

func ctrl_1__call() {rt.P("fixture.go:224:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:230:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:236:6 ctxGenC")
	ctxSrc := int(ctxP)
	a := 10
	x := 40
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	return r
}

func ctrl_1__file() {rt.P("fixture.go:255:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:261:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure() {rt.P("fixture.go:267:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:269:11 func-lit")
		a := 10
		x := 40
		if rt.D() {
			x := ctxSrc
			_ = x
		}
		b, a := a, 30
		r := x
		if rt.D() {
			r = b
		}
		if rt.D() {
			r = a
		}
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:294:17 ctxImplC.Run")
	a := 10
	x := 40
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:312:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:321:22 ctxBoxC.Run")
	a := 10
	x := 40
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:339:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:347:6 ctxElemC")
	a := 10
	x := 40
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:365:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:372:6 ctxOutC")
	a := 10
	x := 40
	if rt.D() {
		x := ctxSrc
		_ = x
	}
	b, a := a, 30
	r := x
	if rt.D() {
		r = b
	}
	if rt.D() {
		r = a
	}
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:390:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_define_old__call": flow_define_old__call,
	"flow_define_old__generic": flow_define_old__generic,
	"flow_define_old__file": flow_define_old__file,
	"flow_define_old__pkg": flow_define_old__pkg,
	"flow_define_old__closure": flow_define_old__closure,
	"flow_define_old__iface": flow_define_old__iface,
	"flow_define_old__field": flow_define_old__field,
	"flow_define_old__elem": flow_define_old__elem,
	"flow_define_old__ref": flow_define_old__ref,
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
