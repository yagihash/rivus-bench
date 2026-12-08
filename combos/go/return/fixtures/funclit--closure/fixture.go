package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:13:6 ctxCallE")
	x := 10
	f := func() int {rt.P("fixture.go:15:7 func-lit")
		return x
	}
	x = ctxSrc
	u := 30
	_ = u
	r := f()
	return r
}

func flow_capture_by_reference__call() {rt.P("fixture.go:25:6 flow_capture_by_reference__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_capture_by_reference__generic() {rt.P("fixture.go:31:6 flow_capture_by_reference__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:37:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := 10
	f := func() int {rt.P("fixture.go:40:7 func-lit")
		return x
	}
	x = ctxSrc
	u := 30
	_ = u
	r := f()
	return r
}

func flow_capture_by_reference__closure() {rt.P("fixture.go:50:6 flow_capture_by_reference__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:52:11 func-lit")
		x := 10
		f := func() int {rt.P("fixture.go:54:8 func-lit")
			return x
		}
		x = ctxSrc
		u := 30
		_ = u
		r := f()
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:71:17 ctxImplE.Run")
	x := 10
	f := func() int {rt.P("fixture.go:73:7 func-lit")
		return x
	}
	x = ctxSrc
	u := 30
	_ = u
	r := f()
	return r
}

func flow_capture_by_reference__iface() {rt.P("fixture.go:83:6 flow_capture_by_reference__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:92:22 ctxBoxE.Run")
	x := 10
	f := func() int {rt.P("fixture.go:94:7 func-lit")
		return x
	}
	x = ctxSrc
	u := 30
	_ = u
	r := f()
	ctxB.f = r
}

func flow_capture_by_reference__field() {rt.P("fixture.go:104:6 flow_capture_by_reference__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:112:6 ctxElemE")
	x := 10
	f := func() int {rt.P("fixture.go:114:7 func-lit")
		return x
	}
	x = ctxSrc
	u := 30
	_ = u
	r := f()
	return []int{r}
}

func flow_capture_by_reference__elem() {rt.P("fixture.go:124:6 flow_capture_by_reference__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:131:6 ctxOutE")
	x := 10
	f := func() int {rt.P("fixture.go:133:7 func-lit")
		return x
	}
	x = ctxSrc
	u := 30
	_ = u
	r := f()
	*ctxO = r
}

func flow_capture_by_reference__ref() {rt.P("fixture.go:143:6 flow_capture_by_reference__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:151:6 ctxCallC")
	x := ctxSrc
	f := func() int {rt.P("fixture.go:153:7 func-lit")
		return x
	}
	x = 20
	u := 30
	_ = u
	r := f()
	return r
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
	x := ctxSrc
	f := func() int {rt.P("fixture.go:178:7 func-lit")
		return x
	}
	x = 20
	u := 30
	_ = u
	r := f()
	return r
}

func ctrl_1__closure() {rt.P("fixture.go:188:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:190:11 func-lit")
		x := ctxSrc
		f := func() int {rt.P("fixture.go:192:8 func-lit")
			return x
		}
		x = 20
		u := 30
		_ = u
		r := f()
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:209:17 ctxImplC.Run")
	x := ctxSrc
	f := func() int {rt.P("fixture.go:211:7 func-lit")
		return x
	}
	x = 20
	u := 30
	_ = u
	r := f()
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:221:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:230:22 ctxBoxC.Run")
	x := ctxSrc
	f := func() int {rt.P("fixture.go:232:7 func-lit")
		return x
	}
	x = 20
	u := 30
	_ = u
	r := f()
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:242:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:250:6 ctxElemC")
	x := ctxSrc
	f := func() int {rt.P("fixture.go:252:7 func-lit")
		return x
	}
	x = 20
	u := 30
	_ = u
	r := f()
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:262:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:269:6 ctxOutC")
	x := ctxSrc
	f := func() int {rt.P("fixture.go:271:7 func-lit")
		return x
	}
	x = 20
	u := 30
	_ = u
	r := f()
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:281:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_capture_by_reference__call": flow_capture_by_reference__call,
	"flow_capture_by_reference__generic": flow_capture_by_reference__generic,
	"flow_capture_by_reference__closure": flow_capture_by_reference__closure,
	"flow_capture_by_reference__iface": flow_capture_by_reference__iface,
	"flow_capture_by_reference__field": flow_capture_by_reference__field,
	"flow_capture_by_reference__elem": flow_capture_by_reference__elem,
	"flow_capture_by_reference__ref": flow_capture_by_reference__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
