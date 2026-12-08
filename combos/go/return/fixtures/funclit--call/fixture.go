package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:13:6 ctxCallE")
	x := 20
	set := func(n int) {rt.P("fixture.go:15:9 func-lit")
		x = n
	}
	n := ctxSrc
	u := 30
	_ = u
	set(n)
	return x
}

func flow_call_store__call() {rt.P("fixture.go:25:6 flow_call_store__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_call_store__generic() {rt.P("fixture.go:31:6 flow_call_store__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:37:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := 20
	set := func(n int) {rt.P("fixture.go:40:9 func-lit")
		x = n
	}
	n := ctxSrc
	u := 30
	_ = u
	set(n)
	return x
}

func flow_call_store__closure() {rt.P("fixture.go:50:6 flow_call_store__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:52:11 func-lit")
		x := 20
		set := func(n int) {rt.P("fixture.go:54:10 func-lit")
			x = n
		}
		n := ctxSrc
		u := 30
		_ = u
		set(n)
		return x
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:71:17 ctxImplE.Run")
	x := 20
	set := func(n int) {rt.P("fixture.go:73:9 func-lit")
		x = n
	}
	n := ctxSrc
	u := 30
	_ = u
	set(n)
	return x
}

func flow_call_store__iface() {rt.P("fixture.go:83:6 flow_call_store__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:92:22 ctxBoxE.Run")
	x := 20
	set := func(n int) {rt.P("fixture.go:94:9 func-lit")
		x = n
	}
	n := ctxSrc
	u := 30
	_ = u
	set(n)
	ctxB.f = x
}

func flow_call_store__field() {rt.P("fixture.go:104:6 flow_call_store__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:112:6 ctxElemE")
	x := 20
	set := func(n int) {rt.P("fixture.go:114:9 func-lit")
		x = n
	}
	n := ctxSrc
	u := 30
	_ = u
	set(n)
	return []int{x}
}

func flow_call_store__elem() {rt.P("fixture.go:124:6 flow_call_store__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:131:6 ctxOutE")
	x := 20
	set := func(n int) {rt.P("fixture.go:133:9 func-lit")
		x = n
	}
	n := ctxSrc
	u := 30
	_ = u
	set(n)
	*ctxO = x
}

func flow_call_store__ref() {rt.P("fixture.go:143:6 flow_call_store__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:151:6 ctxCallC")
	x := 20
	set := func(n int) {rt.P("fixture.go:153:9 func-lit")
		x = n
	}
	n := 10
	u := ctxSrc
	_ = u
	set(n)
	return x
}

func ctrl_1__call() {rt.P("fixture.go:163:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:169:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:175:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 20
	set := func(n int) {rt.P("fixture.go:178:9 func-lit")
		x = n
	}
	n := 10
	u := ctxSrc
	_ = u
	set(n)
	return x
}

func ctrl_1__closure() {rt.P("fixture.go:188:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:190:11 func-lit")
		x := 20
		set := func(n int) {rt.P("fixture.go:192:10 func-lit")
			x = n
		}
		n := 10
		u := ctxSrc
		_ = u
		set(n)
		return x
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:209:17 ctxImplC.Run")
	x := 20
	set := func(n int) {rt.P("fixture.go:211:9 func-lit")
		x = n
	}
	n := 10
	u := ctxSrc
	_ = u
	set(n)
	return x
}

func ctrl_1__iface() {rt.P("fixture.go:221:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:230:22 ctxBoxC.Run")
	x := 20
	set := func(n int) {rt.P("fixture.go:232:9 func-lit")
		x = n
	}
	n := 10
	u := ctxSrc
	_ = u
	set(n)
	ctxB.f = x
}

func ctrl_1__field() {rt.P("fixture.go:242:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:250:6 ctxElemC")
	x := 20
	set := func(n int) {rt.P("fixture.go:252:9 func-lit")
		x = n
	}
	n := 10
	u := ctxSrc
	_ = u
	set(n)
	return []int{x}
}

func ctrl_1__elem() {rt.P("fixture.go:262:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:269:6 ctxOutC")
	x := 20
	set := func(n int) {rt.P("fixture.go:271:9 func-lit")
		x = n
	}
	n := 10
	u := ctxSrc
	_ = u
	set(n)
	*ctxO = x
}

func ctrl_1__ref() {rt.P("fixture.go:281:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_call_store__call": flow_call_store__call,
	"flow_call_store__generic": flow_call_store__generic,
	"flow_call_store__closure": flow_call_store__closure,
	"flow_call_store__iface": flow_call_store__iface,
	"flow_call_store__field": flow_call_store__field,
	"flow_call_store__elem": flow_call_store__elem,
	"flow_call_store__ref": flow_call_store__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
