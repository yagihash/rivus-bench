package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
)

func fixture() {rt.P("fixture.go:7:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowApply[A, B any](a A, f func(A) B) B {rt.P("fixture.go:13:6 flowApply")
	return f(a)
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:17:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	f := func(v int) int {rt.P("fixture.go:21:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	return r
}

func flow_generic_call__call() {rt.P("fixture.go:28:6 flow_generic_call__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_generic_call__generic() {rt.P("fixture.go:34:6 flow_generic_call__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:40:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	f := func(v int) int {rt.P("fixture.go:45:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	return r
}

func flow_generic_call__closure() {rt.P("fixture.go:52:6 flow_generic_call__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:54:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		f := func(v int) int {rt.P("fixture.go:58:8 func-lit")
			return v
		}
		r := flowApply[int, int](x, f)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerE interface{ Run(src int) int }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:72:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	f := func(v int) int {rt.P("fixture.go:76:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	return r
}

func flow_generic_call__iface() {rt.P("fixture.go:83:6 flow_generic_call__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:92:22 ctxBoxE.Run")
	x := ctxSrc
	u := 20
	_ = u
	f := func(v int) int {rt.P("fixture.go:96:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	ctxB.f = r
}

func flow_generic_call__field() {rt.P("fixture.go:103:6 flow_generic_call__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:111:6 ctxElemE")
	x := ctxSrc
	u := 20
	_ = u
	f := func(v int) int {rt.P("fixture.go:115:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	return []int{r}
}

func flow_generic_call__elem() {rt.P("fixture.go:122:6 flow_generic_call__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:129:6 ctxOutE")
	x := ctxSrc
	u := 20
	_ = u
	f := func(v int) int {rt.P("fixture.go:133:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	*ctxO = r
}

func flow_generic_call__ref() {rt.P("fixture.go:140:6 flow_generic_call__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:148:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	f := func(v int) int {rt.P("fixture.go:152:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	return r
}

func ctrl_1__call() {rt.P("fixture.go:159:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:165:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:171:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	f := func(v int) int {rt.P("fixture.go:176:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	return r
}

func ctrl_1__closure() {rt.P("fixture.go:183:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:185:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		f := func(v int) int {rt.P("fixture.go:189:8 func-lit")
			return v
		}
		r := flowApply[int, int](x, f)
		return r
	}
	ctxR := ctxCl()
	sink(ctxR)
}

type ctxRunnerC interface{ Run(src int) int }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:203:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	f := func(v int) int {rt.P("fixture.go:207:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:214:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:223:22 ctxBoxC.Run")
	x := 10
	u := ctxSrc
	_ = u
	f := func(v int) int {rt.P("fixture.go:227:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:234:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:242:6 ctxElemC")
	x := 10
	u := ctxSrc
	_ = u
	f := func(v int) int {rt.P("fixture.go:246:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:253:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:260:6 ctxOutC")
	x := 10
	u := ctxSrc
	_ = u
	f := func(v int) int {rt.P("fixture.go:264:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:271:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_generic_call__call": flow_generic_call__call,
	"flow_generic_call__generic": flow_generic_call__generic,
	"flow_generic_call__closure": flow_generic_call__closure,
	"flow_generic_call__iface": flow_generic_call__iface,
	"flow_generic_call__field": flow_generic_call__field,
	"flow_generic_call__elem": flow_generic_call__elem,
	"flow_generic_call__ref": flow_generic_call__ref,
	"ctrl_1__call": ctrl_1__call,
	"ctrl_1__generic": ctrl_1__generic,
	"ctrl_1__closure": ctrl_1__closure,
	"ctrl_1__iface": ctrl_1__iface,
	"ctrl_1__field": ctrl_1__field,
	"ctrl_1__elem": ctrl_1__elem,
	"ctrl_1__ref": ctrl_1__ref,
}
