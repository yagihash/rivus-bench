package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	carrier "github.com/yagihash/rivus-bench/combos/go/fixtures/indexlistexpr--func/carrier"
)

func fixture() {rt.P("fixture.go:8:6 fixture")
	rt.T(1)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flowApply[A, B any](a A, f func(A) B) B {rt.P("fixture.go:14:6 flowApply")
	return f(a)
}

func ctxCallE(ctxSrc int) {rt.P("fixture.go:18:6 ctxCallE")
	x := ctxSrc
	u := 20
	_ = u
	f := func(v int) int {rt.P("fixture.go:22:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
}

func flow_generic_call__call() {rt.P("fixture.go:29:6 flow_generic_call__call")
	ctxS := source()
	ctxCallE(ctxS)
}

func flow_generic_call__generic() {rt.P("fixture.go:34:6 flow_generic_call__generic")
	ctxS := source()
	ctxGenE(ctxS)
}

func ctxGenE[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:39:6 ctxGenE")
	ctxSrc := int(ctxP)
	x := ctxSrc
	u := 20
	_ = u
	f := func(v int) int {rt.P("fixture.go:44:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
}

func flow_generic_call__file() {rt.P("fixture.go:51:6 flow_generic_call__file")
	ctxS := source()
	ctxFileE(ctxS)
}

func flow_generic_call__pkg() {rt.P("fixture.go:56:6 flow_generic_call__pkg")
	ctxS := source()
	carrier.CtxPkgE(ctxS)
}

func flow_generic_call__closure() {rt.P("fixture.go:61:6 flow_generic_call__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:63:11 func-lit")
		x := ctxSrc
		u := 20
		_ = u
		f := func(v int) int {rt.P("fixture.go:67:8 func-lit")
			return v
		}
		r := flowApply[int, int](x, f)
		sink(r)
	}
	ctxCl()
}

type ctxRunnerE interface{ Run(src int) }

type ctxImplE struct{}

func (ctxImplE) Run(ctxSrc int) {rt.P("fixture.go:80:17 ctxImplE.Run")
	x := ctxSrc
	u := 20
	_ = u
	f := func(v int) int {rt.P("fixture.go:84:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
}

func flow_generic_call__iface() {rt.P("fixture.go:91:6 flow_generic_call__iface")
	ctxS := source()
	var ctxR ctxRunnerE = ctxImplE{}
	ctxR.Run(ctxS)
}

type ctxBoxE struct{ f int }

func flow_generic_call__field() {rt.P("fixture.go:99:6 flow_generic_call__field")
	ctxS := source()
	var ctxB ctxBoxE
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := ctxSrc
	u := 20
	_ = u
	f := func(v int) int {rt.P("fixture.go:107:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
}

func flow_generic_call__elem() {rt.P("fixture.go:114:6 flow_generic_call__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := ctxSrc
	u := 20
	_ = u
	f := func(v int) int {rt.P("fixture.go:121:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
}

func ctxStoreE(ctxP *int, ctxV int) {rt.P("fixture.go:128:6 ctxStoreE")
	*ctxP = ctxV
}

func flow_generic_call__ref() {rt.P("fixture.go:132:6 flow_generic_call__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreE(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := ctxSrc
	u := 20
	_ = u
	f := func(v int) int {rt.P("fixture.go:140:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
}

func ctxCallC(ctxSrc int) {rt.P("fixture.go:147:6 ctxCallC")
	x := 10
	u := ctxSrc
	_ = u
	f := func(v int) int {rt.P("fixture.go:151:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
}

func ctrl_1__call() {rt.P("fixture.go:158:6 ctrl_1__call")
	ctxS := source()
	ctxCallC(ctxS)
}

func ctrl_1__generic() {rt.P("fixture.go:163:6 ctrl_1__generic")
	ctxS := source()
	ctxGenC(ctxS)
}

func ctxGenC[ctxT ~int](ctxP ctxT) {rt.P("fixture.go:168:6 ctxGenC")
	ctxSrc := int(ctxP)
	x := 10
	u := ctxSrc
	_ = u
	f := func(v int) int {rt.P("fixture.go:173:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
}

func ctrl_1__file() {rt.P("fixture.go:180:6 ctrl_1__file")
	ctxS := source()
	ctxFileC(ctxS)
}

func ctrl_1__pkg() {rt.P("fixture.go:185:6 ctrl_1__pkg")
	ctxS := source()
	carrier.CtxPkgC(ctxS)
}

func ctrl_1__closure() {rt.P("fixture.go:190:6 ctrl_1__closure")
	ctxSrc := source()
	ctxCl := func() {rt.P("fixture.go:192:11 func-lit")
		x := 10
		u := ctxSrc
		_ = u
		f := func(v int) int {rt.P("fixture.go:196:8 func-lit")
			return v
		}
		r := flowApply[int, int](x, f)
		sink(r)
	}
	ctxCl()
}

type ctxRunnerC interface{ Run(src int) }

type ctxImplC struct{}

func (ctxImplC) Run(ctxSrc int) {rt.P("fixture.go:209:17 ctxImplC.Run")
	x := 10
	u := ctxSrc
	_ = u
	f := func(v int) int {rt.P("fixture.go:213:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
}

func ctrl_1__iface() {rt.P("fixture.go:220:6 ctrl_1__iface")
	ctxS := source()
	var ctxR ctxRunnerC = ctxImplC{}
	ctxR.Run(ctxS)
}

type ctxBoxC struct{ f int }

func ctrl_1__field() {rt.P("fixture.go:228:6 ctrl_1__field")
	ctxS := source()
	var ctxB ctxBoxC
	ctxB.f = ctxS
	ctxSrc := ctxB.f
	x := 10
	u := ctxSrc
	_ = u
	f := func(v int) int {rt.P("fixture.go:236:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
}

func ctrl_1__elem() {rt.P("fixture.go:243:6 ctrl_1__elem")
	ctxS := source()
	ctxE := []int{ctxS}
	ctxSrc := ctxE[0]
	x := 10
	u := ctxSrc
	_ = u
	f := func(v int) int {rt.P("fixture.go:250:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
}

func ctxStoreC(ctxP *int, ctxV int) {rt.P("fixture.go:257:6 ctxStoreC")
	*ctxP = ctxV
}

func ctrl_1__ref() {rt.P("fixture.go:261:6 ctrl_1__ref")
	ctxS := source()
	var ctxSlot int
	ctxStoreC(&ctxSlot, ctxS)
	ctxSrc := ctxSlot
	x := 10
	u := ctxSrc
	_ = u
	f := func(v int) int {rt.P("fixture.go:269:7 func-lit")
		return v
	}
	r := flowApply[int, int](x, f)
	sink(r)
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
