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
	y := 20
	_ = y
	p := &x
	(*p)++
	sink(x)
}

func flow_step_deref__call() {rt.P("fixture.go:22:6 flow_step_deref__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_step_deref__generic() {rt.P("fixture.go:27:6 flow_step_deref__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:32:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	y := 20
	_ = y
	p := &x
	(*p)++
	sink(x)
}

func flow_step_deref__closure() {rt.P("fixture.go:42:6 flow_step_deref__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:44:11 func-lit")
		x := ctxSrc
		y := 20
		_ = y
		p := &x
		(*p)++
		sink(x)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:59:17 ctxImplE.Run")
	x := ctxSrc
	y := 20
	_ = y
	p := &x
	(*p)++
	sink(x)
}

func flow_step_deref__iface() {rt.P("fixture.go:68:6 flow_step_deref__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_step_deref__field() {rt.P("fixture.go:76:6 flow_step_deref__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	y := 20
	_ = y
	p := &x
	(*p)++
	sink(x)
}

func flow_step_deref__elem() {rt.P("fixture.go:89:6 flow_step_deref__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	y := 20
	_ = y
	p := &x
	(*p)++
	sink(x)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:101:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_step_deref__ref() {rt.P("fixture.go:105:6 flow_step_deref__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	y := 20
	_ = y
	p := &x
	(*p)++
	sink(x)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:118:6 ctxCallC")
	x := 10
	y := ctxSrc
	_ = y
	p := &x
	(*p)++
	sink(x)
}

func ctrl_1__call() {rt.P("fixture.go:127:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:132:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:137:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	y := ctxSrc
	_ = y
	p := &x
	(*p)++
	sink(x)
}

func ctrl_1__closure() {rt.P("fixture.go:147:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:149:11 func-lit")
		x := 10
		y := ctxSrc
		_ = y
		p := &x
		(*p)++
		sink(x)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:164:17 ctxImplC.Run")
	x := 10
	y := ctxSrc
	_ = y
	p := &x
	(*p)++
	sink(x)
}

func ctrl_1__iface() {rt.P("fixture.go:173:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:181:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	y := ctxSrc
	_ = y
	p := &x
	(*p)++
	sink(x)
}

func ctrl_1__elem() {rt.P("fixture.go:194:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	y := ctxSrc
	_ = y
	p := &x
	(*p)++
	sink(x)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:206:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:210:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	y := ctxSrc
	_ = y
	p := &x
	(*p)++
	sink(x)
}

var flowVariants = map[string]func(){
	"flow_step_deref__call": flow_step_deref__call,
	"flow_step_deref__generic": flow_step_deref__generic,
	"flow_step_deref__closure": flow_step_deref__closure,
	"flow_step_deref__iface": flow_step_deref__iface,
	"flow_step_deref__field": flow_step_deref__field,
	"flow_step_deref__elem": flow_step_deref__elem,
	"flow_step_deref__ref": flow_step_deref__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
