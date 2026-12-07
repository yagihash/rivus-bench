package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) {rt.P("fixture.go:13:6 ctxCallE")
	x := 10
	p := &x
	x = ctxSrc
	r := *p
	sink(r)
}

func flow_amp_alias__call() {rt.P("fixture.go:21:6 flow_amp_alias__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_amp_alias__generic() {rt.P("fixture.go:26:6 flow_amp_alias__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:31:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := 10
	p := &x
	x = ctxSrc
	r := *p
	sink(r)
}

func flow_amp_alias__closure() {rt.P("fixture.go:40:6 flow_amp_alias__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:42:11 func-lit")
		x := 10
		p := &x
		x = ctxSrc
		r := *p
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:56:17 ctxImplE.Run")
	x := 10
	p := &x
	x = ctxSrc
	r := *p
	sink(r)
}

func flow_amp_alias__iface() {rt.P("fixture.go:64:6 flow_amp_alias__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_amp_alias__field() {rt.P("fixture.go:72:6 flow_amp_alias__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	p := &x
	x = ctxSrc
	r := *p
	sink(r)
}

func flow_amp_alias__elem() {rt.P("fixture.go:84:6 flow_amp_alias__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	p := &x
	x = ctxSrc
	r := *p
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:95:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_amp_alias__ref() {rt.P("fixture.go:99:6 flow_amp_alias__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	p := &x
	x = ctxSrc
	r := *p
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:111:6 ctxCallC")
	x := ctxSrc
	p := &x
	x = 20
	r := *p
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:119:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:124:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:129:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := ctxSrc
	p := &x
	x = 20
	r := *p
	sink(r)
}

func ctrl_1__closure() {rt.P("fixture.go:138:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:140:11 func-lit")
		x := ctxSrc
		p := &x
		x = 20
		r := *p
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:154:17 ctxImplC.Run")
	x := ctxSrc
	p := &x
	x = 20
	r := *p
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:162:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:170:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	p := &x
	x = 20
	r := *p
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:182:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	p := &x
	x = 20
	r := *p
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:193:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:197:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	p := &x
	x = 20
	r := *p
	sink(r)
}

var flowVariants = map[string]func(){
	"flow_amp_alias__call": flow_amp_alias__call,
	"flow_amp_alias__generic": flow_amp_alias__generic,
	"flow_amp_alias__closure": flow_amp_alias__closure,
	"flow_amp_alias__iface": flow_amp_alias__iface,
	"flow_amp_alias__field": flow_amp_alias__field,
	"flow_amp_alias__elem": flow_amp_alias__elem,
	"flow_amp_alias__ref": flow_amp_alias__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
