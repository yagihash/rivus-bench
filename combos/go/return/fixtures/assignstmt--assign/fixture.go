package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/assignstmt--assign/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:14:6 ctxCallE")
	x := ctxSrc
	y := 20
	z := 30
	u := 40
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	return x
}

func flow_assign_keep__call() {rt.P("fixture.go:30:6 flow_assign_keep__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_assign_keep__generic() {rt.P("fixture.go:36:6 flow_assign_keep__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:42:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	y := 20
	z := 30
	u := 40
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	return x
}

func flow_assign_keep__file() {rt.P("fixture.go:59:6 flow_assign_keep__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_assign_keep__pkg() {rt.P("fixture.go:65:6 flow_assign_keep__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_assign_keep__closure() {rt.P("fixture.go:71:6 flow_assign_keep__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:73:11 func-lit")
		x := ctxSrc
		y := 20
		z := 30
		u := 40
		_ = u
		p := &x
		if rt.D() {
			x = y
		}
		if rt.D() {
			*p = z
		}
		return x
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:96:17 ctxImplE.Run")
	x := ctxSrc
	y := 20
	z := 30
	u := 40
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	return x
}

func flow_assign_keep__iface() {rt.P("fixture.go:112:6 flow_assign_keep__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:121:22 ctxBoxE.Run")
	x := ctxSrc
	y := 20
	z := 30
	u := 40
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	ctxB.f = x
}

func flow_assign_keep__field() {rt.P("fixture.go:137:6 flow_assign_keep__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:145:6 ctxElemE")
	x := ctxSrc
	y := 20
	z := 30
	u := 40
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	return []int{x}
}

func flow_assign_keep__elem() {rt.P("fixture.go:161:6 flow_assign_keep__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:168:6 ctxOutE")
	x := ctxSrc
	y := 20
	z := 30
	u := 40
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	*ctxO = x
}

func flow_assign_keep__ref() {rt.P("fixture.go:184:6 flow_assign_keep__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:192:6 ctxCallC")
	x := 10
	y := 20
	z := 30
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	return x
}

func ctrl_1__call() {rt.P("fixture.go:208:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:214:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:220:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	y := 20
	z := 30
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	return x
}

func ctrl_1__file() {rt.P("fixture.go:237:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:243:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure() {rt.P("fixture.go:249:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:251:11 func-lit")
		x := 10
		y := 20
		z := 30
		u := ctxSrc
		_ = u
		p := &x
		if rt.D() {
			x = y
		}
		if rt.D() {
			*p = z
		}
		return x
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:274:17 ctxImplC.Run")
	x := 10
	y := 20
	z := 30
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	return x
}

func ctrl_1__iface() {rt.P("fixture.go:290:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:299:22 ctxBoxC.Run")
	x := 10
	y := 20
	z := 30
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	ctxB.f = x
}

func ctrl_1__field() {rt.P("fixture.go:315:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:323:6 ctxElemC")
	x := 10
	y := 20
	z := 30
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	return []int{x}
}

func ctrl_1__elem() {rt.P("fixture.go:339:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:346:6 ctxOutC")
	x := 10
	y := 20
	z := 30
	u := ctxSrc
	_ = u
	p := &x
	if rt.D() {
		x = y
	}
	if rt.D() {
		*p = z
	}
	*ctxO = x
}

func ctrl_1__ref() {rt.P("fixture.go:362:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_assign_keep__call": flow_assign_keep__call,
	"flow_assign_keep__generic": flow_assign_keep__generic,
	"flow_assign_keep__file": flow_assign_keep__file,
	"flow_assign_keep__pkg": flow_assign_keep__pkg,
	"flow_assign_keep__closure": flow_assign_keep__closure,
	"flow_assign_keep__iface": flow_assign_keep__iface,
	"flow_assign_keep__field": flow_assign_keep__field,
	"flow_assign_keep__elem": flow_assign_keep__elem,
	"flow_assign_keep__ref": flow_assign_keep__ref,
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
