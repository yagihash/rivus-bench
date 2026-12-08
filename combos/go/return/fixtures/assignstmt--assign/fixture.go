package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:13:6 ctxCallE")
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

func flow_assign_keep__call() {rt.P("fixture.go:29:6 flow_assign_keep__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_assign_keep__generic() {rt.P("fixture.go:35:6 flow_assign_keep__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:41:6 ctxGenE")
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

func flow_assign_keep__closure() {rt.P("fixture.go:58:6 flow_assign_keep__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:60:11 func-lit")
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

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:83:17 ctxImplE.Run")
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

func flow_assign_keep__iface() {rt.P("fixture.go:99:6 flow_assign_keep__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:108:22 ctxBoxE.Run")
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

func flow_assign_keep__field() {rt.P("fixture.go:124:6 flow_assign_keep__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:132:6 ctxElemE")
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

func flow_assign_keep__elem() {rt.P("fixture.go:148:6 flow_assign_keep__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:155:6 ctxOutE")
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

func flow_assign_keep__ref() {rt.P("fixture.go:171:6 flow_assign_keep__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:179:6 ctxCallC")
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

func ctrl_1__call() {rt.P("fixture.go:195:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:201:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:207:6 ctxGenC")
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

func ctrl_1__closure() {rt.P("fixture.go:224:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:226:11 func-lit")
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

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:249:17 ctxImplC.Run")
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

func ctrl_1__iface() {rt.P("fixture.go:265:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:274:22 ctxBoxC.Run")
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

func ctrl_1__field() {rt.P("fixture.go:290:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:298:6 ctxElemC")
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

func ctrl_1__elem() {rt.P("fixture.go:314:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:321:6 ctxOutC")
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

func ctrl_1__ref() {rt.P("fixture.go:337:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_assign_keep__call": flow_assign_keep__call,
	"flow_assign_keep__generic": flow_assign_keep__generic,
	"flow_assign_keep__closure": flow_assign_keep__closure,
	"flow_assign_keep__iface": flow_assign_keep__iface,
	"flow_assign_keep__field": flow_assign_keep__field,
	"flow_assign_keep__elem": flow_assign_keep__elem,
	"flow_assign_keep__ref": flow_assign_keep__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
