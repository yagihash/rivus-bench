package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:13:6 ctxCallE")
	var (
		y = ctxSrc
		z = 20
	)
	_ = z
	return y
}

func flow_var_init__call() {rt.P("fixture.go:22:6 flow_var_init__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_var_init__generic() {rt.P("fixture.go:28:6 flow_var_init__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:34:6 ctxGenE")
	ctxSrc := int(ctxP)
	var (
		y = ctxSrc
		z = 20
	)
	_ = z
	return y
}

func flow_var_init__closure() {rt.P("fixture.go:44:6 flow_var_init__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:46:11 func-lit")
		var (
			y = ctxSrc
			z = 20
		)
		_ = z
		return y
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:62:17 ctxImplE.Run")
	var (
		y = ctxSrc
		z = 20
	)
	_ = z
	return y
}

func flow_var_init__iface() {rt.P("fixture.go:71:6 flow_var_init__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:80:22 ctxBoxE.Run")
	var (
		y = ctxSrc
		z = 20
	)
	_ = z
	ctxB.f = y
}

func flow_var_init__field() {rt.P("fixture.go:89:6 flow_var_init__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:97:6 ctxElemE")
	var (
		y = ctxSrc
		z = 20
	)
	_ = z
	return []int{y}
}

func flow_var_init__elem() {rt.P("fixture.go:106:6 flow_var_init__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:113:6 ctxOutE")
	var (
		y = ctxSrc
		z = 20
	)
	_ = z
	*ctxO = y
}

func flow_var_init__ref() {rt.P("fixture.go:122:6 flow_var_init__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:130:6 ctxCallC")
	var (
		y = 10
		z = ctxSrc
	)
	_ = z
	return y
}

func ctrl_1__call() {rt.P("fixture.go:139:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:145:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:151:6 ctxGenC")
	ctxSrc := int(ctxP)
	var (
		y = 10
		z = ctxSrc
	)
	_ = z
	return y
}

func ctrl_1__closure() {rt.P("fixture.go:161:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:163:11 func-lit")
		var (
			y = 10
			z = ctxSrc
		)
		_ = z
		return y
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:179:17 ctxImplC.Run")
	var (
		y = 10
		z = ctxSrc
	)
	_ = z
	return y
}

func ctrl_1__iface() {rt.P("fixture.go:188:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:197:22 ctxBoxC.Run")
	var (
		y = 10
		z = ctxSrc
	)
	_ = z
	ctxB.f = y
}

func ctrl_1__field() {rt.P("fixture.go:206:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:214:6 ctxElemC")
	var (
		y = 10
		z = ctxSrc
	)
	_ = z
	return []int{y}
}

func ctrl_1__elem() {rt.P("fixture.go:223:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:230:6 ctxOutC")
	var (
		y = 10
		z = ctxSrc
	)
	_ = z
	*ctxO = y
}

func ctrl_1__ref() {rt.P("fixture.go:239:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_var_init__call": flow_var_init__call,
	"flow_var_init__generic": flow_var_init__generic,
	"flow_var_init__closure": flow_var_init__closure,
	"flow_var_init__iface": flow_var_init__iface,
	"flow_var_init__field": flow_var_init__field,
	"flow_var_init__elem": flow_var_init__elem,
	"flow_var_init__ref": flow_var_init__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
