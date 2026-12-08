package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/return/fixtures/indexlistexpr--func/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowApply[A, B any](a A, f func(A) B) B {rt.P("fixture.go:14:6 flowApply")
	return f(a)
}

func ctxCallE(ctxSrc int) int {rt.P("fixture.go:18:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	f := func(v int) int {rt.P("fixture.go:22:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	return r
}

func flow_generic_call__call() {rt.P("fixture.go:29:6 flow_generic_call__call")
	ctxS := source()
	ctxR := ctxCallE(ctxS)
	sink(ctxR)
}

func flow_generic_call__generic() {rt.P("fixture.go:35:6 flow_generic_call__generic")
	ctxS := source()
	ctxR := ctxGenE(ctxS)
	sink(ctxR)
}

func ctxGenE[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:41:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	f := func(v int) int {rt.P("fixture.go:46:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	return r
}

func flow_generic_call__file() {rt.P("fixture.go:53:6 flow_generic_call__file")
	ctxS := source()
	ctxR := ctxFileE(ctxS)
	sink(ctxR)
}

func flow_generic_call__pkg() {rt.P("fixture.go:59:6 flow_generic_call__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgE(ctxS)
	sink(ctxR)
}

func flow_generic_call__closure() {rt.P("fixture.go:65:6 flow_generic_call__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:67:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		f := func(v int) int {rt.P("fixture.go:71:8 func-lit")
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

func (ctxImplE) Run(ctxSrc int) int {rt.P("fixture.go:85:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	f := func(v int) int {rt.P("fixture.go:89:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	return r
}

func flow_generic_call__iface() {rt.P("fixture.go:96:6 flow_generic_call__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxE struct{ f int }

func (ctxB *ctxBoxE) Run(ctxSrc int) {rt.P("fixture.go:105:22 ctxBoxE.Run")
	x := ctxSrc
	u := 20
	_ = u
	f := func(v int) int {rt.P("fixture.go:109:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	ctxB.f = r
}

func flow_generic_call__field() {rt.P("fixture.go:116:6 flow_generic_call__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemE(ctxSrc int) []int {rt.P("fixture.go:124:6 ctxElemE")
	x := ctxSrc
	u := 20
	_ = u
	f := func(v int) int {rt.P("fixture.go:128:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	return []int{r}
}

func flow_generic_call__elem() {rt.P("fixture.go:135:6 flow_generic_call__elem")
	ctxS := source()
	ctxE := ctxElemE(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutE(ctxSrc int, ctxO *int) {rt.P("fixture.go:142:6 ctxOutE")
	x := ctxSrc
	u := 20
	_ = u
	f := func(v int) int {rt.P("fixture.go:146:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	*ctxO = r
}

func flow_generic_call__ref() {rt.P("fixture.go:153:6 flow_generic_call__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutE(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

func ctxCallC(ctxSrc int) int {rt.P("fixture.go:161:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	f := func(v int) int {rt.P("fixture.go:165:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	return r
}

func ctrl_1__call() {rt.P("fixture.go:172:6 ctrl_1__call")
	ctxS := source()
	ctxR := ctxCallC(ctxS)
	sink(ctxR)
}

func ctrl_1__generic() {rt.P("fixture.go:178:6 ctrl_1__generic")
	ctxS := source()
	ctxR := ctxGenC(ctxS)
	sink(ctxR)
}

func ctxGenC[ctxT ~int](ctxP ctxT) int {rt.P("fixture.go:184:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	f := func(v int) int {rt.P("fixture.go:189:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	return r
}

func ctrl_1__file() {rt.P("fixture.go:196:6 ctrl_1__file")
	ctxS := source()
	ctxR := ctxFileC(ctxS)
	sink(ctxR)
}

func ctrl_1__pkg() {rt.P("fixture.go:202:6 ctrl_1__pkg")
	ctxS := source()
	ctxR := carrier.CtxPkgC(ctxS)
	sink(ctxR)
}

func ctrl_1__closure() {rt.P("fixture.go:208:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() int {rt.P("fixture.go:210:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		f := func(v int) int {rt.P("fixture.go:214:8 func-lit")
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

func (ctxImplC) Run(ctxSrc int) int {rt.P("fixture.go:228:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	f := func(v int) int {rt.P("fixture.go:232:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	return r
}

func ctrl_1__iface() {rt.P("fixture.go:239:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxV := ctxR.Run(ctxS)
	sink(ctxV)
}

type ctxBoxC struct{ f int }

func (ctxB *ctxBoxC) Run(ctxSrc int) {rt.P("fixture.go:248:22 ctxBoxC.Run")
	x := 10
	u := ctxSrc
	_ = u
	f := func(v int) int {rt.P("fixture.go:252:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	ctxB.f = r
}

func ctrl_1__field() {rt.P("fixture.go:259:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.Run(ctxS)
	ctxR := ctxB.f
	sink(ctxR)
}

func ctxElemC(ctxSrc int) []int {rt.P("fixture.go:267:6 ctxElemC")
	x := 10
	u := ctxSrc
	_ = u
	f := func(v int) int {rt.P("fixture.go:271:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	return []int{r}
}

func ctrl_1__elem() {rt.P("fixture.go:278:6 ctrl_1__elem")
	ctxS := source()
	ctxE := ctxElemC(ctxS)
	ctxR := ctxE[0]
	sink(ctxR)
}

func ctxOutC(ctxSrc int, ctxO *int) {rt.P("fixture.go:285:6 ctxOutC")
	x := 10
	u := ctxSrc
	_ = u
	f := func(v int) int {rt.P("fixture.go:289:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	*ctxO = r
}

func ctrl_1__ref() {rt.P("fixture.go:296:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxOutC(ctxS, &ctxSlot)
	ctxR := ctxSlot
	sink(ctxR)
}

var flowVariants = map[string]func(){
	"flow_generic_call__call": flow_generic_call__call,
	"flow_generic_call__generic": flow_generic_call__generic,
	"flow_generic_call__file": flow_generic_call__file,
	"flow_generic_call__pkg": flow_generic_call__pkg,
	"flow_generic_call__closure": flow_generic_call__closure,
	"flow_generic_call__iface": flow_generic_call__iface,
	"flow_generic_call__field": flow_generic_call__field,
	"flow_generic_call__elem": flow_generic_call__elem,
	"flow_generic_call__ref": flow_generic_call__ref,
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
